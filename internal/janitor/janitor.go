// Package janitor deletes data once its retention period is over.
package janitor

import (
	"context"
	"log"
	"time"

	"bicing-status/internal/ratelimit"
	"bicing-status/internal/store"
)

type Janitor struct {
	Store     *store.Store
	Limiter   *ratelimit.Limiter // optional
	Now       func() time.Time
	Retention store.Retention
	Interval  time.Duration
}

// Run cleans up once at startup, then every Interval (default 1 h).
func (j *Janitor) Run(ctx context.Context) {
	if j.Interval <= 0 {
		j.Interval = time.Hour
	}
	t := time.NewTicker(j.Interval)
	defer t.Stop()
	for {
		j.RunOnce()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (j *Janitor) RunOnce() {
	res, err := j.Store.Cleanup(j.Now(), j.Retention)
	if err != nil {
		log.Printf("cleanup: %v", err)
		return
	}
	j.Limiter.Sweep(time.Hour)
	if res != (store.CleanupResult{}) {
		log.Printf("cleanup: removed tokens=%d guards=%d reports=%d drops=%d push_jobs=%d",
			res.Tokens, res.Guards, res.Reports, res.Drops, res.PushJobs)
	}
}
