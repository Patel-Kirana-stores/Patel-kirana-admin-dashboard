package voice

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

// The speech engine's files (ADR 0011), checked before first use so a
// swapped or damaged file is never run.
const (
	EngineFile = "whisper-cli.exe"
	ModelFile  = "ggml-large-v3-turbo-q8_0.bin"
	ModelSHA   = "317eb69c11673c9de1e1f0d459b253999804ec71ac4c23c17ecf5fbe24e259a1"
	// SampleRate is what the engine listens at: 16 kHz mono, 16-bit.
	SampleRate = 16000
	// MaxSeconds caps one clip: enough for several entries, and the most
	// whisper reads in one go.
	MaxSeconds = 30
)

// Errors the UI explains.
var (
	ErrNotInstalled = errors.New("voice: speech engine not installed")
	ErrDamaged      = errors.New("voice: speech model damaged")
	ErrTooShort     = errors.New("voice: nothing said")
	ErrTooLong      = errors.New("voice: clip too long")
)

// Engine runs whisper.cpp from a folder on this laptop. Nothing leaves the
// laptop.
type Engine struct {
	dir     string
	lang    string
	threads int

	mu       sync.Mutex
	verified bool
}

// NewEngine uses the engine in dir, listening for lang ("hi", "mr", "en",
// or "auto").
func NewEngine(dir, lang string) *Engine {
	return &Engine{dir: dir, lang: lang, threads: max(1, min(runtime.NumCPU(), 8))}
}

// Dir is where the engine is looked for.
func (e *Engine) Dir() string { return e.dir }

// Ready reports whether the engine and model are in place.
func (e *Engine) Ready() bool {
	for _, f := range []string{EngineFile, ModelFile} {
		st, err := os.Stat(filepath.Join(e.dir, f)) //nolint:gosec // dir is the app's own folder, not user input
		if err != nil || st.Size() == 0 {
			return false
		}
	}
	return true
}

// Warm checks the model while the person is still speaking, so the first
// clip doesn't wait for it. It also pulls the model into the disk cache.
func (e *Engine) Warm() error {
	if !e.Ready() {
		return ErrNotInstalled
	}
	return e.verify()
}

// verify checks the model's SHA-256 once per run of the app.
func (e *Engine) verify() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.verified {
		return nil
	}
	f, err := os.Open(filepath.Join(e.dir, ModelFile)) //nolint:gosec // dir is the app's own folder, not user input
	if err != nil {
		return ErrNotInstalled
	}
	defer f.Close() //nolint:errcheck // read only
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return fmt.Errorf("read model: %w", err)
	}
	if hex.EncodeToString(h.Sum(nil)) != ModelSHA {
		return ErrDamaged
	}
	e.verified = true
	return nil
}

// Transcribe writes what was said in pcm (16 kHz mono samples). prompt
// lists words to expect, such as customer names.
func (e *Engine) Transcribe(ctx context.Context, pcm []int16, prompt string) (string, error) {
	switch {
	case !e.Ready():
		return "", ErrNotInstalled
	case len(pcm) < SampleRate/4:
		return "", ErrTooShort
	case len(pcm) > SampleRate*MaxSeconds:
		return "", ErrTooLong
	}
	if err := e.verify(); err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "pks-voice-*.wav")
	if err != nil {
		return "", fmt.Errorf("temp clip: %w", err)
	}
	defer os.Remove(tmp.Name()) //nolint:errcheck // best effort; it is in the temp folder
	if _, err := tmp.Write(WAV(pcm)); err != nil {
		_ = tmp.Close() //nolint:errcheck // the write error matters more
		return "", fmt.Errorf("write clip: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return "", fmt.Errorf("close clip: %w", err)
	}
	args := []string{
		"-m", filepath.Join(e.dir, ModelFile), "-f", tmp.Name(),
		"-l", e.lang, "-t", fmt.Sprint(e.threads), "-nt", "-np", "-fa",
		"-ac", fmt.Sprint(audioCtx(len(pcm))), "--prompt", prompt,
	}
	cmd := exec.CommandContext(ctx, filepath.Join(e.dir, EngineFile), args...) //nolint:gosec // our own engine, args are not shell-parsed
	cmd.Dir = e.dir
	hide(cmd)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("speech engine: %w: %s", err, tail(errOut.String()))
	}
	return clean(out.String()), nil
}

// audioCtx sizes the engine's look at the audio to the clip: the model
// expects 30 s (1500 frames, 50 a second), and reading a short clip as
// short is several times faster. Below 384 frames it starts repeating
// itself, so that is the floor.
func audioCtx(samples int) int {
	frames := samples*50/SampleRate + 128
	return min(max(frames, 384), 1500)
}

// clean joins the engine's lines, drops its markers ("[BLANK_AUDIO]") and
// any sentence it repeated.
func clean(s string) string {
	var parts []string
	seen := map[string]bool{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			continue
		}
		for _, sentence := range strings.SplitAfter(line, ". ") {
			sentence = strings.TrimSpace(sentence)
			key := strings.ToLower(strings.TrimRight(sentence, ". "))
			if sentence == "" || seen[key] {
				continue
			}
			seen[key] = true
			parts = append(parts, sentence)
		}
	}
	return strings.Join(parts, " ")
}

func tail(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 300 {
		s = s[len(s)-300:]
	}
	return s
}

// WAV wraps 16 kHz mono 16-bit samples in a WAV header.
func WAV(pcm []int16) []byte {
	var b bytes.Buffer
	n := uint32(min(len(pcm), SampleRate*MaxSeconds) * 2) //nolint:gosec // capped far below 4 GB
	pcm = pcm[:n/2]
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, 36+n) //nolint:errcheck // bytes.Buffer never fails
	b.WriteString("WAVEfmt ")
	for _, v := range []any{uint32(16), uint16(1), uint16(1), uint32(SampleRate), uint32(SampleRate * 2), uint16(2), uint16(16)} {
		_ = binary.Write(&b, binary.LittleEndian, v) //nolint:errcheck // bytes.Buffer never fails
	}
	b.WriteString("data")
	_ = binary.Write(&b, binary.LittleEndian, n)   //nolint:errcheck // bytes.Buffer never fails
	_ = binary.Write(&b, binary.LittleEndian, pcm) //nolint:errcheck // bytes.Buffer never fails
	return b.Bytes()
}
