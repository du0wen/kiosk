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
	if !priv.Active || !priv.HideRawLink {
		t.Fatalf("expected active fullpage watermark hiding raw link: %+v", priv)
	}
	if priv.Label != "Confidential · alice@acme.com · 2026-11-29" {
		t.Fatalf("unexpected watermark label %q", priv.Label)
	}

	uri := service.BuildWatermarkSVGDataURI(priv.Label, float64(priv.OpacityPct)/100.0)
	if !strings.HasPrefix(uri, "data:image/svg+xml,") {
		t.Fatalf("unexpected SVG data URI %q", uri)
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
	if htmlRes.Filename != "abc123def456.html" || !strings.Contains(string(htmlRes.Body), "<footer") {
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

func TestApplyTemplateShellAndStarters(t *testing.T) {
	out := service.ApplyTemplateShell("<title>{{ TITLE }}</title><main>{{ CONTENT }}</main>", "<h1>Body</h1>", "Demo")
	if out != "<title>Demo</title><main><h1>Body</h1></main>" {
		t.Fatalf("unexpected shell result %q", out)
	}
	if len(service.StarterTemplates) == 0 {
		t.Fatal("expected built-in starter templates")
	}
}
