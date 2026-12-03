package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	APITokenPrefix       = "kiosk_api_"
	LegacyAPITokenPrefix = "kiosk_live_"
)

var AllScopes = []string{
	"identity:read",
	"pages:read",
	"pages:write",
	"pages:export",
}

type GeneratedToken struct {
	Plaintext   string
	Hash        string
	Fingerprint string
}

func HashToken(plaintext string) string {
	sum := sha256.Sum256([]byte(plaintext))
	return hex.EncodeToString(sum[:])
}

func GenerateRandomOpaqueToken(prefix string) GeneratedToken {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	plain := prefix + base64.RawURLEncoding.EncodeToString(buf)
	hash := HashToken(plain)
	return GeneratedToken{
		Plaintext:   plain,
		Hash:        hash,
		Fingerprint: hash[:12],
	}
}

func GenerateAPIToken() GeneratedToken {
	return GenerateRandomOpaqueToken(APITokenPrefix)
}

func IsSupportedAPIToken(raw string) bool {
	return strings.HasPrefix(raw, APITokenPrefix) || strings.HasPrefix(raw, LegacyAPITokenPrefix)
}

func NormalizeScopes(input []string) ([]string, error) {
	if len(input) == 0 {
		return append([]string{}, AllScopes...), nil
	}
	allowed := make(map[string]bool, len(AllScopes))
	for _, s := range AllScopes {
		allowed[s] = true
	}
	seen := make(map[string]bool, len(input))
	for _, s := range input {
		if !allowed[s] {
			return nil, errors.New("unsupported token scope: " + s)
		}
		if seen[s] {
			return nil, errors.New("duplicate token scope: " + s)
		}
		seen[s] = true
	}
	ordered := make([]string, 0, len(seen))
	for _, s := range AllScopes {
		if seen[s] {
			ordered = append(ordered, s)
		}
	}
	return ordered, nil
}

func HasScope(scopes []string, required string) bool {
	if required == "" {
		return true
	}
	for _, s := range scopes {
		if s == required {
			return true
		}
	}
	return false
}

type ServeTokenClaims struct {
	OrgID       string `json:"o"`
	PageID      string `json:"p"`
	UserID      string `json:"u,omitempty"`
	ViewerEmail string `json:"m,omitempty"`
	ExpMs       int64  `json:"e"`
}

func SignServeToken(secret, orgID, pageID, userID, viewerEmail string, ttl time.Duration) string {
	if ttl == 0 {
		ttl = 60 * time.Second
	}
	raw, _ := json.Marshal(ServeTokenClaims{
		OrgID:       orgID,
		PageID:      pageID,
		UserID:      userID,
		ViewerEmail: viewerEmail,
		ExpMs:       time.Now().Add(ttl).UnixMilli(),
	})
	b64 := base64.RawURLEncoding.EncodeToString(raw)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(b64))
	sig := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	return b64 + "." + sig
}

func VerifyServeToken(secret, token string) (ServeTokenClaims, bool) {
	dot := strings.IndexByte(token, '.')
	if dot <= 0 || secret == "" {
		return ServeTokenClaims{}, false
	}
	b64 := token[:dot]
	sig := token[dot+1:]
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(b64))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if subtle.ConstantTimeCompare([]byte(sig), []byte(expected)) != 1 {
		return ServeTokenClaims{}, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(b64)
	if err != nil {
		return ServeTokenClaims{}, false
	}
	var claims ServeTokenClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return ServeTokenClaims{}, false
	}
	if claims.OrgID == "" || claims.PageID == "" || time.Now().UnixMilli() > claims.ExpMs {
		return ServeTokenClaims{}, false
	}
	return claims, true
}

func VerifyPKCES256(verifier, challenge string) bool {
	if len(verifier) < 43 || len(verifier) > 128 || challenge == "" {
		return false
	}
	sum := sha256.Sum256([]byte(verifier))
	computed := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(challenge)) == 1
}

func IsLoopbackRedirectURI(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "http" {
		return false
	}
	host := u.Hostname()
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func SessionCookieName(secure bool) string {
	if secure {
		return "__Host-kiosk_session"
	}
	return "kiosk_session"
}

func ReadSessionToken(r *http.Request) string {
	for _, name := range []string{"__Host-kiosk_session", "kiosk_session"} {
		if c, err := r.Cookie(name); err == nil && c.Value != "" {
			return c.Value
		}
	}
	return ""
}

func WriteSessionCookie(w http.ResponseWriter, token string, secure bool, maxAgeSec int) {
	http.SetCookie(w, &http.Cookie{
		Name:     SessionCookieName(secure),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   maxAgeSec,
	})
}
