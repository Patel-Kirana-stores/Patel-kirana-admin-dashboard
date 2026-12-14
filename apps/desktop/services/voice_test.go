package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

type fakeEngine struct {
	text   string
	err    error
	prompt string
	got    int
}

func (e *fakeEngine) Ready() bool { return e.err == nil }
func (e *fakeEngine) Dir() string { return `C:\shop\voice` }
func (e *fakeEngine) Transcribe(_ context.Context, pcm []int16, prompt string) (string, error) {
	e.got, e.prompt = len(pcm), prompt
	return e.text, e.err
}

type fakeLister []customers.Row

func (f fakeLister) List(customers.Query) []customers.Row { return f }

func row(n uint64, name string) customers.Row {
	return customers.Row{Customer: customers.Customer{ID: testutil.ID[ids.CustomerID](n), Name: name, Active: true}}
}

var shopRows = fakeLister{row(1, "Ramesh Kumar"), row(2, "Sunita Sharma"), row(3, "Ramesh Patel")}

func clip(samples int) HearForm {
	return HearForm{Audio: base64.StdEncoding.EncodeToString(make([]byte, samples*2))}
}

func TestVoice_HearFillsTheEntry(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	tests := []struct {
		text string
		want VoiceResult
	}{
		{"Sunita ko 50 udhaar.", VoiceResult{CustomerID: testutil.ID[ids.CustomerID](2).String(), Query: "Sunita", Amount: "50", Kind: "udhaar"}},
		{"Ramesh do sau UPI mila", VoiceResult{Query: "Ramesh", Amount: "200", Kind: "received", Method: "upi"}},
		{"Ramesh Patel 99.5 jama cash", VoiceResult{CustomerID: testutil.ID[ids.CustomerID](3).String(), Query: "Ramesh Patel", Amount: "99.50", Kind: "received", Method: "cash"}},
		{"Mohan", VoiceResult{Query: "Mohan"}},
	}
	for _, tc := range tests {
		e := &fakeEngine{text: tc.text}
		v := NewVoice(e, shopRows, ownerSession(), slog.New(slog.NewJSONHandler(&logs, nil)))
		got, err := v.Hear(context.Background(), clip(8000))
		if err != nil {
			t.Fatal(err)
		}
		tc.want.Text = tc.text
		if got != tc.want {
			t.Errorf("%q: got %+v, want %+v", tc.text, got, tc.want)
		}
		if e.got != 8000 || !strings.Contains(e.prompt, "Sunita Sharma") {
			t.Errorf("engine got %d samples, prompt %q", e.got, e.prompt)
		}
	}
	if strings.Contains(logs.String(), "Sunita") || strings.Contains(logs.String(), "udhaar.") {
		t.Errorf("log holds what was said: %s", logs.String())
	}
}

func TestVoice_Refusals(t *testing.T) {
	t.Parallel()
	locked := NewSession(&memSessions{}, func() time.Time { return testutil.T0 })
	quiet := slog.New(slog.DiscardHandler)
	tests := []struct {
		name string
		v    *Voice
		form HearForm
		code Code
		rule string
	}{
		{"locked", NewVoice(&fakeEngine{}, shopRows, locked, quiet), clip(8000), CodeLocked, ""},
		{"not base64", NewVoice(&fakeEngine{}, shopRows, ownerSession(), quiet), HearForm{Audio: "%%"}, CodeValidation, ""},
		{"odd bytes", NewVoice(&fakeEngine{}, shopRows, ownerSession(), quiet), HearForm{Audio: "AAAA"}, CodeValidation, ""},
		{"not installed", NewVoice(&fakeEngine{err: voice.ErrNotInstalled}, shopRows, ownerSession(), quiet), clip(8000), CodeRule, RuleVoiceNotInstalled},
		{"damaged", NewVoice(&fakeEngine{err: voice.ErrDamaged}, shopRows, ownerSession(), quiet), clip(8000), CodeRule, RuleVoiceDamaged},
		{"too short", NewVoice(&fakeEngine{err: voice.ErrTooShort}, shopRows, ownerSession(), quiet), clip(10), CodeRule, RuleVoiceNothing},
		{"too long", NewVoice(&fakeEngine{err: voice.ErrTooLong}, shopRows, ownerSession(), quiet), clip(8000), CodeRule, RuleVoiceTooLong},
		{"silence", NewVoice(&fakeEngine{text: "  "}, shopRows, ownerSession(), quiet), clip(8000), CodeRule, RuleVoiceNothing},
		{"engine crashed", NewVoice(&fakeEngine{err: errors.New("exit 1")}, shopRows, ownerSession(), quiet), clip(8000), CodeStorageUnavailable, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.v.Hear(context.Background(), tc.form)
			var e *Error
			if !errors.As(err, &e) || e.Code != tc.code || e.Rule != tc.rule {
				t.Fatalf("err = %#v, want %s %q", err, tc.code, tc.rule)
			}
		})
	}
}

func TestVoice_Status(t *testing.T) {
	t.Parallel()
	v := NewVoice(&fakeEngine{}, shopRows, ownerSession(), slog.New(slog.DiscardHandler))
	st, err := v.Status()
	if err != nil || !st.Ready || st.Folder != `C:\shop\voice` {
		t.Errorf("status = %+v, %v", st, err)
	}
	locked := NewVoice(&fakeEngine{}, shopRows, NewSession(&memSessions{}, func() time.Time { return testutil.T0 }), slog.New(slog.DiscardHandler))
	if _, err := locked.Status(); err == nil {
		t.Error("locked: want an error")
	}
}
