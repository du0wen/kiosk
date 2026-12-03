package serving

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"net/http"
	"net/url"
	"strings"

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

// BuildServeCSP returns the strict zero-network CSP with frame-ancestors restricted to APP_ORIGIN.
func BuildServeCSP(appOrigin string) string {
	origin := strings.TrimRight(strings.TrimSpace(appOrigin), "/")
	if origin == "" {
		return ServeCSP + "; frame-ancestors 'none'"
	}
	return ServeCSP + "; frame-ancestors " + origin
}

// IsTopLevelDocumentRequest reports whether the browser is navigating directly to /p/{id} as a top-level document.
func IsTopLevelDocumentRequest(r *http.Request) bool {
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("Sec-Fetch-Dest")), "document")
}

func PageHeaders(visibility, contentHash, appOrigin string, isErr, noStore bool) http.Header {
	h := make(http.Header)
	h.Set("Content-Type", "text/html; charset=utf-8")
	h.Set("Content-Security-Policy", BuildServeCSP(appOrigin))
	h.Set("X-Robots-Tag", "noindex, nofollow")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	if isErr || noStore || visibility != "public" {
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

// ServeRaw handles GET /p/{id} on SERVE_ORIGIN as an embed-only endpoint (zero Set-Cookie, strict CSP, server-side watermark).
func (h *Handler) ServeRaw(w http.ResponseWriter, r *http.Request) {
	publicID := r.PathValue("id")
	page, err := h.svc.LookupServingPage(r.Context(), publicID)
	if err != nil {
		writeNotFoundHTML(w)
		return
	}

	cfg := h.svc.Config()
	shellURL := h.svc.PageShellURL(publicID)
	if IsTopLevelDocumentRequest(r) {
		http.Redirect(w, r, shellURL, http.StatusFound)
		return
	}

	k := r.URL.Query().Get("k")
	claims, ok := auth.VerifyServeToken(cfg.AuthSecret, k)
	if !ok || claims.OrgID != page.OrganizationID || claims.PageID != publicID || (page.Visibility != "public" && claims.UserID == "") {
		http.Redirect(w, r, shellURL, http.StatusFound)
		return
	}

	htmlBody, cErr := h.svc.GetHTMLContent(r.Context(), page.ContentID)
	if cErr != nil {
		errHdr := PageHeaders(page.Visibility, page.ContentHash, cfg.AppOrigin, true, true)
		for k, vals := range errHdr {
			w.Header().Set(k, vals[0])
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("Page temporarily unavailable"))
		return
	}

	wm := service.ResolveWatermark(service.WatermarkInput{
		Mode:          page.WatermarkMode,
		Scope:         page.WatermarkScope,
		Text:          page.ExportWatermark,
		OrgName:       page.OrgName,
		IncludeViewer: page.WatermarkIncludeViewer,
		OpacityPct:    page.WatermarkOpacity,
		Visibility:    page.Visibility,
		ViewerEmail:   claims.ViewerEmail,
	})
	finalHTML := service.InjectWatermarkHTML(htmlBody, wm)

	noStore := page.Visibility != "public" || (wm.Active && page.WatermarkIncludeViewer && claims.ViewerEmail != "")
	etagHash := page.ContentHash
	if wm.Active && !noStore {
		sum := sha256.Sum256([]byte(finalHTML))
		etagHash = hex.EncodeToString(sum[:])
	}

	hdr := PageHeaders(page.Visibility, etagHash, cfg.AppOrigin, false, noStore)
	for k, vals := range hdr {
		for _, v := range vals {
			w.Header().Add(k, v)
		}
	}
	if !noStore && page.Visibility == "public" && hdr.Get("ETag") != "" && r.Header.Get("If-None-Match") == hdr.Get("ETag") {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	h.svc.IncrementViews(r.Context(), page.ID)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(finalHTML))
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

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(RenderShellHTML(view, h.svc.PageShellURL(publicID), r.Header.Get("Accept-Language"))))
}

// RenderShellHTML builds the standalone /v/{id} brand shell HTML with an immersive fullscreen toggle.
func RenderShellHTML(view *service.PageViewData, shellURL, acceptLang string) string {
	wmOverlay := ""
	if view.Watermark.Active && view.Watermark.Label != "" {
		if view.Watermark.Mode == "fullpage" {
			uri := service.BuildWatermarkSVGDataURI(view.Watermark.Label, float64(view.Watermark.OpacityPct)/100.0)
			wmOverlay = fmt.Sprintf(`<div class="wm-overlay" style="background-image:url('%s')"></div>`, uri)
		} else if view.Watermark.Mode == "footer" {
			wmOverlay = fmt.Sprintf(`<div class="wm-footer">%s</div>`, html.EscapeString(view.Watermark.Label))
		}
	}
	isEn := strings.HasPrefix(strings.ToLower(strings.TrimSpace(acceptLang)), "en")
	langAttr := "zh-CN"
	fsText, exitFsText, reportText, consoleText := "全屏", "退出全屏", "举报", "控制台"
	if isEn {
		langAttr = "en"
		fsText, exitFsText, reportText, consoleText = "Fullscreen", "Exit fullscreen", "Report", "Console"
	}

	targetURL := strings.TrimSpace(shellURL)
	if targetURL == "" {
		targetURL = "/v/" + url.PathEscape(view.ID)
	}
	reportHref := "/report?url=" + url.QueryEscape(targetURL)

	return fmt.Sprintf(`<!doctype html>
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
.actions a,.actions button{background:none;border:0;padding:0;font:inherit;color:#5e5d59;text-decoration:none;font-size:12.5px;cursor:pointer}
.actions a:hover,.actions button:hover{color:#141413}
.wm-overlay{position:fixed;inset:42px 0 0 0;pointer-events:none;z-index:10;background-repeat:repeat}
.wm-footer{position:fixed;bottom:10px;right:14px;pointer-events:none;z-index:10;font:500 12px/1.3 "Plus Jakarta Sans","Inter",-apple-system,sans-serif;color:rgba(20,20,19,.45)}
#k-exit-fs{display:none;position:fixed;top:12px;right:16px;z-index:20;align-items:center;padding:5px 12px;border-radius:999px;border:1px solid #ded9ce;background:rgba(250,249,245,.92);backdrop-filter:blur(6px);font:inherit;font-size:12px;color:#141413;cursor:pointer;box-shadow:0 2px 8px rgba(20,20,19,.08)}
#k-exit-fs:hover{background:#fff}
body.immersive header{display:none}
body.immersive iframe{height:100%%}
body.immersive .wm-overlay{inset:0}
body.immersive #k-exit-fs{display:inline-flex}
iframe{width:100%%;height:calc(100%% - 42px);border:0;display:block;background:#fff}
</style>
</head>
<body>
<header>
  <span class="brand"><span class="dot"></span><span>%s</span><span class="sep">·</span><span class="title">%s</span></span>
  <nav class="actions"><button id="k-fs" type="button">%s</button><a id="k-rep" href="%s">%s</a><a id="k-con" href="/pages">%s</a></nav>
</header>
<button id="k-exit-fs" type="button">%s</button>
%s
<iframe sandbox="allow-scripts" referrerpolicy="no-referrer" src="%s" title="%s"></iframe>
<script>
try{var l=localStorage.getItem("kiosk_locale");if(l==="en"||l==="zh"){var e=l==="en";document.documentElement.lang=e?"en":"zh-CN";document.getElementById("k-fs").textContent=e?"Fullscreen":"全屏";document.getElementById("k-exit-fs").textContent=e?"Exit fullscreen":"退出全屏";document.getElementById("k-rep").textContent=e?"Report":"举报";document.getElementById("k-con").textContent=e?"Console":"控制台";}}catch(_){}
(function(){var fs=document.getElementById("k-fs"),ex=document.getElementById("k-exit-fs");function enter(){document.body.classList.add("immersive");var r=document.documentElement;if(r.requestFullscreen){try{var p=r.requestFullscreen();if(p&&p.catch)p.catch(function(){});}catch(_){}}}function leave(){document.body.classList.remove("immersive");if(document.fullscreenElement&&document.exitFullscreen){try{var p=document.exitFullscreen();if(p&&p.catch)p.catch(function(){});}catch(_){}}}fs.addEventListener("click",enter);ex.addEventListener("click",leave);document.addEventListener("fullscreenchange",function(){if(!document.fullscreenElement)document.body.classList.remove("immersive");});document.addEventListener("keydown",function(ev){if(ev.key==="Escape"&&document.body.classList.contains("immersive"))leave();});})();
</script>
</body>
</html>`,
		langAttr,
		html.EscapeString(view.Title),
		html.EscapeString(view.BrandName),
		html.EscapeString(view.ThemeColor),
		html.EscapeString(view.BrandName),
		html.EscapeString(view.Title),
		fsText,
		html.EscapeString(reportHref),
		reportText,
		consoleText,
		exitFsText,
		wmOverlay,
		html.EscapeString(view.SrcURL),
		html.EscapeString(view.Title),
	)
}
