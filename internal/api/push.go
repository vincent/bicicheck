package api

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"bicing-status/internal/push"
)

func (a *API) vapidKey(w http.ResponseWriter, r *http.Request) {
	if a.VAPIDPublicKey == "" {
		writeErr(w, http.StatusNotFound, "push disabled")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"key": a.VAPIDPublicKey})
}

type subscribeReq struct {
	Subscription json.RawMessage `json:"subscription"`
	ScanToken    string          `json:"scan_token"`
	DeviceID     string          `json:"device_id"`
}

// subscribe schedules one reminder for a scan, due ReportDelay after this call.
// The client only calls it when the rider says they unlocked the bike, so the
// delay runs from the unlock, and always lands after the report window opens.
func (a *API) subscribe(w http.ResponseWriter, r *http.Request) {
	if a.VAPIDPublicKey == "" {
		writeErr(w, http.StatusNotFound, "push disabled")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 8<<10)
	body, err := io.ReadAll(r.Body)
	var req subscribeReq
	if err != nil || json.Unmarshal(body, &req) != nil || !deviceIDRe.MatchString(req.DeviceID) || len(req.ScanToken) > 200 {
		writeErr(w, http.StatusBadRequest, "bad request")
		return
	}
	sub, err := push.ValidateSubscription(req.Subscription)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}

	hash := a.Signer.Hash(req.ScanToken)
	tok, err := a.Store.LookupToken(hash)
	deviceHash := a.Signer.Hash(req.DeviceID)
	if err != nil || deviceHash != tok.DeviceHash || a.Signer.Verify(req.ScanToken, tok.BikeID, deviceHash) != nil {
		writeErr(w, http.StatusForbidden, "invalid scan token")
		return
	}
	now := a.Now()
	tm := a.timing()
	if tok.Used || now.Sub(tok.CreatedAt) > tm.MaxAge {
		writeErr(w, http.StatusGone, "scan token no longer usable")
		return
	}

	due := now.Add(tm.MinAge)
	if due.After(tok.CreatedAt.Add(tm.MaxAge)) {
		// The token would be dead by the time the reminder fires.
		writeErr(w, http.StatusGone, "scan token no longer usable")
		return
	}
	if _, err := a.Store.AddPushJob(sub, tok.BikeID, req.ScanToken, due); err != nil {
		log.Printf("subscribe: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"due_at": due.Unix()})
}
