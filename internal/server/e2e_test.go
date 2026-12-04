package server_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/du0wen/kiosk/internal/cli"
	"github.com/du0wen/kiosk/internal/server"
	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/pkg/client"
)

func TestEndToEndSDKAndRustCLI(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping E2E integration test")
	}

	ctx := context.Background()
	pool, err := db.OpenPool(ctx, dsn, true)
	if err != nil {
		t.Fatalf("OpenPool failed: %v", err)
	}
	defer pool.Close()

	storageDir := t.TempDir()
	cfgPath := filepath.Join(t.TempDir(), "kiosk.config.json")

	// Start httptest server first so we know its dynamic port for APP_ORIGIN and SERVE_ORIGIN
	var rootHandler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rootHandler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	u, _ := url.Parse(ts.URL)
	port := u.Port()
	appOrigin := "http://127.0.0.1:" + port
	serveOrigin := "http://localhost:" + port

	rt := &config.RuntimeConfig{
		ConfigPath:        cfgPath,
		SetupCompleted:    true,
		AllowPublicSignup: true,
		AppOrigin:         appOrigin,
		ServeOrigin:       serveOrigin,
		DatabaseURL:       dsn,
		StorageLocalDir:   storageDir,
		AuthSecret:        "e2e-test-auth-secret-minimum-32-bytes",
		StorageSecret:     "e2e-test-storage-secret-minimum-32b",
		RateLimitSecret:   "e2e-test-ratelimit-secret-minimum-32",
		AdminEmails:       map[string]struct{}{"founder@acme.com": {}},
	}

	rootHandler, err = server.NewHandler(server.Config{
		Runtime: rt,
		Pool:    pool,
	})
	if err != nil {
		t.Fatalf("NewHandler failed: %v", err)
	}

	// 1. Session SignUp + Me
	sessClient := client.NewSessionClient(appOrigin)
	if _, err := sessClient.SignUpEmail(ctx, "Founder", "founder@acme.com", "密码测试一二三"); err == nil || !strings.Contains(err.Error(), "at least 8 characters") {
		t.Fatalf("expected minimum length error for seven characters, got %v", err)
	}
	reg, err := sessClient.SignUpEmail(ctx, "Founder", "founder@acme.com", "test1234")
	if err != nil {
		t.Fatalf("SignUpEmail failed: %v", err)
	}
	if reg.ActiveOrganizationID == "" {
		t.Fatal("expected activeOrganizationId on sign-up")
	}

	if _, err := sessClient.SignInEmail(ctx, "founder@acme.com", "test1234"); err != nil {
		t.Fatalf("SignInEmail with an eight-character password failed: %v", err)
	}

	me, err := sessClient.Me(ctx)
	if err != nil {
		t.Fatalf("Me() failed: %v", err)
	}
	if me.User == nil || me.User.Email != "founder@acme.com" || !me.IsSystemAdmin {
		t.Fatalf("unexpected Me profile: %+v", me)
	}

	// 2. Full CLI OIDC PKCE loopback dance with explicit consent & org selection -> /api/cli/token
	// Create a second organization so we can verify CLI authorization binds to the explicitly selected org (not blindly orgs[0]).
	var secondOrgResp struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	createOrgBody := bytes.NewBufferString(`{"name":"Design Studio","slug":"design-studio"}`)
	createOrgReq, _ := http.NewRequestWithContext(ctx, http.MethodPost, appOrigin+"/api/v1/orgs", createOrgBody)
	createOrgReq.Header.Set("Content-Type", "application/json")
	createOrgHTTPResp, err := sessClient.HTTPClient.Do(createOrgReq)
	if err != nil {
		t.Fatalf("create second org failed: %v", err)
	}
	if createOrgHTTPResp.StatusCode != http.StatusCreated {
		t.Fatalf("create second org status = %d, want 201", createOrgHTTPResp.StatusCode)
	}
	_ = json.NewDecoder(createOrgHTTPResp.Body).Decode(&secondOrgResp)
	createOrgHTTPResp.Body.Close()
	if secondOrgResp.ID == "" {
		t.Fatal("expected second org ID")
	}

	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk-pkce-e2e"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])
	redirectURI := "http://127.0.0.1:54999/callback"

	noRedirectHTTP := &http.Client{
		Jar: sessClient.HTTPClient.Jar,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
	authzURL := appOrigin + "/api/auth/oauth2/authorize?response_type=code&client_id=kiosk-cli&redirect_uri=" +
		url.QueryEscape(redirectURI) + "&scope=openid&state=xyz123&code_challenge=" + challenge + "&code_challenge_method=S256"
	authzResp, err := noRedirectHTTP.Get(authzURL)
	if err != nil {
		t.Fatalf("authorize GET failed: %v", err)
	}
	authzResp.Body.Close()
	if authzResp.StatusCode != http.StatusFound {
		t.Fatalf("authorize status = %d, want 302", authzResp.StatusCode)
	}
	consentLoc, _ := url.Parse(authzResp.Header.Get("Location"))
	if consentLoc.Path != "/authorize" || consentLoc.Query().Get("client_id") != "kiosk-cli" || consentLoc.Query().Get("state") != "xyz123" {
		t.Fatalf("expected GET /api/auth/oauth2/authorize to redirect to /authorize consent page, got %q", authzResp.Header.Get("Location"))
	}

	// 2a. User denies authorization -> returns loopback error=access_denied
	denyPayload, _ := json.Marshal(map[string]string{
		"clientId":            "kiosk-cli",
		"redirectUri":         redirectURI,
		"state":               "xyz123",
		"codeChallenge":       challenge,
		"codeChallengeMethod": "S256",
		"scope":               "openid",
		"decision":            "deny",
	})
	denyResp, err := sessClient.HTTPClient.Post(appOrigin+"/api/auth/oauth2/authorize", "application/json", bytes.NewReader(denyPayload))
	if err != nil {
		t.Fatalf("authorize deny POST failed: %v", err)
	}
	var denyResult struct {
		RedirectURL string `json:"redirectUrl"`
	}
	_ = json.NewDecoder(denyResp.Body).Decode(&denyResult)
	denyResp.Body.Close()
	if denyResp.StatusCode != http.StatusOK {
		t.Fatalf("authorize deny status = %d, want 200", denyResp.StatusCode)
	}
	denyLoc, _ := url.Parse(denyResult.RedirectURL)
	if denyLoc.Query().Get("error") != "access_denied" || denyLoc.Query().Get("state") != "xyz123" {
		t.Fatalf("unexpected deny redirectUrl %q", denyResult.RedirectURL)
	}

	// 2b. User approves authorization for the second organization
	approvePayload, _ := json.Marshal(map[string]string{
		"clientId":            "kiosk-cli",
		"redirectUri":         redirectURI,
		"state":               "xyz123",
		"codeChallenge":       challenge,
		"codeChallengeMethod": "S256",
		"scope":               "openid",
		"organizationId":      secondOrgResp.ID,
		"decision":            "approve",
	})
	approveResp, err := sessClient.HTTPClient.Post(appOrigin+"/api/auth/oauth2/authorize", "application/json", bytes.NewReader(approvePayload))
	if err != nil {
		t.Fatalf("authorize approve POST failed: %v", err)
	}
	var approveResult struct {
		RedirectURL string `json:"redirectUrl"`
	}
	_ = json.NewDecoder(approveResp.Body).Decode(&approveResult)
	approveResp.Body.Close()
	if approveResp.StatusCode != http.StatusOK {
		t.Fatalf("authorize approve status = %d, want 200", approveResp.StatusCode)
	}
	cbLoc, _ := url.Parse(approveResult.RedirectURL)
	authCode := cbLoc.Query().Get("code")
	if authCode == "" || cbLoc.Query().Get("state") != "xyz123" {
		t.Fatalf("unexpected callback redirect %q", approveResult.RedirectURL)
	}

	oidcToken, err := sessClient.ExchangeOIDCToken(ctx, authCode, "kiosk-cli", redirectURI, verifier)
	if err != nil {
		t.Fatalf("ExchangeOIDCToken failed: %v", err)
	}
	cliAPIToken, err := sessClient.MintCLIToken(ctx, oidcToken)
	if err != nil || !strings.HasPrefix(cliAPIToken, "kiosk_api_") {
		t.Fatalf("MintCLIToken = %q, err = %v", cliAPIToken, err)
	}

	// Verify the minted CLI token is bound to the selected second organization
	sdk := client.New(appOrigin + "/api/v1").WithToken(cliAPIToken)
	cliMe, err := sdk.Me(ctx)
	if err != nil {
		t.Fatalf("CLI sdk.Me() failed: %v", err)
	}
	if cliMe.Organization == nil || cliMe.Organization.ID != secondOrgResp.ID {
		t.Fatalf("CLI token bound to org %+v, want %s", cliMe.Organization, secondOrgResp.ID)
	}
	cliOrgs, err := sdk.ListOrgs(ctx)
	if err != nil {
		t.Fatalf("CLI sdk.ListOrgs() failed: %v", err)
	}
	if len(cliOrgs) < 2 {
		t.Fatalf("CLI sdk.ListOrgs() len = %d, want >= 2", len(cliOrgs))
	}
	var activeMatch bool
	for _, o := range cliOrgs {
		if o.ID == secondOrgResp.ID && o.IsActive {
			activeMatch = true
		}
	}
	if !activeMatch {
		t.Fatalf("CLI sdk.ListOrgs() did not mark %s as active: %+v", secondOrgResp.ID, cliOrgs)
	}

	// 3. SDK operations using Bearer kiosk_api_ token
	created, err := sdk.PublishPage(ctx, "<!doctype html><html><body><h1>V1 Report</h1><p>Initial draft</p></body></html>", client.PublishOptions{
		Title:      "V1 Report",
		Visibility: "org",
	})
	if err != nil {
		t.Fatalf("PublishPage failed: %v", err)
	}

	// 4. Dual-origin Serving checks:
	// Unauthenticated or tokenless request to SERVE_ORIGIN/p/<id> redirects to APP_ORIGIN/v/<id>
	rawClient := &http.Client{CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	serveReq, _ := http.NewRequest(http.MethodGet, appOrigin+"/p/"+created.ID, nil)
	serveReq.Host = "localhost:" + port
	serveResp, err := rawClient.Do(serveReq)
	if err != nil {
		t.Fatalf("SERVE_ORIGIN GET failed: %v", err)
	}
	serveResp.Body.Close()
	if serveResp.StatusCode != http.StatusFound || !strings.Contains(serveResp.Header.Get("Location"), "/v/"+created.ID) {
		t.Fatalf("expected org page without k= to redirect to /v/%s, got %d %q", created.ID, serveResp.StatusCode, serveResp.Header.Get("Location"))
	}

	// Switch to public and verify tokenless /p/<id> redirects to /v/<id>, while signed srcUrl enforces strict CSP + 0 Set-Cookie
	if _, err := sdk.PatchPage(ctx, created.ID, client.PagePatchRequest{Visibility: "public", Title: "Public Report"}); err != nil {
		t.Fatalf("PatchPage failed: %v", err)
	}
	pubBareReq, _ := http.NewRequest(http.MethodGet, appOrigin+"/p/"+created.ID, nil)
	pubBareReq.Host = "localhost:" + port
	pubBareResp, err := rawClient.Do(pubBareReq)
	if err != nil {
		t.Fatalf("SERVE_ORIGIN bare public GET failed: %v", err)
	}
	pubBareResp.Body.Close()
	if pubBareResp.StatusCode != http.StatusFound || !strings.Contains(pubBareResp.Header.Get("Location"), "/v/"+created.ID) {
		t.Fatalf("expected bare public /p/%s to redirect to /v/%s, got %d %q", created.ID, created.ID, pubBareResp.StatusCode, pubBareResp.Header.Get("Location"))
	}

	fetchEmbedURL := func(pubID string) string {
		t.Helper()
		vr, vErr := sessClient.HTTPClient.Get(appOrigin + "/api/v1/pages/" + pubID + "/view")
		if vErr != nil || vr.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/v1/pages/%s/view failed: %v %v", pubID, vr, vErr)
		}
		defer vr.Body.Close()
		var vJSON struct {
			SrcURL string `json:"srcUrl"`
		}
		_ = json.NewDecoder(vr.Body).Decode(&vJSON)
		return vJSON.SrcURL
	}

	pubSrcURL := fetchEmbedURL(created.ID)
	pubReq, _ := http.NewRequest(http.MethodGet, pubSrcURL, nil)
	pubReq.Header.Set("Sec-Fetch-Dest", "iframe")
	pubResp, err := rawClient.Do(pubReq)
	if err != nil {
		t.Fatalf("SERVE_ORIGIN public GET failed: %v", err)
	}
	pubBody, _ := io.ReadAll(pubResp.Body)
	pubResp.Body.Close()
	if pubResp.StatusCode != http.StatusOK || !strings.Contains(string(pubBody), "V1 Report") {
		t.Fatalf("unexpected served body: status=%d body=%q", pubResp.StatusCode, string(pubBody))
	}
	if len(pubResp.Cookies()) != 0 {
		t.Fatalf("SERVE_ORIGIN must set 0 cookies, got %+v", pubResp.Cookies())
	}
	if !strings.Contains(pubResp.Header.Get("Content-Security-Policy"), "connect-src 'none'") || !strings.Contains(pubResp.Header.Get("Content-Security-Policy"), "frame-ancestors ") {
		t.Fatalf("missing strict CSP or frame-ancestors on SERVE_ORIGIN: %q", pubResp.Header.Get("Content-Security-Policy"))
	}

	// Top-level document navigation even with ?k= must bounce back to /v/<id>
	docReq, _ := http.NewRequest(http.MethodGet, pubSrcURL, nil)
	docReq.Header.Set("Sec-Fetch-Dest", "document")
	docResp, err := rawClient.Do(docReq)
	if err != nil {
		t.Fatalf("SERVE_ORIGIN document GET failed: %v", err)
	}
	docResp.Body.Close()
	if docResp.StatusCode != http.StatusFound || !strings.Contains(docResp.Header.Get("Location"), "/v/"+created.ID) {
		t.Fatalf("expected Sec-Fetch-Dest: document to redirect to /v/%s, got %d %q", created.ID, docResp.StatusCode, docResp.Header.Get("Location"))
	}

	// Built-in /v/<id> brand shell works without web SPA
	shellResp, err := http.Get(appOrigin + "/v/" + created.ID)
	if err != nil {
		t.Fatalf("GET /v/<id> failed: %v", err)
	}
	shellBody, _ := io.ReadAll(shellResp.Body)
	shellResp.Body.Close()
	if shellResp.StatusCode != http.StatusOK || !strings.Contains(string(shellBody), "<iframe sandbox=\"allow-scripts\"") {
		t.Fatalf("unexpected /v/<id> shell response: %d %q", shellResp.StatusCode, string(shellBody))
	}

	// 5. Update + Version Restore + Export MD/HTML + 503 PDF degradation
	if _, err := sdk.UpdatePage(ctx, created.ID, "<!doctype html><html><body><h1>V2 Updated</h1></body></html>", client.PublishOptions{}); err != nil {
		t.Fatalf("UpdatePage failed: %v", err)
	}
	versions, err := sessClient.ListPageVersions(ctx, created.ID)
	if err != nil || len(versions) != 2 {
		t.Fatalf("ListPageVersions = %+v, err = %v", versions, err)
	}
	if _, err := sessClient.RestorePageVersion(ctx, created.ID, versions[1].ID); err != nil {
		t.Fatalf("RestorePageVersion failed: %v", err)
	}
	mdExport, err := sdk.ExportPage(ctx, created.ID, "md")
	if err != nil || !strings.Contains(string(mdExport.Body), "# V1 Report") {
		t.Fatalf("ExportPage(md) after restore = %+v, err = %v", mdExport, err)
	}
	if _, err := sdk.ExportPage(ctx, created.ID, "pdf"); err == nil {
		t.Fatal("expected pdf export without render service to fail with 503")
	}

	// 6. Starter Templates + MCP JSON-RPC tool call
	imported, err := sessClient.ImportStarterTemplates(ctx)
	if err != nil || imported == 0 {
		t.Fatalf("ImportStarterTemplates = %d, err = %v", imported, err)
	}
	mcpBody := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"whoami","arguments":{}}}`
	mcpReq, _ := http.NewRequest(http.MethodPost, appOrigin+"/mcp", bytes.NewBufferString(mcpBody))
	mcpReq.Header.Set("Authorization", "Bearer "+cliAPIToken)
	mcpReq.Header.Set("Content-Type", "application/json")
	mcpResp, err := http.DefaultClient.Do(mcpReq)
	if err != nil {
		t.Fatalf("POST /mcp failed: %v", err)
	}
	var mcpOut map[string]any
	_ = json.NewDecoder(mcpResp.Body).Decode(&mcpOut)
	mcpResp.Body.Close()
	if mcpResp.StatusCode != http.StatusOK || mcpOut["result"] == nil {
		t.Fatalf("unexpected MCP response: status=%d body=%+v", mcpResp.StatusCode, mcpOut)
	}

	t.Run("MCP OAuth", func(t *testing.T) { testMCPOAuth(t, appOrigin, reg.ActiveOrganizationID, sessClient.HTTPClient) })

	// 7. Black-box regression with v1 Rust CLI binary (when KIOSK_V1_RUST_CLI is configured)
	rustCLI := os.Getenv("KIOSK_V1_RUST_CLI")
	if _, statErr := os.Stat(rustCLI); rustCLI != "" && statErr == nil {
		workDir, _ := filepath.EvalSymlinks(t.TempDir())
		htmlFile := filepath.Join(workDir, "cli-smoke.html")
		_ = os.WriteFile(htmlFile, []byte("<!doctype html><html><body><h1>From Rust CLI</h1></body></html>"), 0o600)

		runCLI := func(args ...string) string {
			t.Helper()
			cmd := exec.Command(rustCLI, args...)
			cmd.Dir = workDir
			cmd.Env = append(os.Environ(),
				"HOME="+workDir,
				"KIOSK_TOKEN="+cliAPIToken,
				"KIOSK_API_BASE="+appOrigin+"/api/v1",
			)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("rust kiosk %v failed: %v\noutput:\n%s", args, err, string(out))
			}
			return string(out)
		}

		whoamiOut := runCLI("whoami")
		if !strings.Contains(whoamiOut, "founder@acme.com") {
			t.Fatalf("unexpected rust CLI whoami output: %q", whoamiOut)
		}

		pubOut := runCLI("publish", "cli-smoke.html", "--title", "Rust CLI Page", "--json")
		var pubJSON struct {
			URL string `json:"url"`
		}
		if err := json.Unmarshal([]byte(pubOut), &pubJSON); err != nil || !strings.Contains(pubJSON.URL, "/v/") {
			t.Fatalf("unexpected rust CLI publish --json output: %q (err=%v)", pubOut, err)
		}
		parts := strings.Split(strings.TrimRight(pubJSON.URL, "/"), "/v/")
		cliPageID := parts[len(parts)-1]
		if len(cliPageID) != 12 {
			t.Fatalf("expected 12-char page ID in URL %q, got %q", pubJSON.URL, cliPageID)
		}

		// Verify .kiosk/pages.json state file written by Rust CLI
		stateBytes, sErr := os.ReadFile(filepath.Join(workDir, ".kiosk", "pages.json"))
		if sErr != nil || !strings.Contains(string(stateBytes), cliPageID) {
			t.Fatalf("expected .kiosk/pages.json to contain %s: %q (err=%v)", cliPageID, string(stateBytes), sErr)
		}

		runCLI("share", cliPageID, "--public")
		listOut := runCLI("list")
		if !strings.Contains(listOut, cliPageID) {
			t.Fatalf("rust CLI list missing %s: %q", cliPageID, listOut)
		}

		mdPath := filepath.Join(workDir, "exported.md")
		runCLI("export", cliPageID, "--format", "md", "-o", mdPath)
		exportedBytes, err := os.ReadFile(mdPath)
		if err != nil || !strings.Contains(string(exportedBytes), "From Rust CLI") {
			t.Fatalf("unexpected rust CLI exported markdown: %q (err=%v)", string(exportedBytes), err)
		}

		tplOut := runCLI("templates")
		if !strings.Contains(tplOut, "exec-report") {
			t.Fatalf("rust CLI templates missing exec-report: %q", tplOut)
		}

		runCLI("delete", cliPageID)
	}

	// 8. Full Go CLI (internal/cli) E2E including real loopback OIDC PKCE `kiosk login`
	goHome, _ := filepath.EvalSymlinks(t.TempDir())
	goWork, _ := filepath.EvalSymlinks(t.TempDir())
	_ = os.WriteFile(filepath.Join(goWork, "report.html"), []byte("<!doctype html><html><body><h1>Go CLI V1</h1></body></html>"), 0o600)

	runGoCLI := func(args ...string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		code := cli.RunWithEnv(args, cli.Options{
			HomeDir: goHome,
			WorkDir: goWork,
			Env:     map[string]string{},
			BrowserOpener: func(authURL string) error {
				go func() {
					resp, err := noRedirectHTTP.Get(authURL)
					if err != nil {
						t.Errorf("open CLI authorization: %v", err)
						return
					}
					resp.Body.Close()
					consentURL, err := resp.Location()
					if err != nil || resp.StatusCode != http.StatusFound || consentURL.Path != "/authorize" {
						t.Errorf("expected CLI consent redirect, got %d %v (%v)", resp.StatusCode, consentURL, err)
						return
					}
					q := consentURL.Query()
					payload, _ := json.Marshal(map[string]string{
						"clientId":            q.Get("client_id"),
						"redirectUri":         q.Get("redirect_uri"),
						"state":               q.Get("state"),
						"codeChallenge":       q.Get("code_challenge"),
						"codeChallengeMethod": q.Get("code_challenge_method"),
						"scope":               q.Get("scope"),
						"organizationId":      secondOrgResp.ID,
						"decision":            "approve",
					})
					approved, err := sessClient.HTTPClient.Post(appOrigin+"/api/auth/oauth2/authorize", "application/json", bytes.NewReader(payload))
					if err != nil {
						t.Errorf("approve CLI authorization: %v", err)
						return
					}
					var result struct {
						RedirectURL string `json:"redirectUrl"`
					}
					err = json.NewDecoder(approved.Body).Decode(&result)
					approved.Body.Close()
					if err != nil || approved.StatusCode != http.StatusOK || result.RedirectURL == "" {
						t.Errorf("expected approved CLI callback, got %d (%v)", approved.StatusCode, err)
						return
					}
					callback, err := sessClient.HTTPClient.Get(result.RedirectURL)
					if err != nil {
						t.Errorf("complete CLI callback: %v", err)
						return
					}
					callback.Body.Close()
				}()
				return nil
			},
		}, &stdout, &stderr)
		if code != 0 {
			t.Fatalf("go kiosk %v exited %d\nstdout: %s\nstderr: %s", args, code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}

	loginOut := runGoCLI("login", "--host", appOrigin)
	if !strings.Contains(loginOut, "Logged in as founder@acme.com") {
		t.Fatalf("unexpected go CLI login output: %q", loginOut)
	}

	goPub1 := runGoCLI("publish", "report.html", "--json")
	var goPubJSON struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal([]byte(goPub1), &goPubJSON); err != nil || !strings.Contains(goPubJSON.URL, "/v/") {
		t.Fatalf("unexpected go CLI publish output: %q", goPub1)
	}
	goParts := strings.Split(strings.TrimRight(goPubJSON.URL, "/"), "/v/")
	goPageID := goParts[len(goParts)-1]

	// Update same file via .kiosk/pages.json mapping
	_ = os.WriteFile(filepath.Join(goWork, "report.html"), []byte("<!doctype html><html><body><h1>Go CLI V2</h1></body></html>"), 0o600)
	runGoCLI("publish", "report.html")
	runGoCLI("share", goPageID, "--public")

	goMD := runGoCLI("export", goPageID, "--format", "md")
	if !strings.Contains(goMD, "# Go CLI V2") {
		t.Fatalf("expected updated markdown from Go CLI, got %q", goMD)
	}

	runGoCLI("install-skill")
	if _, err := os.Stat(filepath.Join(goWork, ".claude", "skills", "kiosk", "SKILL.md")); err != nil {
		t.Fatalf("expected Claude skill installed: %v", err)
	}

	runGoCLI("delete", goPageID)

	// 9. System Admin soft-deleted & blocked page listing and one-click restore
	delCheckReq, _ := http.NewRequest(http.MethodGet, appOrigin+"/p/"+goPageID, nil)
	delCheckReq.Host = "localhost:" + port
	delCheckResp, err := rawClient.Do(delCheckReq)
	if err != nil || delCheckResp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected soft-deleted page /p/%s to return 404, got %v %v", goPageID, delCheckResp, err)
	}
	delCheckResp.Body.Close()

	delListResp, err := sessClient.HTTPClient.Get(appOrigin + "/api/admin/pages/deleted?q=" + goPageID)
	if err != nil || delListResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/admin/pages/deleted status = %v, err = %v", delListResp, err)
	}
	var delListJSON struct {
		Pages []struct {
			PublicID         string `json:"publicId"`
			State            string `json:"state"`
			OrganizationName string `json:"organizationName"`
		} `json:"pages"`
	}
	_ = json.NewDecoder(delListResp.Body).Decode(&delListJSON)
	delListResp.Body.Close()
	if len(delListJSON.Pages) != 1 || delListJSON.Pages[0].PublicID != goPageID || delListJSON.Pages[0].State != "deleted" {
		t.Fatalf("expected soft-deleted page %s in admin recycle list, got %+v", goPageID, delListJSON.Pages)
	}

	restoreReq, _ := http.NewRequest(http.MethodPost, appOrigin+"/api/admin/pages/"+goPageID+"/restore", nil)
	restoreResp, err := sessClient.HTTPClient.Do(restoreReq)
	if err != nil || restoreResp.StatusCode != http.StatusOK {
		t.Fatalf("POST /api/admin/pages/%s/restore failed: %v %v", goPageID, restoreResp, err)
	}
	restoreResp.Body.Close()

	restoredGetReq, _ := http.NewRequest(http.MethodGet, fetchEmbedURL(goPageID), nil)
	restoredGetReq.Header.Set("Sec-Fetch-Dest", "iframe")
	restoredGetResp, err := rawClient.Do(restoredGetReq)
	if err != nil || restoredGetResp.StatusCode != http.StatusOK {
		t.Fatalf("expected restored page /p/%s to return 200, got %v %v", goPageID, restoredGetResp, err)
	}
	restoredBody, _ := io.ReadAll(restoredGetResp.Body)
	restoredGetResp.Body.Close()
	if !strings.Contains(string(restoredBody), "Go CLI V2") {
		t.Fatalf("expected restored body to contain Go CLI V2, got %q", string(restoredBody))
	}

	// 10. Storage profile migration lifecycle: backfill -> replica fallback -> repoint -> purge
	secondaryDir := t.TempDir()
	createProfBody, _ := json.Marshal(map[string]any{
		"name":        "Secondary Storage",
		"provider":    "filesystem",
		"config":      map[string]any{"rootPath": secondaryDir},
		"credentials": map[string]any{},
	})
	createProfResp, err := sessClient.HTTPClient.Post(appOrigin+"/api/admin/storage/profiles", "application/json", bytes.NewReader(createProfBody))
	if err != nil || createProfResp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/admin/storage/profiles failed: %v %v", createProfResp, err)
	}
	createProfResp.Body.Close()

	type storageProfDTO struct {
		ID          string `json:"id"`
		Name        string `json:"name"`
		IsDefault   bool   `json:"isDefault"`
		ObjectCount int32  `json:"objectCount"`
		StoredBytes int64  `json:"storedBytes"`
	}
	listProfiles := func() (src, dst storageProfDTO) {
		t.Helper()
		resp, lErr := sessClient.HTTPClient.Get(appOrigin + "/api/admin/storage/profiles")
		if lErr != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/admin/storage/profiles failed: %v %v", resp, lErr)
		}
		var out struct {
			Profiles []storageProfDTO `json:"profiles"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		for _, p := range out.Profiles {
			if p.Name == "Default Local Storage" {
				src = p
			} else if p.Name == "Secondary Storage" {
				dst = p
			}
		}
		return src, dst
	}

	srcBefore, dstBefore := listProfiles()
	if srcBefore.ObjectCount == 0 || dstBefore.ObjectCount != 0 {
		t.Fatalf("expected initial src objects > 0 and dst objects == 0, got src=%+v dst=%+v", srcBefore, dstBefore)
	}

	runMig := func(kind string) {
		t.Helper()
		b, _ := json.Marshal(map[string]any{
			"kind":            kind,
			"sourceProfileId": srcBefore.ID,
			"targetProfileId": dstBefore.ID,
		})
		r, mErr := sessClient.HTTPClient.Post(appOrigin+"/api/admin/storage/migrations", "application/json", bytes.NewReader(b))
		if mErr != nil || r.StatusCode != http.StatusCreated {
			t.Fatalf("POST /api/admin/storage/migrations (%s) failed: %v %v", kind, r, mErr)
		}
		var migOut struct {
			FailedCount int32  `json:"failedCount"`
			Status      string `json:"status"`
		}
		_ = json.NewDecoder(r.Body).Decode(&migOut)
		r.Body.Close()
		if migOut.FailedCount != 0 || migOut.Status != "completed" {
			t.Fatalf("migration %s expected completed with 0 failures, got %+v", kind, migOut)
		}
	}

	// 10a. Backfill must record replicated objects in page_content so target objectCount matches source
	runMig("backfill")
	srcAfterBackfill, dstAfterBackfill := listProfiles()
	if srcAfterBackfill.ObjectCount != srcBefore.ObjectCount || dstAfterBackfill.ObjectCount != srcBefore.ObjectCount || dstAfterBackfill.StoredBytes != srcBefore.StoredBytes {
		t.Fatalf("after backfill: expected dst usage (%d objs, %d B) to match src (%d objs, %d B)",
			dstAfterBackfill.ObjectCount, dstAfterBackfill.StoredBytes, srcAfterBackfill.ObjectCount, srcAfterBackfill.StoredBytes)
	}

	// 10b. Promote dst to default & disable src BEFORE repoint: serving must seamlessly fall back to enabled replica
	opPost := func(profID, op string) {
		t.Helper()
		req, _ := http.NewRequest(http.MethodPost, appOrigin+"/api/admin/storage/profiles/"+profID+"/"+op, nil)
		resp, oErr := sessClient.HTTPClient.Do(req)
		if oErr != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("POST /api/admin/storage/profiles/%s/%s failed: %v %v", profID, op, resp, oErr)
		}
		resp.Body.Close()
	}
	opPost(dstBefore.ID, "enable")
	opPost(dstBefore.ID, "default")
	opPost(srcBefore.ID, "disable")

	replicaGetReq, _ := http.NewRequest(http.MethodGet, fetchEmbedURL(goPageID), nil)
	replicaGetReq.Header.Set("Sec-Fetch-Dest", "iframe")
	replicaGetResp, err := rawClient.Do(replicaGetReq)
	if err != nil || replicaGetResp.StatusCode != http.StatusOK {
		t.Fatalf("expected replica fallback on /p/%s when source disabled, got %v %v", goPageID, replicaGetResp, err)
	}
	replicaGetResp.Body.Close()

	// 10c. Repoint after backfill must switch page/version references cleanly without unique constraint conflicts
	runMig("repoint")
	// 10d. Purge removes unreferenced source replicas once target holds verified copies
	runMig("purge")
	srcAfterPurge, dstAfterPurge := listProfiles()
	if srcAfterPurge.ObjectCount != 0 || dstAfterPurge.ObjectCount != srcBefore.ObjectCount {
		t.Fatalf("after repoint+purge: expected src=0 and dst=%d, got src=%+v dst=%+v",
			srcBefore.ObjectCount, srcAfterPurge, dstAfterPurge)
	}

	runGoCLI("logout")
}

func TestOrgMemberDisableAndStyleGuideRead(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping E2E integration test")
	}

	ctx := context.Background()
	pool, err := db.OpenPool(ctx, dsn, true)
	if err != nil {
		t.Fatalf("OpenPool failed: %v", err)
	}
	defer pool.Close()

	storageDir := t.TempDir()
	cfgPath := filepath.Join(t.TempDir(), "kiosk.config.json")

	var rootHandler http.Handler
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rootHandler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	u, _ := url.Parse(ts.URL)
	port := u.Port()
	appOrigin := "http://127.0.0.1:" + port
	serveOrigin := "http://localhost:" + port

	rt := &config.RuntimeConfig{
		ConfigPath:        cfgPath,
		SetupCompleted:    true,
		AllowPublicSignup: true,
		AppOrigin:         appOrigin,
		ServeOrigin:       serveOrigin,
		DatabaseURL:       dsn,
		StorageLocalDir:   storageDir,
		AuthSecret:        "e2e-test-auth-secret-minimum-32-bytes",
		StorageSecret:     "e2e-test-storage-secret-minimum-32b",
		RateLimitSecret:   "e2e-test-ratelimit-secret-minimum-32",
	}

	rootHandler, err = server.NewHandler(server.Config{
		Runtime: rt,
		Pool:    pool,
	})
	if err != nil {
		t.Fatalf("NewHandler failed: %v", err)
	}

	ownerClient := client.NewSessionClient(appOrigin)
	if _, err := ownerClient.SignUpEmail(ctx, "Owner", "owner-disable-test@acme.com", "test1234"); err != nil {
		t.Fatalf("owner SignUpEmail failed: %v", err)
	}
	ownerMe, err := ownerClient.Me(ctx)
	if err != nil || ownerMe.Organization == nil {
		t.Fatalf("owner Me failed: %v", err)
	}
	orgID := ownerMe.Organization.ID

	// Import starter templates so there is at least one template to read
	reqImport, _ := http.NewRequest(http.MethodPost, appOrigin+"/api/v1/templates/import-starters", nil)
	respImport, err := ownerClient.HTTPClient.Do(reqImport)
	if err != nil || respImport.StatusCode != http.StatusOK {
		t.Fatalf("import-starters failed: %v %v", respImport, err)
	}
	respImport.Body.Close()

	// Invite a regular member
	invBody, _ := json.Marshal(map[string]any{"email": "member-disable-test@acme.com", "role": "member"})
	respInv, err := ownerClient.HTTPClient.Post(appOrigin+"/api/v1/orgs/"+orgID+"/invitations", "application/json", bytes.NewReader(invBody))
	if err != nil || respInv.StatusCode != http.StatusCreated {
		t.Fatalf("create invitation failed: %v %v", respInv, err)
	}
	var invOut struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(respInv.Body).Decode(&invOut)
	respInv.Body.Close()

	memberClient := client.NewSessionClient(appOrigin)
	if _, err := memberClient.SignUpEmail(ctx, "Member", "member-disable-test@acme.com", "test1234"); err != nil {
		t.Fatalf("member SignUpEmail failed: %v", err)
	}
	reqAcc, _ := http.NewRequest(http.MethodPost, appOrigin+"/api/v1/invitations/"+invOut.ID+"/accept", nil)
	respAcc, err := memberClient.HTTPClient.Do(reqAcc)
	if err != nil || respAcc.StatusCode != http.StatusOK {
		t.Fatalf("accept invitation failed: %v %v", respAcc, err)
	}
	respAcc.Body.Close()

	// Switch member active org to owner's org
	swBody, _ := json.Marshal(map[string]any{"organizationId": orgID})
	respSw, err := memberClient.HTTPClient.Post(appOrigin+"/api/v1/orgs/active", "application/json", bytes.NewReader(swBody))
	if err != nil || respSw.StatusCode != http.StatusOK {
		t.Fatalf("switch active org failed: %v %v", respSw, err)
	}
	respSw.Body.Close()

	// 1. Ordinary member can read style guide details & versions
	respTpl, err := memberClient.HTTPClient.Get(appOrigin + "/api/v1/templates/exec-report")
	if err != nil || respTpl.StatusCode != http.StatusOK {
		t.Fatalf("member GET template failed: %v %v", respTpl, err)
	}
	respTpl.Body.Close()

	respTplVer, err := memberClient.HTTPClient.Get(appOrigin + "/api/v1/templates/exec-report/versions")
	if err != nil || respTplVer.StatusCode != http.StatusOK {
		t.Fatalf("member GET template versions failed: %v %v", respTplVer, err)
	}
	respTplVer.Body.Close()

	// Member publishes a page and creates an API token
	pubResp, err := memberClient.PublishPage(ctx, "<h1>Member Page</h1>", client.PublishOptions{Title: "Member Page", Visibility: "org"})
	if err != nil {
		t.Fatalf("member publish failed: %v", err)
	}
	tokBody, _ := json.Marshal(map[string]any{"name": "member-cli", "scopes": []string{"identity:read", "pages:read"}})
	respTok, err := memberClient.HTTPClient.Post(appOrigin+"/api/v1/tokens", "application/json", bytes.NewReader(tokBody))
	if err != nil || respTok.StatusCode != http.StatusCreated {
		t.Fatalf("create member token failed: %v %v", respTok, err)
	}
	var tokOut struct {
		Token string `json:"token"`
	}
	_ = json.NewDecoder(respTok.Body).Decode(&tokOut)
	respTok.Body.Close()

	// Find memberId in owner's member list
	respMembers, err := ownerClient.HTTPClient.Get(appOrigin + "/api/v1/orgs/" + orgID + "/members")
	if err != nil || respMembers.StatusCode != http.StatusOK {
		t.Fatalf("list members failed: %v %v", respMembers, err)
	}
	var membersOut struct {
		Members []struct {
			ID     string `json:"id"`
			Email  string `json:"email"`
			Status string `json:"status"`
		} `json:"members"`
	}
	_ = json.NewDecoder(respMembers.Body).Decode(&membersOut)
	respMembers.Body.Close()

	var memberID string
	for _, m := range membersOut.Members {
		if m.Email == "member-disable-test@acme.com" {
			memberID = m.ID
			break
		}
	}
	if memberID == "" {
		t.Fatalf("member not found in list")
	}

	// 2. Owner disables member
	disBody, _ := json.Marshal(map[string]any{"disabled": true})
	reqDis, _ := http.NewRequest(http.MethodPatch, appOrigin+"/api/v1/orgs/"+orgID+"/members/"+memberID, bytes.NewReader(disBody))
	reqDis.Header.Set("Content-Type", "application/json")
	respDis, err := ownerClient.HTTPClient.Do(reqDis)
	if err != nil || respDis.StatusCode != http.StatusOK {
		t.Fatalf("disable member failed: %v %v", respDis, err)
	}
	var disOut struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(respDis.Body).Decode(&disOut)
	respDis.Body.Close()
	if disOut.Status != "disabled" {
		t.Fatalf("expected status 'disabled', got %q", disOut.Status)
	}

	// Disabled member's API token is rejected
	reqTokUse, _ := http.NewRequest(http.MethodGet, appOrigin+"/api/v1/pages", nil)
	reqTokUse.Header.Set("Authorization", "Bearer "+tokOut.Token)
	respTokUse, err := http.DefaultClient.Do(reqTokUse)
	if err != nil || respTokUse.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for disabled member API token, got %v %v", respTokUse, err)
	}
	respTokUse.Body.Close()

	// Disabled member's GET /api/v1/orgs omits the disabled org
	respOrgs, err := memberClient.HTTPClient.Get(appOrigin + "/api/v1/orgs")
	if err != nil || respOrgs.StatusCode != http.StatusOK {
		t.Fatalf("member GET orgs failed: %v %v", respOrgs, err)
	}
	var orgsOut struct {
		Organizations []struct {
			ID string `json:"id"`
		} `json:"organizations"`
	}
	_ = json.NewDecoder(respOrgs.Body).Decode(&orgsOut)
	respOrgs.Body.Close()
	for _, o := range orgsOut.Organizations {
		if o.ID == orgID {
			t.Fatalf("disabled org %s should not be listed in member's /api/v1/orgs", orgID)
		}
	}

	// Published page remains intact and accessible to owner
	respOwnerPage, err := ownerClient.HTTPClient.Get(appOrigin + "/api/v1/pages/" + pubResp.ID + "/view")
	if err != nil || respOwnerPage.StatusCode != http.StatusOK {
		t.Fatalf("expected owner to still access member's published page, got %v %v", respOwnerPage, err)
	}
	respOwnerPage.Body.Close()

	// 3. Owner re-enables member
	enBody, _ := json.Marshal(map[string]any{"disabled": false})
	reqEn, _ := http.NewRequest(http.MethodPatch, appOrigin+"/api/v1/orgs/"+orgID+"/members/"+memberID, bytes.NewReader(enBody))
	reqEn.Header.Set("Content-Type", "application/json")
	respEn, err := ownerClient.HTTPClient.Do(reqEn)
	if err != nil || respEn.StatusCode != http.StatusOK {
		t.Fatalf("re-enable member failed: %v %v", respEn, err)
	}
	respEn.Body.Close()

	// Re-enabled member's API token works again
	reqTokUse2, _ := http.NewRequest(http.MethodGet, appOrigin+"/api/v1/pages", nil)
	reqTokUse2.Header.Set("Authorization", "Bearer "+tokOut.Token)
	respTokUse2, err := http.DefaultClient.Do(reqTokUse2)
	if err != nil || respTokUse2.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 after re-enable, got %v %v", respTokUse2, err)
	}
	respTokUse2.Body.Close()
}
