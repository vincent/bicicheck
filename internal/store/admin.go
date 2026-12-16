package store

import (
	"database/sql"
	"time"
)

// ErrNameTaken is returned by NameBike when the bike already has a name.
var ErrNameTaken = sqlErr("bike already named")

type sqlErr string

func (e sqlErr) Error() string { return string(e) }

// NameBike sets the name only if none is set yet (first writer wins, atomically).
func (s *Store) NameBike(id, name string) error {
	res, err := s.db.Exec(`UPDATE bikes SET name = ? WHERE id = ? AND name IS NULL`, name, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNameTaken
	}
	return nil
}

// SetBikeName is the admin override; an empty name clears it.
func (s *Store) SetBikeName(id, name string) error {
	var v any
	if name != "" {
		v = name
	}
	_, err := s.db.Exec(`UPDATE bikes SET name = ? WHERE id = ?`, v, id)
	return err
}

func (s *Store) SetReportHidden(id int64, hidden bool) error {
	_, err := s.db.Exec(`UPDATE reports SET hidden = ? WHERE id = ?`, hidden, id)
	return err
}

type AdminReport struct {
	ID        int64
	BikeID    string
	BikeName  string
	Score     int
	Comment   string
	Hidden    bool
	CreatedAt time.Time
}

func (s *Store) RecentReports(limit int) ([]AdminReport, error) {
	rows, err := s.db.Query(`
		SELECT r.id, r.bike_id, COALESCE(b.name, ''), r.score, COALESCE(r.comment, ''), r.hidden, r.created_at
		FROM reports r JOIN bikes b ON b.id = r.bike_id
		ORDER BY r.created_at DESC, r.id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AdminReport
	for rows.Next() {
		var r AdminReport
		var at int64
		if err := rows.Scan(&r.ID, &r.BikeID, &r.BikeName, &r.Score, &r.Comment, &r.Hidden, &at); err != nil {
			return nil, err
		}
		r.CreatedAt = time.Unix(at, 0).UTC()
		out = append(out, r)
	}
	return out, rows.Err()
}

// RecordDrop bumps the anonymous counter for a report that was not kept.
func (s *Store) RecordDrop(reason string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO drops(reason, day, count) VALUES (?, ?, 1)
		ON CONFLICT(reason, day) DO UPDATE SET count = count + 1`, reason, now.UTC().Format("2006-01-02"))
	return err
}

type DropCount struct {
	Reason string
	Count  int
}

// DropStats sums drops per reason over the last `days` days.
func (s *Store) DropStats(now time.Time, days int) ([]DropCount, error) {
	since := now.UTC().AddDate(0, 0, -days).Format("2006-01-02")
	rows, err := s.db.Query(`SELECT reason, SUM(count) FROM drops WHERE day >= ? GROUP BY reason ORDER BY SUM(count) DESC`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DropCount
	for rows.Next() {
		var d DropCount
		if err := rows.Scan(&d.Reason, &d.Count); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

type Totals struct{ Bikes, Reports, Hidden int }

func (s *Store) Totals() (t Totals, err error) {
	err = s.db.QueryRow(`SELECT (SELECT COUNT(*) FROM bikes), (SELECT COUNT(*) FROM reports),
		(SELECT COUNT(*) FROM reports WHERE hidden = 1)`).Scan(&t.Bikes, &t.Reports, &t.Hidden)
	return
}

// BikeExists is a cheap existence check for admin forms.
func (s *Store) BikeExists(id string) (bool, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM bikes WHERE id = ?`, id).Scan(&n)
	if err == sql.ErrNoRows {
		return false, nil
	}
	return n > 0, err
}
