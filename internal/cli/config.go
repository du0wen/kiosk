package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const DefaultAPIBase = "https://app.kioskai.dev/api/v1"

// Profile holds the API token for one organization. Tokens are bound to a
// single organization server-side, so the CLI keeps one profile per org.
type Profile struct {
	Token   string `json:"token"`
	APIBase string `json:"apiBase"`
	OrgID   string `json:"orgId"`
	OrgSlug string `json:"orgSlug"`
	OrgName string `json:"orgName"`
	Email   string `json:"email,omitempty"`
}

// Config is the persisted CLI configuration; profiles are keyed by org slug.
type Config struct {
	ActiveOrg string             `json:"activeOrg,omitempty"`
	Profiles  map[string]Profile `json:"profiles,omitempty"`
}

// Credentials are the effective token and target for a single command.
type Credentials struct {
	Token   string
	APIBase string
	OrgID   string // empty when the token comes from KIOSK_TOKEN
	OrgSlug string
	// FromEnv reports that the token came from KIOSK_TOKEN.
	FromEnv bool
	// Explicit reports that the org was chosen with --org or KIOSK_ORG.
	Explicit bool
}

// FindProfile matches an org by slug, ID, or name (case-insensitive).
func (c Config) FindProfile(ref string) (string, Profile, bool) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "", Profile{}, false
	}
	if p, ok := c.Profiles[ref]; ok {
		return ref, p, true
	}
	for key, p := range c.Profiles {
		if p.OrgID == ref || strings.EqualFold(p.OrgSlug, ref) || strings.EqualFold(p.OrgName, ref) {
			return key, p, true
		}
	}
	return "", Profile{}, false
}

// FindProfileByOrgID returns the profile bound to the given organization ID.
func (c Config) FindProfileByOrgID(orgID string) (string, Profile, bool) {
	for key, p := range c.Profiles {
		if orgID != "" && p.OrgID == orgID {
			return key, p, true
		}
	}
	return "", Profile{}, false
}

func (p Profile) Credentials(explicit bool) Credentials {
	return Credentials{Token: p.Token, APIBase: p.APIBase, OrgID: p.OrgID, OrgSlug: p.OrgSlug, Explicit: explicit}
}

func NormalizeAPIBase(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("server URL cannot be empty")
	}
	if !strings.HasPrefix(trimmed, "http://") && !strings.HasPrefix(trimmed, "https://") {
		trimmed = "https://" + trimmed
	}
	clean := strings.TrimRight(trimmed, "/")
	if clean == "http:" || clean == "https:" || strings.HasSuffix(clean, "://") {
		return "", fmt.Errorf("invalid server URL: %s", input)
	}
	if strings.HasSuffix(clean, "/api/v1") {
		return clean, nil
	}
	return clean + "/api/v1", nil
}

func AppOriginFromAPIBase(apiBase string) string {
	clean := strings.TrimRight(apiBase, "/")
	return strings.TrimSuffix(clean, "/api/v1")
}

func ConfigPath(home string) string {
	return filepath.Join(home, ".config", "kiosk", "config.json")
}

func LoadConfig(home string) Config {
	var cfg Config
	if raw, err := os.ReadFile(ConfigPath(home)); err == nil {
		_ = json.Unmarshal(raw, &cfg)
	}
	if cfg.Profiles == nil {
		cfg.Profiles = map[string]Profile{}
	}
	if _, ok := cfg.Profiles[cfg.ActiveOrg]; !ok {
		cfg.ActiveOrg = ""
	}
	return cfg
}

func envLookup(env map[string]string, key string) string {
	if env != nil {
		return strings.TrimSpace(env[key])
	}
	return strings.TrimSpace(os.Getenv(key))
}

// DefaultLoginAPIBase picks the server for a new login when --host is absent:
// KIOSK_API_BASE, then the active profile's server, then the public default.
func DefaultLoginAPIBase(cfg Config, env map[string]string) string {
	apiBase := envLookup(env, "KIOSK_API_BASE")
	if apiBase == "" {
		apiBase = cfg.Profiles[cfg.ActiveOrg].APIBase
	}
	if apiBase == "" {
		apiBase = DefaultAPIBase
	}
	if norm, err := NormalizeAPIBase(apiBase); err == nil {
		return norm
	}
	return DefaultAPIBase
}

// ResolveCredentials selects the token for one command. Precedence:
// KIOSK_TOKEN > --org > KIOSK_ORG > active org.
func ResolveCredentials(home string, env map[string]string, orgFlag string) (Credentials, error) {
	cfg := LoadConfig(home)
	orgFlag = strings.TrimSpace(orgFlag)
	if tok := envLookup(env, "KIOSK_TOKEN"); tok != "" {
		if orgFlag != "" {
			return Credentials{}, errors.New("--org cannot be combined with KIOSK_TOKEN; a token is bound to a single organization")
		}
		return Credentials{Token: tok, APIBase: DefaultLoginAPIBase(cfg, env), FromEnv: true}, nil
	}
	ref := orgFlag
	if ref == "" {
		ref = envLookup(env, "KIOSK_ORG")
	}
	if ref != "" {
		_, p, ok := cfg.FindProfile(ref)
		if !ok {
			return Credentials{}, fmt.Errorf("not logged in to organization %q. Run `kiosk login` and select it", ref)
		}
		return p.Credentials(true), nil
	}
	if p, ok := cfg.Profiles[cfg.ActiveOrg]; ok {
		return p.Credentials(false), nil
	}
	return Credentials{}, errors.New("not logged in. Run `kiosk login` or set KIOSK_TOKEN")
}

func SaveConfig(home string, cfg Config) error {
	p := ConfigPath(home)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(p, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Chmod(p, 0o600)
}
