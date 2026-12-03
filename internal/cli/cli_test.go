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
	cfg := Config{ActiveOrg: "acme", Profiles: map[string]Profile{
		"acme": {Token: "kiosk_api_abc", APIBase: got2, OrgID: "org-a", OrgSlug: "acme", OrgName: "Acme"},
	}}
	if err := SaveConfig(home, cfg); err != nil {
		t.Fatalf("SaveConfig failed: %v", err)
	}
	info, err := os.Stat(ConfigPath(home))
	if err != nil {
		t.Fatalf("stat config.json failed: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Errorf("expected 0600 permissions on config.json, got %o", info.Mode().Perm())
	}
	if loaded := LoadConfig(home); loaded.ActiveOrg != "acme" || loaded.Profiles["acme"].Token != "kiosk_api_abc" {
		t.Fatalf("unexpected loaded config: %+v", loaded)
	}

	resolved, err := ResolveCredentials(home, map[string]string{"KIOSK_TOKEN": "kiosk_api_env"}, "")
	if err != nil || resolved.Token != "kiosk_api_env" || resolved.APIBase != got2 || !resolved.FromEnv {
		t.Fatalf("unexpected resolved credentials: %+v, err = %v", resolved, err)
	}
}

func TestResolveCredentials(t *testing.T) {
	home := t.TempDir()
	cfg := Config{ActiveOrg: "acme", Profiles: map[string]Profile{
		"acme": {Token: "tok_a", APIBase: "https://a.example/api/v1", OrgID: "org-a", OrgSlug: "acme", OrgName: "Acme Inc"},
		"beta": {Token: "tok_b", APIBase: "https://b.example/api/v1", OrgID: "org-b", OrgSlug: "beta", OrgName: "Beta Team"},
	}}
	if err := SaveConfig(home, cfg); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		env       map[string]string
		orgFlag   string
		wantToken string
		wantOrg   string
		explicit  bool
		wantErr   string
	}{
		{name: "active org", env: map[string]string{}, wantToken: "tok_a", wantOrg: "org-a"},
		{name: "flag by slug", env: map[string]string{}, orgFlag: "beta", wantToken: "tok_b", wantOrg: "org-b", explicit: true},
		{name: "flag by name", env: map[string]string{}, orgFlag: "beta team", wantToken: "tok_b", wantOrg: "org-b", explicit: true},
		{name: "flag by id", env: map[string]string{}, orgFlag: "org-b", wantToken: "tok_b", wantOrg: "org-b", explicit: true},
		{name: "KIOSK_ORG env", env: map[string]string{"KIOSK_ORG": "beta"}, wantToken: "tok_b", wantOrg: "org-b", explicit: true},
		{name: "flag beats KIOSK_ORG", env: map[string]string{"KIOSK_ORG": "beta"}, orgFlag: "acme", wantToken: "tok_a", wantOrg: "org-a", explicit: true},
		{name: "unknown org", env: map[string]string{}, orgFlag: "gamma", wantErr: "not logged in to organization"},
		{name: "flag with KIOSK_TOKEN", env: map[string]string{"KIOSK_TOKEN": "tok_env"}, orgFlag: "beta", wantErr: "cannot be combined"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveCredentials(home, tc.env, tc.orgFlag)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Token != tc.wantToken || got.OrgID != tc.wantOrg || got.Explicit != tc.explicit {
				t.Fatalf("got %+v", got)
			}
		})
	}

	empty := t.TempDir()
	if _, err := ResolveCredentials(empty, map[string]string{}, ""); err == nil || !strings.Contains(err.Error(), "not logged in") {
		t.Fatalf("expected not logged in error, got %v", err)
	}
}

func TestMultiOrgProfiles(t *testing.T) {
	orgs := map[string]struct{ id, slug, name string }{
		"Bearer tok_a": {"org-a", "acme", "Acme"},
		"Bearer tok_b": {"org-b", "beta", "Beta"},
	}
	type call struct{ method, path, auth string }
	var calls []call
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		org, ok := orgs[auth]
		if !ok {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":{"code":"unauthorized","message":"bad token"}}`))
			return
		}
		calls = append(calls, call{r.Method, r.URL.Path, auth})
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/me":
			_, _ = w.Write([]byte(`{"user":{"id":"u1","name":"Alice","email":"alice@example.com"},"organization":{"id":"` + org.id + `","name":"` + org.name + `","slug":"` + org.slug + `"},"role":"owner"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/orgs":
			_, _ = w.Write([]byte(`{"organizations":[{"id":"org-a","name":"Acme","slug":"acme","role":"owner","isActive":false,"createdAt":"2026-11-29T00:00:00Z"},{"id":"org-b","name":"Beta","slug":"beta","role":"member","isActive":false,"createdAt":"2026-11-30T00:00:00Z"},{"id":"org-c","name":"Gamma","slug":"gamma","role":"member","isActive":false,"createdAt":"2026-11-30T00:00:00Z"}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/pages":
			id := "page-" + org.slug
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":"` + id + `","url":"http://app/v/` + id + `","rawUrl":"http://serve/p/` + id + `","visibility":"org","createdAt":"2026-11-29T00:00:00Z"}`))
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/api/v1/pages/"):
			id := strings.TrimPrefix(r.URL.Path, "/api/v1/pages/")
			_, _ = w.Write([]byte(`{"id":"` + id + `","url":"http://app/v/` + id + `","rawUrl":"http://serve/p/` + id + `","visibility":"org","updatedAt":"2026-11-29T00:01:00Z"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	home := t.TempDir()
	workDir := t.TempDir()
	_ = os.WriteFile(filepath.Join(workDir, "demo.html"), []byte("<h1>Demo</h1>"), 0o600)
	env := map[string]string{}
	execCLI := func(args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := RunWithEnv(args, Options{HomeDir: home, WorkDir: workDir, Env: env, BrowserOpener: func(string) error { return nil }}, &out, &errBuf)
		return code, out.String(), errBuf.String()
	}
	mustRun := func(args ...string) (string, string) {
		t.Helper()
		code, out, errS := execCLI(args...)
		if code != 0 {
			t.Fatalf("%v failed (%d): %s", args, code, errS)
		}
		return out, errS
	}
	lastCall := func() call { return calls[len(calls)-1] }

	// Logging in to a second org adds a profile instead of replacing the first.
	mustRun("login", "--token", "tok_a", "--host", srv.URL)
	if out, _ := mustRun("login", "--token", "tok_b", "--host", srv.URL); !strings.Contains(out, "Beta") {
		t.Fatalf("login output should name the organization: %q", out)
	}
	cfg := LoadConfig(home)
	if cfg.ActiveOrg != "beta" || len(cfg.Profiles) != 2 || cfg.Profiles["acme"].Token != "tok_a" || cfg.Profiles["beta"].OrgID != "org-b" {
		t.Fatalf("unexpected config after two logins: %+v", cfg)
	}

	// use without args prints the current org; use <org> switches.
	if out, _ := mustRun("use"); !strings.Contains(out, "beta") {
		t.Fatalf("use should print current org, got %q", out)
	}
	if code, _, errS := execCLI("use", "gamma"); code == 0 || !strings.Contains(errS, "kiosk login") {
		t.Fatalf("use unknown org should fail with login hint (%d): %s", code, errS)
	}
	mustRun("use", "Acme")
	if LoadConfig(home).ActiveOrg != "acme" {
		t.Fatal("use Acme did not switch active org")
	}

	// orgs prints a human-readable table by default and JSON with --json.
	tableOut, _ := mustRun("orgs")
	for _, want := range []string{"CURRENT", "SLUG", "NAME", "ROLE", "STATUS", "*", "acme", "beta", "gamma", "logged in", "not logged in"} {
		if !strings.Contains(tableOut, want) {
			t.Fatalf("orgs table missing %q in %q", want, tableOut)
		}
	}
	out, _ := mustRun("orgs", "--json")
	var orgsObj struct {
		Organizations []struct {
			Slug     string `json:"slug"`
			LoggedIn bool   `json:"loggedIn"`
			Current  bool   `json:"current"`
		} `json:"organizations"`
	}
	if err := json.Unmarshal([]byte(out), &orgsObj); err != nil || len(orgsObj.Organizations) != 3 {
		t.Fatalf("orgs output invalid: %v %q", err, out)
	}
	for _, o := range orgsObj.Organizations {
		wantLogged := o.Slug != "gamma"
		wantCurrent := o.Slug == "acme"
		if o.LoggedIn != wantLogged || o.Current != wantCurrent {
			t.Fatalf("unexpected annotation for %s: %+v", o.Slug, o)
		}
	}

	// --org applies to a single command only.
	mustRun("whoami", "--org", "beta")
	if lastCall().auth != "Bearer tok_b" {
		t.Fatalf("--org beta should use tok_b, got %s", lastCall().auth)
	}
	if LoadConfig(home).ActiveOrg != "acme" {
		t.Fatal("--org must not change the active org")
	}

	// Publish in acme records the org in .kiosk/pages.json.
	mustRun("publish", "demo.html")
	if c := lastCall(); c.method != http.MethodPost || c.auth != "Bearer tok_a" {
		t.Fatalf("unexpected publish call: %+v", c)
	}
	if m := ReadState(workDir).Pages["demo.html"]; m.ID != "page-acme" || m.OrgID != "org-a" || m.OrgSlug != "acme" {
		t.Fatalf("unexpected mapping: %+v", m)
	}

	// After switching orgs, re-publishing updates the page in its original org.
	mustRun("use", "beta")
	_, errS := mustRun("publish", "demo.html")
	if c := lastCall(); c.method != http.MethodPut || c.path != "/api/v1/pages/page-acme" || c.auth != "Bearer tok_a" {
		t.Fatalf("expected update in original org, got %+v", c)
	}
	if !strings.Contains(errS, "acme") {
		t.Fatalf("expected a note about updating in acme, got %q", errS)
	}

	// An explicit, conflicting --org is rejected unless --new is given.
	if code, _, errS := execCLI("publish", "demo.html", "--org", "beta"); code == 0 || !strings.Contains(errS, "--new") {
		t.Fatalf("conflicting --org should fail with --new hint (%d): %s", code, errS)
	}
	mustRun("publish", "demo.html", "--org", "beta", "--new")
	if c := lastCall(); c.method != http.MethodPost || c.auth != "Bearer tok_b" {
		t.Fatalf("expected new page in beta, got %+v", c)
	}
	if m := ReadState(workDir).Pages["demo.html"]; m.ID != "page-beta" || m.OrgID != "org-b" {
		t.Fatalf("unexpected mapping after --new: %+v", m)
	}

	// KIOSK_TOKEN cannot be combined with --org.
	env["KIOSK_TOKEN"] = "tok_a"
	if code, _, errS := execCLI("whoami", "--org", "beta"); code == 0 || !strings.Contains(errS, "cannot be combined") {
		t.Fatalf("expected KIOSK_TOKEN/--org conflict (%d): %s", code, errS)
	}
	delete(env, "KIOSK_TOKEN")

	// logout --org removes one profile; logout removes the active one; --all clears everything.
	mustRun("logout", "--org", "acme")
	if cfg := LoadConfig(home); len(cfg.Profiles) != 1 || cfg.ActiveOrg != "beta" {
		t.Fatalf("unexpected config after logout --org acme: %+v", cfg)
	}
	mustRun("login", "--token", "tok_a", "--host", srv.URL)
	mustRun("logout")
	if cfg := LoadConfig(home); len(cfg.Profiles) != 1 || cfg.ActiveOrg != "" || cfg.Profiles["beta"].Token != "tok_b" {
		t.Fatalf("unexpected config after logout: %+v", cfg)
	}
	mustRun("logout", "--all")
	if cfg := LoadConfig(home); len(cfg.Profiles) != 0 {
		t.Fatalf("logout --all should clear profiles: %+v", cfg)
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
			_, _ = w.Write([]byte(`{"id":"01936c00-0000-7000-8000-000000000009","slug":"exec-report","name":"Exec","category":"report","promptGuidelines":"# Exec Style\nUse clean cards.","version":1,"isDefault":false,"updatedAt":"2026-11-29T00:00:00Z"}`))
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

	// orgs lists all organizations the user belongs to (table by default, JSON with --json)
	code, orgsTableOut, orgsTableErr := execCLI("orgs")
	if code != 0 {
		t.Fatalf("orgs failed (%d): %s", code, orgsTableErr)
	}
	if !strings.Contains(orgsTableOut, "acme") || !strings.Contains(orgsTableOut, "beta") {
		t.Fatalf("unexpected orgs table output: %q", orgsTableOut)
	}
	code, orgsOut, orgsErr := execCLI("orgs", "--json")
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

	// template --raw prints Markdown style guidelines
	if code, tplOut, _ := execCLI("template", "exec-report", "--raw"); code != 0 || strings.TrimSpace(tplOut) != "# Exec Style\nUse clean cards." {
		t.Fatalf("template --raw failed (%d): %q", code, tplOut)
	}

	// install-skill includes on-demand template discovery instructions
	if code, _, errS := execCLI("install-skill", "--codex"); code != 0 {
		t.Fatalf("install-skill failed (%d): %s", code, errS)
	}
	skillBytes, err := os.ReadFile(filepath.Join(workDir, ".agents", "skills", "kiosk", "SKILL.md"))
	if err != nil {
		t.Fatalf("read installed SKILL.md: %v", err)
	}
	skillText := string(skillBytes)
	if !strings.Contains(skillText, "kiosk templates") || !strings.Contains(skillText, "kiosk template <slug> --raw") {
		t.Fatalf("expected SKILL.md to document template commands, got %q", skillText)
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

func TestListOutput(t *testing.T) {
	const cursor = "2026-11-30T12:00:00.123456Z"
	const payload = `{"pages":[{"id":"abc123","title":"Release notes","visibility":"org","url":"https://example.test/v/abc123","rawUrl":"https://raw.example.test/p/abc123","viewCount":10}],"total":3,"nextCursor":"` + cursor + `"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/pages" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		if got := r.URL.Query().Get("cursor"); got != "" {
			if got != cursor {
				t.Errorf("cursor = %q, want %q", got, cursor)
			}
			_, _ = w.Write([]byte(`{"pages":[{"id":"def456","title":"Older page"}],"total":1,"nextCursor":null}`))
			return
		}
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	opts := Options{HomeDir: t.TempDir(), WorkDir: t.TempDir(), Env: map[string]string{
		"KIOSK_TOKEN": "test-token", "KIOSK_API_BASE": server.URL + "/api/v1",
	}}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := RunWithEnv(args, opts, &out, &stderr); code != 0 {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		return out.String()
	}
	t.Run("table", func(t *testing.T) {
		out := run(t, "list")
		for _, want := range []string{"ID", "TITLE", "VISIBILITY", "URL", "abc123", "Release notes", "org", "https://example.test/v/abc123", "Showing 1 of 3 pages", "Next cursor: " + cursor} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
		if strings.Contains(out, "raw.example.test") || strings.Contains(out, "viewCount") {
			t.Errorf("unexpected API fields in %q", out)
		}
	})
	t.Run("next page", func(t *testing.T) {
		out := run(t, "list", "--cursor", cursor)
		if !strings.Contains(out, "Older page") || strings.Contains(out, "Next cursor:") {
			t.Fatalf("unexpected final page: %s", out)
		}
		out = run(t, "list", "--cursor", cursor, "--json")
		if !strings.Contains(out, `"id": "def456"`) || !strings.Contains(out, `"nextCursor": null`) {
			t.Fatalf("unexpected final JSON page: %s", out)
		}
	})
	t.Run("json", func(t *testing.T) {
		out := run(t, "list", "--json")
		var res struct {
			Pages []struct {
				RawURL string
			}
			NextCursor string
			Total      int
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || res.Total != 3 || res.NextCursor != cursor || len(res.Pages) != 1 || res.Pages[0].RawURL != "https://raw.example.test/p/abc123" {
			t.Fatalf("unexpected JSON: %s (%v)", out, err)
		}
	})
}

func TestTemplatesOutput(t *testing.T) {
	const tplUUID = "01936c00-0000-7000-8000-000000000009"
	const payload = `{"templates":[{"id":"` + tplUUID + `","slug":"exec-report","name":"Exec","category":"report","description":"Quarterly\n  board   summary","promptGuidelines":"# Exec Style\nUse clean cards.","version":1,"isDefault":true,"updatedAt":"2026-11-29T00:00:00Z"},{"id":"01936c00-0000-7000-8000-000000000010","slug":"minimal-note","name":"Minimal","category":"note","description":null,"promptGuidelines":"# Minimal","version":2,"isDefault":false,"updatedAt":"2026-11-30T00:00:00Z"}]}`
	empty := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/templates" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		if empty {
			_, _ = w.Write([]byte(`{"templates":[]}`))
			return
		}
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	opts := Options{HomeDir: t.TempDir(), WorkDir: t.TempDir(), Env: map[string]string{
		"KIOSK_TOKEN": "test-token", "KIOSK_API_BASE": server.URL + "/api/v1",
	}}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := RunWithEnv(args, opts, &out, &stderr); code != 0 {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		return out.String()
	}

	t.Run("table", func(t *testing.T) {
		out := run(t, "templates")
		for _, want := range []string{"SLUG", "NAME", "CATEGORY", "VERSION", "DEFAULT", "DESCRIPTION", "exec-report", "Exec", "report", "v1", "yes", "Quarterly board summary", "minimal-note", "Minimal", "note", "v2"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
		for _, unwanted := range []string{"promptGuidelines", "updatedAt", tplUUID, "# Exec Style", "Use clean cards."} {
			if strings.Contains(out, unwanted) {
				t.Errorf("unexpected raw field/value %q in %q", unwanted, out)
			}
		}
	})

	t.Run("empty", func(t *testing.T) {
		empty = true
		defer func() { empty = false }()
		out := run(t, "templates")
		if strings.TrimSpace(out) != "No templates found." {
			t.Fatalf("unexpected empty output: %q", out)
		}
	})

	t.Run("json", func(t *testing.T) {
		out := run(t, "templates", "--json")
		var res struct {
			Templates []struct {
				ID               string `json:"id"`
				Slug             string `json:"slug"`
				PromptGuidelines string `json:"promptGuidelines"`
			} `json:"templates"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Templates) != 2 || res.Templates[0].ID != tplUUID || res.Templates[0].Slug != "exec-report" || !strings.Contains(res.Templates[0].PromptGuidelines, "# Exec Style") {
			t.Fatalf("unexpected JSON: %s (%v)", out, err)
		}
	})
}

func TestTemplateOutput(t *testing.T) {
	const tplUUID = "01936c00-0000-7000-8000-000000000009"
	const payload = `{"id":"` + tplUUID + `","slug":"exec-report","name":"Exec","category":"report","description":"Quarterly\n  board   summary","promptGuidelines":"# Exec Style\nUse clean cards.\n","version":1,"isDefault":true,"updatedAt":"2026-11-29T00:00:00Z"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/templates/exec-report" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(payload))
	}))
	defer server.Close()

	opts := Options{HomeDir: t.TempDir(), WorkDir: t.TempDir(), Env: map[string]string{
		"KIOSK_TOKEN": "test-token", "KIOSK_API_BASE": server.URL + "/api/v1",
	}}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := RunWithEnv(args, opts, &out, &stderr); code != 0 {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		return out.String()
	}

	t.Run("formatted", func(t *testing.T) {
		out := run(t, "template", "exec-report")
		for _, want := range []string{"Name:", "Exec", "Slug:", "exec-report", "Category:", "report", "Version:", "v1", "Default:", "yes", "Description:", "Quarterly board summary", "\n\n# Exec Style\nUse clean cards."} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
		for _, unwanted := range []string{"{", "}", tplUUID, "promptGuidelines", "updatedAt"} {
			if strings.Contains(out, unwanted) {
				t.Errorf("unexpected raw JSON/field %q in %q", unwanted, out)
			}
		}
	})

	t.Run("raw", func(t *testing.T) {
		out := run(t, "template", "exec-report", "--raw")
		if strings.TrimSpace(out) != "# Exec Style\nUse clean cards." {
			t.Fatalf("unexpected raw output: %q", out)
		}
	})

	t.Run("json", func(t *testing.T) {
		out := run(t, "template", "exec-report", "--json")
		var res struct {
			ID               string `json:"id"`
			Slug             string `json:"slug"`
			PromptGuidelines string `json:"promptGuidelines"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || res.ID != tplUUID || res.Slug != "exec-report" || !strings.Contains(res.PromptGuidelines, "# Exec Style") {
			t.Fatalf("unexpected JSON: %s (%v)", out, err)
		}
	})

	t.Run("raw and json conflict", func(t *testing.T) {
		var out, stderr bytes.Buffer
		code := RunWithEnv([]string{"template", "exec-report", "--raw", "--json"}, opts, &out, &stderr)
		if code != 2 || !strings.Contains(stderr.String(), "--raw") || !strings.Contains(stderr.String(), "--json") {
			t.Fatalf("expected exit 2 with conflict error, got %d stderr=%q", code, stderr.String())
		}
	})
}

func TestOrgsOutput(t *testing.T) {
	const orgA = "01936c00-0000-7000-8000-000000000002"
	const orgB = "01936c00-0000-7000-8000-000000000003"
	empty := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/me":
			_, _ = w.Write([]byte(`{"user":{"id":"u1","name":"Alice","email":"alice@acme.com"},"organization":{"id":"` + orgA + `","name":"Acme","slug":"acme"},"role":"owner"}`))
		case "/api/v1/orgs":
			if empty {
				_, _ = w.Write([]byte(`{"organizations":[]}`))
				return
			}
			_, _ = w.Write([]byte(`{"organizations":[{"id":"` + orgA + `","name":"Acme","slug":"acme","logoUrl":null,"role":"owner","isActive":true,"createdAt":"2026-11-29T00:00:00Z"},{"id":"` + orgB + `","name":"Beta","slug":"beta","logoUrl":null,"role":"member","isActive":false,"createdAt":"2026-11-30T00:00:00Z"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	home := t.TempDir()
	if err := SaveConfig(home, Config{
		ActiveOrg: "acme",
		Profiles: map[string]Profile{
			"acme": {Token: "tok_a", APIBase: server.URL + "/api/v1", OrgID: orgA, OrgSlug: "acme", OrgName: "Acme"},
		},
	}); err != nil {
		t.Fatal(err)
	}
	opts := Options{HomeDir: home, WorkDir: t.TempDir(), Env: map[string]string{}}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := RunWithEnv(args, opts, &out, &stderr); code != 0 {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		return out.String()
	}

	t.Run("table", func(t *testing.T) {
		out := run(t, "orgs")
		for _, want := range []string{"CURRENT", "SLUG", "NAME", "ROLE", "STATUS", "*", "acme", "Acme", "owner", "logged in", "beta", "Beta", "member", "not logged in"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
		for _, unwanted := range []string{"logoUrl", "isActive", "createdAt", orgA, orgB} {
			if strings.Contains(out, unwanted) {
				t.Errorf("unexpected raw field/value %q in %q", unwanted, out)
			}
		}
	})

	t.Run("empty", func(t *testing.T) {
		empty = true
		defer func() { empty = false }()
		out := run(t, "orgs")
		if strings.TrimSpace(out) != "No organizations found." {
			t.Fatalf("unexpected empty output: %q", out)
		}
	})

	t.Run("json", func(t *testing.T) {
		out := run(t, "orgs", "--json")
		var res struct {
			Organizations []struct {
				ID       string `json:"id"`
				Slug     string `json:"slug"`
				LoggedIn bool   `json:"loggedIn"`
				Current  bool   `json:"current"`
			} `json:"organizations"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || len(res.Organizations) != 2 {
			t.Fatalf("unexpected JSON: %s (%v)", out, err)
		}
		if !res.Organizations[0].LoggedIn || !res.Organizations[0].Current || res.Organizations[1].LoggedIn || res.Organizations[1].Current {
			t.Fatalf("unexpected org flags: %+v", res.Organizations)
		}
	})
}

func TestWhoamiOutput(t *testing.T) {
	const userID = "01936c00-0000-7000-8000-000000000001"
	const orgID = "01936c00-0000-7000-8000-000000000002"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/me" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"user":{"id":"` + userID + `","name":"Alice","email":"alice@acme.com"},"organization":{"id":"` + orgID + `","name":"Acme","slug":"acme"},"role":"owner","isSystemAdmin":true}`))
	}))
	defer server.Close()

	opts := Options{HomeDir: t.TempDir(), WorkDir: t.TempDir(), Env: map[string]string{
		"KIOSK_TOKEN": "test-token", "KIOSK_API_BASE": server.URL + "/api/v1",
	}}
	run := func(t *testing.T, args ...string) string {
		t.Helper()
		var out, stderr bytes.Buffer
		if code := RunWithEnv(args, opts, &out, &stderr); code != 0 {
			t.Fatalf("exit %d: %s", code, &stderr)
		}
		return out.String()
	}

	t.Run("formatted", func(t *testing.T) {
		out := run(t, "whoami")
		for _, want := range []string{"User:", "Alice <alice@acme.com>", "Organization:", "Acme (acme)", "Role:", "owner", "System Admin:", "yes"} {
			if !strings.Contains(out, want) {
				t.Errorf("missing %q in %q", want, out)
			}
		}
		for _, unwanted := range []string{"{", "}", userID, orgID, "isSystemAdmin"} {
			if strings.Contains(out, unwanted) {
				t.Errorf("unexpected raw JSON/field %q in %q", unwanted, out)
			}
		}
	})

	t.Run("json", func(t *testing.T) {
		out := run(t, "whoami", "--json")
		var res struct {
			User struct {
				ID    string `json:"id"`
				Email string `json:"email"`
			} `json:"user"`
			Organization struct {
				ID   string `json:"id"`
				Slug string `json:"slug"`
			} `json:"organization"`
			Role          string `json:"role"`
			IsSystemAdmin bool   `json:"isSystemAdmin"`
		}
		if err := json.Unmarshal([]byte(out), &res); err != nil || res.User.ID != userID || res.Organization.ID != orgID || !res.IsSystemAdmin {
			t.Fatalf("unexpected JSON: %s (%v)", out, err)
		}
	})
}
