package serving_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/du0wen/kiosk/internal/server/service"
	"github.com/du0wen/kiosk/internal/server/serving"
)

func TestServedPageHeadersAndCSP(t *testing.T) {
	h := serving.PageHeaders("public", strings.Repeat("b", 64), "https://app.example.test", false, false)
	csp := h.Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'none'", "connect-src 'none'", "frame-src 'none'", "form-action 'none'", "frame-ancestors https://app.example.test"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP %q missing %q", csp, directive)
		}
	}
	if h.Get("ETag") == "" {
		t.Error("expected ETag header on public page with valid sha256")
	}

	noStorePub := serving.PageHeaders("public", strings.Repeat("b", 64), "https://app.example.test", false, true)
	if noStorePub.Get("Cache-Control") != "private, no-store" || noStorePub.Get("ETag") != "" {
		t.Errorf("expected noStore public page to disable cache and omit ETag, got %+v", noStorePub)
	}

	priv := serving.PageHeaders("org", strings.Repeat("b", 64), "https://app.example.test", false, true)
	if priv.Get("Cache-Control") != "private, no-store" || priv.Get("ETag") != "" {
		t.Errorf("unexpected org page headers: %+v", priv)
	}
}

func TestIsTopLevelDocumentRequest(t *testing.T) {
	docReq := httptest.NewRequest(http.MethodGet, "https://serve.example.test/p/abc?k=1", nil)
	docReq.Header.Set("Sec-Fetch-Dest", "document")
	if !serving.IsTopLevelDocumentRequest(docReq) {
		t.Error("expected Sec-Fetch-Dest: document to be detected as top-level document")
	}

	iframeReq := httptest.NewRequest(http.MethodGet, "https://serve.example.test/p/abc?k=1", nil)
	iframeReq.Header.Set("Sec-Fetch-Dest", "iframe")
	if serving.IsTopLevelDocumentRequest(iframeReq) {
		t.Error("expected Sec-Fetch-Dest: iframe not to be treated as top-level document")
	}

	emptyReq := httptest.NewRequest(http.MethodGet, "https://serve.example.test/p/abc?k=1", nil)
	if serving.IsTopLevelDocumentRequest(emptyReq) {
		t.Error("expected empty Sec-Fetch-Dest not to be treated as top-level document")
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

func TestRenderShellHTML(t *testing.T) {
	view := &service.PageViewData{
		ID:         "abc123def456",
		Title:      "Q4 Report",
		Visibility: "public",
		SrcURL:     "https://serve.example.test/p/abc123def456",
		RawURL:     "https://serve.example.test/p/abc123def456",
		BrandName:  "Acme",
		ThemeColor: "#c96442",
		Watermark: service.WatermarkDisplay{
			Active: false,
			Mode:   "off",
		},
	}
	shellURL := "https://app.example.test/v/abc123def456"

	zhHTML := serving.RenderShellHTML(view, shellURL, "zh-CN")
	if strings.Contains(zhHTML, `id="k-raw"`) || strings.Contains(zhHTML, `href="https://serve.example.test/p/`) {
		t.Fatalf("expected no raw link in shell HTML, got %s", zhHTML)
	}
	for _, want := range []string{
		`id="k-fs"`,
		`id="k-exit-fs"`,
		`全屏`,
		`退出全屏`,
		`id="k-rep" href="/report?url=https%3A%2F%2Fapp.example.test%2Fv%2Fabc123def456"`,
		`id="k-con" href="/pages"`,
		`<iframe sandbox="allow-scripts" referrerpolicy="no-referrer" src="https://serve.example.test/p/abc123def456"`,
	} {
		if !strings.Contains(zhHTML, want) {
			t.Errorf("zh shell HTML missing %q", want)
		}
	}

	view.Watermark = service.WatermarkDisplay{
		Active:     true,
		Mode:       "fullpage",
		Label:      "Acme · alice@acme.com",
		OpacityPct: 10,
	}
	enHTML := serving.RenderShellHTML(view, shellURL, "en-US")
	for _, want := range []string{
		`lang="en"`,
		`>Fullscreen</button>`,
		`>Exit fullscreen</button>`,
		`class="wm-overlay"`,
	} {
		if !strings.Contains(enHTML, want) {
			t.Errorf("en shell HTML missing %q", want)
		}
	}

	view.Watermark = service.WatermarkDisplay{
		Active:     true,
		Mode:       "footer",
		Label:      "Acme · Internal",
		OpacityPct: 8,
	}
	footerHTML := serving.RenderShellHTML(view, shellURL, "en-US")
	if !strings.Contains(footerHTML, `class="wm-footer"`) || !strings.Contains(footerHTML, "Acme · Internal") {
		t.Errorf("expected footer watermark in shell HTML, got %s", footerHTML)
	}
}
