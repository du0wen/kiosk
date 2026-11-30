package db_test

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/du0wen/kiosk/internal/server/db"
)

var (
	uuidV7Re   = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	publicIDRe = regexp.MustCompile(`^[0-9A-Za-z]{12}$`)
)

func TestNewUUIDv7(t *testing.T) {
	first := db.NewUUIDv7()
	if !uuidV7Re.MatchString(first) {
		t.Fatalf("NewUUIDv7() = %q does not match RFC 9562 v7 format", first)
	}

	time.Sleep(2 * time.Millisecond)
	second := db.NewUUIDv7()
	if strings.Compare(first, second) >= 0 {
		t.Fatalf("expected chronological ordering: %q < %q", first, second)
	}

	seen := make(map[string]struct{}, 1000)
	for range 1000 {
		id := db.NewUUIDv7()
		if !uuidV7Re.MatchString(id) {
			t.Fatalf("invalid UUIDv7 %q", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate UUIDv7 %q", id)
		}
		seen[id] = struct{}{}
	}
}

func TestNewPublicID(t *testing.T) {
	seen := make(map[string]struct{}, 1000)
	for range 1000 {
		id := db.NewPublicID()
		if !publicIDRe.MatchString(id) {
			t.Fatalf("NewPublicID() = %q does not match 12-char base62", id)
		}
		if _, dup := seen[id]; dup {
			t.Fatalf("duplicate public ID %q", id)
		}
		seen[id] = struct{}{}
	}
}
