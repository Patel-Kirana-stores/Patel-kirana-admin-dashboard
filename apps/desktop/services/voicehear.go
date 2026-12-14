package services

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

// HearForm is one spoken clip: 16 kHz mono 16-bit samples, little-endian,
// in base64.
type HearForm struct {
	Audio string `json:"audio"`
}

// VoiceEntry is one entry understood. CustomerID is set only when the name
// surely means one customer; otherwise Choices lists the likely ones (none
// when nobody fits, and Query is the name heard, for adding them).
type VoiceEntry struct {
	CustomerID string        `json:"customerId"`
	Query      string        `json:"query"`
	Amount     string        `json:"amount"` // "50", "99.50" or ""
	Kind       string        `json:"kind"`   // udhaar | received | ""
	Method     string        `json:"method"` // cash | upi | ""
	Choices    []CustomerRow `json:"choices"`
}

// VoiceResult is what was said and understood.
type VoiceResult struct {
	Text    string       `json:"text"`
	Engine  string       `json:"engine"` // cloud | laptop
	Ms      int64        `json:"ms"`
	Entries []VoiceEntry `json:"entries"`
}

const (
	// promptNames is how many customers' names the model is told to expect.
	promptNames = 40
	// maxChoices is how many customers "Which one?" offers.
	maxChoices = 3
)

// Hear understands a clip of one or more spoken entries.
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
	names := make([]string, 0, promptNames)
	for i := range rows[:min(len(rows), promptNames)] {
		names = append(names, rows[i].Name)
	}
	// Example lines, Hindi and Marathi, teach the model to write names in
	// English letters and amounts in digits; the names make them easier
	// to catch.
	prompt := "Ramesh Kumar 50 udhaar. Sunita 200 UPI jama. Kamble che 200 rupaye manda. Patil ni 500 dile. " +
		strings.Join(names, ", ") + "."
	start := time.Now()
	text, engine, err := v.transcribe(ctx, pcm, prompt)
	if err != nil {
		return VoiceResult{}, err
	}
	if strings.TrimSpace(text) == "" {
		return VoiceResult{}, &Error{Code: CodeRule, Rule: RuleVoiceNothing}
	}
	out := VoiceResult{Text: text, Engine: engine, Ms: time.Since(start).Milliseconds(), Entries: []VoiceEntry{}}
	sure := 0
	for _, h := range voice.ParseAll(text) {
		e := v.entryOf(h, rows)
		if e.CustomerID != "" {
			sure++
		}
		out.Entries = append(out.Entries, e)
	}
	// What was said names customers and amounts: log only how it went.
	v.log.InfoContext(ctx, "voice heard", "engine", engine, "clip_ms", len(pcm)*1000/voice.SampleRate, "ms", out.Ms,
		"entries", len(out.Entries), "sure", sure)
	return out, nil
}

func (v *Voice) entryOf(h voice.Heard, rows []customers.Row) VoiceEntry {
	e := VoiceEntry{Query: h.Name, Kind: string(h.Kind), Method: string(h.Method), Choices: []CustomerRow{}}
	if h.Rupees > 0 {
		e.Amount = strconv.FormatFloat(h.Rupees, 'f', -1, 64)
		if strings.Contains(e.Amount, ".") {
			e.Amount = strconv.FormatFloat(h.Rupees, 'f', 2, 64)
		}
	}
	cands := make([]voice.Candidate, len(rows))
	byID := make(map[string]*customers.Row, len(rows))
	for i := range rows {
		id := rows[i].ID.String()
		cands[i] = voice.Candidate{ID: id, Name: rows[i].Name}
		byID[id] = &rows[i]
	}
	ranked := voice.Match(h.Name, cands)
	now := v.now()
	if c, ok := voice.Pick(ranked); ok {
		e.CustomerID = c.ID
		e.Choices = append(e.Choices, customerRowOf(byID[c.ID], now))
		return e
	}
	for _, s := range ranked[:min(len(ranked), maxChoices)] {
		e.Choices = append(e.Choices, customerRowOf(byID[s.ID], now))
	}
	return e
}

// transcribe tries Cloudflare, then the laptop model.
func (v *Voice) transcribe(ctx context.Context, pcm []int16, prompt string) (string, string, error) {
	var cloudFail error
	if c := v.cloudVoice(); c != nil {
		cctx, cancel := context.WithTimeout(ctx, 25*time.Second)
		text, err := c.Transcribe(cctx, pcm, prompt)
		cancel()
		switch {
		case err == nil:
			return text, EngineCloud, nil
		case errors.Is(err, voice.ErrTooShort) || errors.Is(err, voice.ErrTooLong):
			return "", "", v.fail(ctx, err)
		}
		cloudFail = v.cloudErr(ctx, "voice cloud failed", err)
	}
	if !v.local.Ready() {
		if cloudFail != nil {
			return "", "", cloudFail
		}
		return "", "", &Error{Code: CodeRule, Rule: RuleVoiceNotInstalled, err: voice.ErrNotInstalled}
	}
	lctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	text, err := v.local.Transcribe(lctx, pcm, prompt)
	if err != nil {
		return "", "", v.fail(ctx, err)
	}
	return text, EngineLaptop, nil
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
