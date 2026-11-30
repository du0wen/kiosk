package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHealthz(t *testing.T) {
	h, err := NewHandler(Config{})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("body[status] = %q, want %q", body["status"], "ok")
	}
}

func TestEmbeddedWebFallback(t *testing.T) {
	h, err := NewHandler(Config{})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if !strings.Contains(rec.Body.String(), "<title>Kiosk") {
		t.Fatalf("expected embedded index.html, got %q", rec.Body.String())
	}
}

func TestWebDirOverride(t *testing.T) {
	dir := t.TempDir()
	custom := "<html><body>Custom UI</body></html>"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(custom), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	h, err := NewHandler(Config{WebDir: dir})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	body, err := io.ReadAll(rec.Result().Body)
	if err != nil {
		t.Fatalf("ReadAll() error = %v", err)
	}
	if string(body) != custom {
		t.Fatalf("body = %q, want %q", string(body), custom)
	}
}

func TestSPAHistoryFallbackAndAPINotFound(t *testing.T) {
	h, err := NewHandler(Config{})
	if err != nil {
		t.Fatalf("NewHandler() error = %v", err)
	}

	// Client-side SPA route falls back to embedded index.html
	for _, spaRoute := range []string{"/pages", "/settings/branding", "/setup"} {
		req := httptest.NewRequest(http.MethodGet, spaRoute, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<div id="app"></div>`) {
			t.Fatalf("GET %s = %d, expected embedded SPA index.html", spaRoute, rec.Code)
		}
	}

	// Unknown /api/* route must return 404 JSON error, never HTML
	apiReq := httptest.NewRequest(http.MethodGet, "/api/v1/does-not-exist", nil)
	apiRec := httptest.NewRecorder()
	h.ServeHTTP(apiRec, apiReq)
	if apiRec.Code != http.StatusNotFound || !strings.Contains(apiRec.Body.String(), `"not_found"`) {
		t.Fatalf("expected 404 JSON for unknown /api route, got %d %q", apiRec.Code, apiRec.Body.String())
	}
}
