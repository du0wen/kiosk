package renderclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/du0wen/kiosk/internal/server/renderclient"
)

func TestRenderClientUnconfiguredDegrades503(t *testing.T) {
	c := renderclient.New("", "")
	_, err := c.Render(context.Background(), renderclient.Request{
		HTML:   "<h1>Hello</h1>",
		Format: "pdf",
	})
	if !errors.Is(err, renderclient.ErrUnavailable) {
		t.Fatalf("expected ErrUnavailable when unconfigured, got %v", err)
	}
}

func TestRenderClientSuccessAndProbe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-render-secret") != "shared-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/healthz" {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"ok"}`))
			return
		}
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["format"] != "pdf" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-1.7-mock"))
	}))
	defer srv.Close()

	c := renderclient.New(srv.URL, "shared-secret")
	if err := c.Ping(context.Background()); err != nil {
		t.Fatalf("Ping failed: %v", err)
	}
	out, err := c.Render(context.Background(), renderclient.Request{
		HTML:             "<h1>Report</h1>",
		Format:           "pdf",
		Watermark:        "Confidential",
		WatermarkMode:    "fullpage",
		WatermarkOpacity: 0.08,
	})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if string(out) != "%PDF-1.7-mock" {
		t.Fatalf("unexpected render output %q", out)
	}
}
