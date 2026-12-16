package push

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"bicing-status/internal/store"
)

type fakeSender struct {
	err   error
	calls []string // payloads
}

func (f *fakeSender) Send(_ context.Context, _ string, payload []byte) error {
	f.calls = append(f.calls, string(payload))
	return f.err
}

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

var t0 = time.Date(2026, 12, 14, 12, 0, 0, 0, time.UTC)

func jobCount(t *testing.T, st *store.Store) int {
	t.Helper()
	var n int
	st.DB().QueryRow(`SELECT COUNT(*) FROM push_jobs`).Scan(&n)
	return n
}

func TestSchedulerSendsOnlyWhenDue(t *testing.T) {
	st := newStore(t)
	snd := &fakeSender{}
	now := t0
	s := &Scheduler{Store: st, Sender: snd, Now: func() time.Time { return now }}
	st.AddPushJob(`{}`, "42", "tok en", t0.Add(10*time.Minute))

	s.RunOnce(context.Background())
	if len(snd.calls) != 0 {
		t.Fatal("sent before due")
	}
	now = t0.Add(10 * time.Minute)
	s.RunOnce(context.Background())
	if len(snd.calls) != 1 || !strings.Contains(snd.calls[0], `"url":"/report/42?t=tok+en"`) {
		t.Fatalf("calls = %v", snd.calls)
	}
	if jobCount(t, st) != 0 {
		t.Error("delivered job should be deleted")
	}
	s.RunOnce(context.Background())
	if len(snd.calls) != 1 {
		t.Error("job delivered twice")
	}
}

func TestSchedulerRetriesThenGivesUp(t *testing.T) {
	st := newStore(t)
	snd := &fakeSender{err: errors.New("503")}
	now := t0
	s := &Scheduler{Store: st, Sender: snd, Now: func() time.Time { return now }}
	st.AddPushJob(`{}`, "1", "t", t0)

	s.RunOnce(context.Background())
	if jobCount(t, st) != 1 {
		t.Fatal("job should be kept for a retry")
	}
	s.RunOnce(context.Background()) // backoff not elapsed
	if len(snd.calls) != 1 {
		t.Errorf("retried too early: %d calls", len(snd.calls))
	}
	for i := 0; i < 5; i++ {
		now = now.Add(2 * time.Minute)
		s.RunOnce(context.Background())
	}
	if len(snd.calls) != maxAttempts {
		t.Errorf("want %d attempts, got %d", maxAttempts, len(snd.calls))
	}
	if jobCount(t, st) != 0 {
		t.Error("job should be dropped after the last attempt")
	}
}

func TestSchedulerDropsGoneSubscription(t *testing.T) {
	st := newStore(t)
	s := &Scheduler{Store: st, Sender: &fakeSender{err: ErrGone}, Now: func() time.Time { return t0 }}
	st.AddPushJob(`{}`, "1", "t", t0)
	s.RunOnce(context.Background())
	if jobCount(t, st) != 0 {
		t.Error("gone subscription should be deleted at once")
	}
}

func TestSchedulerPurgesStaleJobs(t *testing.T) {
	st := newStore(t)
	snd := &fakeSender{}
	s := &Scheduler{Store: st, Sender: snd, Now: func() time.Time { return t0.Add(3 * time.Hour) }}
	st.AddPushJob(`{}`, "1", "t", t0) // server was down for 3 h
	s.RunOnce(context.Background())
	if len(snd.calls) != 0 || jobCount(t, st) != 0 {
		t.Error("a reminder for an expired scan must not be sent")
	}
}

func TestOneJobPerScan(t *testing.T) {
	st := newStore(t)
	a, _ := st.AddPushJob(`{}`, "1", "same", t0)
	b, _ := st.AddPushJob(`{}`, "1", "same", t0)
	if !a || b || jobCount(t, st) != 1 {
		t.Errorf("created=%v,%v count=%d", a, b, jobCount(t, st))
	}
}

func TestKeysPersist(t *testing.T) {
	st := newStore(t)
	k1, err := LoadOrCreateKeys(st, "", "")
	if err != nil || k1.Public == "" || k1.Private == "" {
		t.Fatalf("%v %+v", err, k1)
	}
	k2, _ := LoadOrCreateKeys(st, "", "")
	if k1 != k2 {
		t.Error("keys must be stable across restarts")
	}
	k3, _ := LoadOrCreateKeys(st, "pub", "priv")
	if k3.Public != "pub" {
		t.Error("env keys should win")
	}
}

func TestValidateSubscription(t *testing.T) {
	good := subscriptionFor(t, "https://fcm.googleapis.com/fcm/send/abc")
	if _, err := ValidateSubscription([]byte(good)); err != nil {
		t.Fatalf("good subscription rejected: %v", err)
	}
	var m map[string]any
	json.Unmarshal([]byte(good), &m)
	keys := m["keys"].(map[string]any)
	p, a := keys["p256dh"].(string), keys["auth"].(string)

	bad := map[string]string{
		"http":         strings.Replace(good, "https://", "http://", 1),
		"userinfo":     strings.Replace(good, "https://", "https://u:p@", 1),
		"no scheme":    strings.Replace(good, "https://fcm.googleapis.com/fcm/send/abc", "//x/y", 1),
		"short key":    strings.Replace(good, p, "AA", 1),
		"not on curve": strings.Replace(good, p, strings.Repeat("A", 87), 1),
		"short auth":   strings.Replace(good, a, "BBBB", 1),
		"not json":     "nope",
		"no endpoint":  `{"keys":{}}`,
	}
	for name, raw := range bad {
		if _, err := ValidateSubscription([]byte(raw)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSafeClientBlocksInternalAddresses(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("request reached a loopback server")
	}))
	defer srv.Close()
	if _, err := NewSafeClient().Get(srv.URL); err == nil {
		t.Fatal("loopback connection allowed")
	}
	for _, ip := range []string{"127.0.0.1", "10.1.2.3", "192.168.0.9", "172.16.5.5", "169.254.169.254", "100.64.0.1", "0.0.0.0", "::1", "fe80::1", "fd00::1"} {
		if publicIP(net.ParseIP(ip)) {
			t.Errorf("%s treated as public", ip)
		}
	}
	for _, ip := range []string{"8.8.8.8", "2606:4700:4700::1111"} {
		if !publicIP(net.ParseIP(ip)) {
			t.Errorf("%s treated as non-public", ip)
		}
	}
}
