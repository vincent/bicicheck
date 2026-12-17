package api

import (
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"
)

var goodSub = func() string {
	k, _ := ecdh.P256().GenerateKey(rand.Reader)
	auth := make([]byte, 16)
	rand.Read(auth)
	enc := base64.RawURLEncoding
	return `{"endpoint":"https://push.example.com/send/abc","keys":{"p256dh":"` + enc.EncodeToString(k.PublicKey().Bytes()) + `","auth":"` + enc.EncodeToString(auth) + `"}}`
}()

func subscribe(t *testing.T, e *env, tok, device, sub string) (*http.Response, map[string]any) {
	t.Helper()
	body, _ := json.Marshal(map[string]any{"scan_token": tok, "device_id": device, "subscription": json.RawMessage(sub)})
	return e.post(t, "/api/push/subscribe", string(body))
}

func jobs(t *testing.T, e *env) (n int, due int64) {
	e.st.DB().QueryRow(`SELECT COUNT(*), COALESCE(MAX(due_at),0) FROM push_jobs`).Scan(&n, &due)
	return
}

func TestSubscribeSchedulesReminderTenMinutesAfterUnlock(t *testing.T) {
	e := setup(t)
	e.api.VAPIDPublicKey = "pub"
	tok := scanTok(t, e, "5", dev)
	e.now = e.now.Add(3 * time.Minute) // rider taps "I unlocked it" a bit after scanning

	res, m := subscribe(t, e, tok, dev, goodSub)
	if res.StatusCode != 200 {
		t.Fatalf("status %d %v", res.StatusCode, m)
	}
	want := e.now.Add(10 * time.Minute).Unix()
	n, due := jobs(t, e)
	if n != 1 || due != want {
		t.Errorf("jobs=%d due=%d want %d", n, due, want)
	}
	subscribe(t, e, tok, dev, goodSub) // same scan again
	if n, _ := jobs(t, e); n != 1 {
		t.Errorf("duplicate reminder created: %d", n)
	}
}

func TestSubscribeRefusedWhenTokenWouldExpireFirst(t *testing.T) {
	e := setup(t)
	e.api.VAPIDPublicKey = "pub"
	tok := scanTok(t, e, "5", dev)
	e.now = e.now.Add(DefaultReportMaxAge - 5*time.Minute) // token alive, but not for another 10 min
	if res, _ := subscribe(t, e, tok, dev, goodSub); res.StatusCode != http.StatusGone {
		t.Errorf("got %d, want 410", res.StatusCode)
	}
	if n, _ := jobs(t, e); n != 0 {
		t.Errorf("%d jobs created", n)
	}
}

func TestSubscribeRejections(t *testing.T) {
	e := setup(t)
	e.api.VAPIDPublicKey = "pub"
	tok := scanTok(t, e, "5", dev)
	cases := map[string]struct {
		tok, dev, sub string
		want          int
	}{
		"other device":  {tok, "someone-else-9", goodSub, 403},
		"forged token":  {tok + "x", dev, goodSub, 403},
		"no scan":       {"", dev, goodSub, 403},
		"http endpoint": {tok, dev, strings.Replace(goodSub, "https", "http", 1), 400},
	}
	for name, c := range cases {
		if res, _ := subscribe(t, e, c.tok, c.dev, c.sub); res.StatusCode != c.want {
			t.Errorf("%s: got %d want %d", name, res.StatusCode, c.want)
		}
	}
	e.now = e.now.Add(3 * time.Hour)
	if res, _ := subscribe(t, e, tok, dev, goodSub); res.StatusCode != http.StatusGone {
		t.Errorf("expired token: got %d", res.StatusCode)
	}
	if n, _ := jobs(t, e); n != 0 {
		t.Errorf("%d jobs created by rejected requests", n)
	}
}

func TestSubscribeAfterReportingIsRefused(t *testing.T) {
	e := setup(t)
	e.api.VAPIDPublicKey = "pub"
	tok := scanTok(t, e, "5", dev)
	e.now = e.now.Add(11 * time.Minute)
	send(t, e, tok, dev, 5, "")
	if res, _ := subscribe(t, e, tok, dev, goodSub); res.StatusCode != http.StatusGone {
		t.Errorf("got %d", res.StatusCode)
	}
}

func TestPushDisabledWithoutKeys(t *testing.T) {
	e := setup(t)
	if res, _ := e.get(t, "/api/vapid-public-key"); res.StatusCode != 404 {
		t.Errorf("got %d", res.StatusCode)
	}
	e.api.VAPIDPublicKey = "pub"
	_, m := e.get(t, "/api/vapid-public-key")
	if m["key"] != "pub" {
		t.Errorf("key = %v", m)
	}
}
