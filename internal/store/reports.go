package store

import (
	"database/sql"
	"errors"
	"time"
)

// Reasons a report is not saved. They are only ever logged: clients always see 204.
const (
	Saved        = "saved"
	UnknownToken = "unknown_token"
	TokenUsed    = "token_used"
	TooEarly     = "too_early"
	TooLate      = "too_late"
	Duplicate    = "duplicate_device"
)

type ScanToken struct {
	BikeID     string
	DeviceHash string
	CreatedAt  time.Time
	Used       bool
}

// LookupToken returns sql.ErrNoRows for an unknown token hash.
func (s *Store) LookupToken(tokenHash string) (ScanToken, error) {
	var t ScanToken
	var created int64
	var used sql.NullInt64
	err := s.db.QueryRow(`SELECT bike_id, device_hash, created_at, used_at FROM scan_tokens WHERE token_hash = ?`,
		tokenHash).Scan(&t.BikeID, &t.DeviceHash, &created, &used)
	t.CreatedAt = time.Unix(created, 0)
	t.Used = used.Valid
	return t, err
}

type ReportTiming struct {
	MinAge   time.Duration // a token can't be used before this long after the scan
	MaxAge   time.Duration // ...nor after this long
	GuardTTL time.Duration // how long a device is remembered for dedup
}

// SaveReport atomically consumes the token, enforces one report per
// (bike, device) within GuardTTL, and stores the report. It returns the outcome.
func (s *Store) SaveReport(tokenHash string, score int, comment string, now time.Time, tm ReportTiming) (string, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	var bikeID, deviceHash string
	var created int64
	var used sql.NullInt64
	err = tx.QueryRow(`SELECT bike_id, device_hash, created_at, used_at FROM scan_tokens WHERE token_hash = ?`,
		tokenHash).Scan(&bikeID, &deviceHash, &created, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return UnknownToken, nil
	}
	if err != nil {
		return "", err
	}
	age := now.Sub(time.Unix(created, 0))
	switch {
	case used.Valid:
		return TokenUsed, nil
	case age < tm.MinAge:
		return TooEarly, nil
	case age > tm.MaxAge:
		return TooLate, nil
	}

	// Burn the token first: whatever happens next, it can't be replayed.
	if _, err := tx.Exec(`UPDATE scan_tokens SET used_at = ? WHERE token_hash = ?`, now.Unix(), tokenHash); err != nil {
		return "", err
	}

	// Insert the guard row, or refresh it only if the old one has expired.
	res, err := tx.Exec(`
		INSERT INTO report_guard(bike_id, device_hash, created_at) VALUES (?, ?, ?)
		ON CONFLICT(bike_id, device_hash) DO UPDATE SET created_at = excluded.created_at
		WHERE report_guard.created_at <= ?`,
		bikeID, deviceHash, now.Unix(), now.Add(-tm.GuardTTL).Unix())
	if err != nil {
		return "", err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return Duplicate, tx.Commit() // commit so the burned token stays burned
	}

	var c any
	if comment != "" {
		c = comment
	}
	if _, err := tx.Exec(`INSERT INTO reports(bike_id, score, comment, created_at) VALUES (?, ?, ?, ?)`,
		bikeID, score, c, now.Unix()); err != nil {
		return "", err
	}
	return Saved, tx.Commit()
}
