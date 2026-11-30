package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/du0wen/kiosk/internal/server"
	"github.com/du0wen/kiosk/internal/server/config"
	"github.com/du0wen/kiosk/internal/server/db"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Version is overridden at build time via -ldflags "-X main.Version=...".
var Version = "2.0.0-dev"

func main() {
	addr := flag.String("addr", ":58671", "HTTP listen address")
	webDir := flag.String("web-dir", "", "Optional directory to override embedded web UI")
	cfgPath := flag.String("config", "", "Optional path to kiosk.config.json")
	showVersion := flag.Bool("version", false, "Print kioskd version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("kioskd %s\n", Version)
		os.Exit(0)
	}

	rt, err := config.Load(config.LoadOptions{ConfigPath: *cfgPath})
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if err := config.ValidateOrigins(rt.AppOrigin, rt.ServeOrigin, rt.Production); err != nil {
		log.Fatalf("invalid origin configuration: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var pool *pgxpool.Pool
	if rt.DatabaseURL != "" {
		pool, err = db.OpenPool(ctx, rt.DatabaseURL, true)
		if err != nil {
			log.Fatalf("connect and migrate postgres: %v", err)
		}
		defer pool.Close()
	}

	handler, err := server.NewHandler(server.Config{
		WebDir:  *webDir,
		Runtime: rt,
		Pool:    pool,
	})
	if err != nil {
		log.Fatalf("init server handler: %v", err)
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("server shutdown: %v", err)
		}
	}()

	log.Printf("kioskd listening on %s (app=%s serve=%s)", *addr, rt.AppOrigin, rt.ServeOrigin)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("listen and serve: %v", err)
	}
}
