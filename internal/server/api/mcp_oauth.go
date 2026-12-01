package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/protection"
)

const mcpOAuthPath = "/oauth/mcp"

func (h *Handler) registerMCPOAuthRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", h.handleMCPResourceMetadata)
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", h.handleMCPAuthorizationMetadata)
	mux.HandleFunc("POST "+mcpOAuthPath+"/register", h.handleMCPRegister)
	mux.HandleFunc("GET "+mcpOAuthPath+"/authorize", h.handleMCPAuthorize)
	mux.HandleFunc("POST "+mcpOAuthPath+"/token", h.handleMCPToken)
}

func (h *Handler) handleMCPResourceMetadata(w http.ResponseWriter, _ *http.Request) {
	resource := h.svc.MCPResourceURL()
	writeJSON(w, http.StatusOK, map[string]any{
		"resource": resource, "authorization_servers": []string{strings.TrimSuffix(resource, "/mcp")},
		"bearer_methods_supported": []string{"header"}, "scopes_supported": auth.AllScopes,
	})
}

func (h *Handler) handleMCPAuthorizationMetadata(w http.ResponseWriter, _ *http.Request) {
	issuer := strings.TrimSuffix(h.svc.MCPResourceURL(), "/mcp")
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer": issuer, "authorization_endpoint": issuer + mcpOAuthPath + "/authorize",
		"token_endpoint": issuer + mcpOAuthPath + "/token", "registration_endpoint": issuer + mcpOAuthPath + "/register",
		"response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code"},
		"code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none"},
		"scopes_supported": auth.AllScopes,
	})
}

type mcpClientRegistration struct {
	RedirectURIs            []string `json:"redirect_uris"`
	GrantTypes              []string `json:"grant_types,omitempty"`
	ResponseTypes           []string `json:"response_types,omitempty"`
	TokenEndpointAuthMethod string   `json:"token_endpoint_auth_method,omitempty"`
}

func validMCPRedirect(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || strings.Contains(raw, "#") || len(raw) > 512 {
		return false
	}
	return u.Scheme == "https" || auth.IsLoopbackRedirectURI(raw)
}

func (h *Handler) mcpClientMAC(payload string) []byte {
	mac := hmac.New(sha256.New, []byte(h.svc.Config().AuthSecret))
	mac.Write([]byte("kiosk-mcp-client\x00" + h.svc.MCPResourceURL() + "\x00" + payload))
	return mac.Sum(nil)
}

func (h *Handler) registeredMCPRedirect(clientID, redirect string) bool {
	payload, signature, ok := strings.Cut(clientID, ".")
	if !ok || len(clientID) > 4600 || !validMCPRedirect(redirect) {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(signature)
	if err != nil || !hmac.Equal(sig, h.mcpClientMAC(payload)) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	var registration struct {
		RedirectURIs []string `json:"r"`
	}
	return err == nil && json.Unmarshal(raw, &registration) == nil && slices.Contains(registration.RedirectURIs, redirect)
}

func writeMCPOAuthError(w http.ResponseWriter, status int, code, description string) {
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, status, map[string]string{"error": code, "error_description": description})
}

func (h *Handler) handleMCPRegister(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "mcp-oauth-register", protection.RuleCLI) {
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	var body mcpClientRegistration
	if decodeJSON(r, &body) != nil || len(body.RedirectURIs) == 0 || len(body.RedirectURIs) > 3 {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "Provide one to three redirect URIs")
		return
	}
	for _, redirect := range body.RedirectURIs {
		if !validMCPRedirect(redirect) {
			writeMCPOAuthError(w, http.StatusBadRequest, "invalid_redirect_uri", "Redirects must use HTTPS or loopback HTTP without fragments or credentials")
			return
		}
	}
	if body.TokenEndpointAuthMethod != "" && body.TokenEndpointAuthMethod != "none" ||
		len(body.GrantTypes) > 0 && !slices.Contains(body.GrantTypes, "authorization_code") ||
		len(body.ResponseTypes) > 0 && !slices.Contains(body.ResponseTypes, "code") {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_client_metadata", "Public clients must support authorization_code and code")
		return
	}

	// The signed client ID carries the registered redirect URIs so registration needs no database state.
	raw, _ := json.Marshal(struct {
		Nonce        string   `json:"n"`
		RedirectURIs []string `json:"r"`
	}{auth.GenerateRandomOpaqueToken("").Plaintext, body.RedirectURIs})
	payload := base64.RawURLEncoding.EncodeToString(raw)
	clientID := payload + "." + base64.RawURLEncoding.EncodeToString(h.mcpClientMAC(payload))
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{
		"client_id": clientID, "redirect_uris": body.RedirectURIs, "token_endpoint_auth_method": "none",
		"grant_types": []string{"authorization_code"}, "response_types": []string{"code"},
	})
}

func (h *Handler) validateMCPAuthorization(resource, clientID, redirect, method, challenge, scope string) ([]string, error) {
	if resource != h.svc.MCPResourceURL() || !h.registeredMCPRedirect(clientID, redirect) {
		return nil, errors.New("invalid resource, client, or redirect URI")
	}
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(challenge)
	if method != "S256" || err != nil || len(decoded) != sha256.Size {
		return nil, errors.New("PKCE with a valid S256 challenge is required")
	}
	return auth.NormalizeScopes(strings.Fields(scope))
}

func (h *Handler) handleMCPAuthorize(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer")
	q := r.URL.Query()
	if q.Get("response_type") != "code" {
		writeMCPOAuthError(w, http.StatusBadRequest, "unsupported_response_type", "Expected response_type=code")
		return
	}
	scopes, err := h.validateMCPAuthorization(q.Get("resource"), q.Get("client_id"), q.Get("redirect_uri"), q.Get("code_challenge_method"), q.Get("code_challenge"), q.Get("scope"))
	if err != nil {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_request", err.Error())
		return
	}
	q.Set("scope", strings.Join(scopes, " "))
	h.redirectToConsent(w, r, q.Encode())
}

func (h *Handler) handleMCPToken(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "mcp-oauth-token", protection.RuleCLI) {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	mediaType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mediaType != "application/x-www-form-urlencoded" || r.ParseForm() != nil {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_request", "Expected a form-encoded token request")
		return
	}
	form := r.PostForm
	if form.Get("grant_type") != "authorization_code" {
		writeMCPOAuthError(w, http.StatusBadRequest, "unsupported_grant_type", "Expected grant_type=authorization_code")
		return
	}
	if form.Get("resource") != h.svc.MCPResourceURL() {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_target", "Invalid MCP resource")
		return
	}
	clientID, redirect := form.Get("client_id"), form.Get("redirect_uri")
	if !h.registeredMCPRedirect(clientID, redirect) {
		writeMCPOAuthError(w, http.StatusBadRequest, "invalid_client", "Unknown client or redirect URI")
		return
	}
	token, expires, scopes, err := h.svc.ExchangeMCPAuthCode(r.Context(), form.Get("code"), clientID, redirect, form.Get("code_verifier"))
	if err != nil {
		if err.Status >= 500 {
			writeMCPOAuthError(w, err.Status, "server_error", err.Message)
		} else {
			writeMCPOAuthError(w, http.StatusBadRequest, "invalid_grant", err.Message)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": expires, "scope": strings.Join(scopes, " ")})
}
