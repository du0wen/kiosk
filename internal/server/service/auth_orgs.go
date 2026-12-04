package service

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/db/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var slugCleanRe = regexp.MustCompile(`[^a-z0-9-]+`)

func makeSlug(name string) string {
	base := slugCleanRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(name)), "-")
	base = strings.Trim(base, "-")
	if base == "" {
		base = "ws"
	}
	if len(base) > 32 {
		base = base[:32]
	}
	return fmt.Sprintf("%s-%s", base, strings.ToLower(db.NewPublicID()[:6]))
}

func (s *Service) createDefaultOrgForUser(ctx context.Context, q *sqlc.Queries, u sqlc.User, workspaceName string) (sqlc.Organization, error) {
	wsName := strings.TrimSpace(workspaceName)
	if wsName == "" {
		wsName = u.Name + "'s Workspace"
	}
	org, err := q.CreateOrganization(ctx, sqlc.CreateOrganizationParams{
		ID:   db.NewPGUUIDv7(),
		Name: wsName,
		Slug: makeSlug(wsName),
	})
	if err != nil {
		return sqlc.Organization{}, err
	}
	_, err = q.AddOrgMember(ctx, sqlc.AddOrgMemberParams{
		ID:             db.NewPGUUIDv7(),
		OrganizationID: org.ID,
		UserID:         u.ID,
		Role:           string(auth.RoleOwner),
	})
	return org, err
}

func (s *Service) createSessionForUser(ctx context.Context, q *sqlc.Queries, userID, activeOrgID pgtype.UUID, ip, ua string) (string, error) {
	tok := auth.GenerateRandomOpaqueToken("ksess_")
	_, err := q.CreateSession(ctx, sqlc.CreateSessionParams{
		ID:                   db.NewPGUUIDv7(),
		UserID:               userID,
		TokenHash:            tok.Hash,
		ActiveOrganizationID: activeOrgID,
		IpAddress:            pgText(ip),
		UserAgent:            pgText(ua),
		ExpiresAt:            time.Now().Add(30 * 24 * time.Hour),
	})
	return tok.Plaintext, err
}

func (s *Service) RegisterEmail(ctx context.Context, name, email, password, workspaceName, ip, ua string, bypassSignupPolicy bool) (sqlc.User, pgtype.UUID, string, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return sqlc.User{}, pgtype.UUID{}, "", errDB
	}
	if !bypassSignupPolicy && !cfg.AllowPublicSignup {
		return sqlc.User{}, pgtype.UUID{}, "", Forbidden("Public signup is disabled")
	}
	cleanName := strings.TrimSpace(name)
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if cleanName == "" || !strings.Contains(cleanEmail, "@") {
		return sqlc.User{}, pgtype.UUID{}, "", BadRequest("Valid name and email are required")
	}
	if utf8.RuneCountInString(password) < 8 {
		return sqlc.User{}, pgtype.UUID{}, "", BadRequest("Password must be at least 8 characters")
	}
	if _, err := q.GetUserByEmail(ctx, cleanEmail); err == nil {
		return sqlc.User{}, pgtype.UUID{}, "", Conflict("email_taken", "Email is already registered")
	}

	pwHash, err := auth.HashPassword(password)
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to hash password")
	}

	u, err := q.CreateUser(ctx, sqlc.CreateUserParams{
		ID:            db.NewPGUUIDv7(),
		Name:          cleanName,
		Email:         cleanEmail,
		EmailVerified: false,
		PasswordHash:  pgText(pwHash),
	})
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Conflict("email_taken", "Email is already registered")
	}
	org, err := s.createDefaultOrgForUser(ctx, q, u, workspaceName)
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to initialize default workspace")
	}
	sessPlain, err := s.createSessionForUser(ctx, q, u.ID, org.ID, ip, ua)
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to create session")
	}
	return u, org.ID, sessPlain, nil
}

func (s *Service) LoginEmail(ctx context.Context, email, password, ip, ua string) (sqlc.User, pgtype.UUID, string, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return sqlc.User{}, pgtype.UUID{}, "", errDB
	}
	u, err := q.GetUserByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || !u.PasswordHash.Valid || !auth.VerifyPassword(password, u.PasswordHash.String) {
		return sqlc.User{}, pgtype.UUID{}, "", Unauthorized("Invalid email or password")
	}
	orgs, _ := q.ListUserOrganizations(ctx, u.ID)
	var activeOrg pgtype.UUID
	if len(orgs) > 0 {
		activeOrg = orgs[0].ID
	} else if created, err := s.createDefaultOrgForUser(ctx, q, u, ""); err == nil {
		activeOrg = created.ID
	}
	sessPlain, err := s.createSessionForUser(ctx, q, u.ID, activeOrg, ip, ua)
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to create session")
	}
	return u, activeOrg, sessPlain, nil
}

func (s *Service) LoginExternalIdentity(ctx context.Context, ext *auth.ExternalIdentity, ip, ua string) (sqlc.User, pgtype.UUID, string, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return sqlc.User{}, pgtype.UUID{}, "", errDB
	}
	u, err := q.GetUserByIdentity(ctx, sqlc.GetUserByIdentityParams{
		Provider:        ext.Provider,
		ProviderSubject: ext.Subject,
	})
	if err != nil {
		u, err = q.GetUserByEmail(ctx, ext.Email)
		if err != nil {
			if !cfg.AllowPublicSignup {
				return sqlc.User{}, pgtype.UUID{}, "", Forbidden("Public signup is disabled")
			}
			u, err = q.CreateUser(ctx, sqlc.CreateUserParams{
				ID:            db.NewPGUUIDv7(),
				Name:          ext.Name,
				Email:         ext.Email,
				EmailVerified: true,
				AvatarUrl:     pgText(ext.AvatarURL),
			})
			if err != nil {
				return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to create user")
			}
			_, _ = s.createDefaultOrgForUser(ctx, q, u, "")
		}
		_, _ = q.UpsertUserIdentity(ctx, sqlc.UpsertUserIdentityParams{
			ID:              db.NewPGUUIDv7(),
			UserID:          u.ID,
			Provider:        ext.Provider,
			ProviderSubject: ext.Subject,
			Email:           pgText(ext.Email),
		})
	}
	orgs, _ := q.ListUserOrganizations(ctx, u.ID)
	var activeOrg pgtype.UUID
	if len(orgs) > 0 {
		activeOrg = orgs[0].ID
	}
	sessPlain, err := s.createSessionForUser(ctx, q, u.ID, activeOrg, ip, ua)
	if err != nil {
		return sqlc.User{}, pgtype.UUID{}, "", Internal("failed to create session")
	}
	return u, activeOrg, sessPlain, nil
}

func (s *Service) RevokeSession(ctx context.Context, rawToken string) {
	if rawToken == "" {
		return
	}
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return
	}
	_ = q.DeleteSessionByHash(ctx, auth.HashToken(rawToken))
}

func (s *Service) ResolveSessionCaller(ctx context.Context, rawSessionToken string) (*auth.Caller, *Error) {
	if rawSessionToken == "" {
		return nil, Unauthorized("Authentication required")
	}
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	sess, err := q.GetValidSessionByHash(ctx, auth.HashToken(rawSessionToken))
	if err != nil {
		return nil, Unauthorized("Invalid or expired session")
	}

	activeOrg := sess.ActiveOrganizationID
	var role auth.Role
	if activeOrg.Valid {
		if m, mErr := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{
			OrganizationID: activeOrg,
			UserID:         sess.UserID,
		}); mErr == nil {
			role = auth.Role(m.Role)
		} else {
			activeOrg = pgtype.UUID{}
		}
	}
	if !activeOrg.Valid {
		orgs, _ := q.ListUserOrganizations(ctx, sess.UserID)
		if len(orgs) > 0 {
			activeOrg = orgs[0].ID
			role = auth.Role(orgs[0].Role)
			_ = q.SetSessionActiveOrg(ctx, sqlc.SetSessionActiveOrgParams{
				ID:                   sess.ID,
				ActiveOrganizationID: activeOrg,
			})
		}
	}

	return &auth.Caller{
		UserID:         db.UUIDString(sess.UserID),
		UserEmail:      sess.UserEmail,
		UserName:       sess.UserName,
		OrganizationID: db.UUIDString(activeOrg),
		Role:           role,
		Scopes:         auth.AllScopes,
		SessionID:      db.UUIDString(sess.ID),
		IsSystemAdmin:  cfg.IsAdminEmail(sess.UserEmail),
	}, nil
}

func (s *Service) ResolveCaller(ctx context.Context, bearerToken, rawSessionToken, requiredScope string) (*auth.Caller, *Error) {
	return s.resolveCaller(ctx, bearerToken, rawSessionToken, requiredScope, false)
}

func (s *Service) resolveCaller(ctx context.Context, bearerToken, rawSessionToken, requiredScope string, allowMCP bool) (*auth.Caller, *Error) {
	_, q, cfg, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if bearerToken != "" {
		var tokenHash string
		switch {
		case auth.IsSupportedAPIToken(bearerToken):
			tokenHash = auth.HashToken(bearerToken)
		case allowMCP && strings.HasPrefix(bearerToken, mcpAccessTokenPrefix):
			tokenHash = s.mcpAccessTokenHash(bearerToken)
		default:
			return nil, Unauthorized("Invalid Bearer token")
		}
		tok, err := q.GetValidAPITokenByHash(ctx, tokenHash)
		if err != nil {
			return nil, Unauthorized("Invalid or revoked token")
		}
		scopes := tok.Scopes
		if len(scopes) == 0 {
			scopes = auth.AllScopes
		}
		if !auth.HasScope(scopes, requiredScope) {
			return nil, InsufficientScope(requiredScope)
		}
		m, err := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{
			OrganizationID: tok.OrganizationID,
			UserID:         tok.CreatedBy,
		})
		if err != nil {
			return nil, Forbidden("Not a member of this organization")
		}
		u, err := q.GetUserByID(ctx, tok.CreatedBy)
		if err != nil {
			return nil, Unauthorized("Token owner not found")
		}
		_ = q.TouchAPIToken(ctx, tok.ID)
		return &auth.Caller{
			UserID:         db.UUIDString(u.ID),
			UserEmail:      u.Email,
			UserName:       u.Name,
			OrganizationID: db.UUIDString(tok.OrganizationID),
			Role:           auth.Role(m.Role),
			Scopes:         scopes,
			TokenID:        db.UUIDString(tok.ID),
			IsSystemAdmin:  cfg.IsAdminEmail(u.Email),
		}, nil
	}
	if rawSessionToken != "" {
		return s.ResolveSessionCaller(ctx, rawSessionToken)
	}
	return nil, Unauthorized("Missing authentication credentials")
}

func (s *Service) MintCLIAuthCode(ctx context.Context, caller *auth.Caller, organizationID, clientID, redirectURI, challenge, method string, scopes []string) (string, *Error) {
	if clientID == "" || !auth.IsLoopbackRedirectURI(redirectURI) {
		return "", BadRequest("redirect_uri must be an http loopback URL")
	}
	if method != "S256" || challenge == "" {
		return "", BadRequest("PKCE code_challenge with S256 is required")
	}
	if len(scopes) == 0 {
		scopes = []string{"openid"}
	}
	return s.mintAuthCode(ctx, caller, organizationID, clientID, redirectURI, challenge, "kcode_", scopes)
}

func (s *Service) mintAuthCode(ctx context.Context, caller *auth.Caller, organizationID, clientID, redirectURI, challenge, prefix string, scopes []string) (string, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return "", errDB
	}
	oid, _, rErr := s.requireOrgRole(ctx, caller, organizationID)
	if rErr != nil {
		return "", rErr
	}
	uid, _ := db.ParseUUID(caller.UserID)
	tok := auth.GenerateRandomOpaqueToken(prefix)
	_, err := q.CreateOIDCAuthCode(ctx, sqlc.CreateOIDCAuthCodeParams{
		ID:                  db.NewPGUUIDv7(),
		CodeHash:            tok.Hash,
		ClientID:            clientID,
		UserID:              uid,
		OrganizationID:      oid,
		RedirectUri:         redirectURI,
		CodeChallenge:       challenge,
		CodeChallengeMethod: "S256",
		Scopes:              scopes,
		ExpiresAt:           time.Now().Add(5 * time.Minute),
	})
	if err != nil {
		return "", Internal("failed to issue authorization code")
	}
	return tok.Plaintext, nil
}

func (s *Service) ExchangeCLIOIDCToken(ctx context.Context, code, clientID, redirectURI, verifier string) (string, int, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return "", 0, errDB
	}
	if strings.HasPrefix(code, mcpAuthCodePrefix) {
		return "", 0, Unauthorized("Invalid or expired authorization code")
	}
	row, err := q.ConsumeOIDCAuthCode(ctx, auth.HashToken(code))
	if err != nil {
		return "", 0, Unauthorized("Invalid or expired authorization code")
	}
	if row.ClientID != clientID || row.RedirectUri != redirectURI || !auth.VerifyPKCES256(verifier, row.CodeChallenge) {
		return "", 0, Unauthorized("PKCE verification failed")
	}
	tok := auth.GenerateRandomOpaqueToken("koidc_")
	const ttlSec = 300
	_, err = q.CreateOIDCAccessToken(ctx, sqlc.CreateOIDCAccessTokenParams{
		ID:             db.NewPGUUIDv7(),
		TokenHash:      tok.Hash,
		ClientID:       clientID,
		UserID:         row.UserID,
		OrganizationID: row.OrganizationID,
		Scopes:         row.Scopes,
		ExpiresAt:      time.Now().Add(ttlSec * time.Second),
	})
	if err != nil {
		return "", 0, Internal("failed to mint OIDC access token")
	}
	return tok.Plaintext, ttlSec, nil
}

func (s *Service) ExchangeCLIToken(ctx context.Context, oidcAccessToken string) (string, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return "", errDB
	}
	row, err := q.ConsumeOIDCAccessToken(ctx, auth.HashToken(oidcAccessToken))
	if err != nil {
		return "", Unauthorized("Invalid or expired OIDC token")
	}
	var orgID pgtype.UUID
	if row.OrganizationID.Valid {
		if _, mErr := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{
			OrganizationID: row.OrganizationID,
			UserID:         row.UserID,
		}); mErr != nil {
			return "", Forbidden("Not a member of authorized organization")
		}
		orgID = row.OrganizationID
	} else {
		orgs, err := q.ListUserOrganizations(ctx, row.UserID)
		if err != nil || len(orgs) == 0 {
			return "", &Error{Status: 400, Code: "no_org", Message: "No organization for this user"}
		}
		orgID = orgs[0].ID
	}
	gen := auth.GenerateAPIToken()
	exp := time.Now().Add(90 * 24 * time.Hour)
	created, err := q.CreateAPIToken(ctx, sqlc.CreateAPITokenParams{
		ID:               db.NewPGUUIDv7(),
		OrganizationID:   orgID,
		CreatedBy:        row.UserID,
		Name:             "CLI",
		TokenHash:        gen.Hash,
		TokenFingerprint: gen.Fingerprint,
		Scopes:           auth.AllScopes,
		ExpiresAt:        &exp,
	})
	if err != nil {
		return "", Internal("failed to create CLI token")
	}
	if u, uErr := q.GetUserByID(ctx, row.UserID); uErr == nil {
		s.RecordAudit(ctx, orgID, row.UserID, u.Email, "token.create", "token", db.UUIDString(created.ID), "CLI")
	}
	return gen.Plaintext, nil
}

func (s *Service) GetMeProfile(ctx context.Context, caller *auth.Caller) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	uid, _ := db.ParseUUID(caller.UserID)
	u, err := q.GetUserByID(ctx, uid)
	if err != nil {
		return nil, NotFound("User not found")
	}
	var orgObj any
	if caller.OrganizationID != "" {
		oid, _ := db.ParseUUID(caller.OrganizationID)
		if o, oErr := q.GetOrganizationByID(ctx, oid); oErr == nil {
			orgObj = map[string]any{
				"id":   db.UUIDString(o.ID),
				"name": o.Name,
				"slug": o.Slug,
			}
		}
	}
	return map[string]any{
		"user": map[string]any{
			"id":        db.UUIDString(u.ID),
			"name":      u.Name,
			"email":     u.Email,
			"avatarUrl": textPtr(u.AvatarUrl),
		},
		"organization":  orgObj,
		"role":          caller.Role,
		"isSystemAdmin": caller.IsSystemAdmin,
	}, nil
}

func (s *Service) ListOrgs(ctx context.Context, caller *auth.Caller) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	uid, _ := db.ParseUUID(caller.UserID)
	rows, err := q.ListUserOrganizations(ctx, uid)
	if err != nil {
		return nil, Internal("failed to list organizations")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		idStr := db.UUIDString(r.ID)
		out = append(out, map[string]any{
			"id":        idStr,
			"name":      r.Name,
			"slug":      r.Slug,
			"logoUrl":   textPtr(r.LogoUrl),
			"role":      r.Role,
			"isActive":  idStr == caller.OrganizationID,
			"createdAt": r.CreatedAt,
		})
	}
	return out, nil
}

func (s *Service) CreateOrg(ctx context.Context, caller *auth.Caller, name, slug string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || len(cleanName) > 80 {
		return nil, BadRequest("Organization name must be 1..80 characters")
	}
	cleanSlug := strings.TrimSpace(slug)
	if cleanSlug == "" {
		cleanSlug = makeSlug(cleanName)
	}
	uid, _ := db.ParseUUID(caller.UserID)
	org, err := q.CreateOrganization(ctx, sqlc.CreateOrganizationParams{
		ID:   db.NewPGUUIDv7(),
		Name: cleanName,
		Slug: cleanSlug,
	})
	if err != nil {
		return nil, Conflict("slug_taken", "Organization slug is already in use")
	}
	_, err = q.AddOrgMember(ctx, sqlc.AddOrgMemberParams{
		ID:             db.NewPGUUIDv7(),
		OrganizationID: org.ID,
		UserID:         uid,
		Role:           string(auth.RoleOwner),
	})
	if err != nil {
		return nil, Internal("failed to add owner membership")
	}
	if caller.SessionID != "" {
		sid, _ := db.ParseUUID(caller.SessionID)
		_ = q.SetSessionActiveOrg(ctx, sqlc.SetSessionActiveOrgParams{ID: sid, ActiveOrganizationID: org.ID})
	}
	return map[string]any{
		"id":        db.UUIDString(org.ID),
		"name":      org.Name,
		"slug":      org.Slug,
		"logoUrl":   textPtr(org.LogoUrl),
		"role":      auth.RoleOwner,
		"isActive":  true,
		"createdAt": org.CreatedAt,
	}, nil
}

func (s *Service) SetActiveOrg(ctx context.Context, caller *auth.Caller, targetOrgID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, err := db.ParseUUID(targetOrgID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("Invalid organizationId")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	m, err := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{OrganizationID: oid, UserID: uid})
	if err != nil {
		return nil, Forbidden("Not a member of target organization")
	}
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	if caller.SessionID != "" {
		sid, _ := db.ParseUUID(caller.SessionID)
		_ = q.SetSessionActiveOrg(ctx, sqlc.SetSessionActiveOrgParams{ID: sid, ActiveOrganizationID: oid})
	}
	return map[string]any{
		"id":        db.UUIDString(org.ID),
		"name":      org.Name,
		"slug":      org.Slug,
		"logoUrl":   textPtr(org.LogoUrl),
		"role":      m.Role,
		"isActive":  true,
		"createdAt": org.CreatedAt,
	}, nil
}

func (s *Service) requireOrgRole(ctx context.Context, caller *auth.Caller, orgIDStr string) (pgtype.UUID, auth.Role, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return pgtype.UUID{}, "", errDB
	}
	oid, err := db.ParseUUID(orgIDStr)
	if err != nil || !oid.Valid {
		return pgtype.UUID{}, "", BadRequest("Invalid orgId")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	m, err := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{OrganizationID: oid, UserID: uid})
	if err != nil {
		return pgtype.UUID{}, "", Forbidden("Not a member of this organization")
	}
	return oid, auth.Role(m.Role), nil
}

func (s *Service) GetOrgDetail(ctx context.Context, caller *auth.Caller, orgID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return nil, rErr
	}
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	usage, _ := q.GetOrgUsageSummary(ctx, oid)
	return map[string]any{
		"organization": map[string]any{
			"id":        db.UUIDString(org.ID),
			"name":      org.Name,
			"slug":      org.Slug,
			"logoUrl":   textPtr(org.LogoUrl),
			"role":      role,
			"isActive":  db.UUIDString(org.ID) == caller.OrganizationID,
			"createdAt": org.CreatedAt,
		},
		"usage": map[string]any{
			"pageCount":        usage.PageCount,
			"storageBytes":     usage.StorageBytes,
			"memberCount":      usage.MemberCount,
			"activeTokenCount": usage.ActiveTokenCount,
		},
		"quotas": s.quotas,
	}, nil
}

func (s *Service) RenameOrg(ctx context.Context, caller *auth.Caller, orgID, name string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return nil, rErr
	}
	if !auth.Can(role, auth.PermOrgUpdate, false) {
		return nil, Forbidden("Insufficient permissions")
	}
	clean := strings.TrimSpace(name)
	if clean == "" || len(clean) > 80 {
		return nil, BadRequest("Organization name must be 1..80 characters")
	}
	org, err := q.UpdateOrganizationName(ctx, sqlc.UpdateOrganizationNameParams{ID: oid, Name: clean})
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	return map[string]any{
		"id":        db.UUIDString(org.ID),
		"name":      org.Name,
		"slug":      org.Slug,
		"logoUrl":   textPtr(org.LogoUrl),
		"role":      role,
		"isActive":  db.UUIDString(org.ID) == caller.OrganizationID,
		"createdAt": org.CreatedAt,
	}, nil
}

func (s *Service) DeleteOrg(ctx context.Context, caller *auth.Caller, orgID, confirmName string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return rErr
	}
	if !auth.Can(role, auth.PermOrgDelete, false) {
		return Forbidden("Only organization owner can delete organization")
	}
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return NotFound("Organization not found")
	}
	if strings.TrimSpace(confirmName) != org.Name {
		return BadRequest("Confirmation name does not match organization name")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	count, _ := q.CountUserOrganizations(ctx, uid)
	if count <= 1 {
		return Conflict("last_org", "Cannot delete your last remaining organization")
	}
	if err := q.DeleteOrganization(ctx, oid); err != nil {
		return Internal("failed to delete organization")
	}
	return nil
}

func (s *Service) TransferOrgOwnership(ctx context.Context, caller *auth.Caller, orgID, targetUserID string) *Error {
	pool, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return rErr
	}
	if !auth.Can(role, auth.PermOrgTransfer, false) {
		return Forbidden("Only owner can transfer ownership")
	}
	if targetUserID == caller.UserID {
		return BadRequest("Target user is already owner")
	}
	targetUID, err := db.ParseUUID(targetUserID)
	if err != nil || !targetUID.Valid {
		return BadRequest("Invalid targetUserId")
	}
	tm, err := q.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{OrganizationID: oid, UserID: targetUID})
	if err != nil || tm.Role != string(auth.RoleAdmin) {
		return BadRequest("Target member must be an existing admin in this organization")
	}
	callerUID, _ := db.ParseUUID(caller.UserID)
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Internal("failed to begin transaction")
	}
	defer tx.Rollback(ctx)
	qtx := q.WithTx(tx)
	if err := qtx.UpdateOrgMemberRoleByUser(ctx, sqlc.UpdateOrgMemberRoleByUserParams{
		OrganizationID: oid, UserID: targetUID, Role: string(auth.RoleOwner),
	}); err != nil {
		return Internal("failed to promote new owner")
	}
	if err := qtx.UpdateOrgMemberRoleByUser(ctx, sqlc.UpdateOrgMemberRoleByUserParams{
		OrganizationID: oid, UserID: callerUID, Role: string(auth.RoleAdmin),
	}); err != nil {
		return Internal("failed to demote previous owner")
	}
	if err := tx.Commit(ctx); err != nil {
		return Internal("failed to commit transfer")
	}
	s.RecordAudit(ctx, oid, callerUID, caller.UserEmail, "org.transfer", "member", targetUserID, "Transferred organization ownership")
	return nil
}

func (s *Service) ListMembersAndInvites(ctx context.Context, caller *auth.Caller, orgID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return nil, rErr
	}
	members, _ := q.ListOrgMembers(ctx, oid)
	invites, _ := q.ListPendingOrgInvitations(ctx, oid)
	mOut := make([]map[string]any, 0, len(members))
	for _, m := range members {
		status := "active"
		if m.DisabledAt != nil {
			status = "disabled"
		}
		mOut = append(mOut, map[string]any{
			"id":         db.UUIDString(m.ID),
			"userId":     db.UUIDString(m.UserID),
			"name":       m.Name,
			"email":      m.Email,
			"role":       m.Role,
			"status":     status,
			"disabledAt": m.DisabledAt,
			"joinedAt":   m.CreatedAt,
		})
	}
	iOut := make([]map[string]any, 0, len(invites))
	for _, inv := range invites {
		iOut = append(iOut, map[string]any{
			"id":        db.UUIDString(inv.ID),
			"email":     inv.Email,
			"role":      inv.Role,
			"status":    inv.Status,
			"expiresAt": inv.ExpiresAt,
			"createdAt": inv.CreatedAt,
		})
	}
	return map[string]any{"members": mOut, "invitations": iOut}, nil
}

type MemberUpdateInput struct {
	Role     *string
	Disabled *bool
}

func ValidateMemberUpdate(callerUserID, targetUserID, targetRole string, in MemberUpdateInput) *Error {
	if in.Role == nil && in.Disabled == nil {
		return BadRequest("At least one of role or disabled is required")
	}
	if in.Role != nil && *in.Role != "admin" && *in.Role != "member" {
		return BadRequest("role must be 'admin' or 'member'")
	}
	if targetRole == string(auth.RoleOwner) {
		return Forbidden("Cannot modify organization owner")
	}
	if targetUserID == callerUserID {
		return BadRequest("Cannot modify your own role or disable yourself")
	}
	return nil
}

func (s *Service) UpdateMemberRole(ctx context.Context, caller *auth.Caller, orgID, memberID, nextRole string) (map[string]any, *Error) {
	return s.UpdateMember(ctx, caller, orgID, memberID, MemberUpdateInput{Role: &nextRole})
}

func (s *Service) UpdateMember(ctx context.Context, caller *auth.Caller, orgID, memberID string, in MemberUpdateInput) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return nil, rErr
	}
	if !auth.Can(role, auth.PermMemberManage, false) {
		return nil, Forbidden("Insufficient permissions")
	}
	mid, err := db.ParseUUID(memberID)
	if err != nil || !mid.Valid {
		return nil, BadRequest("Invalid memberId")
	}
	target, err := q.GetOrgMemberByID(ctx, sqlc.GetOrgMemberByIDParams{OrganizationID: oid, ID: mid})
	if err != nil {
		return nil, NotFound("Member not found")
	}
	if vErr := ValidateMemberUpdate(caller.UserID, db.UUIDString(target.UserID), target.Role, in); vErr != nil {
		return nil, vErr
	}

	updated := target
	actorUID, _ := db.ParseUUID(caller.UserID)
	if in.Role != nil {
		updated, err = q.UpdateOrgMemberRole(ctx, sqlc.UpdateOrgMemberRoleParams{
			OrganizationID: oid, ID: mid, Role: *in.Role,
		})
		if err != nil {
			return nil, Internal("failed to update member role")
		}
		s.RecordAudit(ctx, oid, actorUID, caller.UserEmail, "member.role", "member", memberID, "role="+*in.Role)
	}
	if in.Disabled != nil {
		var disabledAt *time.Time
		action := "member.enable"
		if *in.Disabled {
			now := time.Now()
			disabledAt = &now
			action = "member.disable"
		}
		updated, err = q.UpdateOrgMemberDisabled(ctx, sqlc.UpdateOrgMemberDisabledParams{
			OrganizationID: oid, ID: mid, DisabledAt: disabledAt,
		})
		if err != nil {
			return nil, Internal("failed to update member status")
		}
		s.RecordAudit(ctx, oid, actorUID, caller.UserEmail, action, "member", memberID, "")
	}

	u, _ := q.GetUserByID(ctx, updated.UserID)
	status := "active"
	if updated.DisabledAt != nil {
		status = "disabled"
	}
	return map[string]any{
		"id":         db.UUIDString(updated.ID),
		"userId":     db.UUIDString(updated.UserID),
		"name":       u.Name,
		"email":      u.Email,
		"role":       updated.Role,
		"status":     status,
		"disabledAt": updated.DisabledAt,
		"joinedAt":   updated.CreatedAt,
	}, nil
}

func (s *Service) RemoveMember(ctx context.Context, caller *auth.Caller, orgID, memberID string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return rErr
	}
	if !auth.Can(role, auth.PermMemberManage, false) {
		return Forbidden("Insufficient permissions")
	}
	mid, err := db.ParseUUID(memberID)
	if err != nil || !mid.Valid {
		return BadRequest("Invalid memberId")
	}
	target, err := q.GetOrgMemberByID(ctx, sqlc.GetOrgMemberByIDParams{OrganizationID: oid, ID: mid})
	if err != nil {
		return NotFound("Member not found")
	}
	if target.Role == string(auth.RoleOwner) {
		return Forbidden("Cannot remove organization owner")
	}
	if db.UUIDString(target.UserID) == caller.UserID {
		return BadRequest("Cannot remove yourself")
	}
	if _, err := q.DeleteOrgMember(ctx, sqlc.DeleteOrgMemberParams{OrganizationID: oid, ID: mid}); err != nil {
		return Internal("failed to remove member")
	}
	actorUID, _ := db.ParseUUID(caller.UserID)
	s.RecordAudit(ctx, oid, actorUID, caller.UserEmail, "member.remove", "member", memberID, "")
	return nil
}

func (s *Service) CreateInvitation(ctx context.Context, caller *auth.Caller, orgID, email, invRole string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return nil, rErr
	}
	if !auth.Can(role, auth.PermMemberInvite, false) {
		return nil, Forbidden("Insufficient permissions")
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(email))
	if !strings.Contains(cleanEmail, "@") || (invRole != "admin" && invRole != "member") {
		return nil, BadRequest("Valid email and role ('admin'|'member') required")
	}
	usage, _ := q.GetOrgUsageSummary(ctx, oid)
	if int(usage.MemberCount) >= s.quotas.MaxMembers {
		return nil, QuotaExceeded("maxMembers", int64(usage.MemberCount), int64(s.quotas.MaxMembers))
	}
	actorUID, _ := db.ParseUUID(caller.UserID)
	inv, err := q.CreateOrgInvitation(ctx, sqlc.CreateOrgInvitationParams{
		ID:             db.NewPGUUIDv7(),
		OrganizationID: oid,
		Email:          cleanEmail,
		Role:           invRole,
		InviterID:      actorUID,
		ExpiresAt:      time.Now().Add(7 * 24 * time.Hour),
	})
	if err != nil {
		return nil, Internal("failed to create invitation")
	}
	s.RecordAudit(ctx, oid, actorUID, caller.UserEmail, "member.invite", "invitation", db.UUIDString(inv.ID), cleanEmail)
	return map[string]any{
		"id":        db.UUIDString(inv.ID),
		"email":     inv.Email,
		"role":      inv.Role,
		"status":    inv.Status,
		"expiresAt": inv.ExpiresAt,
		"createdAt": inv.CreatedAt,
	}, nil
}

func (s *Service) CancelInvitation(ctx context.Context, caller *auth.Caller, orgID, invID string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, role, rErr := s.requireOrgRole(ctx, caller, orgID)
	if rErr != nil {
		return rErr
	}
	if !auth.Can(role, auth.PermMemberInvite, false) {
		return Forbidden("Insufficient permissions")
	}
	iid, err := db.ParseUUID(invID)
	if err != nil || !iid.Valid {
		return BadRequest("Invalid invitationId")
	}
	rows, err := q.CancelOrgInvitation(ctx, sqlc.CancelOrgInvitationParams{OrganizationID: oid, ID: iid})
	if err != nil || rows == 0 {
		return NotFound("Invitation not found")
	}
	return nil
}

func (s *Service) GetInvitation(ctx context.Context, invID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	iid, err := db.ParseUUID(invID)
	if err != nil || !iid.Valid {
		return nil, NotFound("Invitation not found")
	}
	inv, err := q.GetOrgInvitationDetail(ctx, iid)
	if err != nil {
		return nil, NotFound("Invitation not found")
	}
	return map[string]any{
		"id":               db.UUIDString(inv.ID),
		"organizationName": inv.OrganizationName,
		"inviterEmail":     textPtr(inv.InviterEmail),
		"email":            inv.Email,
		"role":             inv.Role,
		"status":           inv.Status,
		"expiresAt":        inv.ExpiresAt,
	}, nil
}

func (s *Service) AcceptInvitation(ctx context.Context, caller *auth.Caller, invID string) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	iid, err := db.ParseUUID(invID)
	if err != nil || !iid.Valid {
		return nil, NotFound("Invitation not found")
	}
	inv, err := q.GetOrgInvitationDetail(ctx, iid)
	if err != nil {
		return nil, NotFound("Invitation not found")
	}
	if inv.Status != "pending" || time.Now().After(inv.ExpiresAt) {
		return nil, BadRequest("Invitation is no longer valid")
	}
	if !strings.EqualFold(inv.Email, caller.UserEmail) {
		return nil, Forbidden("Invitation email does not match signed-in account")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	if _, err := q.AddOrgMember(ctx, sqlc.AddOrgMemberParams{
		ID:             db.NewPGUUIDv7(),
		OrganizationID: inv.OrganizationID,
		UserID:         uid,
		Role:           inv.Role,
	}); err != nil {
		return nil, Forbidden("Already a member or disabled in this organization")
	}
	_, _ = q.UpdateOrgInvitationStatus(ctx, sqlc.UpdateOrgInvitationStatusParams{ID: iid, Status: "accepted"})
	return s.SetActiveOrg(ctx, caller, db.UUIDString(inv.OrganizationID))
}

func (s *Service) RejectInvitation(ctx context.Context, caller *auth.Caller, invID string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	iid, err := db.ParseUUID(invID)
	if err != nil || !iid.Valid {
		return NotFound("Invitation not found")
	}
	inv, err := q.GetOrgInvitationDetail(ctx, iid)
	if err != nil {
		return NotFound("Invitation not found")
	}
	if !strings.EqualFold(inv.Email, caller.UserEmail) {
		return Forbidden("Invitation email does not match signed-in account")
	}
	_, _ = q.UpdateOrgInvitationStatus(ctx, sqlc.UpdateOrgInvitationStatusParams{ID: iid, Status: "rejected"})
	return nil
}

func (s *Service) ListTokens(ctx context.Context, caller *auth.Caller) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, err := db.ParseUUID(caller.OrganizationID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("No active organization")
	}
	rows, err := q.ListOrgAPITokens(ctx, oid)
	if err != nil {
		return nil, Internal("failed to list tokens")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		creator := db.UUIDString(r.CreatedBy)
		if r.CreatorName.Valid && r.CreatorName.String != "" {
			creator = r.CreatorName.String
		} else if r.CreatorEmail.Valid && r.CreatorEmail.String != "" {
			creator = r.CreatorEmail.String
		}
		scopes := r.Scopes
		if len(scopes) == 0 {
			scopes = auth.AllScopes
		}
		out = append(out, map[string]any{
			"id":               db.UUIDString(r.ID),
			"name":             r.Name,
			"tokenFingerprint": r.TokenFingerprint,
			"scopes":           scopes,
			"expiresAt":        r.ExpiresAt,
			"lastUsedAt":       r.LastUsedAt,
			"revokedAt":        r.RevokedAt,
			"createdAt":        r.CreatedAt,
			"creator":          creator,
		})
	}
	return out, nil
}

func (s *Service) CreateToken(ctx context.Context, caller *auth.Caller, name string, rawScopes []string, expiresInDays *int) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, err := db.ParseUUID(caller.OrganizationID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("No active organization")
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = "token"
	}
	scopes, err := auth.NormalizeScopes(rawScopes)
	if err != nil {
		return nil, BadRequest(err.Error())
	}
	usage, _ := q.GetOrgUsageSummary(ctx, oid)
	if int(usage.ActiveTokenCount) >= s.quotas.MaxActiveTokens {
		return nil, QuotaExceeded("maxActiveTokens", int64(usage.ActiveTokenCount), int64(s.quotas.MaxActiveTokens))
	}
	var exp *time.Time
	if expiresInDays != nil {
		if *expiresInDays != 30 && *expiresInDays != 90 && *expiresInDays != 365 {
			return nil, BadRequest("expiresInDays must be 30, 90, 365, or null")
		}
		t := time.Now().Add(time.Duration(*expiresInDays) * 24 * time.Hour)
		exp = &t
	}
	uid, _ := db.ParseUUID(caller.UserID)
	gen := auth.GenerateAPIToken()
	row, err := q.CreateAPIToken(ctx, sqlc.CreateAPITokenParams{
		ID:               db.NewPGUUIDv7(),
		OrganizationID:   oid,
		CreatedBy:        uid,
		Name:             cleanName,
		TokenHash:        gen.Hash,
		TokenFingerprint: gen.Fingerprint,
		Scopes:           scopes,
		ExpiresAt:        exp,
	})
	if err != nil {
		return nil, Internal("failed to create token")
	}
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "token.create", "token", db.UUIDString(row.ID), cleanName)
	return map[string]any{
		"token": gen.Plaintext,
		"metadata": map[string]any{
			"id":               db.UUIDString(row.ID),
			"name":             row.Name,
			"tokenFingerprint": row.TokenFingerprint,
			"scopes":           row.Scopes,
			"expiresAt":        row.ExpiresAt,
			"lastUsedAt":       row.LastUsedAt,
			"revokedAt":        row.RevokedAt,
			"createdAt":        row.CreatedAt,
			"creator":          caller.UserName,
		},
	}, nil
}

func (s *Service) RevokeToken(ctx context.Context, caller *auth.Caller, tokenID string) *Error {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	tid, err := db.ParseUUID(tokenID)
	if err != nil || !tid.Valid {
		return BadRequest("Invalid token ID")
	}
	rows, err := q.RevokeAPIToken(ctx, sqlc.RevokeAPITokenParams{ID: tid, OrganizationID: oid})
	if err != nil || rows == 0 {
		return NotFound("Token not found")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, "token.revoke", "token", tokenID, "")
	return nil
}

func (s *Service) loadEffectiveOrgSettings(ctx context.Context, q *sqlc.Queries, oid pgtype.UUID) sqlc.OrgSetting {
	st, err := q.GetOrgSettings(ctx, oid)
	if err != nil {
		return sqlc.OrgSetting{
			OrganizationID:         oid,
			WatermarkMode:          "footer",
			WatermarkScope:         "org_only",
			WatermarkIncludeViewer: false,
			WatermarkOpacity:       8,
			AllowPublicPages:       true,
			AllowMemberExport:      true,
		}
	}
	return st
}

func (s *Service) GetSettings(ctx context.Context, caller *auth.Caller) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, err := db.ParseUUID(caller.OrganizationID)
	if err != nil || !oid.Valid {
		return nil, BadRequest("No active organization")
	}
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	st := s.loadEffectiveOrgSettings(ctx, q, oid)
	usage, _ := q.GetOrgUsageSummary(ctx, oid)
	return map[string]any{
		"settings": map[string]any{
			"organizationName":       org.Name,
			"themeColor":             textPtr(st.ThemeColor),
			"exportWatermark":        textPtr(st.ExportWatermark),
			"watermarkMode":          st.WatermarkMode,
			"watermarkScope":         st.WatermarkScope,
			"watermarkIncludeViewer": st.WatermarkIncludeViewer,
			"watermarkOpacity":       st.WatermarkOpacity,
			"allowPublicPages":       st.AllowPublicPages,
			"allowMemberExport":      st.AllowMemberExport,
		},
		"usage": map[string]any{
			"pageCount":        usage.PageCount,
			"storageBytes":     usage.StorageBytes,
			"memberCount":      usage.MemberCount,
			"activeTokenCount": usage.ActiveTokenCount,
		},
		"quotas": s.quotas,
	}, nil
}

type UpdateSettingsInput struct {
	ThemeColor             *string
	ThemeColorSet          bool
	ExportWatermark        *string
	ExportWatermarkSet     bool
	WatermarkMode          *string
	WatermarkScope         *string
	WatermarkIncludeViewer *bool
	WatermarkOpacity       *int
	AllowPublicPages       *bool
	AllowMemberExport      *bool
}

func (s *Service) UpdateSettings(ctx context.Context, caller *auth.Caller, in UpdateSettingsInput) (map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	if !auth.Can(caller.Role, auth.PermOrgUpdate, false) {
		return nil, Forbidden("Only owners and admins can update organization settings")
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	org, err := q.GetOrganizationByID(ctx, oid)
	if err != nil {
		return nil, NotFound("Organization not found")
	}
	cur := s.loadEffectiveOrgSettings(ctx, q, oid)

	if in.ThemeColorSet {
		if in.ThemeColor == nil || strings.TrimSpace(*in.ThemeColor) == "" {
			cur.ThemeColor = pgtype.Text{}
		} else {
			cur.ThemeColor = pgText(strings.TrimSpace(*in.ThemeColor))
		}
	}
	if in.ExportWatermarkSet {
		if in.ExportWatermark == nil || strings.TrimSpace(*in.ExportWatermark) == "" {
			cur.ExportWatermark = pgtype.Text{}
		} else {
			cur.ExportWatermark = pgText(strings.TrimSpace(*in.ExportWatermark))
		}
	}
	if in.WatermarkMode != nil {
		m := *in.WatermarkMode
		if m != "off" && m != "footer" && m != "fullpage" {
			return nil, BadRequest("invalid watermarkMode")
		}
		cur.WatermarkMode = m
	}
	if in.WatermarkScope != nil {
		sc := *in.WatermarkScope
		if sc != "org_only" && sc != "all" {
			return nil, BadRequest("invalid watermarkScope")
		}
		cur.WatermarkScope = sc
	}
	if in.WatermarkIncludeViewer != nil {
		cur.WatermarkIncludeViewer = *in.WatermarkIncludeViewer
	}
	if in.WatermarkOpacity != nil {
		cur.WatermarkOpacity = int32(ClampOpacityPct(*in.WatermarkOpacity))
	}
	if in.AllowPublicPages != nil {
		cur.AllowPublicPages = *in.AllowPublicPages
	}
	if in.AllowMemberExport != nil {
		cur.AllowMemberExport = *in.AllowMemberExport
	}

	saved, err := q.UpsertOrgSettings(ctx, sqlc.UpsertOrgSettingsParams{
		OrganizationID:         oid,
		ThemeColor:             cur.ThemeColor,
		ExportWatermark:        cur.ExportWatermark,
		WatermarkMode:          cur.WatermarkMode,
		WatermarkScope:         cur.WatermarkScope,
		WatermarkIncludeViewer: cur.WatermarkIncludeViewer,
		WatermarkOpacity:       cur.WatermarkOpacity,
		AllowPublicPages:       cur.AllowPublicPages,
		AllowMemberExport:      cur.AllowMemberExport,
	})
	if err != nil {
		return nil, Internal("failed to update organization settings")
	}
	uid, _ := db.ParseUUID(caller.UserID)
	action := "org.branding"
	if in.AllowPublicPages != nil || in.AllowMemberExport != nil {
		action = "org.security"
	}
	s.RecordAudit(ctx, oid, uid, caller.UserEmail, action, "org", caller.OrganizationID, "Updated settings")
	return map[string]any{
		"organizationName":       org.Name,
		"themeColor":             textPtr(saved.ThemeColor),
		"exportWatermark":        textPtr(saved.ExportWatermark),
		"watermarkMode":          saved.WatermarkMode,
		"watermarkScope":         saved.WatermarkScope,
		"watermarkIncludeViewer": saved.WatermarkIncludeViewer,
		"watermarkOpacity":       saved.WatermarkOpacity,
		"allowPublicPages":       saved.AllowPublicPages,
		"allowMemberExport":      saved.AllowMemberExport,
	}, nil
}

func (s *Service) ListAuditLogs(ctx context.Context, caller *auth.Caller, action string, limit int) ([]map[string]any, *Error) {
	_, q, _, errDB := s.dbState()
	if errDB != nil {
		return nil, errDB
	}
	oid, _ := db.ParseUUID(caller.OrganizationID)
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := q.ListOrgAuditLogs(ctx, sqlc.ListOrgAuditLogsParams{
		OrganizationID: oid,
		Action:         pgText(strings.TrimSpace(action)),
		Limit:          int32(limit),
	})
	if err != nil {
		return nil, Internal("failed to list audit logs")
	}
	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		var actorUID any
		if r.ActorUserID.Valid {
			actorUID = db.UUIDString(r.ActorUserID)
		}
		out = append(out, map[string]any{
			"id":          db.UUIDString(r.ID),
			"actorUserId": actorUID,
			"actorEmail":  textPtr(r.ActorEmail),
			"action":      r.Action,
			"targetType":  textPtr(r.TargetType),
			"targetId":    textPtr(r.TargetID),
			"summary":     textPtr(r.Summary),
			"createdAt":   r.CreatedAt,
		})
	}
	return out, nil
}

func isNotFound(err error) bool {
	return errors.Is(err, pgx.ErrNoRows)
}
