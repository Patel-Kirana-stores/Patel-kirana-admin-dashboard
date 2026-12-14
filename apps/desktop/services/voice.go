package services

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

// Voice rules the UI explains.
const (
	RuleVoiceNotInstalled = "voice_not_installed"
	RuleVoiceDamaged      = "voice_damaged"
	RuleVoiceNothing      = "voice_nothing_heard"
	RuleVoiceTooLong      = "voice_too_long"
)

// SpeechEngine turns audio into text on this laptop.
type SpeechEngine interface {
	Ready() bool
	Dir() string
	Transcribe(ctx context.Context, pcm []int16, prompt string) (string, error)
}

// CustomerLister lists customers for matching a spoken name.
type CustomerLister interface {
	List(q customers.Query) []customers.Row
}

// Voice turns a spoken entry into a filled-in khata entry (ADR 0011). It
// never saves: the person checks it and presses Enter.
type Voice struct {
	engine  SpeechEngine
	khata   CustomerLister
	session *Session
	log     *slog.Logger
}

// NewVoice returns the Voice service.
func NewVoice(engine SpeechEngine, khata CustomerLister, session *Session, log *slog.Logger) *Voice {
	return &Voice{engine: engine, khata: khata, session: session, log: log}
}

// VoiceStatus says whether voice entry can be used here.
type VoiceStatus struct {
	Ready  bool   `json:"ready"`
	Folder string `json:"folder"` // where the engine goes, for the owner
}

// Status reports whether the speech engine is installed.
func (v *Voice) Status() (VoiceStatus, error) {
	if _, err := v.session.Actor(); err != nil {
		return VoiceStatus{}, &Error{Code: CodeLocked, err: err}
	}
	return VoiceStatus{Ready: v.engine.Ready(), Folder: v.engine.Dir()}, nil
}

// HearForm is one spoken clip: 16 kHz mono 16-bit samples, little-endian,
// in base64.
type HearForm struct {
	Audio string `json:"audio"`
}

// VoiceResult is what was understood. CustomerID is set only when the name
// surely means one customer; otherwise Query goes in the search box.
type VoiceResult struct {
	Text       string `json:"text"`
	CustomerID string `json:"customerId"`
	Query      string `json:"query"`
	Amount     string `json:"amount"` // "50", "99.50" or ""
	Kind       string `json:"kind"`   // udhaar | received | ""
	Method     string `json:"method"` // cash | upi | ""
}

// promptNames is how many customers' names the engine is told to expect.
const promptNames = 40

// Hear understands one spoken entry.
func (v *Voice) Hear(ctx context.Context, f HearForm) (VoiceResult, error) {
	if _, err := v.session.Actor(); err != nil {
		return VoiceResult{}, &Error{Code: CodeLocked, err: err}
	}
	raw, err := base64.StdEncoding.DecodeString(f.Audio)
	if err != nil || len(raw)%2 != 0 {
		return VoiceResult{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "audio", Code: "invalid"}}}
	}
	pcm := make([]int16, len(raw)/2)
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(raw[2*i:])) //nolint:gosec // reinterpreting sample bits
	}
	rows := v.khata.List(customers.Query{Filter: customers.FilterAll, Sort: customers.SortRecent})
	cands := make([]voice.Candidate, len(rows))
	names := make([]string, 0, promptNames)
	for i := range rows {
		cands[i] = voice.Candidate{ID: rows[i].ID.String(), Name: rows[i].Name}
		if i < promptNames {
			names = append(names, rows[i].Name)
		}
	}
	// Example lines teach the engine to write names in English letters and
	// amounts in digits; the names make them easier to catch.
	prompt := "Ramesh Kumar 50 udhaar. Sunita 200 UPI jama. Cash. " + strings.Join(names, ", ") + "."
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	start := time.Now()
	text, err := v.engine.Transcribe(ctx, pcm, prompt)
	if err != nil {
		return VoiceResult{}, v.fail(ctx, err)
	}
	if strings.TrimSpace(text) == "" {
		return VoiceResult{}, &Error{Code: CodeRule, Rule: RuleVoiceNothing}
	}
	h := voice.Parse(text)
	out := VoiceResult{Text: text, Query: h.Name, Kind: string(h.Kind), Method: string(h.Method)}
	if h.Rupees > 0 {
		out.Amount = strconv.FormatFloat(h.Rupees, 'f', -1, 64)
		if strings.Contains(out.Amount, ".") {
			out.Amount = strconv.FormatFloat(h.Rupees, 'f', 2, 64)
		}
	}
	if c, ok := voice.Pick(voice.Match(h.Name, cands)); ok {
		out.CustomerID = c.ID
	}
	// The transcript names a customer and an amount: log only how it went.
	v.log.InfoContext(ctx, "voice heard", "ms", time.Since(start).Milliseconds(),
		"matched", out.CustomerID != "", "amount", out.Amount != "", "kind", out.Kind)
	return out, nil
}

func (v *Voice) fail(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, voice.ErrNotInstalled):
		return &Error{Code: CodeRule, Rule: RuleVoiceNotInstalled, err: err}
	case errors.Is(err, voice.ErrDamaged):
		v.log.WarnContext(ctx, "speech model checksum mismatch")
		return &Error{Code: CodeRule, Rule: RuleVoiceDamaged, err: err}
	case errors.Is(err, voice.ErrTooShort):
		return &Error{Code: CodeRule, Rule: RuleVoiceNothing, err: err}
	case errors.Is(err, voice.ErrTooLong):
		return &Error{Code: CodeRule, Rule: RuleVoiceTooLong, err: err}
	}
	return internalErr(ctx, v.log, "transcribe", err)
}
