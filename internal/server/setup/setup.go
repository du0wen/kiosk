package setup

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/du0wen/kiosk/internal/server/auth"
	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/du0wen/kiosk/internal/server/service"
	"github.com/du0wen/kiosk/internal/server/storage"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]any{"code": code, "message": msg},
	})
}

func (h *Handler) ensureUnlocked(w http.ResponseWriter) (*config.RuntimeConfig, bool) {
	cfg := h.svc.Config()
	if cfg.SetupCompleted {
		writeErr(w, http.StatusForbidden, "setup_locked", "Instance setup has already been completed")
		return nil, false
	}
	return cfg, true
}

func (h *Handler) Status(w http.ResponseWriter, _ *http.Request) {
	cfg, ok := h.ensureUnlocked(w)
	if !ok {
		return
	}
	writable := false
	dir := filepath.Dir(cfg.ConfigPath)
	if os.MkdirAll(dir, 0o700) == nil {
		probe := filepath.Join(dir, ".kiosk-write-probe")
		if os.WriteFile(probe, []byte("ok"), 0o600) == nil {
			_ = os.Remove(probe)
			writable = true
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"writable": writable,
		"defaults": map[string]any{
			"appOrigin":          cfg.AppOrigin,
			"serveOrigin":        cfg.ServeOrigin,
			"databaseUrl":        cfg.DatabaseURL,
			"databaseUrlPresent": cfg.DatabaseURL != "",
			"localStorageDir":    cfg.StorageLocalDir,
			"configPath":         cfg.ConfigPath,
		},
	})
}

func (h *Handler) TestDB(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.ensureUnlocked(w); !ok {
		return
	}
	var body struct {
		DatabaseURL string `json:"databaseUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.DatabaseURL) == "" {
		writeErr(w, http.StatusBadRequest, "bad_request", "databaseUrl is required")
		return
	}
	if err := db.TestConnection(r.Context(), body.DatabaseURL); err != nil {
		writeErr(w, http.StatusBadRequest, "db_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) InitDB(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.ensureUnlocked(w); !ok {
		return
	}
	var body struct {
		DatabaseURL string `json:"databaseUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || strings.TrimSpace(body.DatabaseURL) == "" {
		writeErr(w, http.StatusBadRequest, "bad_request", "databaseUrl is required")
		return
	}
	pool, err := db.OpenPool(r.Context(), body.DatabaseURL, true)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "migration_failed", err.Error())
		return
	}
	pool.Close()
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) TestStorage(w http.ResponseWriter, r *http.Request) {
	cfg, ok := h.ensureUnlocked(w)
	if !ok {
		return
	}
	var body struct {
		Provider    string         `json:"provider"`
		Config      map[string]any `json:"config"`
		Credentials map[string]any `json:"credentials"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid JSON payload")
		return
	}
	if body.Provider == "filesystem" {
		if body.Config == nil {
			body.Config = map[string]any{}
		}
		rp, _ := body.Config["rootPath"].(string)
		if strings.TrimSpace(rp) == "" {
			rp = cfg.StorageLocalDir
		}
		if err := config.AssertStorageDirIsolated(rp, cfg.ConfigPath); err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
		body.Config["rootPath"] = rp
	}
	store, err := storage.NewStoreFromProfile(body.Provider, body.Config, body.Credentials)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	if err := store.Ping(r.Context()); err != nil {
		writeErr(w, http.StatusBadRequest, "storage_error", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (h *Handler) Complete(w http.ResponseWriter, r *http.Request) {
	curCfg, ok := h.ensureUnlocked(w)
	if !ok {
		return
	}
	var body struct {
		AppOrigin         string `json:"appOrigin"`
		ServeOrigin       string `json:"serveOrigin"`
		DatabaseURL       string `json:"databaseUrl"`
		AllowPublicSignup bool   `json:"allowPublicSignup"`
		Storage           struct {
			Provider    string         `json:"provider"`
			Name        string         `json:"name"`
			LocalDir    string         `json:"localDir"`
			Config      map[string]any `json:"config"`
			Credentials map[string]any `json:"credentials"`
		} `json:"storage"`
		Admin struct {
			Name          string `json:"name"`
			Email         string `json:"email"`
			Password      string `json:"password"`
			WorkspaceName string `json:"workspaceName"`
		} `json:"admin"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", "Invalid JSON payload")
		return
	}
	if err := config.ValidateOrigins(body.AppOrigin, body.ServeOrigin, curCfg.Production); err != nil {
		writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
		return
	}
	localDir := curCfg.StorageLocalDir
	if body.Storage.Provider == "filesystem" && strings.TrimSpace(body.Storage.LocalDir) != "" {
		localDir = strings.TrimSpace(body.Storage.LocalDir)
	}
	if body.Storage.Provider == "filesystem" {
		if err := config.AssertStorageDirIsolated(localDir, curCfg.ConfigPath); err != nil {
			writeErr(w, http.StatusBadRequest, "bad_request", err.Error())
			return
		}
	}

	pool, err := db.OpenPool(r.Context(), body.DatabaseURL, true)
	if err != nil {
		writeErr(w, http.StatusBadRequest, "db_error", err.Error())
		return
	}

	adminEmail := strings.ToLower(strings.TrimSpace(body.Admin.Email))
	fc := config.FileConfig{
		Version:        1,
		SetupCompleted: true,
		CompletedAt:    time.Now().UTC().Format(time.RFC3339),
		Auth:           config.AuthFileConfig{AllowPublicSignup: body.AllowPublicSignup},
		Origins:        config.OriginsFileConfig{AppOrigin: body.AppOrigin, ServeOrigin: body.ServeOrigin},
		Database:       config.DatabaseFileConfig{URL: body.DatabaseURL},
		Storage:        config.StorageFileConfig{LocalDir: localDir},
		AdminEmails:    []string{adminEmail},
		Secrets: config.SecretsFileConfig{
			AuthSecret:        config.GenerateSecret(),
			StorageCredential: config.GenerateSecret(),
			RateLimitKey:      config.GenerateSecret(),
			OperationsHash:    config.GenerateSecret(),
			RenderShared:      config.GenerateSecret(),
		},
	}

	newRT := *curCfg
	newRT.SetupCompleted = true
	newRT.AllowPublicSignup = body.AllowPublicSignup
	newRT.AppOrigin = strings.TrimRight(body.AppOrigin, "/")
	newRT.ServeOrigin = strings.TrimRight(body.ServeOrigin, "/")
	newRT.DatabaseURL = body.DatabaseURL
	newRT.StorageLocalDir = localDir
	newRT.AuthSecret = fc.Secrets.AuthSecret
	newRT.StorageSecret = fc.Secrets.StorageCredential
	newRT.AdminEmails = map[string]struct{}{adminEmail: {}}

	h.svc.Reconfigure(&newRT, pool)

	u, _, sessToken, regErr := h.svc.RegisterEmail(
		context.Background(),
		body.Admin.Name,
		adminEmail,
		body.Admin.Password,
		body.Admin.WorkspaceName,
		r.RemoteAddr,
		r.UserAgent(),
		true,
	)
	if regErr != nil {
		writeErr(w, regErr.Status, regErr.Code, regErr.Message)
		return
	}

	if body.Storage.Provider == "filesystem" || body.Storage.Provider == "" {
		_, _ = h.svc.EnsureDefaultLocalStorageProfile(r.Context())
	} else {
		profName := body.Storage.Name
		if profName == "" {
			profName = "Primary Storage"
		}
		if created, pErr := h.svc.AdminCreateStorageProfile(r.Context(), u.ID, profName, body.Storage.Provider, body.Storage.Config, body.Storage.Credentials); pErr == nil {
			if pid, ok := created["id"].(string); ok {
				_, _ = h.svc.AdminTestStorageProfile(r.Context(), pid)
				_, _ = h.svc.AdminSetDefaultStorageProfile(r.Context(), u.ID, pid)
			}
		}
	}

	auth.WriteSessionCookie(w, sessToken, strings.HasPrefix(newRT.AppOrigin, "https://"), 30*24*3600)

	persisted := true
	var cfgPathOut any = curCfg.ConfigPath
	var envSnippet any
	if err := config.WriteFileConfig(curCfg.ConfigPath, fc); err != nil {
		persisted = false
		cfgPathOut = nil
		envSnippet = fmt.Sprintf("APP_ORIGIN=%s\nSERVE_ORIGIN=%s\nDATABASE_URL=%s\nADMIN_EMAILS=%s\nAUTH_SECRET=%s\nSTORAGE_CREDENTIAL_KEY=%s\n",
			newRT.AppOrigin, newRT.ServeOrigin, newRT.DatabaseURL, adminEmail, newRT.AuthSecret, newRT.StorageSecret)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"persistedToDisk": persisted,
		"configPath":      cfgPathOut,
		"envSnippet":      envSnippet,
	})
}
