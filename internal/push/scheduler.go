package push

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/url"
	"time"

	"bicing-status/internal/store"
)

const (
	maxAttempts  = 3
	retryBackoff = time.Minute
	staleAfter   = 2 * time.Hour // beyond this the scan token is dead, a reminder is useless
	batchSize    = 50
)

// Scheduler delivers due reminders. Jobs live in SQLite, so pending
// reminders survive a restart.
type Scheduler struct {
	Store    *store.Store
	Sender   Sender
	Now      func() time.Time
	Interval time.Duration
}

// Payload is what the service worker receives (encrypted end to end).
// Text is chosen by the service worker so it can follow the browser language.
type Payload struct {
	BikeID string `json:"bike_id"`
	URL    string `json:"url"`
}

func (s *Scheduler) Run(ctx context.Context) {
	if s.Interval <= 0 {
		s.Interval = 30 * time.Second
	}
	t := time.NewTicker(s.Interval)
	defer t.Stop()
	for {
		s.RunOnce(ctx)
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// RunOnce processes every job that is due now.
func (s *Scheduler) RunOnce(ctx context.Context) {
	now := s.Now()
	if _, err := s.Store.PurgeStalePushJobs(now.Add(-staleAfter)); err != nil {
		log.Printf("push: purge: %v", err)
	}
	jobs, err := s.Store.DuePushJobs(now, batchSize)
	if err != nil {
		log.Printf("push: list due jobs: %v", err)
		return
	}
	for _, j := range jobs {
		if ctx.Err() != nil {
			return
		}
		s.deliver(ctx, j, now)
	}
}

func (s *Scheduler) deliver(ctx context.Context, j store.PushJob, now time.Time) {
	body, _ := json.Marshal(Payload{
		BikeID: j.BikeID,
		URL:    "/report/" + url.PathEscape(j.BikeID) + "?t=" + url.QueryEscape(j.ScanToken),
	})
	err := s.Sender.Send(ctx, j.SubscriptionJSON, body)
	switch {
	case err == nil:
		s.must(s.Store.DeletePushJob(j.ID))
	case errors.Is(err, ErrGone):
		log.Printf("push: subscription gone (job %d), dropping", j.ID)
		s.must(s.Store.DeletePushJob(j.ID))
	case j.Attempts+1 >= maxAttempts:
		log.Printf("push: giving up on job %d: %v", j.ID, err)
		s.must(s.Store.DeletePushJob(j.ID))
	default:
		log.Printf("push: job %d failed (attempt %d): %v", j.ID, j.Attempts+1, err)
		s.must(s.Store.RetryPushJob(j.ID, now.Add(retryBackoff)))
	}
}

func (s *Scheduler) must(err error) {
	if err != nil {
		log.Printf("push: store: %v", err)
	}
}
