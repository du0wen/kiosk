package mcp_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/mcp"
	"github.com/du0wen/kiosk/internal/server/service"
)

func TestMCPHostGuardAndProtocol(t *testing.T) {
	cfg := &config.RuntimeConfig{
		AppOrigin:   "http://localhost:58671",
		ServeOrigin: "http://serve.kiosk.test:58671",
	}
	svc := service.New(cfg, nil)
	h := mcp.NewHandler(svc, func(_ *http.Request, _ string) (*auth.Caller, *service.Error) {
		return &auth.Caller{
			UserID:         "01936c00-0000-7000-8000-000000000001",
			OrganizationID: "01936c00-0000-7000-8000-000000000002",
			Role:           auth.RoleOwner,
			Scopes:         auth.AllScopes,
		}, nil
	})

	// Disallowed Host rejected with 403
	badHostReq := httptest.NewRequest(http.MethodPost, "http://evil.com/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":1,"method":"ping"}`))
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badHostReq)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disallowed host, got %d", badRec.Code)
	}

	// Valid tools/list returns all 6 contract tools
	listReq := httptest.NewRequest(http.MethodPost, "http://localhost:58671/mcp", bytes.NewBufferString(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	listRec := httptest.NewRecorder()
	h.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on tools/list, got %d (%s)", listRec.Code, listRec.Body.String())
	}
	var resp struct {
		Result struct {
			Tools []struct {
				Name string `json:"name"`
			} `json:"tools"`
		} `json:"result"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal tools/list failed: %v", err)
	}
	if len(resp.Result.Tools) != 6 {
		t.Fatalf("expected 6 MCP tools, got %d", len(resp.Result.Tools))
	}
}

func TestMCPAuthorizationChallenge(t *testing.T) {
	svc := service.New(&config.RuntimeConfig{AppOrigin: "https://app.example.test"}, nil)
	h := mcp.NewHandler(svc, nil)
	req := httptest.NewRequest(http.MethodPost, "https://app.example.test/mcp", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	want := `Bearer resource_metadata="https://app.example.test/.well-known/oauth-protected-resource/mcp"`
	if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != want {
		t.Fatalf("status=%d challenge=%q", rec.Code, rec.Header().Get("WWW-Authenticate"))
	}
}
