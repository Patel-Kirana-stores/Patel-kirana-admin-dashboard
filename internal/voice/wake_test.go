package voice

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestWakeHelper stands in for the PowerShell listener: it prints what
// PKS_WAKE_LINES holds, then waits or ends.
func TestWakeHelper(t *testing.T) {
	lines, ok := os.LookupEnv("PKS_WAKE_LINES")
	if !ok {
		t.Skip("helper process only")
	}
	for _, l := range strings.Split(lines, ";") {
		fmt.Println(l)
	}
	if os.Getenv("PKS_WAKE_STAY") == "1" {
		time.Sleep(time.Minute)
	}
	os.Exit(0)
}

func fakeListener(lines string, stay bool) func(ctx context.Context) *exec.Cmd {
	return func(ctx context.Context) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestWakeHelper$") //nolint:gosec // the test binary itself
		cmd.Env = append(os.Environ(), "PKS_WAKE_LINES="+lines)
		if stay {
			cmd.Env = append(cmd.Env, "PKS_WAKE_STAY=1")
		}
		return cmd
	}
}

func TestWake_HearsOnlySureWakes(t *testing.T) {
	t.Parallel()
	var n atomic.Int32
	got := make(chan struct{}, 4)
	w := NewWake(func() { n.Add(1); got <- struct{}{} }, slog.New(slog.DiscardHandler))
	w.command = fakeListener("ready;wake 0.95;wake 0.42;noise;wake 0.81", true)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx, time.After); close(done) }()
	w.Set(true)
	for range 2 {
		select {
		case <-got:
		case <-time.After(20 * time.Second):
			t.Fatal("no wake heard")
		}
	}
	if !w.On() {
		t.Error("want on")
	}
	w.Set(false)
	w.Set(false)
	cancel()
	<-done
	if n.Load() != 2 {
		t.Errorf("wakes = %d, want 2 (0.95 and 0.81, not 0.42)", n.Load())
	}
}

func TestWake_RestartsAStoppedListener(t *testing.T) {
	t.Parallel()
	w := NewWake(func() {}, slog.New(slog.DiscardHandler))
	w.command = fakeListener("ready", false) // ends at once
	waits := make(chan time.Duration, 16)
	after := func(d time.Duration) <-chan time.Time {
		select {
		case waits <- d:
		default:
		}
		c := make(chan time.Time, 1)
		c <- time.Time{}
		return c
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	w.Set(true)
	go func() { w.Run(ctx, after); close(done) }()
	var got []time.Duration
	for len(got) < 2 {
		select {
		case d := <-waits:
			got = append(got, d)
		case <-time.After(20 * time.Second):
			t.Fatal("listener not restarted")
		}
	}
	cancel()
	<-done
	if got[0] != time.Second || got[1] != 2*time.Second {
		t.Errorf("waits %v, want 1s then 2s", got)
	}
}

func TestWake_FailsToStart(t *testing.T) {
	t.Parallel()
	w := NewWake(func() {}, slog.New(slog.DiscardHandler))
	w.command = func(ctx context.Context) *exec.Cmd { return exec.CommandContext(ctx, "pks-no-such-program") }
	if err := w.listen(context.Background()); err == nil {
		t.Error("want an error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	w.Run(ctx, time.After) // ends at once
}

func TestPowershell_ScriptNamesThisProcess(t *testing.T) {
	t.Parallel()
	cmd := powershell(context.Background())
	if !strings.HasSuffix(cmd.Path, "powershell.exe") && cmd.Args[0] != "powershell.exe" {
		t.Errorf("command = %v", cmd.Args[0])
	}
	if cmd.Args[len(cmd.Args)-2] != "-EncodedCommand" {
		t.Errorf("args = %v", cmd.Args)
	}
}

// TestWake_RealListener starts Windows' listener when PKS_WAKE_REAL=1, waits
// until it is ready, then stops it.
func TestWake_RealListener(t *testing.T) {
	if os.Getenv("PKS_WAKE_REAL") != "1" {
		t.Skip("set PKS_WAKE_REAL=1 to start the real listener")
	}
	var logs strings.Builder
	var mu sync.Mutex
	w := NewWake(func() {}, slog.New(slog.NewTextHandler(writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return logs.Write(p)
	}), nil)))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { w.Run(ctx, time.After); close(done) }()
	w.Set(true)
	deadline := time.Now().Add(30 * time.Second)
	for {
		mu.Lock()
		ready := strings.Contains(logs.String(), "wake listener ready")
		mu.Unlock()
		if ready {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("listener never ready: %s", logs.String())
		}
		time.Sleep(100 * time.Millisecond) //nolint:forbidigo // polling a real process with a deadline
	}
	cancel()
	<-done
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }
