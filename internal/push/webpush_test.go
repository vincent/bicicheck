package push

import (
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// subscriptionFor builds a valid browser-style subscription pointing at url.
func subscriptionFor(t *testing.T, url string) string {
	t.Helper()
	k, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	auth := make([]byte, 16)
	rand.Read(auth)
	enc := base64.RawURLEncoding
	b, _ := json.Marshal(map[string]any{
		"endpoint": url,
		"keys":     map[string]string{"p256dh": enc.EncodeToString(k.PublicKey().Bytes()), "auth": enc.EncodeToString(auth)},
	})
	return string(b)
}

func TestWebPushSend(t *testing.T) {
	var got *http.Request
	status := http.StatusCreated
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r
		w.WriteHeader(status)
	}))
	defer srv.Close()

	st := newStore(t)
	keys, err := LoadOrCreateKeys(st, "", "")
	if err != nil {
		t.Fatal(err)
	}
	w := &WebPush{Keys: keys, Subject: "https://bicing.example.com", Client: srv.Client()}
	sub := subscriptionFor(t, srv.URL)

	if err := w.Send(context.Background(), sub, []byte(`{"bike_id":"1"}`)); err != nil {
		t.Fatalf("send: %v", err)
	}
	if !strings.HasPrefix(got.Header.Get("Authorization"), "vapid ") {
		t.Errorf("missing VAPID auth: %q", got.Header.Get("Authorization"))
	}
	if got.Header.Get("Content-Encoding") != "aes128gcm" || got.Header.Get("TTL") != "7200" {
		t.Errorf("headers: %v", got.Header)
	}

	for _, code := range []int{http.StatusNotFound, http.StatusGone} {
		status = code
		if err := w.Send(context.Background(), sub, []byte("x")); !errors.Is(err, ErrGone) {
			t.Errorf("%d should mean gone, got %v", code, err)
		}
	}
	status = http.StatusServiceUnavailable
	if err := w.Send(context.Background(), sub, []byte("x")); err == nil || errors.Is(err, ErrGone) {
		t.Errorf("503 should be a retryable error, got %v", err)
	}
	if err := w.Send(context.Background(), "garbage", []byte("x")); !errors.Is(err, ErrGone) {
		t.Errorf("unusable subscription should not be retried, got %v", err)
	}
}
