package protection

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrRateLimited = errors.New("rate limit exceeded")

type Rule struct {
	Limit  int
	Window time.Duration
}

var (
	RuleAuth   = Rule{Limit: 20, Window: time.Minute}
	RuleWrite  = Rule{Limit: 120, Window: time.Minute}
	RuleExport = Rule{Limit: 30, Window: time.Minute}
	RuleReport = Rule{Limit: 10, Window: time.Minute}
	RuleCLI    = Rule{Limit: 20, Window: time.Minute}
)

type Limiter interface {
	Allow(ctx context.Context, key string, rule Rule) error
}

type bucket struct {
	count   int
	resetAt time.Time
}

type MemoryLimiter struct {
	mu      sync.Mutex
	buckets map[string]bucket
}

func NewMemoryLimiter() *MemoryLimiter {
	return &MemoryLimiter{buckets: make(map[string]bucket)}
}

func (m *MemoryLimiter) Allow(_ context.Context, key string, rule Rule) error {
	if rule.Limit <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	b, ok := m.buckets[key]
	if !ok || !now.Before(b.resetAt) {
		m.buckets[key] = bucket{count: 1, resetAt: now.Add(rule.Window)}
		return nil
	}
	if b.count >= rule.Limit {
		return ErrRateLimited
	}
	b.count++
	m.buckets[key] = b
	return nil
}

// RedisLimiter speaks minimal RESP to Redis with automatic fallback to MemoryLimiter.
type RedisLimiter struct {
	addr     string
	password string
	fallback *MemoryLimiter
}

func NewLimiter(redisURL string) Limiter {
	mem := NewMemoryLimiter()
	if strings.TrimSpace(redisURL) == "" {
		return mem
	}
	u, err := url.Parse(redisURL)
	if err != nil || u.Host == "" {
		return mem
	}
	pass, _ := u.User.Password()
	return &RedisLimiter{addr: u.Host, password: pass, fallback: mem}
}

func (r *RedisLimiter) Allow(ctx context.Context, key string, rule Rule) error {
	d := net.Dialer{Timeout: 500 * time.Millisecond}
	conn, err := d.DialContext(ctx, "tcp", r.addr)
	if err != nil {
		return r.fallback.Allow(ctx, key, rule)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(800 * time.Millisecond))
	rw := bufio.NewReadWriter(bufio.NewReader(conn), bufio.NewWriter(conn))

	if r.password != "" {
		if _, err := r.execRESP(rw, "AUTH", r.password); err != nil {
			return r.fallback.Allow(ctx, key, rule)
		}
	}
	res, err := r.execRESP(rw, "INCR", "kiosk:rl:"+key)
	if err != nil {
		return r.fallback.Allow(ctx, key, rule)
	}
	count, _ := strconv.Atoi(strings.TrimPrefix(strings.TrimSpace(res), ":"))
	if count == 1 {
		_, _ = r.execRESP(rw, "PEXPIRE", "kiosk:rl:"+key, strconv.FormatInt(rule.Window.Milliseconds(), 10))
	}
	if count > rule.Limit {
		return ErrRateLimited
	}
	return nil
}

func (r *RedisLimiter) execRESP(rw *bufio.ReadWriter, args ...string) (string, error) {
	if _, err := fmt.Fprintf(rw, "*%d\r\n", len(args)); err != nil {
		return "", err
	}
	for _, a := range args {
		if _, err := fmt.Fprintf(rw, "$%d\r\n%s\r\n", len(a), a); err != nil {
			return "", err
		}
	}
	if err := rw.Flush(); err != nil {
		return "", err
	}
	line, err := rw.ReadString('\n')
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(line, "-") {
		return "", errors.New(strings.TrimSpace(line))
	}
	return line, nil
}

func HashReporterIP(ip string) string {
	clean := strings.TrimSpace(ip)
	if clean == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(clean))
	return hex.EncodeToString(sum[:])
}
