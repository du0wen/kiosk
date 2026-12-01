package server_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func testMCPOAuth(t *testing.T, origin, orgID string, session *http.Client) {
	t.Helper()
	resource := origin + "/mcp"
	browser := *session
	browser.CheckRedirect = func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }
	request := func(client *http.Client, method, target, contentType, body, token string, want int) (*http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, target, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if client == &browser && method == http.MethodPost {
			req.Header.Set("Origin", origin)
		}
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		data, err := io.ReadAll(resp.Body)
		if err != nil || resp.StatusCode != want {
			t.Fatalf("%s %s: status %d, want %d; body=%s; error=%v", method, req.URL.Path, resp.StatusCode, want, data, err)
		}
		return resp, data
	}
	decode := func(data []byte, dst any) {
		t.Helper()
		if err := json.Unmarshal(data, dst); err != nil {
			t.Fatalf("decode response: %v", err)
		}
	}
	anon := &http.Client{CheckRedirect: browser.CheckRedirect}
	resp, _ := request(anon, http.MethodPost, resource, "application/json", "", "", http.StatusUnauthorized)
	metadataURL := origin + "/.well-known/oauth-protected-resource/mcp"
	if !strings.Contains(resp.Header.Get("WWW-Authenticate"), metadataURL) {
		t.Fatal("missing protected resource metadata challenge")
	}
	_, data := request(anon, http.MethodGet, metadataURL, "", "", "", http.StatusOK)
	var metadata struct {
		Resource             string
		AuthorizationServers []string `json:"authorization_servers"`
	}
	decode(data, &metadata)
	if metadata.Resource != resource || len(metadata.AuthorizationServers) != 1 || metadata.AuthorizationServers[0] != origin {
		t.Fatalf("unexpected resource metadata: %+v", metadata)
	}
	_, data = request(anon, http.MethodGet, metadata.AuthorizationServers[0]+"/.well-known/oauth-authorization-server", "", "", "", http.StatusOK)
	var endpoints struct {
		Register  string `json:"registration_endpoint"`
		Authorize string `json:"authorization_endpoint"`
		Token     string `json:"token_endpoint"`
	}
	decode(data, &endpoints)

	const callback = "https://client.example.test/oauth/callback"
	request(anon, http.MethodPost, endpoints.Register, "application/json", `{"redirect_uris":["http://client.example.test/callback"]}`, "", http.StatusBadRequest)
	_, data = request(anon, http.MethodPost, endpoints.Register, "application/json", `{"redirect_uris":["`+callback+`"],"token_endpoint_auth_method":"none"}`, "", http.StatusCreated)
	var registration struct {
		ClientID string `json:"client_id"`
	}
	decode(data, &registration)

	verifier := strings.Repeat("a", 48)
	digest := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(digest[:])
	query := url.Values{
		"response_type": {"code"}, "client_id": {registration.ClientID}, "redirect_uri": {callback},
		"code_challenge_method": {"S256"}, "code_challenge": {challenge},
		"resource": {resource}, "scope": {"identity:read"}, "state": {"test-state"},
	}
	query.Set("redirect_uri", "https://other.example.test/callback")
	request(anon, http.MethodGet, endpoints.Authorize+"?"+query.Encode(), "", "", "", http.StatusBadRequest)
	query.Set("redirect_uri", callback)
	authorizeURL := endpoints.Authorize + "?" + query.Encode()
	resp, _ = request(anon, http.MethodGet, authorizeURL, "", "", "", http.StatusFound)
	if !strings.HasPrefix(resp.Header.Get("Location"), origin+"/sign-in?callback=") {
		t.Fatal("unauthenticated authorization did not lead to sign-in")
	}
	resp, _ = request(&browser, http.MethodGet, authorizeURL, "", "", "", http.StatusFound)
	if !strings.HasPrefix(resp.Header.Get("Location"), origin+"/authorize?") {
		t.Fatal("authenticated authorization did not lead to consent")
	}

	decision := func(value string) url.Values {
		payload, err := json.Marshal(map[string]string{
			"clientId": registration.ClientID, "redirectUri": callback, "state": "test-state",
			"codeChallengeMethod": "S256", "codeChallenge": challenge, "scope": "identity:read",
			"resource": resource, "organizationId": orgID, "decision": value,
		})
		if err != nil {
			t.Fatal(err)
		}
		_, data := request(&browser, http.MethodPost, origin+"/api/auth/oauth2/authorize", "application/json", string(payload), "", http.StatusOK)
		var consent struct{ RedirectURL string }
		decode(data, &consent)
		redirectURL, err := url.Parse(consent.RedirectURL)
		if err != nil || !strings.HasPrefix(consent.RedirectURL, callback+"?") || redirectURL.Query().Get("state") != "test-state" {
			t.Fatal("unexpected consent redirect or state")
		}
		return redirectURL.Query()
	}
	if denied := decision("deny"); denied.Get("error") != "access_denied" || denied.Has("code") {
		t.Fatal("cancel should return access_denied")
	}
	code := decision("approve").Get("code")
	if code == "" {
		t.Fatal("missing MCP authorization code")
	}
	form := url.Values{
		"grant_type": {"authorization_code"}, "redirect_uri": {callback}, "client_id": {registration.ClientID},
		"code": {code}, "code_verifier": {verifier}, "resource": {resource},
	}
	request(anon, http.MethodPost, origin+"/api/auth/oauth2/token", "application/x-www-form-urlencoded", form.Encode(), "", http.StatusUnauthorized)
	form.Set("resource", origin+"/api")
	request(anon, http.MethodPost, endpoints.Token, "application/x-www-form-urlencoded", form.Encode(), "", http.StatusBadRequest)
	form.Set("resource", resource)
	form.Set("code_verifier", strings.Repeat("b", 48))
	request(anon, http.MethodPost, endpoints.Token, "application/x-www-form-urlencoded", form.Encode(), "", http.StatusBadRequest)
	form.Set("code_verifier", verifier)
	_, data = request(anon, http.MethodPost, endpoints.Token, "application/x-www-form-urlencoded", form.Encode(), "", http.StatusOK)
	var token struct {
		AccessToken string `json:"access_token"`
		Scope       string
	}
	decode(data, &token)
	if token.AccessToken == "" || token.Scope != "identity:read" {
		t.Fatal("unexpected access token or granted scope")
	}
	request(anon, http.MethodPost, endpoints.Token, "application/x-www-form-urlencoded", form.Encode(), "", http.StatusBadRequest)
	request(anon, http.MethodGet, origin+"/api/v1/me", "", "", token.AccessToken, http.StatusUnauthorized)
	for range 2 {
		_, data = request(anon, http.MethodPost, resource, "application/json", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami"}}`, token.AccessToken, http.StatusOK)
		if !bytes.Contains(data, []byte(orgID)) {
			t.Fatalf("MCP call did not use authorized workspace: %s", data)
		}
	}
	_, data = request(anon, http.MethodPost, resource, "application/json", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"list_pages"}}`, token.AccessToken, http.StatusOK)
	if !bytes.Contains(data, []byte("Token lacks pages:read scope")) {
		t.Fatalf("MCP did not enforce OAuth scope: %s", data)
	}
}
