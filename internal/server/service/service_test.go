package service_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/du0wen/kiosk/internal/server/renderclient"
	"github.com/du0wen/kiosk/internal/server/service"
)

func TestResolveWatermarkAndSVG(t *testing.T) {
	now := time.Date(2026, 11, 29, 10, 0, 0, 0, time.UTC)

	// org_only suppresses watermark on public pages
	pub := service.ResolveWatermark(service.WatermarkInput{
		Mode:       "fullpage",
		Scope:      "org_only",
		OrgName:    "Acme Corp",
		OpacityPct: 8,
		Visibility: "public",
		Now:        now,
	})
	if pub.Active {
		t.Fatal("expected org_only watermark to be inactive on public page")
	}

	// fullpage with viewer email on org page
	priv := service.ResolveWatermark(service.WatermarkInput{
		Mode:          "fullpage",
		Scope:         "org_only",
		Text:          "Confidential",
		OrgName:       "Acme Corp",
		IncludeViewer: true,
		OpacityPct:    12,
		Visibility:    "org",
		ViewerEmail:   "alice@acme.com",
		Now:           now,
	})
	if !priv.Active {
		t.Fatalf("expected active fullpage watermark: %+v", priv)
	}
	if priv.Label != "Confidential · alice@acme.com · 2026-11-29" {
		t.Fatalf("unexpected watermark label %q", priv.Label)
	}

	uri := service.BuildWatermarkSVGDataURI(priv.Label, float64(priv.OpacityPct)/100.0)
	if !strings.HasPrefix(uri, "data:image/svg+xml,") {
		t.Fatalf("unexpected SVG data URI %q", uri)
	}
}

func TestInjectWatermarkHTML(t *testing.T) {
	src := "<!doctype html><html><body><h1>Report</h1></BODY></html>"
	if got := service.InjectWatermarkHTML(src, service.WatermarkDisplay{Active: false}); got != src {
		t.Fatalf("inactive watermark should not modify HTML, got %q", got)
	}

	full := service.InjectWatermarkHTML(src, service.WatermarkDisplay{
		Active:     true,
		Mode:       "fullpage",
		Label:      "Acme · alice@acme.com",
		OpacityPct: 10,
	})
	if !strings.Contains(full, `data-kiosk-wm="1"`) || !strings.Contains(full, "data:image/svg+xml,") || !strings.Contains(full, `data-kiosk-wm="1"`) {
		t.Fatalf("expected fullpage watermark overlay, got %q", full)
	}
	if idxWM, idxBody := strings.Index(full, `data-kiosk-wm="1"`), strings.Index(full, "</BODY>"); idxWM < 0 || idxBody < 0 || idxWM > idxBody {
		t.Fatalf("expected watermark injected before </BODY>, got %q", full)
	}

	footer := service.InjectWatermarkHTML("<p>No body tag</p>", service.WatermarkDisplay{
		Active: true,
		Mode:   "footer",
		Label:  "Confidential · <Acme>",
	})
	if !strings.Contains(footer, `data-kiosk-wm="1"`) || !strings.Contains(footer, "Confidential · &lt;Acme&gt;") {
		t.Fatalf("expected escaped footer watermark appended, got %q", footer)
	}
}

func TestExportMarkdownHTMLAndRenderDegradation(t *testing.T) {
	ctx := context.Background()
	rawHTML := "<!doctype html><html><body><h1>Quarterly Review</h1><p>Revenue grew <strong>42%</strong>.</p></body></html>"

	mdRes, err := service.RenderExportPayload(ctx, nil, "abc123def456", "Quarterly Review!", rawHTML, "md", service.WatermarkDisplay{})
	if err != nil {
		t.Fatalf("md export failed: %v", err)
	}
	if mdRes.Filename != "quarterly-review.md" {
		t.Errorf("unexpected filename %q", mdRes.Filename)
	}
	if !strings.Contains(string(mdRes.Body), "# Quarterly Review") || !strings.Contains(string(mdRes.Body), "**42%**") {
		t.Errorf("unexpected markdown output: %q", string(mdRes.Body))
	}

	htmlRes, err := service.RenderExportPayload(ctx, nil, "abc123def456", "", rawHTML, "html", service.WatermarkDisplay{
		Active:     true,
		Mode:       "footer",
		Label:      "Internal Only",
		OpacityPct: 8,
	})
	if err != nil {
		t.Fatalf("html export failed: %v", err)
	}
	if htmlRes.Filename != "abc123def456.html" || !strings.Contains(string(htmlRes.Body), `data-kiosk-wm="1"`) || !strings.Contains(string(htmlRes.Body), "Internal Only") {
		t.Errorf("expected footer watermark in exported html: %q", string(htmlRes.Body))
	}

	_, err = service.RenderExportPayload(ctx, renderclient.New("", ""), "abc123def456", "Doc", rawHTML, "pdf", service.WatermarkDisplay{})
	if err == nil {
		t.Fatal("expected pdf export without render service to return error")
	}
	domErr, ok := err.(*service.Error)
	if !ok || domErr.Status != 503 {
		t.Fatalf("expected 503 service.Error when render is unconfigured, got %T %v", err, err)
	}
}

func TestStarterStyleGuidelines(t *testing.T) {
	seen := make(map[string]bool, len(service.StarterTemplates))
	for _, st := range service.StarterTemplates {
		if strings.TrimSpace(st.Slug) == "" || strings.TrimSpace(st.Name) == "" || strings.TrimSpace(st.Category) == "" || strings.TrimSpace(st.Description) == "" {
			t.Fatalf("starter missing metadata: %+v", st)
		}
		if strings.TrimSpace(st.PromptGuidelines) == "" || !strings.Contains(st.PromptGuidelines, ":root") {
			t.Fatalf("starter %s missing Markdown style tokens", st.Slug)
		}
		if strings.Contains(st.PromptGuidelines, "{{ TITLE }}") || strings.Contains(st.PromptGuidelines, "{{ CONTENT }}") {
			t.Fatalf("starter %s should not contain HTML fill-in placeholders", st.Slug)
		}
		seen[st.Slug] = true
	}
	for _, want := range []string{"exec-report", "kpi-dashboard", "architecture-rfc", "slide-deck"} {
		if !seen[want] {
			t.Fatalf("expected built-in starter %q, got %v", want, seen)
		}
	}
}
