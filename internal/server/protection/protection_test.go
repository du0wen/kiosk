package protection_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/du0wen/kiosk/internal/server/protection"
)

func TestMemoryLimiter(t *testing.T) {
	ctx := context.Background()
	lim := protection.NewMemoryLimiter()

	rule := protection.Rule{Limit: 2, Window: 80 * time.Millisecond}
	if err := lim.Allow(ctx, "ip:1.2.3.4", rule); err != nil {
		t.Fatalf("1st request failed: %v", err)
	}
	if err := lim.Allow(ctx, "ip:1.2.3.4", rule); err != nil {
		t.Fatalf("2nd request failed: %v", err)
	}
	if err := lim.Allow(ctx, "ip:1.2.3.4", rule); !errors.Is(err, protection.ErrRateLimited) {
		t.Fatalf("expected ErrRateLimited on 3rd request, got %v", err)
	}

	time.Sleep(90 * time.Millisecond)
	if err := lim.Allow(ctx, "ip:1.2.3.4", rule); err != nil {
		t.Fatalf("expected request after window reset to pass, got %v", err)
	}
}

func TestHashReporterIP(t *testing.T) {
	if got := protection.HashReporterIP(""); got != "" {
		t.Errorf("expected empty IP to return empty hash, got %q", got)
	}
	got := protection.HashReporterIP("203.0.113.10")
	if len(got) != 64 {
		t.Errorf("expected 64-char sha256 hex, got %q", got)
	}
}
