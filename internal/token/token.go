// Package token issues and verifies HMAC-signed scan tokens.
package token

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"strings"
)

var ErrInvalid = errors.New("invalid token")

var enc = base64.RawURLEncoding

// Signer binds tokens to a (bike, device) pair using a server secret.
type Signer struct{ secret []byte }

func NewSigner(secret []byte) *Signer { return &Signer{secret: secret} }

func (s *Signer) mac(nonce []byte, bikeID, deviceHash string) []byte {
	m := hmac.New(sha256.New, s.secret)
	m.Write(nonce)
	m.Write([]byte{0})
	m.Write([]byte(bikeID))
	m.Write([]byte{0})
	m.Write([]byte(deviceHash))
	return m.Sum(nil)
}

// Issue returns a fresh token for the given bike and device hash.
func (s *Signer) Issue(bikeID, deviceHash string) (string, error) {
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	return enc.EncodeToString(nonce) + "." + enc.EncodeToString(s.mac(nonce, bikeID, deviceHash)), nil
}

// Verify checks the signature against the claimed bike and device hash.
func (s *Signer) Verify(tok, bikeID, deviceHash string) error {
	n, sig, ok := strings.Cut(tok, ".")
	if !ok {
		return ErrInvalid
	}
	nonce, err1 := enc.DecodeString(n)
	got, err2 := enc.DecodeString(sig)
	if err1 != nil || err2 != nil || len(nonce) != 16 {
		return ErrInvalid
	}
	if !hmac.Equal(got, s.mac(nonce, bikeID, deviceHash)) {
		return ErrInvalid
	}
	return nil
}

// Hash is the form in which tokens and device IDs are stored.
func (s *Signer) Hash(v string) string {
	m := hmac.New(sha256.New, s.secret)
	m.Write([]byte(v))
	return hex.EncodeToString(m.Sum(nil))
}
