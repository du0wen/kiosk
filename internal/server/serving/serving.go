package serving

import (
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/service"
)

const ServeCSP = "default-src 'none'; script-src 'unsafe-inline' 'unsafe-eval' blob:; style-src 'unsafe-inline'; img-src data: blob:; font-src data:; media-src data: blob:; connect-src 'none'; form-action 'none'; base-uri 'none'; frame-src 'none'"

type RouteDecisionKind int

const (
	DecisionNext RouteDecisionKind = iota
	DecisionRedirect
	DecisionNotFound
)

type RouteDecision struct {
	Kind     RouteDecisionKind
	Location string
}

func hostOf(origin string) string {
	u, err := url.Parse(strings.TrimSpace(origin))
	if err != nil || u.Host == "" {
		return strings.TrimSpace(origin)
	}
	return u.Host
}

func DecideHostRoute(reqHost, reqPath, serveOrigin string) RouteDecision {
	serveHost := hostOf(serveOrigin)
	isServe := serveHost != "" && strings.EqualFold(reqHost, serveHost)

	if isServe {
		if strings.HasPrefix(reqPath, "/p/") || reqPath == "/report" || reqPath == "/favicon.ico" || reqPath == "/healthz" {
			return RouteDecision{Kind: DecisionNext}
		}
		return RouteDecision{Kind: DecisionNotFound}
	}

	if strings.HasPrefix(reqPath, "/p/") && serveOrigin != "" {
		return RouteDecision{
			Kind:     DecisionRedirect,
			Location: strings.TrimRight(serveOrigin, "/") + reqPath,
		}
	}
	return RouteDecision{Kind: DecisionNext}
}

func PageHeaders(visibility, contentHash string, isErr bool) http.Header {
	h := make(http.Header)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", ServeCSP)
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if isErr || visibility == "org" {
		h.Set("Cache-Control", "private, no-store")
	} else {
		h.Set("Cache-Control", "public, max-age=0, s-maxage=0, must-revalidate")
		if len(contentHash) == 64 {
			h.Set("ETag", fmt.Sprintf(`"sha256-%s"`, contentHash))
		}
	}
	return h
}

func writeNotFoundHTML(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte("<!doctype html><meta name=viewport content='width=device-width'><meta name=robots content=noindex><title>Not found</title><h1>404 — page not found</h1>"))
}

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// ServeRaw handles GET /p/{id} on SERVE_ORIGIN (zero Set-Cookie, strict CSP).
func (h *Handler) ServeRaw(w http.ResponseWriter, r *http.Request) {
	publicID := r.PathValue("id")
	page, err := h.svc.LookupServingPage(r.Context(), publicID)
	if err != nil {
		writeNotFoundHTML(w)
		return
	}

	cfg := h.svc.Config()
	if page.Visibility != "public" {
		k := r.URL.Query().Get("k")
		claims, ok := auth.VerifyServeToken(cfg.AuthSecret, k)
		if !ok || claims.OrgID != page.OrganizationID {
			bounce := strings.TrimRight(cfg.AppOrigin, "/") + "/serve-auth?next=" + url.QueryEscape(publicID)
			http.Redirect(w, r, bounce, http.StatusFound)
			return
		}
	}

	hdr := PageHeaders(page.Visibility, page.ContentHash, false)
	for k, vals := range hdr {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	if page.Visibility == "public" && hdr.Get("ETag") != "" && r.Header.Get("If-None-Match") == hdr.Get("ETag") {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	htmlBody, cErr := h.svc.GetHTMLContent(r.Context(), page.ContentID)
	if cErr != nil {
		errHdr := PageHeaders(page.Visibility, page.ContentHash, true)
		for k, vals := range errHdr {
			w.Header().Set(k, vals[0])
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Page temporarily unavailable"))
		return
	}

	h.svc.IncrementViews(r.Context(), page.ID)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(htmlBody))
}

// ServeAuthGate handles GET /serve-auth on APP_ORIGIN to bounce signed serve-tokens back to SERVE_ORIGIN.
func (h *Handler) ServeAuthGate(w http.ResponseWriter, r *http.Request) {
	next := strings.TrimSpace(r.URL.Query().Get("next"))
	if next == "" {
		http.Error(w, "Missing next", http.StatusBadRequest)
		return
	}
	cfg := h.svc.Config()
	sessToken := auth.ReadSessionToken(r)
	caller, cErr := h.svc.ResolveSessionCaller(r.Context(), sessToken)
	if cErr != nil {
		cb := "/serve-auth?next=" + url.QueryEscape(next)
		http.Redirect(w, r, strings.TrimRight(cfg.AppOrigin, "/")+"/sign-in?callback="+url.QueryEscape(cb), http.StatusFound)
		return
	}

	page, pErr := h.svc.LookupServingPage(r.Context(), next)
	if pErr != nil {
		writeNotFoundHTML(w)
		return
	}
	rawURL := strings.TrimRight(cfg.ServeOrigin, "/") + "/p/" + url.PathEscape(next)
	if page.Visibility == "public" {
		http.Redirect(w, r, rawURL, http.StatusFound)
		return
	}
	if !h.svc.IsMemberOfOrg(r.Context(), caller.UserID, page.OrganizationID) {
		http.Error(w, "You do not have access to this page.", http.StatusForbidden)
		return
	}
	k := auth.SignServeToken(cfg.AuthSecret, page.OrganizationID, caller.UserID, 2*time.Minute)
	http.Redirect(w, r, rawURL+"?k="+url.QueryEscape(k), http.StatusFound)
}

// ServeShell renders the built-in lightweight /v/{id} brand shell HTML on APP_ORIGIN.
func (h *Handler) ServeShell(w http.ResponseWriter, r *http.Request) {
	publicID := r.PathValue("id")
	sessToken := auth.ReadSessionToken(r)
	view, err := h.svc.GetPageView(r.Context(), sessToken, publicID)
	if err != nil {
		if err.Status == http.StatusUnauthorized {
			cb := "/v/" + url.PathEscape(publicID)
			http.Redirect(w, r, strings.TrimRight(h.svc.Config().AppOrigin, "/")+"/sign-in?callback="+url.QueryEscape(cb), http.StatusFound)
			return
		}
		if err.Status == http.StatusForbidden {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte("<!doctype html><title>Access denied</title><h1>403 — Access restricted to organization members</h1>"))
			return
		}
		writeNotFoundHTML(w)
		return
	}

	wmOverlay := ""
	if view.Watermark.Active && view.Watermark.Mode == "fullpage" && view.Watermark.Label != "" {
		uri := service.BuildWatermarkSVGDataURI(view.Watermark.Label, float64(view.Watermark.OpacityPct)/100.0)
		wmOverlay = fmt.Sprintf(`<div style="position:fixed;inset:44px 0 0 0;pointer-events:none;z-index:10;background-repeat:repeat;background-image:url('%s')"></div>`, uri)
	}
	isEn := strings.HasPrefix(strings.ToLower(strings.TrimSpace(r.Header.Get("Accept-Language"))), "en")
	langAttr := "zh-CN"
	rawText, reportText, consoleText := "原始页面", "举报", "控制台"
	if isEn {
		langAttr = "en"
		rawText, reportText, consoleText = "Raw", "Report", "Console"
	}

	rawLink := ""
	if !view.Watermark.HideRawLink {
		rawLink = fmt.Sprintf(`<a id="k-raw" href="%s" target="_blank" rel="noopener">%s</a>`, html.EscapeString(view.SrcURL), rawText)
	}
	reportHref := "/report?url=" + url.QueryEscape(view.RawURL)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.WriteHeader(http.StatusOK)
	_, _ = fmt.Fprintf(w, `<!doctype html>
<html lang="%s">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<meta name="robots" content="noindex,nofollow">
<title>%s · %s</title>
<style>
*{box-sizing:border-box;margin:0;padding:0}
html,body{height:100%%;font-family:"Plus Jakarta Sans","Inter",-apple-system,"PingFang SC",sans-serif;background:#faf9f5;color:#141413;overflow:hidden}
header{height:42px;background:#faf9f5;border-bottom:1px solid #ded9ce;display:flex;align-items:center;justify-content:space-between;padding:0 16px;gap:12px}
.brand{display:inline-flex;align-items:center;gap:8px;font-size:13.5px;font-weight:500;color:#141413;overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
.dot{width:8px;height:8px;border-radius:999px;background:%s;flex-shrink:0}
.sep{color:#87867f}
.title{font-family:"Newsreader","Iowan Old Style",Georgia,"Songti SC",serif;font-size:14.5px;color:#141413}
.actions{display:flex;gap:14px;align-items:center;flex-shrink:0}
.actions a{color:#5e5d59;text-decoration:none;font-size:12.5px}
.actions a:hover{color:#141413}
iframe{width:100%%;height:calc(100%% - 42px);border:0;display:block;background:#fff}
</style>
</head>
<body>
<header>
  <span class="brand"><span class="dot"></span><span>%s</span><span class="sep">·</span><span class="title">%s</span></span>
  <nav class="actions">%s<a id="k-rep" href="%s">%s</a><a id="k-con" href="/pages">%s</a></nav>
</header>
%s
<iframe sandbox="allow-scripts" referrerpolicy="no-referrer" src="%s" title="%s"></iframe>
<script>
try{var l=localStorage.getItem("kiosk_locale");if(l==="en"||l==="zh"){var e=l==="en";document.documentElement.lang=e?"en":"zh-CN";var r=document.getElementById("k-raw");if(r)r.textContent=e?"Raw":"原始页面";document.getElementById("k-rep").textContent=e?"Report":"举报";document.getElementById("k-con").textContent=e?"Console":"控制台";}}catch(_){}
</script>
</body>
</html>`,
		langAttr,
		html.EscapeString(view.Title),
		html.EscapeString(view.BrandName),
		html.EscapeString(view.ThemeColor),
		html.EscapeString(view.BrandName),
		html.EscapeString(view.Title),
		rawLink,
		html.EscapeString(reportHref),
		reportText,
		consoleText,
		wmOverlay,
		html.EscapeString(view.SrcURL),
		html.EscapeString(view.Title),
	)
}
