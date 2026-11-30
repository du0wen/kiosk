package db

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

const base62Alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

var (
	uuidMu     sync.Mutex
	lastUnixMs int64
	lastSeq    uint16
)

// NewUUIDv7 generates a monotonic RFC 9562 version-7 UUID formatted as a lowercase 36-char string.
func NewUUIDv7() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}

	uuidMu.Lock()
	nowMs := time.Now().UnixMilli()
	if nowMs > lastUnixMs {
		lastUnixMs = nowMs
		lastSeq = binary.BigEndian.Uint16(b[6:8]) & 0x0fff
	} else {
		nowMs = lastUnixMs
		lastSeq = (lastSeq + 1) & 0x0fff
		if lastSeq == 0 {
			lastUnixMs++
			nowMs = lastUnixMs
		}
	}
	seq := lastSeq
	uuidMu.Unlock()

	b[0] = byte(nowMs >> 40)
	b[1] = byte(nowMs >> 32)
	b[2] = byte(nowMs >> 24)
	b[3] = byte(nowMs >> 16)
	b[4] = byte(nowMs >> 8)
	b[5] = byte(nowMs)

	// version 7 (0111) + 12-bit monotonic sequence
	b[6] = 0x70 | byte((seq>>8)&0x0f)
	b[7] = byte(seq)

	// variant RFC 9562 (10xx)
	b[8] = (b[8] & 0x3f) | 0x80

	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// NewPublicID generates an unbiased 12-character base62 public identifier.
func NewPublicID() string {
	const length = 12
	// 248 is the largest multiple of 62 <= 255, avoiding modulo bias.
	const maxUnbiased = 247
	out := make([]byte, 0, length)
	var buf [32]byte
	for len(out) < length {
		if _, err := rand.Read(buf[:]); err != nil {
			panic(err)
		}
		for _, v := range buf {
			if v <= maxUnbiased {
				out = append(out, base62Alphabet[int(v)%len(base62Alphabet)])
				if len(out) == length {
					break
				}
			}
		}
	}
	return string(out)
}

// ParseUUID parses a canonical UUID string into pgtype.UUID.
func ParseUUID(s string) (pgtype.UUID, error) {
	var u pgtype.UUID
	if s == "" {
		return u, nil
	}
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}, err
	}
	return u, nil
}

// MustUUID parses a UUID string or panics (intended for freshly generated NewUUIDv7 values).
func MustUUID(s string) pgtype.UUID {
	u, err := ParseUUID(s)
	if err != nil {
		panic(err)
	}
	return u
}

// NewPGUUIDv7 generates a new monotonic UUIDv7 directly as pgtype.UUID.
func NewPGUUIDv7() pgtype.UUID {
	return MustUUID(NewUUIDv7())
}

// UUIDString formats a pgtype.UUID as canonical lowercase string, or empty if null.
func UUIDString(u pgtype.UUID) string {
	if !u.Valid {
		return ""
	}
	b := u.Bytes
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
