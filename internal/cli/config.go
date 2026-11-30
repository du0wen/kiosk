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

type Config struct {
	Token   string `json:"token,omitempty"`
	APIBase string `json:"apiBase"`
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

func ResolveConfig(home string, env map[string]string) Config {
	var saved Config
	if raw, err := os.ReadFile(ConfigPath(home)); err == nil {
		_ = json.Unmarshal(raw, &saved)
	}
	lookup := func(key string) string {
		if env != nil {
			if v, ok := env[key]; ok {
				return strings.TrimSpace(v)
			}
			return ""
		}
		return strings.TrimSpace(os.Getenv(key))
	}

	tok := lookup("KIOSK_TOKEN")
	if tok == "" {
		tok = saved.Token
	}
	apiBase := lookup("KIOSK_API_BASE")
	if apiBase == "" {
		apiBase = saved.APIBase
	}
	if apiBase == "" {
		apiBase = DefaultAPIBase
	}
	if norm, err := NormalizeAPIBase(apiBase); err == nil {
		apiBase = norm
	}
	return Config{Token: tok, APIBase: apiBase}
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
