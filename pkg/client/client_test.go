package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthzOK(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/healthz" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	if err := c.Healthz(context.Background()); err != nil {
		t.Fatalf("Healthz() error = %v", err)
	}
}

func TestHealthzErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	c := New(srv.URL)
	if err := c.Healthz(context.Background()); err == nil {
		t.Fatal("Healthz() expected error, got nil")
	}
}

func TestListOrgs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/orgs" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer kiosk_api_tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"organizations":[{"id":"01936c00-0000-7000-8000-000000000002","name":"Acme","slug":"acme","logoUrl":null,"role":"owner","isActive":true,"createdAt":"2026-11-29T00:00:00Z"},{"id":"01936c00-0000-7000-8000-000000000003","name":"Beta","slug":"beta","logoUrl":null,"role":"member","isActive":false,"createdAt":"2026-11-30T00:00:00Z"}]}`))
	}))
	defer srv.Close()

	c := New(srv.URL).WithToken("kiosk_api_tok")
	orgs, err := c.ListOrgs(context.Background())
	if err != nil {
		t.Fatalf("ListOrgs() error = %v", err)
	}
	if len(orgs) != 2 {
		t.Fatalf("len(orgs) = %d, want 2", len(orgs))
	}
	if orgs[0].Slug != "acme" || !orgs[0].IsActive || orgs[0].Role != "owner" {
		t.Fatalf("unexpected first org: %+v", orgs[0])
	}
	if orgs[1].Slug != "beta" || orgs[1].IsActive || orgs[1].Role != "member" {
		t.Fatalf("unexpected second org: %+v", orgs[1])
	}
}
