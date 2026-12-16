// Package store wraps the SQLite database.
package store

import (
	"database/sql"
	"fmt"
	"io/fs"
	"sort"
	"time"

	_ "modernc.org/sqlite"

	"bicing-status/migrations"
)

const (
	StatusMaxReports = 10
	StatusWindow     = 30 * 24 * time.Hour
	MaxComments      = 5
)

type Store struct{ db *sql.DB }

type Bike struct {
	ID   string  `json:"id"`
	Name *string `json:"name"`
}

type Status struct {
	AvgScore       *float64 `json:"avg_score"`
	Count          int      `json:"count"`
	LastAt         *int64   `json:"last_at"`
	RecentComments []string `json:"recent_comments"`
}

// Open opens (and migrates) the database at path.
func Open(path string) (*Store, error) {
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)", path)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	// SQLite allows a single writer; one connection avoids lock contention.
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate() error {
	if _, err := s.db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (name TEXT PRIMARY KEY)`); err != nil {
		return err
	}
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM schema_migrations WHERE name = ?`, f).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			continue
		}
		body, err := fs.ReadFile(migrations.FS, f)
		if err != nil {
			return err
		}
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migration %s: %w", f, err)
		}
		if _, err := tx.Exec(`INSERT INTO schema_migrations(name) VALUES (?)`, f); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

// EnsureBike creates the bike if missing and returns it.
func (s *Store) EnsureBike(id string, now time.Time) (Bike, error) {
	if _, err := s.db.Exec(`INSERT OR IGNORE INTO bikes(id, created_at) VALUES (?, ?)`, id, now.Unix()); err != nil {
		return Bike{}, err
	}
	var b Bike
	err := s.db.QueryRow(`SELECT id, name FROM bikes WHERE id = ?`, id).Scan(&b.ID, &b.Name)
	return b, err
}

// GetBike returns sql.ErrNoRows if the bike is unknown.
func (s *Store) GetBike(id string) (Bike, error) {
	var b Bike
	err := s.db.QueryRow(`SELECT id, name FROM bikes WHERE id = ?`, id).Scan(&b.ID, &b.Name)
	return b, err
}

// BikeStatus summarises the last StatusMaxReports visible reports within StatusWindow.
func (s *Store) BikeStatus(id string, now time.Time) (Status, error) {
	rows, err := s.db.Query(`
		SELECT score, comment, created_at FROM reports
		WHERE bike_id = ? AND hidden = 0 AND created_at >= ?
		ORDER BY created_at DESC, id DESC LIMIT ?`,
		id, now.Add(-StatusWindow).Unix(), StatusMaxReports)
	if err != nil {
		return Status{}, err
	}
	defer rows.Close()

	st := Status{RecentComments: []string{}}
	sum := 0
	for rows.Next() {
		var score int
		var comment sql.NullString
		var at int64
		if err := rows.Scan(&score, &comment, &at); err != nil {
			return Status{}, err
		}
		if st.Count == 0 {
			st.LastAt = &at
		}
		st.Count++
		sum += score
		if comment.Valid && comment.String != "" && len(st.RecentComments) < MaxComments {
			st.RecentComments = append(st.RecentComments, comment.String)
		}
	}
	if err := rows.Err(); err != nil {
		return Status{}, err
	}
	if st.Count > 0 {
		avg := float64(sum) / float64(st.Count)
		st.AvgScore = &avg
	}
	return st, nil
}

// SaveScanToken records an issued token (by hash) so it can be consumed once.
func (s *Store) SaveScanToken(tokenHash, bikeID, deviceHash string, now time.Time) error {
	_, err := s.db.Exec(`INSERT INTO scan_tokens(token_hash, bike_id, device_hash, created_at) VALUES (?, ?, ?, ?)`,
		tokenHash, bikeID, deviceHash, now.Unix())
	return err
}

// DB exposes the handle for tests.
func (s *Store) DB() *sql.DB { return s.db }
