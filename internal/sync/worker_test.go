package sync

import (
	"context"
	"errors"
	"io"
	"log/slog"
	stdsync "sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
)

var t0 = time.Date(2026, 12, 13, 9, 0, 0, 0, time.UTC)

type fakeOutbox struct {
	mu      stdsync.Mutex
	ops     []PendingOp
	acked   []Ack
	readErr error
	ackErr  error
}

func (f *fakeOutbox) Pending(_ context.Context, limit int) ([]PendingOp, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.readErr != nil {
		return nil, f.readErr
	}
	var out []PendingOp
	for _, op := range f.ops {
		if len(out) < limit {
			out = append(out, op)
		}
	}
	return out, nil
}

func (f *fakeOutbox) Acknowledge(_ context.Context, acks []Ack, _ time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ackErr != nil {
		return f.ackErr
	}
	f.acked = append(f.acked, acks...)
	done := map[ids.OpID]bool{}
	for _, a := range acks {
		if a.Problem == "" {
			done[a.ID] = true
		}
	}
	kept := f.ops[:0]
	for _, op := range f.ops {
		if !done[op.ID] {
			kept = append(kept, op)
		}
	}
	f.ops = kept
	return nil
}

type fakeCloud struct {
	pushes  int
	err     error
	short   bool
	problem ids.OpID
}

func (c *fakeCloud) Push(_ context.Context, ops []PendingOp) ([]Ack, error) {
	c.pushes++
	if c.err != nil {
		return nil, c.err
	}
	if c.short {
		return nil, nil
	}
	acks := make([]Ack, len(ops))
	for i, op := range ops {
		acks[i] = Ack{ID: op.ID, Entity: op.Entity, EntityID: op.EntityID}
		if op.ID == c.problem {
			acks[i].Problem = "not valid"
		}
	}
	return acks, nil
}

func ops(n int) []PendingOp {
	out := make([]PendingOp, n)
	for i := range out {
		id, _ := ids.New[ids.OpID]() //nolint:errcheck // never fails in tests
		out[i] = PendingOp{ID: id, Entity: EntityLedgerEntry, Op: OpInsert}
	}
	return out
}

func quiet() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func worker(o *fakeOutbox, c Cloud) *Worker {
	return NewWorker(o, func() Cloud { return c }, func() time.Time { return t0 }, quiet())
}

func TestOnce_PushesEverythingInBatches(t *testing.T) {
	t.Parallel()
	o := &fakeOutbox{ops: ops(MaxBatch*2 + 5)}
	c := &fakeCloud{}
	w := worker(o, c)
	sent, err := w.Once(context.Background())
	if err != nil || sent != MaxBatch*2+5 || c.pushes != 3 || len(o.ops) != 0 {
		t.Fatalf("sent %d err %v pushes %d left %d", sent, err, c.pushes, len(o.ops))
	}
	st := w.Status()
	if !st.Connected || st.Failing || !st.LastSync.Equal(t0) || st.Problems != 0 {
		t.Errorf("status %+v", st)
	}
}

func TestOnce_KeepsRefusedRowsAndStops(t *testing.T) {
	t.Parallel()
	all := ops(MaxBatch)
	o := &fakeOutbox{ops: append([]PendingOp{}, all...)}
	c := &fakeCloud{problem: all[3].ID}
	w := worker(o, c)
	sent, err := w.Once(context.Background())
	if err != nil || sent != MaxBatch-1 || c.pushes != 1 {
		t.Fatalf("sent %d err %v pushes %d", sent, err, c.pushes)
	}
	if len(o.ops) != 1 || o.ops[0].ID != all[3].ID {
		t.Errorf("refused row should stay pending: %v", o.ops)
	}
	if w.Status().Problems != 1 {
		t.Errorf("problems = %d", w.Status().Problems)
	}
}

func TestOnce_NothingToDo(t *testing.T) {
	t.Parallel()
	c := &fakeCloud{}
	sent, err := worker(&fakeOutbox{}, c).Once(context.Background())
	if err != nil || sent != 0 || c.pushes != 0 {
		t.Errorf("sent %d err %v pushes %d", sent, err, c.pushes)
	}
}

func TestOnce_Errors(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	tests := []struct {
		name    string
		outbox  *fakeOutbox
		cloud   Cloud
		want    error
		failing bool
	}{
		{"no cloud", &fakeOutbox{ops: ops(1)}, nil, ErrNoCloud, false},
		{"outbox unreadable", &fakeOutbox{readErr: boom}, &fakeCloud{}, boom, false},
		{"cloud unreachable", &fakeOutbox{ops: ops(1)}, &fakeCloud{err: boom}, boom, true},
		{"cloud answers short", &fakeOutbox{ops: ops(2)}, &fakeCloud{short: true}, ErrShortAck, true},
		{"acks not recorded", &fakeOutbox{ops: ops(1), ackErr: boom}, &fakeCloud{}, boom, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cloud := func() Cloud { return tc.cloud }
			if tc.cloud == nil {
				cloud = func() Cloud { return nil }
			}
			w := NewWorker(tc.outbox, cloud, func() time.Time { return t0 }, quiet())
			_, err := w.Once(context.Background())
			if !errors.Is(err, tc.want) {
				t.Errorf("err = %v, want %v", err, tc.want)
			}
			if w.Status().Failing != tc.failing {
				t.Errorf("failing = %v", w.Status().Failing)
			}
		})
	}
}

func TestRun_RetriesWithBackoffAndStopsOnCancel(t *testing.T) {
	t.Parallel()
	o := &fakeOutbox{ops: ops(1)}
	c := &fakeCloud{err: errors.New("offline")}
	w := worker(o, c)
	ctx, cancel := context.WithCancel(context.Background())
	waits := make(chan time.Duration, 10)
	after := func(d time.Duration) <-chan time.Time {
		waits <- d
		ch := make(chan time.Time, 1)
		ch <- t0
		if len(waits) == 4 {
			cancel()
		}
		return ch
	}
	done := make(chan struct{})
	go func() { w.Run(ctx, after); close(done) }()
	<-done
	var got []time.Duration
	for len(waits) > 0 {
		got = append(got, <-waits)
	}
	if len(got) < 3 || got[0] < FirstRetry || got[1] < 2*FirstRetry || got[2] < 4*FirstRetry {
		t.Errorf("waits %v should double from %v", got, FirstRetry)
	}
}

func TestRun_WakesAndWaitsTheIntervalWhenHealthy(t *testing.T) {
	t.Parallel()
	o := &fakeOutbox{ops: ops(1)}
	c := &fakeCloud{}
	w := worker(o, c)
	ctx, cancel := context.WithCancel(context.Background())
	waits := make(chan time.Duration, 10)
	never := make(chan time.Time)
	after := func(d time.Duration) <-chan time.Time {
		waits <- d
		if len(waits) == 1 {
			w.Wake()
			w.Wake() // a second wake while one is waiting is dropped
		} else {
			cancel()
		}
		return never
	}
	done := make(chan struct{})
	go func() { w.Run(ctx, after); close(done) }()
	<-done
	if d := <-waits; d != Interval {
		t.Errorf("healthy wait = %v, want %v", d, Interval)
	}
	if c.pushes != 1 {
		t.Errorf("pushes = %d", c.pushes)
	}
}

func TestRun_StopsWhenCancelledDuringPush(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w := worker(&fakeOutbox{ops: ops(1)}, &fakeCloud{err: context.Canceled})
	w.Run(ctx, func(time.Duration) <-chan time.Time { t.Error("should not wait"); return nil })
}

func TestRun_IdleWithoutCloud(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	w := NewWorker(&fakeOutbox{}, func() Cloud { return nil }, time.Now, quiet())
	var got time.Duration
	w.Run(ctx, func(d time.Duration) <-chan time.Time { got = d; cancel(); return make(chan time.Time) })
	if got != Interval {
		t.Errorf("wait = %v", got)
	}
}
