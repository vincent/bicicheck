package api

import (
	"net/http"
	"strconv"
	"time"

	"bicing-status/internal/ratelimit"
)

// Per-IP limits. Generous on purpose: mobile carriers put many riders behind one IP.
var (
	ruleScan      = ratelimit.Rule{Max: 60, Window: 10 * time.Minute}
	ruleReport    = ratelimit.Rule{Max: 20, Window: 10 * time.Minute}
	ruleSubscribe = ratelimit.Rule{Max: 20, Window: 10 * time.Minute}
	ruleName      = ratelimit.Rule{Max: 10, Window: 10 * time.Minute}
	ruleAdminFail = ratelimit.Rule{Max: 10, Window: 10 * time.Minute}
)

func (a *API) ip(r *http.Request) string { return ratelimit.ClientIP(r, a.ProxyHeader) }

// limited wraps a handler with a per-IP limit that answers 429.
// (Reports don't use it: they must keep answering 204, see report().)
func (a *API) limited(name string, rule ratelimit.Rule, h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !a.Limiter.Allow(name, a.ip(r), rule) {
			w.Header().Set("Retry-After", strconv.Itoa(int(rule.Window.Seconds())))
			writeErr(w, http.StatusTooManyRequests, "too many requests")
			return
		}
		h(w, r)
	}
}
