package voice

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf16"
)

// WakePhrase starts voice entry hands-free (ADR 0013): the shop's
// initials, said as letters. Windows' offline recogniser caught "P K S" at
// 0.95 in tests without firing on shop talk; "Okay Khata", the first
// choice, missed an Indian accent at the counter and still works too.
const WakePhrase = "PKS"

// MinWakeConfidence is how sure the recogniser must be: below the 0.8 the
// test voices reached, for accents, and above "be kiss" (0.71).
const MinWakeConfidence = 0.75

// wakeScript listens with System.Speech (en-US, offline, in Windows) for
// the wake phrase only, and prints "wake <confidence>". It stops by itself
// when the app is gone, so it never keeps the microphone after a crash.
const wakeScript = `$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Speech
$r = New-Object System.Speech.Recognition.SpeechRecognitionEngine([Globalization.CultureInfo]'en-US')
$c = New-Object System.Speech.Recognition.Choices
$c.Add('p k s'); $c.Add('pks'); $c.Add('okay khata'); $c.Add('ok khata')
$r.LoadGrammar((New-Object System.Speech.Recognition.Grammar((New-Object System.Speech.Recognition.GrammarBuilder($c)))))
$r.SetInputToDefaultAudioDevice()
[Console]::Out.WriteLine('ready'); [Console]::Out.Flush()
while (Get-Process -Id %d -ErrorAction SilentlyContinue) {
  $res = $r.Recognize([TimeSpan]::FromSeconds(3))
  if ($res) { [Console]::Out.WriteLine('wake ' + $res.Confidence.ToString([Globalization.CultureInfo]::InvariantCulture)); [Console]::Out.Flush() }
}`

// Wake runs the wake-phrase listener while it is switched on. What it
// hears never leaves the laptop and is not kept.
type Wake struct {
	heard   func()
	log     *slog.Logger
	command func(ctx context.Context) *exec.Cmd

	mu      sync.Mutex
	on      bool
	changed chan struct{}
}

// NewWake calls heard each time the wake phrase is said.
func NewWake(heard func(), log *slog.Logger) *Wake {
	return &Wake{heard: heard, log: log, command: powershell, changed: make(chan struct{}, 1)}
}

func powershell(ctx context.Context) *exec.Cmd {
	script := fmt.Sprintf(wakeScript, os.Getpid())
	b := make([]byte, 0, 2*len(script))
	for _, r := range utf16.Encode([]rune(script)) {
		b = binary.LittleEndian.AppendUint16(b, r)
	}
	// A fixed program, and a script built from a constant and our own PID.
	cmd := exec.CommandContext(ctx, "powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", //nolint:gosec // see above
		"-ExecutionPolicy", "Bypass", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	hide(cmd)
	return cmd
}

// Set switches listening on or off.
func (w *Wake) Set(on bool) {
	w.mu.Lock()
	changed := w.on != on
	w.on = on
	w.mu.Unlock()
	if changed {
		select {
		case w.changed <- struct{}{}:
		default:
		}
	}
}

// On reports whether listening is switched on.
func (w *Wake) On() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.on
}

// Run listens while switched on, restarting the listener if it stops
// (1 s, doubling to 1 min), until ctx ends.
func (w *Wake) Run(ctx context.Context, after func(time.Duration) <-chan time.Time) {
	wait := time.Second
	for ctx.Err() == nil {
		if !w.On() {
			select {
			case <-ctx.Done():
				return
			case <-w.changed:
			}
			continue
		}
		lctx, cancel := context.WithCancel(ctx)
		done := make(chan error, 1)
		go func() { done <- w.listen(lctx) }()
		select {
		case <-ctx.Done():
			stopListener(cancel, done)
			return
		case <-w.changed:
			stopListener(cancel, done)
			wait = time.Second
			continue
		case err := <-done:
			cancel()
			w.log.Warn("wake listener stopped", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-w.changed:
		case <-after(wait):
		}
		wait = min(2*wait, time.Minute)
	}
}

// stopListener stops a running listener and waits for it. Its error only
// says it was stopped, which is what was asked.
func stopListener(cancel context.CancelFunc, done <-chan error) {
	cancel()
	if err := <-done; err != nil {
		return
	}
}

// listen runs the listener once and reports each wake.
func (w *Wake) listen(ctx context.Context) error {
	cmd := w.command(ctx)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return fmt.Errorf("wake listener output: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start wake listener: %w", err)
	}
	sc := bufio.NewScanner(out)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "ready" {
			w.log.Info("wake listener ready")
			continue
		}
		conf, ok := strings.CutPrefix(line, "wake ")
		if !ok {
			continue
		}
		c, err := strconv.ParseFloat(conf, 64)
		if err != nil {
			continue
		}
		// Only how sure it was: what was said is never logged.
		w.log.Info("wake phrase", "confidence", math.Round(c*100)/100, "taken", c >= MinWakeConfidence)
		if c >= MinWakeConfidence {
			w.heard()
		}
	}
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("wake listener: %w", err)
	}
	return fmt.Errorf("wake listener: ended")
}
