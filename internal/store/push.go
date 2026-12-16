package store

import (
	"database/sql"
	"errors"
	"time"
)

// GetSetting returns "" when the key is unset.
func (s *Store) GetSetting(key string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return v, err
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(`INSERT INTO settings(key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

type PushJob struct {
	ID               int64
	SubscriptionJSON string
	BikeID           string
	ScanToken        string
	Attempts         int
}

// AddPushJob schedules a reminder; a second job for the same scan is ignored.
// It reports whether a new job was created.
func (s *Store) AddPushJob(subscriptionJSON, bikeID, scanToken string, due time.Time) (bool, error) {
	res, err := s.db.Exec(`INSERT OR IGNORE INTO push_jobs(subscription_json, bike_id, scan_token, due_at) VALUES (?, ?, ?, ?)`,
		subscriptionJSON, bikeID, scanToken, due.Unix())
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// DuePushJobs returns unsent jobs whose time has come, oldest first.
func (s *Store) DuePushJobs(now time.Time, limit int) ([]PushJob, error) {
	rows, err := s.db.Query(`SELECT id, subscription_json, bike_id, scan_token, attempts FROM push_jobs
		WHERE sent_at IS NULL AND due_at <= ? ORDER BY due_at LIMIT ?`, now.Unix(), limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []PushJob
	for rows.Next() {
		var j PushJob
		if err := rows.Scan(&j.ID, &j.SubscriptionJSON, &j.BikeID, &j.ScanToken, &j.Attempts); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

// DeletePushJob removes a job (sent, or its subscription is gone). Nothing
// about a delivered reminder is kept.
func (s *Store) DeletePushJob(id int64) error {
	_, err := s.db.Exec(`DELETE FROM push_jobs WHERE id = ?`, id)
	return err
}

func (s *Store) RetryPushJob(id int64, due time.Time) error {
	_, err := s.db.Exec(`UPDATE push_jobs SET attempts = attempts + 1, due_at = ? WHERE id = ?`, due.Unix(), id)
	return err
}

// PurgeStalePushJobs drops jobs whose scan token has expired anyway.
func (s *Store) PurgeStalePushJobs(olderThan time.Time) (int64, error) {
	res, err := s.db.Exec(`DELETE FROM push_jobs WHERE due_at < ?`, olderThan.Unix())
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}
