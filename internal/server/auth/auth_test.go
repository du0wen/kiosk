package auth_test

import (
	"crypto/sha256"
	"encoding/base64"
	"strings"
	"testing"
	"time"

	"github.com/du0wen/kiosk/internal/server/auth"
)

func TestPasswordArgon2id(t *testing.T) {
	hash, err := auth.HashPassword("correct-horse-battery-staple")
	if err != nil {
		t.Fatalf("HashPassword failed: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$") {
		t.Fatalf("unexpected PHC format: %q", hash)
	}
	if !auth.VerifyPassword("correct-horse-battery-staple", hash) {
		t.Error("expected matching password to verify")
	}
	if auth.VerifyPassword("wrong-password-123", hash) {
		t.Error("expected wrong password to fail")
	}
}

func TestAPITokenAndScopes(t *testing.T) {
	tok := auth.GenerateAPIToken()
	if !strings.HasPrefix(tok.Plaintext, "kiosk_api_") {
		t.Fatalf("expected kiosk_api_ prefix, got %q", tok.Plaintext)
	}
	if len(tok.Hash) != 64 || tok.Fingerprint != tok.Hash[:12] {
		t.Fatalf("unexpected hash/fingerprint: %+v", tok)
	}
	if auth.HashToken(tok.Plaintext) != tok.Hash {
		t.Error("HashToken mismatch")
	}

	scopes, err := auth.NormalizeScopes([]string{"pages:write", "identity:read"})
	if err != nil || len(scopes) != 2 {
		t.Fatalf("NormalizeScopes = %v, err = %v", scopes, err)
	}
	if _, err := auth.NormalizeScopes([]string{"unknown:scope"}); err == nil {
		t.Error("expected unknown scope to fail")
	}
}

func TestServeTokenSignAndVerify(t *testing.T) {
	secret := "test-auth-secret-32-bytes-minimum"
	token := auth.SignServeToken(secret, "org-123", "page-abc123", "user-456", "alice@acme.com", 60*time.Second)
	claims, ok := auth.VerifyServeToken(secret, token)
	if !ok || claims.OrgID != "org-123" || claims.PageID != "page-abc123" || claims.UserID != "user-456" || claims.ViewerEmail != "alice@acme.com" {
		t.Fatalf("VerifyServeToken = %+v, ok = %v", claims, ok)
	}

	anonToken := auth.SignServeToken(secret, "org-123", "page-pub456", "", "", 60*time.Second)
	anonClaims, ok := auth.VerifyServeToken(secret, anonToken)
	if !ok || anonClaims.OrgID != "org-123" || anonClaims.PageID != "page-pub456" || anonClaims.UserID != "" {
		t.Fatalf("anonymous VerifyServeToken = %+v, ok = %v", anonClaims, ok)
	}

	expired := auth.SignServeToken(secret, "org-123", "page-abc123", "user-456", "alice@acme.com", -1*time.Second)
	if _, ok := auth.VerifyServeToken(secret, expired); ok {
		t.Error("expected expired serve token to fail")
	}
	if _, ok := auth.VerifyServeToken("other-secret", token); ok {
		t.Error("expected wrong secret to fail")
	}
}

func TestPKCEAndLoopbackValidation(t *testing.T) {
	verifier := "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"
	sum := sha256.Sum256([]byte(verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	if !auth.VerifyPKCES256(verifier, challenge) {
		t.Error("expected valid S256 PKCE verifier to pass")
	}
	if auth.VerifyPKCES256("tampered-verifier", challenge) {
		t.Error("expected tampered verifier to fail")
	}
	if !auth.IsLoopbackRedirectURI("http://127.0.0.1:54321/callback") {
		t.Error("expected 127.0.0.1 loopback redirect URI to be allowed")
	}
	if auth.IsLoopbackRedirectURI("https://evil.example.com/callback") {
		t.Error("expected external redirect URI to be rejected")
	}
}

func TestRBACPermissions(t *testing.T) {
	if !auth.Can(auth.RoleMember, auth.PermPageDelete, true) {
		t.Error("member should be able to delete own page")
	}
	if auth.Can(auth.RoleMember, auth.PermPageDelete, false) {
		t.Error("member must not delete another user's page")
	}
	if !auth.Can(auth.RoleAdmin, auth.PermPageDelete, false) {
		t.Error("admin should be able to delete any org page")
	}
	if auth.Can(auth.RoleAdmin, auth.PermOrgTransfer, false) {
		t.Error("only owner can transfer org")
	}
	if !auth.Can(auth.RoleOwner, auth.PermOrgTransfer, false) {
		t.Error("owner should be able to transfer org")
	}
}
