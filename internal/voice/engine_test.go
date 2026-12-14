package voice

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWAV_Header(t *testing.T) {
	t.Parallel()
	w := WAV([]int16{1, -1, 300})
	if !bytes.HasPrefix(w, []byte("RIFF")) || string(w[8:16]) != "WAVEfmt " || string(w[36:40]) != "data" {
		t.Fatalf("header = %q", w[:44])
	}
	if n := binary.LittleEndian.Uint32(w[40:44]); n != 6 || len(w) != 50 {
		t.Errorf("data size %d, file %d", n, len(w))
	}
	if r := binary.LittleEndian.Uint32(w[24:28]); r != SampleRate {
		t.Errorf("rate = %d", r)
	}
}

func TestClean(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		" Ramesh Kumar, 50 rupees udhaar.\n":               "Ramesh Kumar, 50 rupees udhaar.",
		"[BLANK_AUDIO]\n":                                  "",
		" Sunita 200 UPI. Sunita 200 UPI. Sunita 200 UPI.": "Sunita 200 UPI.",
		"Gurpreet 1200,\n Cash jama.":                      "Gurpreet 1200, Cash jama.",
		"Ramesh 50 udhaar. ramesh 50 udhaar. Sunita 20.":   "Ramesh 50 udhaar. Sunita 20.",
	} {
		if got := clean(in); got != want {
			t.Errorf("clean(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAudioCtx(t *testing.T) {
	t.Parallel()
	for samples, want := range map[int]int{0: 384, SampleRate * 3: 384, SampleRate * 10: 628, SampleRate * 60: 1500} {
		if got := audioCtx(samples); got != want {
			t.Errorf("audioCtx(%d) = %d, want %d", samples, got, want)
		}
	}
}

func TestEngine_RefusesBeforeRunning(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	e := NewEngine(dir, "hi")
	ctx := context.Background()
	if e.Ready() || e.Dir() != dir {
		t.Fatal("empty folder should not be ready")
	}
	if _, err := e.Transcribe(ctx, make([]int16, SampleRate), ""); !errors.Is(err, ErrNotInstalled) {
		t.Errorf("not installed: %v", err)
	}
	for _, f := range []string{EngineFile, ModelFile} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("not the real file"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if !e.Ready() {
		t.Fatal("files in place: want ready")
	}
	if _, err := e.Transcribe(ctx, make([]int16, 100), ""); !errors.Is(err, ErrTooShort) {
		t.Errorf("short: %v", err)
	}
	if _, err := e.Transcribe(ctx, make([]int16, SampleRate*(MaxSeconds+1)), ""); !errors.Is(err, ErrTooLong) {
		t.Errorf("long: %v", err)
	}
	// A swapped model is never run.
	if _, err := e.Transcribe(ctx, make([]int16, SampleRate), ""); !errors.Is(err, ErrDamaged) {
		t.Errorf("damaged: %v", err)
	}
}

// TestEngine_Real runs the real engine on a recorded clip when one is set up:
// PKS_VOICE_DIR (the voice folder) and PKS_VOICE_CLIP (a 16 kHz mono WAV).
func TestEngine_Real(t *testing.T) {
	dir, clip := os.Getenv("PKS_VOICE_DIR"), os.Getenv("PKS_VOICE_CLIP")
	if dir == "" || clip == "" {
		t.Skip("PKS_VOICE_DIR and PKS_VOICE_CLIP not set")
	}
	raw, err := os.ReadFile(clip) //nolint:gosec // a test file the developer names
	if err != nil {
		t.Fatal(err)
	}
	pcm := make([]int16, (len(raw)-44)/2)
	if err := binary.Read(bytes.NewReader(raw[44:]), binary.LittleEndian, pcm); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	start := time.Now()
	text, err := NewEngine(dir, "hi").Transcribe(ctx, pcm, "Ramesh Kumar 50 udhaar. Sunita 200 UPI jama. Ramesh Kumar, Sunita Sharma.")
	if err != nil {
		t.Fatal(err)
	}
	h := Parse(text)
	t.Logf("%v: %q → %+v", time.Since(start).Round(time.Millisecond), text, h)
	if h.Rupees == 0 || h.Name == "" {
		t.Errorf("heard %q: no name or amount", text)
	}
}
