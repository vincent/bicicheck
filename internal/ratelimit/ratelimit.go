// Package ratelimit is a small in-memory fixed-window limiter keyed by client IP.
//
// Nothing is persisted: keys are hashed with a random per-process salt and
// vanish on restart, so no IP-derived data ever reaches the database.
package ratelimit

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Rule struct {
	Max    int
	Window time.Duration
}

type bucket struct {
	start time.Time
	n     int
}

const maxBuckets = 200_000 // fail open rather than grow without bound

type Limiter struct {
	Now func() time.Time

	mu      sync.Mutex
	salt    [16]byte
	buckets map[string]*bucket
}

func New() *Limiter {
	l := &Limiter{Now: time.Now, buckets: map[string]*bucket{}}
	rand.Read(l.salt[:])
	return l
}

func (l *Limiter) key(name, ip string) string {
	h := sha256.Sum256(append(l.salt[:], ip...))
	return name + "|" + hex.EncodeToString(h[:8])
}

// Allow counts one hit for (name, ip) and reports whether it is within the rule.
// A nil Limiter allows everything.
func (l *Limiter) Allow(name, ip string, r Rule) bool {
	if l == nil {
		return true
	}
	now := l.Now()
	k := l.key(name, ip)
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[k]
	if b == nil || now.Sub(b.start) >= r.Window {
		if b == nil && len(l.buckets) >= maxBuckets {
			return true
		}
		l.buckets[k] = &bucket{start: now, n: 1}
		return true
	}
	b.n++
	return b.n <= r.Max
}

// Sweep drops expired buckets; call it periodically.
func (l *Limiter) Sweep(maxWindow time.Duration) {
	if l == nil {
		return
	}
	now := l.Now()
	l.mu.Lock()
	defer l.mu.Unlock()
	for k, b := range l.buckets {
		if now.Sub(b.start) >= maxWindow {
			delete(l.buckets, k)
		}
	}
}

// ClientIP returns the caller's address. If proxyHeader is set (e.g.
// "X-Forwarded-For", "CF-Connecting-IP") it is trusted: only enable it when
// the app really sits behind that proxy, or clients can spoof their IP.
// For X-Forwarded-For the LAST entry is used: it is the one our proxy added.
// IPv6 addresses are reduced to their /64.
func ClientIP(r *http.Request, proxyHeader string) string {
	raw := ""
	if proxyHeader != "" {
		v := r.Header.Get(proxyHeader)
		if i := strings.LastIndex(v, ","); i >= 0 {
			v = v[i+1:]
		}
		raw = strings.TrimSpace(v)
	}
	if net.ParseIP(raw) == nil {
		raw, _, _ = net.SplitHostPort(r.RemoteAddr)
	}
	ip := net.ParseIP(raw)
	if ip == nil {
		return raw
	}
	if ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return ip.String()
}
