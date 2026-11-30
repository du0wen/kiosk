package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/net/publicsuffix"
)

type AuthFileConfig struct {
	AllowPublicSignup bool `json:"allowPublicSignup"`
}

type OriginsFileConfig struct {
	AppOrigin   string `json:"appOrigin"`
	ServeOrigin string `json:"serveOrigin"`
}

type DatabaseFileConfig struct {
	URL string `json:"url"`
}

type StorageFileConfig struct {
	LocalDir string `json:"localDir"`
}

type SecretsFileConfig struct {
	AuthSecret        string `json:"authSecret"`
	StorageCredential string `json:"storageCredential"`
	RateLimitKey      string `json:"rateLimitKey"`
	OperationsHash    string `json:"operationsHash"`
	RenderShared      string `json:"renderShared"`
}

type OAuthClientConfig struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
}

type OIDCClientConfig struct {
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	IssuerURL    string `json:"issuerUrl"`
	DisplayName  string `json:"displayName,omitempty"`
}

type OAuthFileConfig struct {
	GitHub *OAuthClientConfig `json:"github,omitempty"`
	Google *OAuthClientConfig `json:"google,omitempty"`
	OIDC   *OIDCClientConfig  `json:"oidc,omitempty"`
}

type FileConfig struct {
	Version        int                `json:"version"`
	SetupCompleted bool               `json:"setupCompleted"`
	CompletedAt    string             `json:"completedAt,omitempty"`
	Auth           AuthFileConfig     `json:"auth"`
	Origins        OriginsFileConfig  `json:"origins"`
	Database       DatabaseFileConfig `json:"database"`
	Storage        StorageFileConfig  `json:"storage"`
	AdminEmails    []string           `json:"adminEmails"`
	Secrets        SecretsFileConfig  `json:"secrets"`
	OAuth          OAuthFileConfig    `json:"oauth"`
}

type RuntimeConfig struct {
	ConfigPath        string
	Production        bool
	SetupCompleted    bool
	AllowPublicSignup bool
	AppOrigin         string
	ServeOrigin       string
	DatabaseURL       string
	StorageLocalDir   string
	RedisURL          string
	RenderServiceURL  string
	RenderSecret      string
	AuthSecret        string
	StorageSecret     string
	RateLimitSecret   string
	AdminEmails       map[string]struct{}
	GitHubOAuth       *OAuthClientConfig
	GoogleOAuth       *OAuthClientConfig
	OIDCProvider      *OIDCClientConfig
}

func (c *RuntimeConfig) IsAdminEmail(email string) bool {
	if c == nil || email == "" {
		return false
	}
	_, ok := c.AdminEmails[strings.ToLower(strings.TrimSpace(email))]
	return ok
}

type LoadOptions struct {
	ConfigPath string
	Env        map[string]string
}

func GenerateSecret() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

func NormalizeOrigin(raw string) (string, *url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", nil, fmt.Errorf("invalid origin %q", raw)
	}
	return u.Scheme + "://" + u.Host, u, nil
}

func ValidateOrigins(appOrigin, serveOrigin string, production bool) error {
	normApp, appURL, err := NormalizeOrigin(appOrigin)
	if err != nil {
		return fmt.Errorf("APP_ORIGIN: %w", err)
	}
	normServe, serveURL, err := NormalizeOrigin(serveOrigin)
	if err != nil {
		return fmt.Errorf("SERVE_ORIGIN: %w", err)
	}
	if strings.EqualFold(normApp, normServe) {
		return errors.New("APP_ORIGIN and SERVE_ORIGIN must be different origins")
	}
	if production {
		if appURL.Scheme != "https" || serveURL.Scheme != "https" {
			return errors.New("APP_ORIGIN and SERVE_ORIGIN must use HTTPS in production")
		}
		appDom, errA := publicsuffix.EffectiveTLDPlusOne(appURL.Hostname())
		serveDom, errS := publicsuffix.EffectiveTLDPlusOne(serveURL.Hostname())
		if errA == nil && errS == nil && strings.EqualFold(appDom, serveDom) {
			return errors.New("APP_ORIGIN and SERVE_ORIGIN must be two separate registrable domains in production")
		}
	}
	return nil
}

func AssertStorageDirIsolated(storageDir, configPath string) error {
	absStorage, err := filepath.Abs(storageDir)
	if err != nil {
		return err
	}
	absCfgDir, err := filepath.Abs(filepath.Dir(configPath))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absCfgDir, absStorage)
	if err == nil && (rel == "." || (!strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != "..")) {
		return fmt.Errorf("storage directory %q must not overlap config directory %q", absStorage, absCfgDir)
	}
	return nil
}

func WriteFileConfig(path string, cfg FileConfig) error {
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func ReadFileConfig(path string) (*FileConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var cfg FileConfig
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func envLookup(env map[string]string, key string) string {
	if env != nil {
		if v, ok := env[key]; ok {
			return strings.TrimSpace(v)
		}
		return ""
	}
	return strings.TrimSpace(os.Getenv(key))
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func Load(opts LoadOptions) (*RuntimeConfig, error) {
	cfgPath := opts.ConfigPath
	if cfgPath == "" {
		cfgPath = firstNonEmpty(envLookup(opts.Env, "KIOSK_CONFIG_PATH"), "./data/config/kiosk.config.json")
	}

	fc, err := ReadFileConfig(cfgPath)
	if err != nil {
		return nil, err
	}
	if fc == nil {
		fc = &FileConfig{Auth: AuthFileConfig{AllowPublicSignup: true}}
	}

	prod := strings.EqualFold(envLookup(opts.Env, "KIOSK_ENV"), "production") ||
		strings.EqualFold(envLookup(opts.Env, "GO_ENV"), "production")

	appOrigin := firstNonEmpty(envLookup(opts.Env, "APP_ORIGIN"), fc.Origins.AppOrigin, "http://localhost:58671")
	serveOrigin := firstNonEmpty(envLookup(opts.Env, "SERVE_ORIGIN"), fc.Origins.ServeOrigin, "http://serve.kiosk.test:58671")
	dbURL := firstNonEmpty(envLookup(opts.Env, "DATABASE_URL"), fc.Database.URL)
	storageDir := firstNonEmpty(envLookup(opts.Env, "STORAGE_LOCAL_DIR"), fc.Storage.LocalDir, "./data/storage")

	allowSignup := fc.Auth.AllowPublicSignup
	if v := envLookup(opts.Env, "ALLOW_PUBLIC_SIGNUP"); v != "" {
		allowSignup = strings.EqualFold(v, "true") || v == "1"
	}

	setupDone := fc.SetupCompleted || dbURL != ""
	if v := envLookup(opts.Env, "KIOSK_SETUP_COMPLETED"); v != "" {
		setupDone = strings.EqualFold(v, "true") || v == "1"
	}

	admins := make(map[string]struct{})
	for _, e := range fc.AdminEmails {
		if clean := strings.ToLower(strings.TrimSpace(e)); clean != "" {
			admins[clean] = struct{}{}
		}
	}
	for _, e := range strings.Split(envLookup(opts.Env, "ADMIN_EMAILS"), ",") {
		if clean := strings.ToLower(strings.TrimSpace(e)); clean != "" {
			admins[clean] = struct{}{}
		}
	}

	rt := &RuntimeConfig{
		ConfigPath:        cfgPath,
		Production:        prod,
		SetupCompleted:    setupDone,
		AllowPublicSignup: allowSignup,
		AppOrigin:         strings.TrimRight(appOrigin, "/"),
		ServeOrigin:       strings.TrimRight(serveOrigin, "/"),
		DatabaseURL:       dbURL,
		StorageLocalDir:   storageDir,
		RedisURL:          envLookup(opts.Env, "REDIS_URL"),
		RenderServiceURL:  strings.TrimRight(envLookup(opts.Env, "RENDER_SERVICE_URL"), "/"),
		RenderSecret:      firstNonEmpty(envLookup(opts.Env, "RENDER_SHARED_SECRET"), fc.Secrets.RenderShared),
		AuthSecret:        firstNonEmpty(envLookup(opts.Env, "AUTH_SECRET"), envLookup(opts.Env, "BETTER_AUTH_SECRET"), fc.Secrets.AuthSecret, "dev-insecure-auth-secret-change-me-32b"),
		StorageSecret:     firstNonEmpty(envLookup(opts.Env, "STORAGE_CREDENTIAL_KEY"), fc.Secrets.StorageCredential, "dev-insecure-storage-key-change-me-32"),
		RateLimitSecret:   firstNonEmpty(envLookup(opts.Env, "RATE_LIMIT_KEY_SECRET"), fc.Secrets.RateLimitKey, "dev-insecure-ratelimit-key-change-32"),
		AdminEmails:       admins,
		GitHubOAuth:       fc.OAuth.GitHub,
		GoogleOAuth:       fc.OAuth.Google,
		OIDCProvider:      fc.OAuth.OIDC,
	}

	if ghID, ghSec := envLookup(opts.Env, "GITHUB_CLIENT_ID"), envLookup(opts.Env, "GITHUB_CLIENT_SECRET"); ghID != "" && ghSec != "" {
		rt.GitHubOAuth = &OAuthClientConfig{ClientID: ghID, ClientSecret: ghSec}
	}
	if gID, gSec := envLookup(opts.Env, "GOOGLE_CLIENT_ID"), envLookup(opts.Env, "GOOGLE_CLIENT_SECRET"); gID != "" && gSec != "" {
		rt.GoogleOAuth = &OAuthClientConfig{ClientID: gID, ClientSecret: gSec}
	}
	if oidcID, oidcSec, oidcIss := envLookup(opts.Env, "OIDC_CLIENT_ID"), envLookup(opts.Env, "OIDC_CLIENT_SECRET"), envLookup(opts.Env, "OIDC_ISSUER_URL"); oidcID != "" && oidcSec != "" && oidcIss != "" {
		rt.OIDCProvider = &OIDCClientConfig{
			ClientID:     oidcID,
			ClientSecret: oidcSec,
			IssuerURL:    oidcIss,
			DisplayName:  firstNonEmpty(envLookup(opts.Env, "OIDC_DISPLAY_NAME"), "SSO"),
		}
	}

	return rt, nil
}
