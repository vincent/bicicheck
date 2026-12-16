package ratelimit

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestAllowWindow(t *testing.T) {
	now := time.Unix(1000, 0)
	l := New()
	l.Now = func() time.Time { return now }
	r := Rule{Max: 3, Window: time.Minute}
	for i := 0; i < 3; i++ {
		if !l.Allow("scan", "1.1.1.1", r) {
			t.Fatalf("hit %d refused", i)
		}
	}
	if l.Allow("scan", "1.1.1.1", r) {
		t.Error("4th hit allowed")
	}
	if !l.Allow("scan", "2.2.2.2", r) || !l.Allow("report", "1.1.1.1", r) {
		t.Error("limits must be per IP and per name")
	}
	now = now.Add(61 * time.Second)
	if !l.Allow("scan", "1.1.1.1", r) {
		t.Error("window should have reset")
	}
}

func TestSweepAndNil(t *testing.T) {
	now := time.Unix(1000, 0)
	l := New()
	l.Now = func() time.Time { return now }
	l.Allow("a", "1.1.1.1", Rule{1, time.Minute})
	now = now.Add(time.Hour)
	l.Sweep(time.Minute)
	if len(l.buckets) != 0 {
		t.Error("expired bucket kept")
	}
	var nl *Limiter
	if !nl.Allow("a", "x", Rule{0, time.Minute}) {
		t.Error("nil limiter must allow")
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.5:4000"
	r.Header.Set("X-Forwarded-For", "6.6.6.6, 198.51.100.7")
	if got := ClientIP(r, ""); got != "203.0.113.5" {
		t.Errorf("untrusted header was used: %s", got)
	}
	if got := ClientIP(r, "X-Forwarded-For"); got != "198.51.100.7" {
		t.Errorf("want the proxy-added (last) entry, got %s", got)
	}
	r.Header.Set("X-Forwarded-For", "garbage")
	if got := ClientIP(r, "X-Forwarded-For"); got != "203.0.113.5" {
		t.Errorf("bad header should fall back, got %s", got)
	}
	r6 := httptest.NewRequest("GET", "/", nil)
	r6.RemoteAddr = "[2001:db8:1:2:aaaa:bbbb:cccc:dddd]:5000"
	if got := ClientIP(r6, ""); got != "2001:db8:1:2::" {
		t.Errorf("ipv6 should collapse to /64, got %s", got)
	}
}
