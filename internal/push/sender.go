package push

import (
	"context"
	"crypto/ecdh"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	webpush "github.com/SherClockHolmes/webpush-go"

	"bicing-status/internal/store"
)

// ErrGone means the push service says the subscription no longer exists.
var ErrGone = errors.New("subscription gone")

type Sender interface {
	Send(ctx context.Context, subscriptionJSON string, payload []byte) error
}

const vapidPrivate, vapidPublic = "vapid_private", "vapid_public"

// Keys are the VAPID key pair identifying this server to push services.
type Keys struct{ Public, Private string }

// LoadOrCreateKeys takes the key pair from the environment values if both are
// set, otherwise from the database, generating and storing one on first run.
// Changing keys invalidates every existing subscription.
func LoadOrCreateKeys(st *store.Store, envPublic, envPrivate string) (Keys, error) {
	if envPublic != "" && envPrivate != "" {
		return Keys{envPublic, envPrivate}, nil
	}
	pub, err := st.GetSetting(vapidPublic)
	if err != nil {
		return Keys{}, err
	}
	priv, err := st.GetSetting(vapidPrivate)
	if err != nil {
		return Keys{}, err
	}
	if pub != "" && priv != "" {
		return Keys{pub, priv}, nil
	}
	priv, pub, err = webpush.GenerateVAPIDKeys()
	if err != nil {
		return Keys{}, err
	}
	if err := st.SetSetting(vapidPrivate, priv); err != nil {
		return Keys{}, err
	}
	if err := st.SetSetting(vapidPublic, pub); err != nil {
		return Keys{}, err
	}
	return Keys{pub, priv}, nil
}

type WebPush struct {
	Keys    Keys
	Subject string // https:// URL or mailto: address, required by push services
	Client  webpush.HTTPClient
}

func (w *WebPush) Send(ctx context.Context, subscriptionJSON string, payload []byte) error {
	var sub webpush.Subscription
	if err := json.Unmarshal([]byte(subscriptionJSON), &sub); err != nil {
		return ErrGone // unusable: retrying can't help
	}
	res, err := webpush.SendNotificationWithContext(ctx, payload, &sub, &webpush.Options{
		HTTPClient:      w.Client,
		Subscriber:      w.Subject,
		VAPIDPublicKey:  w.Keys.Public,
		VAPIDPrivateKey: w.Keys.Private,
		TTL:             2 * 60 * 60,
		Urgency:         webpush.UrgencyNormal,
	})
	if err != nil {
		return err
	}
	defer res.Body.Close()
	io.Copy(io.Discard, io.LimitReader(res.Body, 4<<10))
	switch {
	case res.StatusCode == http.StatusNotFound || res.StatusCode == http.StatusGone:
		return ErrGone
	case res.StatusCode >= 200 && res.StatusCode < 300:
		return nil
	}
	return fmt.Errorf("push service answered %d", res.StatusCode)
}

// ValidateSubscription checks a browser-supplied subscription before it is stored.
// The keys must really decode (p256dh as a P-256 point, auth as 16 bytes), so
// junk is refused now instead of wasting delivery attempts later.
func ValidateSubscription(raw []byte) (string, error) {
	var s webpush.Subscription
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", errors.New("malformed subscription")
	}
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil || len(s.Endpoint) > 1000 {
		return "", errors.New("endpoint must be an https URL")
	}
	p, err := decodeKey(s.Keys.P256dh)
	if err != nil {
		return "", errors.New("bad p256dh key")
	}
	if _, err := ecdh.P256().NewPublicKey(p); err != nil {
		return "", errors.New("bad p256dh key")
	}
	if a, err := decodeKey(s.Keys.Auth); err != nil || len(a) != 16 {
		return "", errors.New("bad auth key")
	}
	canon, _ := json.Marshal(webpush.Subscription{Endpoint: s.Endpoint, Keys: s.Keys})
	return string(canon), nil
}

// decodeKey accepts base64url with or without padding, as browsers differ.
func decodeKey(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "="))
}
