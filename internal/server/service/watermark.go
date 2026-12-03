package service

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"strings"
	"time"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/du0wen/kiosk/internal/server/renderclient"
)

type WatermarkInput struct {
	Mode          string
	Scope         string
	Text          string
	OrgName       string
	IncludeViewer bool
	OpacityPct    int
	Visibility    string
	ViewerEmail   string
	Now           time.Time
}

type WatermarkDisplay struct {
	Active     bool   `json:"active"`
	Mode       string `json:"mode"`
	Label      string `json:"label,omitempty"`
	OpacityPct int    `json:"opacity"`
}

func ClampOpacityPct(v int) int {
	if v < 4 {
		if v == 0 {
			return 8
		}
		return 4
	}
	if v > 25 {
		return 25
	}
	return v
}

func ResolveWatermark(in WatermarkInput) WatermarkDisplay {
	opacity := ClampOpacityPct(in.OpacityPct)
	mode := in.Mode
	if mode != "off" && mode != "footer" && mode != "fullpage" {
		mode = "footer"
	}
	scope := in.Scope
	if scope != "org_only" && scope != "all" {
		scope = "org_only"
	}

	if mode == "off" || (scope == "org_only" && in.Visibility == "public") {
		return WatermarkDisplay{Active: false, Mode: mode, OpacityPct: opacity}
	}

	base := strings.TrimSpace(in.Text)
	if base == "" && mode == "fullpage" {
		base = strings.TrimSpace(in.OrgName)
		if base == "" {
			base = "Kiosk"
		}
	}
	viewer := strings.TrimSpace(in.ViewerEmail)
	if base == "" && (!in.IncludeViewer || viewer == "") {
		return WatermarkDisplay{Active: false, Mode: mode, OpacityPct: opacity}
	}

	var parts []string
	if base != "" {
		parts = append(parts, base)
	}
	if in.IncludeViewer && viewer != "" {
		now := in.Now
		if now.IsZero() {
			now = time.Now().UTC()
		}
		parts = append(parts, viewer, now.UTC().Format("2006-01-02"))
	}

	return WatermarkDisplay{
		Active:     true,
		Mode:       mode,
		Label:      strings.Join(parts, " · "),
		OpacityPct: opacity,
	}
}

func BuildWatermarkSVGDataURI(label string, opacity float64) string {
	if opacity < 0.02 {
		opacity = 0.02
	}
	if opacity > 0.35 {
		opacity = 0.35
	}
	runes := []rune(label)
	if len(runes) > 120 {
		label = string(runes[:120])
	}
	safeText := html.EscapeString(label)
	width := len(label)*10 + 120
	if width < 280 {
		width = 280
	}
	if width > 520 {
		width = 520
	}
	const height = 180
	svg := fmt.Sprintf(
		`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d">`+
			`<text x="50%%" y="50%%" dominant-baseline="middle" text-anchor="middle" `+
			`fill="rgba(15,23,42,%.2f)" font-family="system-ui,-apple-system,sans-serif" `+
			`font-size="14" font-weight="600" transform="rotate(-28 %d %d)">%s</text></svg>`,
		width, height, opacity, width/2, height/2, safeText,
	)
	return "data:image/svg+xml," + url.PathEscape(svg)
}

var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)

func ExportFilename(publicID, title, ext string) string {
	slug := strings.ToLower(strings.TrimSpace(title))
	slug = nonAlnumRe.ReplaceAllString(slug, "-")
	slug = strings.Trim(slug, "-")
	if len(slug) > 60 {
		slug = slug[:60]
	}
	if slug == "" {
		slug = publicID
	}
	return slug + "." + ext
}

var bodyCloseRe = regexp.MustCompile(`(?i)</body>`)

// InjectWatermarkHTML injects a non-interactive watermark overlay into HTML before </body> (or appends it).
func InjectWatermarkHTML(contentHTML string, wm WatermarkDisplay) string {
	if !wm.Active || wm.Label == "" {
		return contentHTML
	}
	var overlay string
	if wm.Mode == "fullpage" {
		uri := BuildWatermarkSVGDataURI(wm.Label, float64(wm.OpacityPct)/100.0)
		overlay = fmt.Sprintf(
			`<div data-kiosk-wm="1" style="position:fixed;inset:0;pointer-events:none;z-index:2147483647;background-repeat:repeat;background-image:url('%s')"></div>`,
			uri,
		)
	} else {
		overlay = fmt.Sprintf(
			`<div data-kiosk-wm="1" style="position:fixed;bottom:10px;right:14px;pointer-events:none;z-index:2147483647;font:500 12px/1.3 system-ui,-apple-system,sans-serif;color:rgba(15,23,42,0.45)">%s</div>`,
			html.EscapeString(wm.Label),
		)
	}
	locs := bodyCloseRe.FindAllStringIndex(contentHTML, -1)
	if len(locs) > 0 {
		last := locs[len(locs)-1]
		return contentHTML[:last[0]] + "\n" + overlay + "\n" + contentHTML[last[0]:]
	}
	return contentHTML + "\n" + overlay
}

type ExportPayload struct {
	Body        []byte
	ContentType string
	Filename    string
}

func RenderExportPayload(
	ctx context.Context,
	renderer *renderclient.Client,
	publicID, title, contentHTML, format string,
	wm WatermarkDisplay,
) (*ExportPayload, error) {
	switch format {
	case "md":
		md, err := htmltomarkdown.ConvertString(contentHTML)
		if err != nil {
			return nil, BadRequest("failed to convert HTML to Markdown")
		}
		return &ExportPayload{
			Body:        []byte(md),
			ContentType: "text/markdown; charset=utf-8",
			Filename:    ExportFilename(publicID, title, "md"),
		}, nil

	case "html":
		return &ExportPayload{
			Body:        []byte(InjectWatermarkHTML(contentHTML, wm)),
			ContentType: "text/html; charset=utf-8",
			Filename:    ExportFilename(publicID, title, "html"),
		}, nil

	case "pdf", "png", "jpeg":
		if renderer == nil || !renderer.Enabled() {
			return nil, Unavailable("render_unavailable", "Optional render service is not configured")
		}
		req := renderclient.Request{
			HTML:   contentHTML,
			Format: format,
		}
		if wm.Active && wm.Label != "" {
			req.Watermark = wm.Label
			req.WatermarkMode = wm.Mode
			req.WatermarkOpacity = float64(wm.OpacityPct) / 100.0
		}
		out, err := renderer.Render(ctx, req)
		if err != nil {
			if errors.Is(err, renderclient.ErrUnavailable) {
				return nil, Unavailable("render_unavailable", "Render service is unreachable")
			}
			return nil, &Error{Status: 502, Code: "export_failed", Message: err.Error()}
		}
		ct := map[string]string{
			"pdf":  "application/pdf",
			"png":  "image/png",
			"jpeg": "image/jpeg",
		}[format]
		return &ExportPayload{
			Body:        out,
			ContentType: ct,
			Filename:    ExportFilename(publicID, title, format),
		}, nil

	default:
		return nil, BadRequest("format must be md|html|pdf|png|jpeg")
	}
}
