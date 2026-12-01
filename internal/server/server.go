package server

import (
	"encoding/json"
	"io/fs"
	"net/http"
	"os"
	"path"
	"strings"

	"github.com/du0wen/kiosk/apps/web"
	"github.com/du0wen/kiosk/internal/server/api"
	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/mcp"
	"github.com/du0wen/kiosk/internal/server/service"
	"github.com/du0wen/kiosk/internal/server/serving"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Config configures the kioskd HTTP handler.
type Config struct {
	WebDir  string
	Runtime *config.RuntimeConfig
	Pool    *pgxpool.Pool
	Service *service.Service
}

// NewHandler constructs the root dual-origin HTTP handler for kioskd.
func NewHandler(cfg Config) (http.Handler, error) {
	var webFS fs.FS
	if cfg.WebDir != "" {
		webFS = os.DirFS(cfg.WebDir)
	} else {
		embedded, err := web.DistFS()
		if err != nil {
			return nil, err
		}
		webFS = embedded
	}

	rt := cfg.Runtime
	if rt == nil {
		loaded, err := config.Load(config.LoadOptions{})
		if err != nil {
			return nil, err
		}
		rt = loaded
	}

	svc := cfg.Service
	if svc == nil {
		svc = service.New(rt, cfg.Pool)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealthz)

	apiHandler := api.NewHandler(svc)
	apiHandler.RegisterRoutes(mux)

	servingHandler := serving.NewHandler(svc)
	mux.HandleFunc("GET /p/{id}", servingHandler.ServeRaw)
	mux.HandleFunc("GET /v/{id}", servingHandler.ServeShell)
	mux.HandleFunc("GET /serve-auth", servingHandler.ServeAuthGate)

	mcpHandler := mcp.NewHandler(svc, nil)
	mux.Handle("/mcp", mcpHandler)

	fileServer := http.FileServerFS(webFS)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/authorize" {
			w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
			w.Header().Set("Cache-Control", "no-store")
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"error": map[string]any{"code": "not_found", "message": "API endpoint not found"},
			})
			return
		}
		clean := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if clean != "" {
			if _, err := fs.Stat(webFS, clean); err != nil {
				// SPA history-mode fallback to index.html
				if idx, rErr := fs.ReadFile(webFS, "index.html"); rErr == nil {
					w.Header().Set("Content-Type", "text/html; charset=utf-8")
					w.WriteHeader(http.StatusOK)
					_, _ = w.Write(idx)
					return
				}
			}
		}
		fileServer.ServeHTTP(w, r)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		curCfg := svc.Config()
		decision := serving.DecideHostRoute(r.Host, r.URL.Path, curCfg.ServeOrigin)
		switch decision.Kind {
		case serving.DecisionNotFound:
			http.NotFound(w, r)
			return
		case serving.DecisionRedirect:
			target := decision.Location
			if r.URL.RawQuery != "" {
				target += "?" + r.URL.RawQuery
			}
			http.Redirect(w, r, target, http.StatusFound)
			return
		default:
			mux.ServeHTTP(w, r)
		}
	}), nil
}

func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
