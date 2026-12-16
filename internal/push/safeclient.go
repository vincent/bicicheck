// Package push sends Web Push reminders and schedules them.
package push

import (
	"errors"
	"net"
	"net/http"
	"syscall"
	"time"
)

var cgnat = mustCIDR("100.64.0.0/10")

func mustCIDR(s string) *net.IPNet {
	_, n, err := net.ParseCIDR(s)
	if err != nil {
		panic(err)
	}
	return n
}

// publicIP reports whether ip is a routable public address.
func publicIP(ip net.IP) bool {
	return ip.IsGlobalUnicast() && !ip.IsPrivate() && !cgnat.Contains(ip)
}

var errBlocked = errors.New("push endpoint resolves to a non-public address")

// NewSafeClient returns an HTTP client that refuses to connect to private,
// loopback or link-local addresses. Subscription endpoints come from
// untrusted browsers, so without this the server could be pointed at
// internal services (SSRF). The check runs on the resolved IP at dial time,
// which also defeats DNS rebinding.
func NewSafeClient() *http.Client {
	d := &net.Dialer{
		Timeout: 10 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}
			if ip := net.ParseIP(host); ip == nil || !publicIP(ip) {
				return errBlocked
			}
			return nil
		},
	}
	return &http.Client{
		Timeout:       15 * time.Second,
		Transport:     &http.Transport{DialContext: d.DialContext, TLSHandshakeTimeout: 10 * time.Second},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}
