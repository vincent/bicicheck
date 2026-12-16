package api

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"bicing-status/internal/store"
)

const MaxCommentRunes = 500

// Defaults for the report window; overridable on API for tests and REPORT_DELAY.
const (
	DefaultReportDelay  = 10 * time.Minute
	DefaultReportMaxAge = 2 * time.Hour
	DefaultGuardTTL     = 48 * time.Hour
)

func (a *API) timing() store.ReportTiming {
	t := store.ReportTiming{MinAge: DefaultReportDelay, MaxAge: DefaultReportMaxAge, GuardTTL: DefaultGuardTTL}
	if a.ReportDelay != nil {
		t.MinAge = *a.ReportDelay
	}
	return t
}

type reportReq struct {
	ScanToken string `json:"scan_token"`
	DeviceID  string `json:"device_id"`
	Score     int    `json:"score"`
	Comment   string `json:"comment"`
}

// cleanComment trims, drops control characters and caps the length.
func cleanComment(s string) string {
	s = strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) || (r >= 0x202A && r <= 0x202E) || (r >= 0x2066 && r <= 0x2069) { // control + bidi overrides
			return -1
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > MaxCommentRunes {
		s = string([]rune(s)[:MaxCommentRunes])
	}
	return s
}

// drop records (anonymously, by reason and day) and logs a report that was not kept.
func (a *API) drop(reason, bike string) {
	log.Printf("report dropped: %s bike=%s", reason, bike)
	if err := a.Store.RecordDrop(reason, a.Now()); err != nil {
		log.Printf("record drop: %v", err)
	}
}

// report ALWAYS answers 204: a client must not be able to tell whether its
// report was kept, not even when it is rate limited. The real outcome is only
// logged and counted for the admin.
func (a *API) report(w http.ResponseWriter, r *http.Request) {
	defer w.WriteHeader(http.StatusNoContent)

	if !a.Limiter.Allow("report", a.ip(r), ruleReport) {
		a.drop("rate_limited", "-")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	var req reportReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		a.drop("bad_json", "-")
		return
	}
	if req.Score < 1 || req.Score > 5 || !deviceIDRe.MatchString(req.DeviceID) || len(req.ScanToken) > 200 {
		a.drop("invalid_input", "-")
		return
	}

	hash := a.Signer.Hash(req.ScanToken)
	tok, err := a.Store.LookupToken(hash)
	if err != nil {
		a.drop(store.UnknownToken, "-")
		return
	}
	deviceHash := a.Signer.Hash(req.DeviceID)
	if deviceHash != tok.DeviceHash || a.Signer.Verify(req.ScanToken, tok.BikeID, deviceHash) != nil {
		a.drop("bad_signature_or_device", tok.BikeID)
		return
	}

	outcome, err := a.Store.SaveReport(hash, req.Score, cleanComment(req.Comment), a.Now(), a.timing())
	if err != nil {
		log.Printf("report: store error: %v", err)
		return
	}
	if outcome != store.Saved {
		a.drop(outcome, tok.BikeID)
	}
}
