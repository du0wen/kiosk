package storage_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/du0wen/kiosk/internal/server/storage"
)

func TestSealAndOpenCredentials(t *testing.T) {
	secret := "super-secret-storage-credential-key-32b"
	plain := map[string]any{
		"accessKeyId":     "AKIA123",
		"secretAccessKey": "s3cr3t",
	}

	sealed, err := storage.SealCredentials(secret, plain)
	if err != nil {
		t.Fatalf("SealCredentials failed: %v", err)
	}
	if sealed.Ciphertext == "" || sealed.IV == "" || sealed.Tag == "" {
		t.Fatalf("expected non-empty sealed fields: %+v", sealed)
	}

	opened, err := storage.OpenCredentials(secret, sealed)
	if err != nil {
		t.Fatalf("OpenCredentials failed: %v", err)
	}
	if opened["accessKeyId"] != "AKIA123" || opened["secretAccessKey"] != "s3cr3t" {
		t.Fatalf("unexpected decrypted payload: %+v", opened)
	}

	if _, err := storage.OpenCredentials("wrong-secret-key", sealed); err == nil {
		t.Error("expected wrong key to fail decryption")
	}
}

func TestComputeContentHashValidation(t *testing.T) {
	if _, _, err := storage.ComputeContentHash(nil); err == nil {
		t.Error("expected empty content to fail")
	}
	oversize := bytes.Repeat([]byte("a"), storage.MaxPageSizeBytes+1)
	if _, _, err := storage.ComputeContentHash(oversize); err != storage.ErrPageTooLarge {
		t.Errorf("expected ErrPageTooLarge, got %v", err)
	}
	hash, size, err := storage.ComputeContentHash([]byte("<h1>Hello</h1>"))
	if err != nil {
		t.Fatalf("ComputeContentHash failed: %v", err)
	}
	if len(hash) != 64 || size != 14 {
		t.Fatalf("unexpected hash=%q size=%d", hash, size)
	}
}

func TestLocalStoreLifecycleAndTraversalGuard(t *testing.T) {
	ctx := context.Background()
	store, err := storage.NewLocalStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStore failed: %v", err)
	}
	if err := store.Ping(ctx); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}

	if err := store.Put(ctx, "../escape.html", []byte("bad")); err == nil {
		t.Fatal("expected path traversal key to be rejected")
	}

	key := storage.ObjectKey("01936c00-0000-7000-8000-000000000001", strings.Repeat("a", 64))
	payload := []byte("<!doctype html><title>Hi</title>")
	if err := store.Put(ctx, key, payload); err != nil {
		t.Fatalf("Put failed: %v", err)
	}

	exists, err := store.Exists(ctx, key)
	if err != nil || !exists {
		t.Fatalf("Exists = %v, err = %v", exists, err)
	}

	got, err := store.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("Get = %q, want %q", got, payload)
	}

	if err := store.Delete(ctx, key); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	exists, _ = store.Exists(ctx, key)
	if exists {
		t.Fatal("expected key to be deleted")
	}
}

func TestS3StoreSigV4RoundTrip(t *testing.T) {
	var mu sync.Mutex
	objects := make(map[string][]byte)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 ") {
			http.Error(w, "missing sigv4 auth", http.StatusForbidden)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodHead:
			if r.URL.Path == "/my-bucket" || r.URL.Path == "/my-bucket/" {
				w.WriteHeader(http.StatusOK)
				return
			}
			if _, ok := objects[r.URL.Path]; !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodPut:
			b, _ := io.ReadAll(r.Body)
			objects[r.URL.Path] = b
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			b, ok := objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				return
			}
			_, _ = w.Write(b)
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	store, err := storage.NewS3Store(storage.S3Config{
		Endpoint:        srv.URL,
		Region:          "us-east-1",
		Bucket:          "my-bucket",
		ForcePathStyle:  true,
		AccessKeyID:     "AKIAIOSFODNN7EXAMPLE",
		SecretAccessKey: "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY",
	})
	if err != nil {
		t.Fatalf("NewS3Store failed: %v", err)
	}

	ctx := context.Background()
	if err := store.Ping(ctx); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}
	if err := store.Put(ctx, "organizations/org1/ab/hash.html", []byte("<p>s3</p>")); err != nil {
		t.Fatalf("Put failed: %v", err)
	}
	got, err := store.Get(ctx, "organizations/org1/ab/hash.html")
	if err != nil || string(got) != "<p>s3</p>" {
		t.Fatalf("Get = %q, err = %v", got, err)
	}
	if err := store.Delete(ctx, "organizations/org1/ab/hash.html"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
}
