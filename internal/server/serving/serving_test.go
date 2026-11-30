package serving_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/du0wen/kiosk/internal/server/serving"
)

func TestServedPageHeadersAndCSP(t *testing.T) {
	h := serving.PageHeaders("public", strings.Repeat("b", 64), false)
	csp := h.Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'none'", "connect-src 'none'", "frame-src 'none'", "form-action 'none'"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP %q missing %q", csp, directive)
		}
	}
	if h.Get("ETag") == "" {
		t.Error("expected ETag header on public page with valid sha256")
	}

	priv := serving.PageHeaders("org", strings.Repeat("b", 64), false)
	if priv.Get("Cache-Control") != "private, no-store" || priv.Get("ETag") != "" {
		t.Errorf("unexpected org page headers: %+v", priv)
	}
}

func TestHostRoutingDecision(t *testing.T) {
	// SERVE_ORIGIN blocks /api/*
	d1 := serving.DecideHostRoute("serve.kiosk.test:58671", "/api/v1/me", "http://serve.kiosk.test:58671")
	if d1.Kind != serving.DecisionNotFound {
		t.Errorf("expected SERVE_ORIGIN /api/v1/me to return NotFound, got %+v", d1)
	}

	// SERVE_ORIGIN allows /p/<id>
	d2 := serving.DecideHostRoute("serve.kiosk.test:58671", "/p/abc123def456", "http://serve.kiosk.test:58671")
	if d2.Kind != serving.DecisionNext {
		t.Errorf("expected SERVE_ORIGIN /p/<id> to proceed, got %+v", d2)
	}

	// APP_ORIGIN redirects /p/<id> to SERVE_ORIGIN
	d3 := serving.DecideHostRoute("localhost:58671", "/p/abc123def456", "http://serve.kiosk.test:58671")
	if d3.Kind != serving.DecisionRedirect || d3.Location != "http://serve.kiosk.test:58671/p/abc123def456" {
		t.Errorf("expected APP_ORIGIN /p/<id> redirect, got %+v", d3)
	}
	_ = http.StatusOK
}
