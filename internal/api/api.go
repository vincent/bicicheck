// Package api implements the HTTP handlers.
package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"regexp"
	"time"

	"bicing-status/internal/ratelimit"
	"bicing-status/internal/store"
	"bicing-status/internal/token"
)

var bikeIDRe = regexp.MustCompile(`^[A-Za-z0-9-]{1,32}$`)
var deviceIDRe = regexp.MustCompile(`^[A-Za-z0-9-]{8,64}$`)

type API struct {
	Store  *store.Store
	Signer *token.Signer
	Now    func() time.Time
	Static fs.FS // optional: built frontend served on every non-API path

	// ReportDelay overrides the 10 min wait between a scan and its report (REPORT_DELAY).
	ReportDelay *time.Duration

	// VAPIDPublicKey enables push when set.
	VAPIDPublicKey string

	Limiter       *ratelimit.Limiter // nil = no rate limiting
	ProxyHeader   string             // trusted client-IP header, e.g. X-Forwarded-For; empty = use the socket address
	AdminPassword string             // enables /admin when non-empty
	NameBlocklist []string           // extra forbidden words for bike names
}

func (a *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("POST /api/scan", a.limited("scan", ruleScan, a.scan))
	mux.HandleFunc("PUT /api/bikes/{id}/name", a.limited("name", ruleName, a.nameBike))
	mux.HandleFunc("GET /api/bikes/{id}/status", a.status)
	mux.HandleFunc("POST /api/reports", a.report)
	mux.HandleFunc("GET /api/vapid-public-key", a.vapidKey)
	mux.HandleFunc("POST /api/push/subscribe", a.limited("subscribe", ruleSubscribe, a.subscribe))
	mux.HandleFunc("GET /admin", a.adminOnly(a.adminIndex))
	mux.HandleFunc("POST /admin/reports/{id}/hidden", a.adminOnly(a.adminHide))
	mux.HandleFunc("POST /admin/bikes/rename", a.adminOnly(a.adminRename))
	if a.Static != nil {
		mux.Handle("/", SPAHandler(a.Static))
	}
	return mux
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func (a *API) health(w http.ResponseWriter, r *http.Request) {
	if err := a.Store.DB().PingContext(r.Context()); err != nil {
		writeErr(w, http.StatusServiceUnavailable, "db unavailable")
		return
	}
	w.Write([]byte("ok"))
}

type scanReq struct {
	BikeID   string `json:"bike_id"`
	DeviceID string `json:"device_id"`
}

func (a *API) scan(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	var req scanReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "bad json")
		return
	}
	if !bikeIDRe.MatchString(req.BikeID) || !deviceIDRe.MatchString(req.DeviceID) {
		writeErr(w, http.StatusBadRequest, "invalid bike_id or device_id")
		return
	}
	now := a.Now()
	deviceHash := a.Signer.Hash(req.DeviceID)

	bike, err := a.Store.EnsureBike(req.BikeID, now)
	if err != nil {
		log.Printf("scan: ensure bike: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	st, err := a.Store.BikeStatus(bike.ID, now)
	if err != nil {
		log.Printf("scan: status: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	tok, err := a.Signer.Issue(bike.ID, deviceHash)
	if err != nil {
		log.Printf("scan: issue: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	if err := a.Store.SaveScanToken(a.Signer.Hash(tok), bike.ID, deviceHash, now); err != nil {
		log.Printf("scan: save token: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bike": bike, "status": st, "scan_token": tok})
}

func (a *API) status(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !bikeIDRe.MatchString(id) {
		writeErr(w, http.StatusBadRequest, "invalid bike id")
		return
	}
	bike, err := a.Store.GetBike(id)
	if errors.Is(err, sql.ErrNoRows) {
		writeErr(w, http.StatusNotFound, "unknown bike")
		return
	}
	if err != nil {
		log.Printf("status: get bike: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	st, err := a.Store.BikeStatus(id, a.Now())
	if err != nil {
		log.Printf("status: %v", err)
		writeErr(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"bike": bike, "status": st})
}
