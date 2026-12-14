package sync

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	stdsync "sync"
	"time"
)

// Retry timing (AGENTS.md §8.4).
const (
	Interval   = 5 * time.Second
	FirstRetry = time.Second
	MaxRetry   = 5 * time.Minute
)

// Status is what the sync badge shows.
type Status struct {
	Connected bool
	LastSync  time.Time // zero until the first successful push
	Failing   bool      // the last attempt couldn't reach the cloud
	Problems  int       // operations the cloud refused, in the last push
}

// Worker pushes the outbox to the cloud in the background. It is the only
// code on the laptop that talks to the cloud (AGENTS.md §4 rule 4).
type Worker struct {
	outbox Outbox
	cloud  func() Cloud // nil while sync isn't set up
	now    func() time.Time
	log    *slog.Logger

	mu     stdsync.Mutex
	status Status
	wake   chan struct{}
}

// NewWorker returns a worker. cloud is asked for the current connection on
// every round, so connecting later needs no restart.
func NewWorker(outbox Outbox, cloud func() Cloud, now func() time.Time, log *slog.Logger) *Worker {
	return &Worker{outbox: outbox, cloud: cloud, now: now, log: log, wake: make(chan struct{}, 1)}
}

// Status returns the latest state.
func (w *Worker) Status() Status {
	w.mu.Lock()
	defer w.mu.Unlock()
	s := w.status
	s.Connected = w.cloud() != nil
	return s
}

// Wake asks the worker to push now, for example right after connecting.
func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// Once pushes every pending operation, a batch at a time, and returns how
// many the cloud accepted.
func (w *Worker) Once(ctx context.Context) (int, error) {
	cloud := w.cloud()
	if cloud == nil {
		return 0, ErrNoCloud
	}
	sent, problems := 0, 0
	for {
		ops, err := w.outbox.Pending(ctx, MaxBatch)
		if err != nil {
			return sent, fmt.Errorf("read outbox: %w", err)
		}
		if len(ops) == 0 {
			break
		}
		acks, err := cloud.Push(ctx, ops)
		if err != nil {
			w.fail()
			return sent, fmt.Errorf("push %d ops: %w", len(ops), err)
		}
		if len(acks) != len(ops) {
			w.fail()
			return sent, ErrShortAck
		}
		if err := w.outbox.Acknowledge(ctx, acks, w.now()); err != nil {
			return sent, fmt.Errorf("record acks: %w", err)
		}
		batchProblems := 0
		for i := range acks {
			if acks[i].Problem != "" {
				batchProblems++
			}
		}
		sent += len(acks) - batchProblems
		problems = batchProblems
		if batchProblems > 0 || len(ops) < MaxBatch {
			// Refused rows stay pending; don't loop over them again now.
			break
		}
	}
	w.mu.Lock()
	w.status.LastSync, w.status.Failing, w.status.Problems = w.now(), false, problems
	w.mu.Unlock()
	return sent, nil
}

func (w *Worker) fail() {
	w.mu.Lock()
	w.status.Failing = true
	w.mu.Unlock()
}

// Run pushes every Interval, or sooner when woken, backing off with jitter
// while the cloud can't be reached, until ctx ends.
func (w *Worker) Run(ctx context.Context, after func(time.Duration) <-chan time.Time) {
	retry := FirstRetry
	for {
		wait := Interval
		sent, err := w.Once(ctx)
		switch {
		case err == nil:
			retry = FirstRetry
			if sent > 0 {
				w.log.Info("sync pushed", "ops", sent)
			}
		case ctx.Err() != nil:
			return
		case err != ErrNoCloud: //nolint:errorlint // sentinel returned unwrapped by Once
			w.log.Warn("sync failed", "err", err, "retry_in", retry.String())
			wait = retry + time.Duration(rand.Int64N(int64(retry/2)+1)) //nolint:gosec // jitter, not security
			retry = min(retry*2, MaxRetry)
		}
		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		case <-after(wait):
		}
	}
}
