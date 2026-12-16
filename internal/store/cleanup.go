package store

import "time"

// Retention says how long each kind of data is kept.
type Retention struct {
	Fingerprints time.Duration // scan tokens + device guard rows (hashed device ids)
	Reports      time.Duration
	Drops        time.Duration
}

var DefaultRetention = Retention{
	Fingerprints: 48 * time.Hour,
	Reports:      90 * 24 * time.Hour,
	Drops:        30 * 24 * time.Hour,
}

type CleanupResult struct{ Tokens, Guards, Reports, Drops, PushJobs int64 }

// Cleanup deletes expired data. Dedup correctness never depends on it (expiry
// is also checked when reports arrive); it exists so nothing is kept longer
// than promised.
func (s *Store) Cleanup(now time.Time, r Retention) (res CleanupResult, err error) {
	del := func(q string, arg any, out *int64) bool {
		if err != nil {
			return false
		}
		var r2 interface{ RowsAffected() (int64, error) }
		r2, err = s.db.Exec(q, arg)
		if err == nil {
			*out, _ = r2.RowsAffected()
		}
		return err == nil
	}
	del(`DELETE FROM scan_tokens WHERE created_at < ?`, now.Add(-r.Fingerprints).Unix(), &res.Tokens)
	del(`DELETE FROM report_guard WHERE created_at < ?`, now.Add(-r.Fingerprints).Unix(), &res.Guards)
	del(`DELETE FROM reports WHERE created_at < ?`, now.Add(-r.Reports).Unix(), &res.Reports)
	del(`DELETE FROM drops WHERE day < ?`, now.Add(-r.Drops).UTC().Format("2006-01-02"), &res.Drops)
	del(`DELETE FROM push_jobs WHERE due_at < ?`, now.Add(-r.Fingerprints).Unix(), &res.PushJobs)
	return
}
