package mcp

import (
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/service"
)

type Authenticator func(r *http.Request, requiredScope string) (*auth.Caller, *service.Error)

type Handler struct {
	svc  *service.Service
	auth Authenticator
}

func NewHandler(svc *service.Service, authFn Authenticator) *Handler {
	if authFn == nil {
		authFn = func(r *http.Request, scope string) (*auth.Caller, *service.Error) {
			hdr := strings.TrimSpace(r.Header.Get("Authorization"))
			var bearer string
			if strings.HasPrefix(strings.ToLower(hdr), "bearer ") {
				bearer = strings.TrimSpace(hdr[7:])
			}
			if bearer == "" {
				return nil, service.Unauthorized("Missing Bearer token")
			}
			return svc.ResolveMCPCaller(r.Context(), bearer, scope)
		}
	}
	return &Handler{svc: svc, auth: authFn}
}

func hostNameOnly(raw string) string {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

func (h *Handler) allowedRequest(r *http.Request) (bool, string) {
	cfg := h.svc.Config()
	appHost := hostNameOnly(cfg.AppOrigin)
	reqHost := hostNameOnly(r.Host)
	if reqHost == "" || (reqHost != appHost && reqHost != "localhost" && reqHost != "127.0.0.1" && reqHost != "::1") {
		return false, "Host not allowed"
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		if !strings.EqualFold(strings.TrimRight(origin, "/"), strings.TrimRight(cfg.AppOrigin, "/")) {
			return false, "Origin not allowed"
		}
	}
	return true, ""
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

func writeRPCError(w http.ResponseWriter, status int, id any, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": msg},
	})
}

func writeRPCResult(w http.ResponseWriter, id any, result any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"result":  result,
	})
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		writeRPCError(w, http.StatusMethodNotAllowed, nil, -32000, "Method not allowed")
		return
	}
	if ok, reason := h.allowedRequest(r); !ok {
		writeRPCError(w, http.StatusForbidden, nil, -32000, reason)
		return
	}

	caller, authErr := h.auth(r, "")
	if authErr != nil {
		if authErr.Status == http.StatusUnauthorized {
			metadata := strings.TrimSuffix(h.svc.MCPResourceURL(), "/mcp") + "/.well-known/oauth-protected-resource/mcp"
			challenge := `Bearer resource_metadata="` + metadata + `"`
			if r.Header.Get("Authorization") != "" {
				challenge += `, error="invalid_token"`
			}
			w.Header().Set("WWW-Authenticate", challenge)
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_ = json.NewEncoder(w).Encode(map[string]string{
				"error":             "invalid_token",
				"error_description": authErr.Message,
			})
			return
		}
		writeRPCError(w, authErr.Status, nil, -32000, authErr.Message)
		return
	}

	var req rpcRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.JSONRPC != "2.0" {
		writeRPCError(w, http.StatusBadRequest, nil, -32700, "Invalid JSON-RPC 2.0 request")
		return
	}
	var idVal any
	if len(req.ID) > 0 {
		_ = json.Unmarshal(req.ID, &idVal)
	}

	switch req.Method {
	case "notifications/initialized":
		w.WriteHeader(http.StatusAccepted)
		return
	case "ping":
		writeRPCResult(w, idVal, map[string]any{})
		return
	case "initialize":
		writeRPCResult(w, idVal, map[string]any{
			"protocolVersion": "2025-03-26",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "kioskd", "version": "0.1.0"},
		})
		return
	case "tools/list":
		writeRPCResult(w, idVal, map[string]any{"tools": toolDefinitions})
		return
	case "tools/call":
		h.handleToolCall(w, r, idVal, caller, req.Params)
		return
	default:
		writeRPCError(w, http.StatusOK, idVal, -32601, "Method not found: "+req.Method)
	}
}

func (h *Handler) handleToolCall(w http.ResponseWriter, r *http.Request, id any, caller *auth.Caller, rawParams json.RawMessage) {
	var call struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(rawParams, &call); err != nil || call.Name == "" {
		writeRPCError(w, http.StatusOK, id, -32602, "Invalid tool call params")
		return
	}

	toolErr := func(msg string) {
		writeRPCResult(w, id, map[string]any{
			"isError": true,
			"content": []map[string]any{{"type": "text", "text": msg}},
		})
	}
	toolOK := func(payload any) {
		b, _ := json.Marshal(payload)
		writeRPCResult(w, id, map[string]any{
			"content": []map[string]any{{"type": "text", "text": string(b)}},
		})
	}

	ctx := r.Context()
	switch call.Name {
	case "whoami":
		if !auth.HasScope(caller.Scopes, "identity:read") {
			toolErr("Token lacks identity:read scope")
			return
		}
		res, err := h.svc.GetMeProfile(ctx, caller)
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	case "publish_page":
		if !auth.HasScope(caller.Scopes, "pages:write") {
			toolErr("Token lacks pages:write scope")
			return
		}
		var args struct {
			HTML       string `json:"html"`
			PageID     string `json:"pageId"`
			Title      string `json:"title"`
			Visibility string `json:"visibility"`
		}
		if err := json.Unmarshal(call.Arguments, &args); err != nil {
			toolErr("Invalid arguments")
			return
		}
		var (
			res map[string]any
			err *service.Error
		)
		if args.PageID != "" {
			res, err = h.svc.UpdatePage(ctx, caller, args.PageID, []byte(args.HTML), args.Title, args.Visibility)
		} else {
			res, err = h.svc.CreatePage(ctx, caller, []byte(args.HTML), args.Title, args.Visibility)
		}
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	case "list_pages":
		if !auth.HasScope(caller.Scopes, "pages:read") {
			toolErr("Token lacks pages:read scope")
			return
		}
		var args struct {
			Cursor string `json:"cursor"`
			Limit  int    `json:"limit"`
		}
		_ = json.Unmarshal(call.Arguments, &args)
		res, err := h.svc.ListPages(ctx, caller, service.ListPagesFilter{Cursor: args.Cursor, Limit: args.Limit})
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	case "get_page":
		if !auth.HasScope(caller.Scopes, "pages:read") {
			toolErr("Token lacks pages:read scope")
			return
		}
		var args struct {
			PageID string `json:"pageId"`
		}
		_ = json.Unmarshal(call.Arguments, &args)
		res, err := h.svc.GetPage(ctx, caller, args.PageID)
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	case "set_page_visibility":
		if !auth.HasScope(caller.Scopes, "pages:write") {
			toolErr("Token lacks pages:write scope")
			return
		}
		var args struct {
			PageID     string `json:"pageId"`
			Visibility string `json:"visibility"`
		}
		_ = json.Unmarshal(call.Arguments, &args)
		res, err := h.svc.PatchPage(ctx, caller, args.PageID, args.Visibility, "")
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	case "delete_page":
		if !auth.HasScope(caller.Scopes, "pages:write") {
			toolErr("Token lacks pages:write scope")
			return
		}
		var args struct {
			PageID string `json:"pageId"`
		}
		_ = json.Unmarshal(call.Arguments, &args)
		if err := h.svc.DeletePage(ctx, caller, args.PageID); err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(map[string]any{"id": args.PageID, "deleted": true})

	case "list_templates":
		if !auth.HasScope(caller.Scopes, "pages:read") {
			toolErr("Token lacks pages:read scope")
			return
		}
		var args struct {
			Category string `json:"category"`
		}
		_ = json.Unmarshal(call.Arguments, &args)
		res, err := h.svc.ListTemplates(ctx, caller, args.Category)
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(map[string]any{"templates": res})

	case "get_template":
		if !auth.HasScope(caller.Scopes, "pages:read") {
			toolErr("Token lacks pages:read scope")
			return
		}
		var args struct {
			Slug    string `json:"slug"`
			Version *int   `json:"version"`
		}
		if err := json.Unmarshal(call.Arguments, &args); err != nil || strings.TrimSpace(args.Slug) == "" {
			toolErr("Template slug is required")
			return
		}
		res, err := h.svc.GetTemplate(ctx, caller, strings.TrimSpace(args.Slug), args.Version)
		if err != nil {
			toolErr(err.Message)
			return
		}
		toolOK(res)

	default:
		writeRPCError(w, http.StatusOK, id, -32602, "Unknown tool: "+call.Name)
	}
}

var toolDefinitions = []map[string]any{
	{
		"name":        "publish_page",
		"description": "Publish a new HTML page or update one by page ID.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"html"},
			"properties": map[string]any{
				"html":       map[string]any{"type": "string", "minLength": 1},
				"pageId":     map[string]any{"type": "string"},
				"title":      map[string]any{"type": "string"},
				"visibility": map[string]any{"type": "string", "enum": []string{"org", "public"}},
			},
		},
	},
	{
		"name":        "list_pages",
		"description": "List page metadata in the current organization.",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"cursor": map[string]any{"type": "string"},
				"limit":  map[string]any{"type": "integer", "minimum": 1, "maximum": 100},
			},
		},
	},
	{
		"name":        "get_page",
		"description": "Get metadata for one page without returning its HTML.",
		"inputSchema": map[string]any{
			"type":       "object",
			"required":   []string{"pageId"},
			"properties": map[string]any{"pageId": map[string]any{"type": "string"}},
		},
	},
	{
		"name":        "set_page_visibility",
		"description": "Set a page to organization-private or public.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"pageId", "visibility"},
			"properties": map[string]any{
				"pageId":     map[string]any{"type": "string"},
				"visibility": map[string]any{"type": "string", "enum": []string{"org", "public"}},
			},
		},
	},
	{
		"name":        "delete_page",
		"description": "Soft-delete a page in the current organization.",
		"inputSchema": map[string]any{
			"type":       "object",
			"required":   []string{"pageId"},
			"properties": map[string]any{"pageId": map[string]any{"type": "string"}},
		},
	},
	{
		"name":        "list_templates",
		"description": "List organization Markdown style guideline templates (call only when the user asks to follow an organization template).",
		"inputSchema": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"category": map[string]any{"type": "string", "enum": []string{"report", "proposal", "dashboard", "doc", "deck", "custom"}},
			},
		},
	},
	{
		"name":        "get_template",
		"description": "Fetch a specific organization Markdown style guideline template by slug.",
		"inputSchema": map[string]any{
			"type":     "object",
			"required": []string{"slug"},
			"properties": map[string]any{
				"slug":    map[string]any{"type": "string"},
				"version": map[string]any{"type": "integer", "minimum": 1},
			},
		},
	},
	{
		"name":        "whoami",
		"description": "Show the current user, organization, and role.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
	},
}
