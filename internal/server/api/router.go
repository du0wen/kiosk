package api

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/protection"
	"github.com/du0wen/kiosk/internal/server/service"
	"github.com/du0wen/kiosk/internal/server/setup"
	"github.com/du0wen/kiosk/internal/server/storage"
)

type Handler struct {
	svc   *service.Service
	setup *setup.Handler
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		svc:   svc,
		setup: setup.NewHandler(svc),
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// Auth & OIDC
	h.registerMCPOAuthRoutes(mux)
	mux.HandleFunc("GET /api/auth/providers", h.handleAuthProviders)
	mux.HandleFunc("POST /api/auth/sign-up", h.handleSignUp)
	mux.HandleFunc("POST /api/auth/sign-in", h.handleSignIn)
	mux.HandleFunc("POST /api/auth/sign-out", h.handleSignOut)
	mux.HandleFunc("GET /api/auth/oauth/{provider}/start", h.handleOAuthStart)
	mux.HandleFunc("GET /api/auth/oauth/{provider}/callback", h.handleOAuthCallback)
	mux.HandleFunc("GET /api/auth/oauth2/authorize", h.handleOIDCAuthorize)
	mux.HandleFunc("POST /api/auth/oauth2/authorize", h.handleOIDCAuthorizeDecision)
	mux.HandleFunc("POST /api/auth/oauth2/token", h.handleOIDCToken)
	mux.HandleFunc("POST /api/cli/token", h.handleCLIToken)
	mux.HandleFunc("GET /api/v1/me", h.handleGetMe)

	// Orgs, Members & Invitations
	mux.HandleFunc("GET /api/v1/orgs", h.handleListOrgs)
	mux.HandleFunc("POST /api/v1/orgs", h.handleCreateOrg)
	mux.HandleFunc("POST /api/v1/orgs/active", h.handleSetActiveOrg)
	mux.HandleFunc("GET /api/v1/orgs/{orgId}", h.handleGetOrg)
	mux.HandleFunc("PATCH /api/v1/orgs/{orgId}", h.handleUpdateOrg)
	mux.HandleFunc("DELETE /api/v1/orgs/{orgId}", h.handleDeleteOrg)
	mux.HandleFunc("POST /api/v1/orgs/{orgId}/transfer", h.handleTransferOrg)
	mux.HandleFunc("GET /api/v1/orgs/{orgId}/members", h.handleListMembers)
	mux.HandleFunc("PATCH /api/v1/orgs/{orgId}/members/{memberId}", h.handleUpdateMemberRole)
	mux.HandleFunc("DELETE /api/v1/orgs/{orgId}/members/{memberId}", h.handleRemoveMember)
	mux.HandleFunc("POST /api/v1/orgs/{orgId}/invitations", h.handleCreateInvitation)
	mux.HandleFunc("DELETE /api/v1/orgs/{orgId}/invitations/{invitationId}", h.handleCancelInvitation)
	mux.HandleFunc("GET /api/v1/invitations/{invitationId}", h.handleGetInvitation)
	mux.HandleFunc("POST /api/v1/invitations/{invitationId}/accept", h.handleAcceptInvitation)
	mux.HandleFunc("POST /api/v1/invitations/{invitationId}/reject", h.handleRejectInvitation)

	// Pages
	mux.HandleFunc("GET /api/v1/pages", h.handleListPages)
	mux.HandleFunc("POST /api/v1/pages", h.handleCreatePage)
	mux.HandleFunc("GET /api/v1/pages/{id}", h.handleGetPage)
	mux.HandleFunc("PUT /api/v1/pages/{id}", h.handleUpdatePage)
	mux.HandleFunc("PATCH /api/v1/pages/{id}", h.handlePatchPage)
	mux.HandleFunc("DELETE /api/v1/pages/{id}", h.handleDeletePage)
	mux.HandleFunc("GET /api/v1/pages/{id}/export", h.handleExportPage)
	mux.HandleFunc("GET /api/v1/pages/{id}/view", h.handleGetPageView)
	mux.HandleFunc("GET /api/v1/pages/{id}/versions", h.handleListPageVersions)
	mux.HandleFunc("POST /api/v1/pages/{id}/versions/{versionId}/restore", h.handleRestorePageVersion)

	// API Tokens
	mux.HandleFunc("GET /api/v1/tokens", h.handleListTokens)
	mux.HandleFunc("POST /api/v1/tokens", h.handleCreateToken)
	mux.HandleFunc("DELETE /api/v1/tokens/{id}", h.handleRevokeToken)

	// Templates
	mux.HandleFunc("GET /api/v1/templates", h.handleListTemplates)
	mux.HandleFunc("POST /api/v1/templates", h.handleCreateTemplate)
	mux.HandleFunc("POST /api/v1/templates/import-starters", h.handleImportStarters)
	mux.HandleFunc("GET /api/v1/templates/{slug}", h.handleGetTemplate)
	mux.HandleFunc("PUT /api/v1/templates/{slug}", h.handleUpdateTemplate)
	mux.HandleFunc("DELETE /api/v1/templates/{slug}", h.handleDeleteTemplate)
	mux.HandleFunc("GET /api/v1/templates/{slug}/versions", h.handleListTemplateVersions)
	mux.HandleFunc("POST /api/v1/templates/{slug}/versions/{versionNumber}/restore", h.handleRestoreTemplateVersion)

	// Settings, Audit & Public Reports
	mux.HandleFunc("GET /api/v1/settings", h.handleGetSettings)
	mux.HandleFunc("PATCH /api/v1/settings", h.handleUpdateSettings)
	mux.HandleFunc("GET /api/v1/audit-logs", h.handleListAuditLogs)
	mux.HandleFunc("POST /api/v1/reports", h.handleSubmitReport)

	// Admin
	mux.HandleFunc("GET /api/admin/readiness", h.handleAdminReadiness)
	mux.HandleFunc("GET /api/admin/signup-policy", h.handleGetSignupPolicy)
	mux.HandleFunc("PATCH /api/admin/signup-policy", h.handlePatchSignupPolicy)
	mux.HandleFunc("POST /api/admin/unpublish", h.handleAdminUnpublish)
	mux.HandleFunc("GET /api/admin/pages/deleted", h.handleAdminListDeletedPages)
	mux.HandleFunc("POST /api/admin/pages/{id}/restore", h.handleAdminRestorePage)
	mux.HandleFunc("GET /api/admin/reports", h.handleAdminListReports)
	mux.HandleFunc("PATCH /api/admin/reports/{id}", h.handleAdminUpdateReport)
	mux.HandleFunc("GET /api/admin/storage/profiles", h.handleAdminListStorageProfiles)
	mux.HandleFunc("POST /api/admin/storage/profiles", h.handleAdminCreateStorageProfile)
	mux.HandleFunc("PATCH /api/admin/storage/profiles/{id}", h.handleAdminUpdateStorageProfile)
	mux.HandleFunc("DELETE /api/admin/storage/profiles/{id}", h.handleAdminDeleteStorageProfile)
	mux.HandleFunc("POST /api/admin/storage/profiles/{id}/test", h.handleAdminTestStorageProfile)
	mux.HandleFunc("POST /api/admin/storage/profiles/{id}/enable", h.handleAdminEnableStorageProfile)
	mux.HandleFunc("POST /api/admin/storage/profiles/{id}/disable", h.handleAdminDisableStorageProfile)
	mux.HandleFunc("POST /api/admin/storage/profiles/{id}/default", h.handleAdminDefaultStorageProfile)
	mux.HandleFunc("GET /api/admin/storage/migrations", h.handleAdminListStorageMigrations)
	mux.HandleFunc("POST /api/admin/storage/migrations", h.handleAdminCreateStorageMigration)
	mux.HandleFunc("GET /api/admin/storage/migrations/{id}", h.handleAdminGetStorageMigration)

	// Setup Wizard
	mux.HandleFunc("GET /api/setup/status", h.setup.Status)
	mux.HandleFunc("POST /api/setup/test-db", h.setup.TestDB)
	mux.HandleFunc("POST /api/setup/init-db", h.setup.InitDB)
	mux.HandleFunc("POST /api/setup/test-storage", h.setup.TestStorage)
	mux.HandleFunc("POST /api/setup/complete", h.setup.Complete)
}

func (h *Handler) isSecureOrigin() bool {
	return strings.HasPrefix(h.svc.Config().AppOrigin, "https://")
}

func (h *Handler) handleAuthProviders(w http.ResponseWriter, _ *http.Request) {
	cfg := h.svc.Config()
	var oidcName any
	if cfg.OIDCProvider != nil && cfg.OIDCProvider.DisplayName != "" {
		oidcName = cfg.OIDCProvider.DisplayName
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"emailPassword":     true,
		"github":            cfg.GitHubOAuth != nil && cfg.GitHubOAuth.ClientID != "",
		"google":            cfg.GoogleOAuth != nil && cfg.GoogleOAuth.ClientID != "",
		"oidc":              cfg.OIDCProvider != nil && cfg.OIDCProvider.ClientID != "",
		"oidcDisplayName":   oidcName,
		"allowPublicSignup": cfg.AllowPublicSignup,
	})
}

func (h *Handler) handleSignUp(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "signup", protection.RuleAuth) {
		return
	}
	var body struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	u, orgID, sess, sErr := h.svc.RegisterEmail(r.Context(), body.Name, body.Email, body.Password, "", clientIP(r), r.UserAgent(), false)
	if sErr != nil {
		writeServiceError(w, sErr)
		return
	}
	auth.WriteSessionCookie(w, sess, h.isSecureOrigin(), 30*24*3600)
	writeJSON(w, http.StatusCreated, map[string]any{
		"user": map[string]any{
			"id":    db.UUIDString(u.ID),
			"name":  u.Name,
			"email": u.Email,
		},
		"activeOrganizationId": db.UUIDString(orgID),
	})
}

func (h *Handler) handleSignIn(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "signin", protection.RuleAuth) {
		return
	}
	var body struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	u, orgID, sess, sErr := h.svc.LoginEmail(r.Context(), body.Email, body.Password, clientIP(r), r.UserAgent())
	if sErr != nil {
		writeServiceError(w, sErr)
		return
	}
	auth.WriteSessionCookie(w, sess, h.isSecureOrigin(), 30*24*3600)
	writeJSON(w, http.StatusOK, map[string]any{
		"user": map[string]any{
			"id":    db.UUIDString(u.ID),
			"name":  u.Name,
			"email": u.Email,
		},
		"activeOrganizationId": db.UUIDString(orgID),
	})
}

func (h *Handler) handleSignOut(w http.ResponseWriter, r *http.Request) {
	h.svc.RevokeSession(r.Context(), auth.ReadSessionToken(r))
	auth.WriteSessionCookie(w, "", h.isSecureOrigin(), -1)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleOAuthStart(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	ocfg, _, err := auth.BuildOAuth2Config(h.svc.Config(), provider)
	if err != nil {
		writeServiceError(w, service.BadRequest(err.Error()))
		return
	}
	cbURL := r.URL.Query().Get("callbackURL")
	if cbURL == "" || !strings.HasPrefix(cbURL, "/") {
		cbURL = "/pages"
	}
	stateTok := auth.GenerateRandomOpaqueToken("ost_")
	http.SetCookie(w, &http.Cookie{
		Name:     "kiosk_oauth_state",
		Value:    stateTok.Plaintext + "|" + cbURL,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.isSecureOrigin(),
		SameSite: http.SameSiteLaxMode,
		MaxAge:   600,
	})
	http.Redirect(w, r, ocfg.AuthCodeURL(stateTok.Plaintext), http.StatusFound)
}

func (h *Handler) handleOAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := r.PathValue("provider")
	stateCookie, err := r.Cookie("kiosk_oauth_state")
	if err != nil || stateCookie.Value == "" {
		writeServiceError(w, service.BadRequest("Missing OAuth state cookie"))
		return
	}
	parts := strings.SplitN(stateCookie.Value, "|", 2)
	cbURL := "/pages"
	if len(parts) == 2 && strings.HasPrefix(parts[1], "/") {
		cbURL = parts[1]
	}
	if r.URL.Query().Get("state") != parts[0] {
		writeServiceError(w, service.BadRequest("OAuth state mismatch"))
		return
	}
	ext, fErr := auth.FetchExternalIdentity(r.Context(), h.svc.Config(), provider, r.URL.Query().Get("code"))
	if fErr != nil {
		writeServiceError(w, service.BadRequest(fErr.Error()))
		return
	}
	_, _, sess, sErr := h.svc.LoginExternalIdentity(r.Context(), ext, clientIP(r), r.UserAgent())
	if sErr != nil {
		writeServiceError(w, sErr)
		return
	}
	auth.WriteSessionCookie(w, sess, h.isSecureOrigin(), 30*24*3600)
	http.Redirect(w, r, cbURL, http.StatusFound)
}

func (h *Handler) handleOIDCAuthorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if q.Get("response_type") != "code" {
		writeServiceError(w, service.BadRequest("response_type must be 'code'"))
		return
	}
	if strings.TrimSpace(q.Get("client_id")) == "" {
		writeServiceError(w, service.BadRequest("client_id is required"))
		return
	}
	redirectURI := q.Get("redirect_uri")
	if !auth.IsLoopbackRedirectURI(redirectURI) {
		writeServiceError(w, service.BadRequest("redirect_uri must be a loopback http URL"))
		return
	}
	if q.Get("code_challenge_method") != "S256" || strings.TrimSpace(q.Get("code_challenge")) == "" {
		writeServiceError(w, service.BadRequest("PKCE code_challenge with S256 is required"))
		return
	}
	h.redirectToConsent(w, r, r.URL.RawQuery)
}

func (h *Handler) redirectToConsent(w http.ResponseWriter, r *http.Request, consentQuery string) {
	appOrigin := strings.TrimRight(h.svc.Config().AppOrigin, "/")
	if _, cErr := h.svc.ResolveSessionCaller(r.Context(), auth.ReadSessionToken(r)); cErr != nil {
		cb := r.URL.RequestURI()
		http.Redirect(w, r, appOrigin+"/sign-in?callback="+url.QueryEscape(cb), http.StatusFound)
		return
	}
	consentURL := appOrigin + "/authorize"
	if consentQuery != "" {
		consentURL += "?" + consentQuery
	}
	http.Redirect(w, r, consentURL, http.StatusFound)
}

func (h *Handler) handleOIDCAuthorizeDecision(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		ClientID            string `json:"clientId"`
		RedirectURI         string `json:"redirectUri"`
		State               string `json:"state"`
		CodeChallenge       string `json:"codeChallenge"`
		CodeChallengeMethod string `json:"codeChallengeMethod"`
		Scope               string `json:"scope"`
		Resource            string `json:"resource"`
		OrganizationID      string `json:"organizationId"`
		Decision            string `json:"decision"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	var mcpScopes []string
	if body.Resource != "" {
		w.Header().Set("Cache-Control", "no-store")
		mediaType := strings.TrimSpace(strings.SplitN(r.Header.Get("Content-Type"), ";", 2)[0])
		appOrigin := strings.TrimRight(h.svc.Config().AppOrigin, "/")
		if mediaType != "application/json" || r.Header.Get("Origin") != appOrigin {
			writeServiceError(w, service.Forbidden("MCP consent requires a same-origin JSON request"))
			return
		}
		var err error
		mcpScopes, err = h.validateMCPAuthorization(body.Resource, body.ClientID, body.RedirectURI, body.CodeChallengeMethod, body.CodeChallenge, body.Scope)
		if err != nil {
			writeServiceError(w, service.BadRequest(err.Error()))
			return
		}
	} else if strings.TrimSpace(body.ClientID) == "" || !auth.IsLoopbackRedirectURI(body.RedirectURI) {
		writeServiceError(w, service.BadRequest("clientId and loopback redirectUri are required"))
		return
	}
	target, err := url.Parse(body.RedirectURI)
	if err != nil {
		writeServiceError(w, service.BadRequest("invalid redirectUri"))
		return
	}
	tq := target.Query()
	switch body.Decision {
	case "deny":
		tq.Set("error", "access_denied")
		if body.State != "" {
			tq.Set("state", body.State)
		}
		target.RawQuery = tq.Encode()
		writeJSON(w, http.StatusOK, map[string]any{"redirectUrl": target.String()})
	case "approve":
		var code string
		var mErr *service.Error
		if body.Resource != "" {
			code, mErr = h.svc.MintMCPAuthCode(r.Context(), caller, body.OrganizationID, body.ClientID, body.RedirectURI, body.CodeChallenge, mcpScopes)
		} else {
			code, mErr = h.svc.MintCLIAuthCode(
				r.Context(),
				caller,
				body.OrganizationID,
				body.ClientID,
				body.RedirectURI,
				body.CodeChallenge,
				body.CodeChallengeMethod,
				strings.Fields(body.Scope),
			)
		}
		if mErr != nil {
			writeServiceError(w, mErr)
			return
		}
		tq.Set("code", code)
		if body.State != "" {
			tq.Set("state", body.State)
		}
		target.RawQuery = tq.Encode()
		writeJSON(w, http.StatusOK, map[string]any{"redirectUrl": target.String()})
	default:
		writeServiceError(w, service.BadRequest("decision must be 'approve' or 'deny'"))
	}
}

func (h *Handler) handleOIDCToken(w http.ResponseWriter, r *http.Request) {
	var grantType, code, clientID, redirectURI, verifier string
	ct := r.Header.Get("Content-Type")
	if strings.Contains(ct, "application/json") {
		var body struct {
			GrantType    string `json:"grant_type"`
			Code         string `json:"code"`
			ClientID     string `json:"client_id"`
			RedirectURI  string `json:"redirect_uri"`
			CodeVerifier string `json:"code_verifier"`
		}
		if err := decodeJSON(r, &body); err != nil {
			writeServiceError(w, err)
			return
		}
		grantType, code, clientID, redirectURI, verifier = body.GrantType, body.Code, body.ClientID, body.RedirectURI, body.CodeVerifier
	} else {
		_ = r.ParseForm()
		grantType = r.FormValue("grant_type")
		code = r.FormValue("code")
		clientID = r.FormValue("client_id")
		redirectURI = r.FormValue("redirect_uri")
		verifier = r.FormValue("code_verifier")
	}
	if grantType != "authorization_code" {
		writeServiceError(w, service.BadRequest("grant_type must be authorization_code"))
		return
	}
	accessTok, expIn, sErr := h.svc.ExchangeCLIOIDCToken(r.Context(), code, clientID, redirectURI, verifier)
	if sErr != nil {
		writeServiceError(w, sErr)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": accessTok,
		"token_type":   "Bearer",
		"expires_in":   expIn,
	})
}

func (h *Handler) handleCLIToken(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "cli-token", protection.RuleCLI) {
		return
	}
	bearer := extractBearer(r)
	if bearer == "" {
		writeServiceError(w, service.Unauthorized("Missing Bearer token"))
		return
	}
	tok, sErr := h.svc.ExchangeCLIToken(r.Context(), bearer)
	if sErr != nil {
		writeServiceError(w, sErr)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"token": tok})
}

func (h *Handler) handleGetMe(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "identity:read")
	if !ok {
		return
	}
	res, err := h.svc.GetMeProfile(r.Context(), caller)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// Orgs

func (h *Handler) handleListOrgs(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "identity:read")
	if !ok {
		return
	}
	orgs, err := h.svc.ListOrgs(r.Context(), caller)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"organizations": orgs})
}

func (h *Handler) handleCreateOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.CreateOrg(r.Context(), caller, body.Name, body.Slug)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleSetActiveOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		OrganizationID string `json:"organizationId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.SetActiveOrg(r.Context(), caller, body.OrganizationID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleGetOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetOrgDetail(r.Context(), caller, r.PathValue("orgId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleUpdateOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.RenameOrg(r.Context(), caller, r.PathValue("orgId"), body.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleDeleteOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		ConfirmName string `json:"confirmName"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.svc.DeleteOrg(r.Context(), caller, r.PathValue("orgId"), body.ConfirmName); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleTransferOrg(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		TargetUserID string `json:"targetUserId"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := h.svc.TransferOrgOwnership(r.Context(), caller, r.PathValue("orgId"), body.TargetUserID); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) handleListMembers(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	res, err := h.svc.ListMembersAndInvites(r.Context(), caller, r.PathValue("orgId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleUpdateMemberRole(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		Role     *string `json:"role"`
		Disabled *bool   `json:"disabled"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.UpdateMember(r.Context(), caller, r.PathValue("orgId"), r.PathValue("memberId"), service.MemberUpdateInput{
		Role:     body.Role,
		Disabled: body.Disabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleRemoveMember(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	if err := h.svc.RemoveMember(r.Context(), caller, r.PathValue("orgId"), r.PathValue("memberId")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleCreateInvitation(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.CreateInvitation(r.Context(), caller, r.PathValue("orgId"), body.Email, body.Role)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleCancelInvitation(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	if err := h.svc.CancelInvitation(r.Context(), caller, r.PathValue("orgId"), r.PathValue("invitationId")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleGetInvitation(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetInvitation(r.Context(), r.PathValue("invitationId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAcceptInvitation(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	res, err := h.svc.AcceptInvitation(r.Context(), caller, r.PathValue("invitationId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleRejectInvitation(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	if err := h.svc.RejectInvitation(r.Context(), caller, r.PathValue("invitationId")); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// Pages

func readBoundedHTML(r *http.Request) ([]byte, *service.Error) {
	b, err := io.ReadAll(io.LimitReader(r.Body, storage.MaxPageSizeBytes+1))
	if err != nil {
		return nil, service.BadRequest("Failed to read request body")
	}
	if len(b) > storage.MaxPageSizeBytes {
		return nil, service.TooLarge("HTML payload exceeds 2 MiB limit")
	}
	return b, nil
}

func decodeTitleHeader(r *http.Request) string {
	raw := r.Header.Get("X-Kiosk-Title")
	if strings.EqualFold(r.Header.Get("X-Kiosk-Title-Encoding"), "uri") {
		if decoded, err := url.PathUnescape(raw); err == nil {
			return decoded
		}
	}
	return raw
}

func (h *Handler) handleCreatePage(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "pages-write", protection.RuleWrite) {
		return
	}
	caller, ok := h.requireCaller(w, r, "pages:write")
	if !ok {
		return
	}
	htmlBytes, rErr := readBoundedHTML(r)
	if rErr != nil {
		writeServiceError(w, rErr)
		return
	}
	res, err := h.svc.CreatePage(r.Context(), caller, htmlBytes, decodeTitleHeader(r), r.Header.Get("X-Kiosk-Visibility"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleListPages(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "pages:read")
	if !ok {
		return
	}
	q := r.URL.Query()
	pageNum, _ := strconv.Atoi(q.Get("page"))
	limit, _ := strconv.Atoi(q.Get("limit"))
	res, err := h.svc.ListPages(r.Context(), caller, service.ListPagesFilter{
		Cursor:     q.Get("cursor"),
		Query:      q.Get("q"),
		Visibility: q.Get("visibility"),
		Owner:      q.Get("owner"),
		Sort:       q.Get("sort"),
		Page:       pageNum,
		Limit:      limit,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleGetPage(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "pages:read")
	if !ok {
		return
	}
	res, err := h.svc.GetPage(r.Context(), caller, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleUpdatePage(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "pages-write", protection.RuleWrite) {
		return
	}
	caller, ok := h.requireCaller(w, r, "pages:write")
	if !ok {
		return
	}
	htmlBytes, rErr := readBoundedHTML(r)
	if rErr != nil {
		writeServiceError(w, rErr)
		return
	}
	res, err := h.svc.UpdatePage(r.Context(), caller, r.PathValue("id"), htmlBytes, decodeTitleHeader(r), r.Header.Get("X-Kiosk-Visibility"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handlePatchPage(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "pages-write", protection.RuleWrite) {
		return
	}
	caller, ok := h.requireCaller(w, r, "pages:write")
	if !ok {
		return
	}
	var body struct {
		Visibility string `json:"visibility"`
		Title      string `json:"title"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.PatchPage(r.Context(), caller, r.PathValue("id"), body.Visibility, body.Title)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleDeletePage(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "pages-write", protection.RuleWrite) {
		return
	}
	caller, ok := h.requireCaller(w, r, "pages:write")
	if !ok {
		return
	}
	if err := h.svc.DeletePage(r.Context(), caller, r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleExportPage(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "pages-export", protection.RuleExport) {
		return
	}
	caller, ok := h.requireCaller(w, r, "pages:export")
	if !ok {
		return
	}
	res, err := h.svc.ExportPage(r.Context(), caller, r.PathValue("id"), r.URL.Query().Get("format"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	w.Header().Set("Content-Type", res.ContentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, res.Filename))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(res.Body)
}

func (h *Handler) handleGetPageView(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.GetPageView(r.Context(), auth.ReadSessionToken(r), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleListPageVersions(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	versions, err := h.svc.ListPageVersions(r.Context(), caller, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": versions})
}

func (h *Handler) handleRestorePageVersion(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	res, err := h.svc.RestorePageVersion(r.Context(), caller, r.PathValue("id"), r.PathValue("versionId"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// Tokens

func (h *Handler) handleListTokens(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	tokens, err := h.svc.ListTokens(r.Context(), caller)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tokens": tokens})
}

func (h *Handler) handleCreateToken(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body struct {
		Name          string   `json:"name"`
		Scopes        []string `json:"scopes"`
		ExpiresInDays *int     `json:"expiresInDays"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.CreateToken(r.Context(), caller, body.Name, body.Scopes, body.ExpiresInDays)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleRevokeToken(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	if err := h.svc.RevokeToken(r.Context(), caller, r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// Templates

func (h *Handler) handleListTemplates(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "pages:read")
	if !ok {
		return
	}
	list, err := h.svc.ListTemplates(r.Context(), caller, r.URL.Query().Get("category"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": list})
}

func (h *Handler) handleGetTemplate(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireCaller(w, r, "pages:read")
	if !ok {
		return
	}
	var verPtr *int
	if vStr := r.URL.Query().Get("version"); vStr != "" {
		v, pErr := strconv.Atoi(vStr)
		if pErr != nil || v < 1 {
			writeServiceError(w, service.BadRequest("version must be a positive integer"))
			return
		}
		verPtr = &v
	}
	res, err := h.svc.GetTemplate(r.Context(), caller, r.PathValue("slug"), verPtr)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleCreateTemplate(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body service.TemplateInput
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.CreateTemplate(r.Context(), caller, body)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleUpdateTemplate(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var body service.TemplateInput
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.UpdateTemplate(r.Context(), caller, r.PathValue("slug"), body)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleDeleteTemplate(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	if err := h.svc.DeleteTemplate(r.Context(), caller, r.PathValue("slug")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleListTemplateVersions(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	vers, err := h.svc.ListTemplateVersions(r.Context(), caller, r.PathValue("slug"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"versions": vers})
}

func (h *Handler) handleRestoreTemplateVersion(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	verNum, pErr := strconv.Atoi(r.PathValue("versionNumber"))
	if pErr != nil || verNum < 1 {
		writeServiceError(w, service.BadRequest("Invalid versionNumber"))
		return
	}
	res, err := h.svc.RestoreTemplateVersion(r.Context(), caller, r.PathValue("slug"), verNum)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleImportStarters(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	n, err := h.svc.ImportStarters(r.Context(), caller)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"importedCount": n})
}

// Settings, Audit & Reports

func (h *Handler) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	res, err := h.svc.GetSettings(r.Context(), caller)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	var raw map[string]any
	if err := decodeJSON(r, &raw); err != nil {
		writeServiceError(w, err)
		return
	}
	var in service.UpdateSettingsInput
	if v, exists := raw["themeColor"]; exists {
		in.ThemeColorSet = true
		if s, ok := v.(string); ok {
			in.ThemeColor = &s
		}
	}
	if v, exists := raw["exportWatermark"]; exists {
		in.ExportWatermarkSet = true
		if s, ok := v.(string); ok {
			in.ExportWatermark = &s
		}
	}
	if s, ok := raw["watermarkMode"].(string); ok {
		in.WatermarkMode = &s
	}
	if s, ok := raw["watermarkScope"].(string); ok {
		in.WatermarkScope = &s
	}
	if b, ok := raw["watermarkIncludeViewer"].(bool); ok {
		in.WatermarkIncludeViewer = &b
	}
	if n, ok := raw["watermarkOpacity"].(float64); ok {
		iv := int(n)
		in.WatermarkOpacity = &iv
	}
	if b, ok := raw["allowPublicPages"].(bool); ok {
		in.AllowPublicPages = &b
	}
	if b, ok := raw["allowMemberExport"].(bool); ok {
		in.AllowMemberExport = &b
	}
	res, err := h.svc.UpdateSettings(r.Context(), caller, in)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleListAuditLogs(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSession(w, r)
	if !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	logs, err := h.svc.ListAuditLogs(r.Context(), caller, r.URL.Query().Get("action"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"logs": logs, "nextCursor": nil})
}

func (h *Handler) handleSubmitReport(w http.ResponseWriter, r *http.Request) {
	if !h.checkLimit(w, r, "report", protection.RuleReport) {
		return
	}
	var body struct {
		PageURL  string `json:"pageUrl"`
		Reason   string `json:"reason"`
		Category string `json:"category"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.SubmitAbuseReport(r.Context(), body.PageURL, body.Reason, body.Category, clientIP(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

// System Admin

func (h *Handler) handleAdminReadiness(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	status, report := h.svc.AdminReadiness(r.Context())
	writeJSON(w, status, report)
}

func (h *Handler) handleGetSignupPolicy(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"allowPublicSignup": h.svc.Config().AllowPublicSignup})
}

func (h *Handler) handlePatchSignupPolicy(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	var body struct {
		AllowPublicSignup *bool `json:"allowPublicSignup"`
	}
	if err := decodeJSON(r, &body); err != nil || body.AllowPublicSignup == nil {
		writeServiceError(w, service.BadRequest("allowPublicSignup boolean is required"))
		return
	}
	h.svc.SetAllowPublicSignup(*body.AllowPublicSignup)
	writeJSON(w, http.StatusOK, map[string]any{"allowPublicSignup": *body.AllowPublicSignup})
}

func (h *Handler) handleAdminUnpublish(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	var body struct {
		PublicID string `json:"publicId"`
		Reason   string `json:"reason"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	okUnpub, err := h.svc.AdminUnpublish(r.Context(), body.PublicID, body.Reason)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": okUnpub})
}

func (h *Handler) handleAdminListDeletedPages(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	pages, err := h.svc.AdminListInactivePages(r.Context(), r.URL.Query().Get("q"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": pages})
}

func (h *Handler) handleAdminRestorePage(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	okRestored, err := h.svc.AdminRestorePage(r.Context(), caller, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": okRestored})
}

func (h *Handler) handleAdminListReports(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	reports, err := h.svc.AdminListReports(r.Context(), r.URL.Query().Get("status"), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"reports": reports})
}

func (h *Handler) handleAdminUpdateReport(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	res, err := h.svc.AdminUpdateReport(r.Context(), r.PathValue("id"), body.Status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminListStorageProfiles(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	profiles, err := h.svc.AdminListStorageProfiles(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"profiles": profiles})
}

func (h *Handler) handleAdminCreateStorageProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		Name        string         `json:"name"`
		Provider    string         `json:"provider"`
		Config      map[string]any `json:"config"`
		Credentials map[string]any `json:"credentials"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminCreateStorageProfile(r.Context(), uid, body.Name, body.Provider, body.Config, body.Credentials)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleAdminUpdateStorageProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		Name        string         `json:"name"`
		Config      map[string]any `json:"config"`
		Credentials map[string]any `json:"credentials"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminUpdateStorageProfile(r.Context(), uid, r.PathValue("id"), body.Name, body.Config, body.Credentials)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminDeleteStorageProfile(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	if err := h.svc.AdminDeleteStorageProfile(r.Context(), r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) handleAdminTestStorageProfile(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	res, err := h.svc.AdminTestStorageProfile(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminEnableStorageProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminSetStorageProfileEnabled(r.Context(), uid, r.PathValue("id"), true)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminDisableStorageProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminSetStorageProfileEnabled(r.Context(), uid, r.PathValue("id"), false)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminDefaultStorageProfile(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminSetDefaultStorageProfile(r.Context(), uid, r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (h *Handler) handleAdminListStorageMigrations(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	list, err := h.svc.AdminListStorageMigrations(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"migrations": list})
}

func (h *Handler) handleAdminCreateStorageMigration(w http.ResponseWriter, r *http.Request) {
	caller, ok := h.requireSystemAdmin(w, r)
	if !ok {
		return
	}
	var body struct {
		Kind            string         `json:"kind"`
		SourceProfileID string         `json:"sourceProfileId"`
		TargetProfileID string         `json:"targetProfileId"`
		Options         map[string]any `json:"options"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeServiceError(w, err)
		return
	}
	uid, _ := db.ParseUUID(caller.UserID)
	res, err := h.svc.AdminCreateStorageMigration(r.Context(), uid, body.Kind, body.SourceProfileID, body.TargetProfileID, body.Options)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) handleAdminGetStorageMigration(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireSystemAdmin(w, r); !ok {
		return
	}
	res, err := h.svc.AdminGetStorageMigration(r.Context(), r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}
