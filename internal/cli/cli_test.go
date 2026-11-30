package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunVersion(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"version"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("code = %d, want 0", code)
	}
	if !strings.Contains(out.String(), "kiosk ") {
		t.Fatalf("stdout = %q, want prefix 'kiosk '", out.String())
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"nope"}, &out, &errBuf)
	if code != 2 {
		t.Fatalf("code = %d, want 2", code)
	}
	if !strings.Contains(errBuf.String(), "unknown command") {
		t.Fatalf("stderr = %q, want unknown command error", errBuf.String())
	}
}

func TestNormalizeAPIBaseAndConfig(t *testing.T) {
	got, err := NormalizeAPIBase("kiosk.company.com/")
	if err != nil || got != "https://kiosk.company.com/api/v1" {
		t.Fatalf("NormalizeAPIBase = %q, err = %v", got, err)
	}
	got2, err := NormalizeAPIBase("http://localhost:58671/api/v1/")
	if err != nil || got2 != "http://localhost:58671/api/v1" {
		t.Fatalf("NormalizeAPIBase = %q, err = %v", got2, err)
	}

	home := t.TempDir()
	if err := SaveConfig(home, Config{Token: "kiosk_api_abc", APIBase: got2}); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	info, err := os.Stat(ConfigPath(home))
	if err != nil {
		t.Fatalf("stat config.json failed: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("expected 0600 permissions on config.json, got %o", info.Mode().Perm())
	}

	resolved := ResolveConfig(home, map[string]string{"KIOSK_TOKEN": "kiosk_api_env"})
	if resolved.Token != "kiosk_api_env" || resolved.APIBase != got2 {
		t.Fatalf("unexpected resolved config: %+v", resolved)
	}
}

func TestStateMappingAndInstallSkill(t *testing.T) {
	root := t.TempDir()
	file := filepath.Join(root, "reports", "q4.html")
	_ = os.MkdirAll(filepath.Dir(file), 0o755)
	_ = os.WriteFile(file, []byte("<h1>Q4</h1>"), 0o600)

	if id, isUpdate := ResolveIdentity(root, file, "", false); isUpdate || id != "" {
		t.Fatalf("expected initial create, got id=%q isUpdate=%v", id, isUpdate)
	}
	if err := WriteMapping(root, "reports/q4.html", PageMapping{ID: "abc123def456", URL: "http://localhost/v/abc123def456"}); err != nil {
		t.Fatalf("WriteMapping failed: %v", err)
	}
	if id, isUpdate := ResolveIdentity(root, file, "", false); !isUpdate || id != "abc123def456" {
		t.Fatalf("expected mapped update to abc123def456, got id=%q isUpdate=%v", id, isUpdate)
	}
	if _, isUpdate := ResolveIdentity(root, file, "", true); isUpdate {
		t.Fatal("expected --new to force create")
	}

}

func TestInstallSkills(t *testing.T) {
	for _, tc := range []struct {
		name          string
		claude, codex bool
		dirs          []string
	}{
		{"both", false, false, []string{".claude", ".agents"}},
		{"claude", true, false, []string{".claude"}},
		{"codex", false, true, []string{".agents"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			agents := filepath.Join(root, "AGENTS.md")
			const existing = "# Existing project instructions\n"
			if err := os.WriteFile(agents, []byte(existing), 0o644); err != nil {
				t.Fatal(err)
			}

			for range 2 {
				written, err := InstallSkills(root, tc.claude, tc.codex)
				if err != nil || len(written) != len(tc.dirs) {
					t.Fatalf("InstallSkills = %v, err = %v", written, err)
				}
				for i, dir := range tc.dirs {
					want := filepath.Join(root, dir, "skills", "kiosk", "SKILL.md")
					if written[i] != want {
						t.Fatalf("installed %s, want %s", written[i], want)
					}
					content, err := os.ReadFile(want)
					if err != nil || !strings.HasPrefix(string(content), "---\nname: kiosk\ndescription:") {
						t.Fatalf("expected skill frontmatter in %s, err = %v", want, err)
					}
				}
			}

			content, err := os.ReadFile(agents)
			if err != nil || string(content) != existing {
				t.Fatalf("AGENTS.md changed: %q, err = %v", content, err)
			}
		})
	}
}

func TestCLICommandsEndToEndMock(t *testing.T) {
	var createdCalls, updatedCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer kiosk_api_test123" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"bad token"}}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/me":
			_, _ = w.Write([]byte(`{"user":{"id":"01936c00-0000-7000-8000-000000000001","name":"Alice","email":"alice@acme.com"},"organization":{"id":"01936c00-0000-7000-8000-000000000002","name":"Acme","slug":"acme"},"role":"owner"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/orgs":
			_, _ = w.Write([]byte(`{"organizations":[{"id":"01936c00-0000-7000-8000-000000000002","name":"Acme","slug":"acme","logoUrl":null,"role":"owner","isActive":true,"createdAt":"2026-11-29T00:00:00Z"},{"id":"01936c00-0000-7000-8000-000000000003","name":"Beta","slug":"beta","logoUrl":null,"role":"member","isActive":false,"createdAt":"2026-11-30T00:00:00Z"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/pages":
			createdCalls++
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"page12345678","url":"http://localhost:58671/v/page12345678","rawUrl":"http://serve/p/page12345678","visibility":"org","createdAt":"2026-11-29T00:00:00Z"}`))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/pages/page12345678":
			updatedCalls++
			_, _ = w.Write([]byte(`{"id":"page12345678","url":"http://localhost:58671/v/page12345678","rawUrl":"http://serve/p/page12345678","visibility":"org","updatedAt":"2026-11-29T00:01:00Z"}`))
		case r.Method == http.MethodPatch && r.URL.Path == "/api/v1/pages/page12345678":
			_, _ = w.Write([]byte(`{"id":"page12345678","url":"http://localhost:58671/v/page12345678","rawUrl":"http://serve/p/page12345678","visibility":"public"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/pages/page12345678/export":
			w.Header().Set("Content-Type", "text/markdown; charset=utf-8")
			_, _ = w.Write([]byte("# Exported MD\n"))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/templates/exec-report":
			_, _ = w.Write([]byte(`{"id":"01936c00-0000-7000-8000-000000000009","slug":"exec-report","name":"Exec","category":"report","version":1,"isDefault":true,"html":"<h1>Shell</h1>","updatedAt":"2026-11-29T00:00:00Z"}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/api/v1/pages/page12345678":
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	workDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(workDir, "demo.html"), []byte("<h1>Demo</h1>"), 0o600)

	execCLI := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := RunWithEnv(args, Options{
			HomeDir:       home,
			WorkDir:       workDir,
			Env:           map[string]string{},
			Stdin:         strings.NewReader(""),
			BrowserOpener: func(string) error { return nil },
		}, &out, &errBuf)
		return code, out.String(), errBuf.String()
	}

	if code, _, errS := execCLI("login", "--token", "kiosk_api_test123", "--host", srv.URL); code != 0 {
		t.Fatalf("login failed (%d): %s", code, errS)
	}

	// orgs lists all organizations the user belongs to
	code, orgsOut, orgsErr := execCLI("orgs")
	if code != 0 {
		t.Fatalf("orgs failed (%d): %s", code, orgsErr)
	}
	var orgsObj struct {
		Organizations []struct {
			Slug     string `json:"slug"`
			Role     string `json:"role"`
			IsActive bool   `json:"isActive"`
		} `json:"organizations"`
	}
	if err := json.Unmarshal([]byte(orgsOut), &orgsObj); err != nil {
		t.Fatalf("orgs output is not valid JSON: %v (out=%q)", err, orgsOut)
	}
	if len(orgsObj.Organizations) != 2 || orgsObj.Organizations[0].Slug != "acme" || !orgsObj.Organizations[0].IsActive || orgsObj.Organizations[1].Slug != "beta" || orgsObj.Organizations[1].IsActive {
		t.Fatalf("unexpected orgs output: %+v", orgsObj.Organizations)
	}

	// 1st publish creates page & writes .kiosk/pages.json
	code, pubOut, _ := execCLI("publish", "demo.html", "--json")
	if code != 0 {
		t.Fatalf("1st publish failed (%d)", code)
	}
	var pubObj map[string]string
	_ = json.Unmarshal([]byte(pubOut), &pubObj)
	if pubObj["url"] != "http://localhost:58671/v/page12345678" || createdCalls != 1 {
		t.Fatalf("unexpected 1st publish: out=%q created=%d", pubOut, createdCalls)
	}

	// 2nd publish of same file automatically updates existing page!
	if code, _, errS := execCLI("publish", "demo.html"); code != 0 {
		t.Fatalf("2nd publish failed (%d): %s", code, errS)
	}
	if updatedCalls != 1 {
		t.Fatalf("expected 2nd publish to call PUT update, updatedCalls=%d", updatedCalls)
	}

	// open prints mapped URL
	if code, openOut, _ := execCLI("open", "demo.html"); code != 0 || !strings.Contains(openOut, "/v/page12345678") {
		t.Fatalf("open failed (%d): %q", code, openOut)
	}

	// share --public
	if code, shareOut, _ := execCLI("share", "page12345678", "--public"); code != 0 || !strings.Contains(shareOut, "(public)") {
		t.Fatalf("share failed (%d): %q", code, shareOut)
	}

	// export --format md prints to stdout when -o omitted
	if code, mdOut, _ := execCLI("export", "page12345678", "--format", "md"); code != 0 || mdOut != "# Exported MD\n" {
		t.Fatalf("export md failed (%d): %q", code, mdOut)
	}

	// template --html prints raw template HTML
	if code, tplOut, _ := execCLI("template", "exec-report", "--html"); code != 0 || strings.TrimSpace(tplOut) != "<h1>Shell</h1>" {
		t.Fatalf("template --html failed (%d): %q", code, tplOut)
	}

	// delete + logout
	if code, _, _ := execCLI("delete", "page12345678"); code != 0 {
		t.Fatal("delete failed")
	}
	if code, _, _ := execCLI("logout"); code != 0 {
		t.Fatal("logout failed")
	}
}

func TestBrowserLoginAccessDenied(t *testing.T) {
	var out bytes.Buffer
	opener := func(authURL string) error {
		go func() {
			parsed, err := url.Parse(authURL)
			if err != nil {
				return
			}
			redirectURI := parsed.Query().Get("redirect_uri")
			state := parsed.Query().Get("state")
			cb, err := url.Parse(redirectURI)
			if err != nil {
				return
			}
			q := cb.Query()
			q.Set("error", "access_denied")
			q.Set("state", state)
			cb.RawQuery = q.Encode()
			resp, err := http.Get(cb.String())
			if err == nil {
				resp.Body.Close()
			}
		}()
		return nil
	}

	_, err := BrowserLogin(context.Background(), "http://127.0.0.1:58671/api/v1", opener, &out)
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "cancelled") && !strings.Contains(strings.ToLower(err.Error()), "denied") {
		t.Fatalf("expected cancellation/denied error, got %v", err)
	}
}
