package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/du0wen/kiosk/internal/server/config"
)

func TestValidateOrigins(t *testing.T) {
	tests := []struct {
		name        string
		appOrigin   string
		serveOrigin string
		production  bool
		wantErr     bool
	}{
		{
			name:        "dev distinct hosts ok",
			appOrigin:   "http://localhost:58671",
			serveOrigin: "http://serve.kiosk.test:58671",
			production:  false,
			wantErr:     false,
		},
		{
			name:        "identical origin rejected",
			appOrigin:   "http://localhost:58671",
			serveOrigin: "http://localhost:58671",
			production:  false,
			wantErr:     true,
		},
		{
			name:        "production requires https",
			appOrigin:   "http://app.kioskai.dev",
			serveOrigin: "https://kioskusercontent.com",
			production:  true,
			wantErr:     true,
		},
		{
			name:        "production rejects shared registrable domain",
			appOrigin:   "https://app.example.com",
			serveOrigin: "https://serve.example.com",
			production:  true,
			wantErr:     true,
		},
		{
			name:        "production distinct registrable domains ok",
			appOrigin:   "https://app.kioskai.dev",
			serveOrigin: "https://kioskusercontent.com",
			production:  true,
			wantErr:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := config.ValidateOrigins(tc.appOrigin, tc.serveOrigin, tc.production)
			if (err != nil) != tc.wantErr {
				t.Fatalf("ValidateOrigins(%q, %q, prod=%v) err = %v, wantErr %v",
					tc.appOrigin, tc.serveOrigin, tc.production, err, tc.wantErr)
			}
		})
	}
}

func TestSaveLoadMergeAndStorageIsolation(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "cfg", "kiosk.config.json")
	storageDir := filepath.Join(tmp, "storage")

	if err := config.AssertStorageDirIsolated(storageDir, cfgPath); err != nil {
		t.Fatalf("expected isolated storage dir to pass, got: %v", err)
	}
	if err := config.AssertStorageDirIsolated(filepath.Join(tmp, "cfg", "nested"), cfgPath); err == nil {
		t.Fatal("expected storage dir nested inside config dir to fail")
	}

	fileCfg := config.FileConfig{
		Version:        1,
		SetupCompleted: true,
		Auth:           config.AuthFileConfig{AllowPublicSignup: false},
		Origins: config.OriginsFileConfig{
			AppOrigin:   "http://localhost:58671",
			ServeOrigin: "http://serve.kiosk.test:58671",
		},
		Database:    config.DatabaseFileConfig{URL: "postgresql://localhost:5432/kiosk"},
		Storage:     config.StorageFileConfig{LocalDir: storageDir},
		AdminEmails: []string{"admin@example.com"},
		Secrets: config.SecretsFileConfig{
			AuthSecret:        "secret-from-file-0123456789abcdef",
			StorageCredential: "storage-key-0123456789abcdef0123",
		},
	}

	if err := config.WriteFileConfig(cfgPath, fileCfg); err != nil {
		t.Fatalf("WriteFileConfig failed: %v", err)
	}

	if _, err := os.Stat(cfgPath); err != nil {
		t.Fatalf("expected %s on disk: %v", cfgPath, err)
	}

	// Env overrides file values
	rt, err := config.Load(config.LoadOptions{
		ConfigPath: cfgPath,
		Env: map[string]string{
			"APP_ORIGIN": "http://127.0.0.1:58671",
		},
	})
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if rt.AppOrigin != "http://127.0.0.1:58671" {
		t.Errorf("expected env APP_ORIGIN override, got %q", rt.AppOrigin)
	}
	if rt.ServeOrigin != "http://serve.kiosk.test:58671" {
		t.Errorf("expected ServeOrigin from file, got %q", rt.ServeOrigin)
	}
	if !rt.IsAdminEmail("ADMIN@example.com") {
		t.Error("expected case-insensitive admin email match")
	}
}
