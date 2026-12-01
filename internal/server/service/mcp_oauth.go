package service

import (
	"context"
	"strings"
	"time"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/db/sqlc"
)

const (
	mcpAuthCodePrefix    = "kmcpc_"
	mcpAccessTokenPrefix = "kmcp_"
	mcpAccessLifetime    = 24 * time.Hour
)

func (s *Service) MCPResourceURL() string {
	return strings.TrimRight(s.Config().AppOrigin, "/") + "/mcp"
}

func (s *Service) mcpAccessTokenHash(token string) string {
	return auth.HashToken(s.MCPResourceURL() + "\x00" + token)
}

func (s *Service) ResolveMCPCaller(ctx context.Context, bearer, requiredScope string) (*auth.Caller, *Error) {
	return s.resolveCaller(ctx, bearer, "", requiredScope, true)
}

func (s *Service) MintMCPAuthCode(ctx context.Context, caller *auth.Caller, organizationID, clientID, redirectURI, challenge string, scopes []string) (string, *Error) {
	return s.mintAuthCode(ctx, caller, organizationID, clientID, redirectURI, challenge, mcpAuthCodePrefix, scopes)
}

func (s *Service) ExchangeMCPAuthCode(ctx context.Context, code, clientID, redirectURI, verifier string) (string, int, []string, *Error) {
	if !strings.HasPrefix(code, mcpAuthCodePrefix) {
		return "", 0, nil, Unauthorized("Invalid authorization code")
	}
	pool, q, _, dbErr := s.dbState()
	if dbErr != nil {
		return "", 0, nil, dbErr
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", 0, nil, Internal("failed to start MCP token exchange")
	}
	defer tx.Rollback(ctx)
	queries := q.WithTx(tx)
	row, err := queries.ConsumeOIDCAuthCode(ctx, auth.HashToken(code))
	if err != nil || row.ClientID != clientID || row.RedirectUri != redirectURI || !auth.VerifyPKCES256(verifier, row.CodeChallenge) {
		return "", 0, nil, Unauthorized("Invalid authorization code or PKCE verifier")
	}
	_, err = queries.GetOrgMemberByUser(ctx, sqlc.GetOrgMemberByUserParams{OrganizationID: row.OrganizationID, UserID: row.UserID})
	if err != nil {
		return "", 0, nil, Forbidden("Not a member of authorized organization")
	}

	usage, err := queries.GetOrgUsageSummary(ctx, row.OrganizationID)
	if err != nil {
		return "", 0, nil, Internal("failed to check token quota")
	}
	if int(usage.ActiveTokenCount) >= s.quotas.MaxActiveTokens {
		return "", 0, nil, QuotaExceeded("maxActiveTokens", int64(usage.ActiveTokenCount), int64(s.quotas.MaxActiveTokens))
	}

	token := auth.GenerateRandomOpaqueToken(mcpAccessTokenPrefix)
	expires := time.Now().Add(mcpAccessLifetime)
	created, err := queries.CreateAPIToken(ctx, sqlc.CreateAPITokenParams{
		ID:               db.NewPGUUIDv7(),
		OrganizationID:   row.OrganizationID,
		CreatedBy:        row.UserID,
		Name:             "MCP",
		TokenHash:        s.mcpAccessTokenHash(token.Plaintext),
		TokenFingerprint: token.Fingerprint,
		Scopes:           row.Scopes,
		ExpiresAt:        &expires,
	})
	if err != nil {
		return "", 0, nil, Internal("failed to create MCP token")
	}
	if err := tx.Commit(ctx); err != nil {
		return "", 0, nil, Internal("failed to complete MCP token exchange")
	}
	if user, err := q.GetUserByID(ctx, row.UserID); err == nil {
		s.RecordAudit(ctx, row.OrganizationID, row.UserID, user.Email, "token.create", "token", db.UUIDString(created.ID), "MCP")
	}
	return token.Plaintext, int(mcpAccessLifetime.Seconds()), row.Scopes, nil
}
