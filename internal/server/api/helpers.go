package api

import (
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/protection"
	"github.com/du0wen/kiosk/internal/server/service"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeServiceError(w http.ResponseWriter, err *service.Error) {
	if err == nil {
		return
	}
	if err.Code == "insufficient_scope" {
		w.Header().Set("WWW-Authenticate", `Bearer error="insufficient_scope"`)
	}
	if err.Code == "quota_exceeded" {
		writeJSON(w, err.Status, map[string]any{
			"error": map[string]any{
				"code":    err.Code,
				"message": err.Message,
				"quota":   err.Quota,
				"current": err.Current,
				"limit":   err.Limit,
			},
		})
		return
	}
	writeJSON(w, err.Status, map[string]any{
		"error": map[string]any{
			"code":    err.Code,
			"message": err.Message,
		},
	})
}

func decodeJSON(r *http.Request, dst any) *service.Error {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		return service.BadRequest("Invalid JSON payload")
	}
	return nil
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	if xrip := r.Header.Get("X-Real-IP"); xrip != "" {
		return strings.TrimSpace(xrip)
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func extractBearer(r *http.Request) string {
	hdr := strings.TrimSpace(r.Header.Get("Authorization"))
	if len(hdr) > 7 && strings.EqualFold(hdr[:7], "Bearer ") {
		return strings.TrimSpace(hdr[7:])
	}
	return ""
}

func (h *Handler) checkLimit(w http.ResponseWriter, r *http.Request, scope string, rule protection.Rule) bool {
	key := fmt.Sprintf("%s:%s", scope, clientIP(r))
	if err := h.svc.Limiter().Allow(r.Context(), key, rule); err != nil {
		writeServiceError(w, service.RateLimited())
		return false
	}
	return true
}

func (h *Handler) requireCaller(w http.ResponseWriter, r *http.Request, requiredScope string) (*auth.Caller, bool) {
	caller, err := h.svc.ResolveCaller(r.Context(), extractBearer(r), auth.ReadSessionToken(r), requiredScope)
	if err != nil {
		writeServiceError(w, err)
		return nil, false
	}
	return caller, true
}

func (h *Handler) requireSession(w http.ResponseWriter, r *http.Request) (*auth.Caller, bool) {
	caller, err := h.svc.ResolveSessionCaller(r.Context(), auth.ReadSessionToken(r))
	if err != nil {
		writeServiceError(w, err)
		return nil, false
	}
	return caller, true
}

func (h *Handler) requireSystemAdmin(w http.ResponseWriter, r *http.Request) (*auth.Caller, bool) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return nil, false
	}
	if !caller.IsSystemAdmin {
		writeServiceError(w, service.Forbidden("System administrators only"))
		return nil, false
	}
	return caller, true
}
