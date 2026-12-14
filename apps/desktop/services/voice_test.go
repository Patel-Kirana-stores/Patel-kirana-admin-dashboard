package services

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

type fakeEngine struct {
	text     string
	err      error
	notReady bool
	warmed   int
	prompt   string
	got      int
}

func (e *fakeEngine) Ready() bool { return !e.notReady }
func (e *fakeEngine) Dir() string { return `C:\shop\voice` }
func (e *fakeEngine) Warm() error { e.warmed++; return e.err }
func (e *fakeEngine) Transcribe(_ context.Context, pcm []int16, prompt string) (string, error) {
	e.got, e.prompt = len(pcm), prompt
	return e.text, e.err
}

type fakeCloud struct {
	fakeEngine
	account string
}

func (c *fakeCloud) Account() string { return c.account }
func (c *fakeCloud) Token() string   { return "tok_test" }

type memSecret struct {
	mu  sync.Mutex
	s   string
	err error
}

func (m *memSecret) Get() (string, error) { m.mu.Lock(); defer m.mu.Unlock(); return m.s, m.err }
func (m *memSecret) Set(s string) error   { m.mu.Lock(); defer m.mu.Unlock(); m.s = s; return m.err }
func (m *memSecret) Delete() error        { m.mu.Lock(); defer m.mu.Unlock(); m.s = ""; return m.err }

type fakeWake struct{ on bool }

func (w *fakeWake) Set(on bool) { w.on = on }
func (w *fakeWake) On() bool    { return w.on }

type fakeLister []customers.Row

func (f fakeLister) List(customers.Query) []customers.Row { return f }

func row(n uint64, name string) customers.Row {
	return customers.Row{Customer: customers.Customer{ID: testutil.ID[ids.CustomerID](n), Name: name, Active: true}}
}

var shopRows = fakeLister{row(1, "Ramesh Kumar"), row(2, "Sunita Sharma"), row(3, "Ramesh Patel")}

func clip(samples int) HearForm {
	return HearForm{Audio: base64.StdEncoding.EncodeToString(make([]byte, samples*2))}
}

func cid(n uint64) string { return testutil.ID[ids.CustomerID](n).String() }

type voiceRig struct {
	v      *Voice
	local  *fakeEngine
	cloud  *fakeCloud
	secret *memSecret
	wake   *fakeWake
	logs   *bytes.Buffer
}

func newVoiceRig(session *Session) *voiceRig {
	r := &voiceRig{local: &fakeEngine{}, cloud: &fakeCloud{account: "0123456789abcdef0123456789abcdef"}, secret: &memSecret{}, wake: &fakeWake{}, logs: &bytes.Buffer{}}
	newCloud := func(account, token string) (CloudVoice, error) {
		if account == "bad" {
			return nil, voice.ErrBadAccount
		}
		if token == "bad" {
			return nil, voice.ErrBadToken
		}
		return r.cloud, nil
	}
	r.v = NewVoice(r.local, shopRows, r.secret, newCloud, r.wake, session, func() time.Time { return testutil.T0 }, slog.New(slog.NewJSONHandler(r.logs, nil)))
	return r
}

func lockedSession() *Session {
	return NewSession(&memSessions{}, func() time.Time { return testutil.T0 })
}

func helperSession() *Session {
	return signedIn(auth.Actor{Person: testutil.ID[ids.PersonID](2), Role: auth.RoleHelper}, "Helper")
}

func TestVoice_HearOnTheLaptop(t *testing.T) {
	t.Parallel()
	r := newVoiceRig(ownerSession())
	r.local.text = "Ramesh Patel took 99.5 udhaar, Sunita ji ne 200 UPI diye. Ramesh 30 cash jama. Mohan 10 udhaar"
	got, err := r.v.Hear(context.Background(), clip(8000))
	if err != nil {
		t.Fatal(err)
	}
	if got.Engine != EngineLaptop || got.Text != r.local.text || len(got.Entries) != 4 {
		t.Fatalf("got %+v", got)
	}
	want := []VoiceEntry{
		{CustomerID: cid(3), Query: "Ramesh Patel", Amount: "99.50", Kind: "udhaar"},
		{CustomerID: cid(2), Query: "Sunita", Amount: "200", Kind: "received", Method: "upi"},
		{Query: "Ramesh", Amount: "30", Kind: "received", Method: "cash"},
		{Query: "Mohan", Amount: "10", Kind: "udhaar"},
	}
	choices := [][]string{{cid(3)}, {cid(2)}, {cid(1), cid(3)}, {}}
	for i, e := range got.Entries {
		ids := make([]string, len(e.Choices))
		for j, c := range e.Choices {
			ids[j] = c.ID
		}
		e.Choices = nil
		if !reflect.DeepEqual(e, want[i]) || strings.Join(ids, ",") != strings.Join(choices[i], ",") {
			t.Errorf("entry %d = %+v choices %v, want %+v choices %v", i, e, ids, want[i], choices[i])
		}
	}
	if r.local.got != 8000 || !strings.Contains(r.local.prompt, "Sunita Sharma") {
		t.Errorf("engine got %d samples, prompt %q", r.local.got, r.local.prompt)
	}
	if strings.Contains(r.logs.String(), "Sunita") || strings.Contains(r.logs.String(), "udhaar") {
		t.Errorf("log holds what was said: %s", r.logs.String())
	}
}

func TestVoice_CloudFirstThenLaptop(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newVoiceRig(ownerSession())
	r.cloud.text, r.local.text = "Sunita 50 udhaar", "Sunita 60 udhaar"
	if _, err := r.v.Connect(ctx, VoiceKeyForm{Account: "acct", Token: "tok"}); err != nil {
		t.Fatal(err)
	}
	got, err := r.v.Hear(ctx, clip(8000))
	if err != nil || got.Engine != EngineCloud || got.Entries[0].Amount != "50" {
		t.Fatalf("cloud: %+v %v", got, err)
	}
	// No internet: the laptop model answers instead.
	r.cloud.err = errors.New("dial tcp: no route")
	got, err = r.v.Hear(ctx, clip(8000))
	if err != nil || got.Engine != EngineLaptop || got.Entries[0].Amount != "60" {
		t.Fatalf("fallback: %+v %v", got, err)
	}
	// No voice folder either: say why.
	r.local.notReady = true
	if _, err := r.v.Hear(ctx, clip(8000)); !isRule(err, RuleVoiceCloudUnreachable) {
		t.Fatalf("offline with no folder: %v", err)
	}
	r.cloud.err = voice.ErrCloudLimit
	if _, err := r.v.Hear(ctx, clip(8000)); !isRule(err, RuleVoiceCloudLimit) {
		t.Fatalf("limit: %v", err)
	}
	r.cloud.err = voice.ErrTooLong
	if _, err := r.v.Hear(ctx, clip(8000)); !isRule(err, RuleVoiceTooLong) {
		t.Fatalf("too long: %v", err)
	}
}

func isRule(err error, rule string) bool {
	var e *Error
	return errors.As(err, &e) && e.Code == CodeRule && e.Rule == rule
}

func TestVoice_ConnectSavesTheKey(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	r := newVoiceRig(ownerSession())
	st, err := r.v.Connect(ctx, VoiceKeyForm{Account: "acct", Token: "tok"})
	if err != nil || !st.Cloud || !st.Ready || st.Account != "cdef" {
		t.Fatalf("status %+v, %v", st, err)
	}
	if !strings.Contains(r.secret.s, "tok_test") || r.cloud.got != voice.SampleRate {
		t.Errorf("secret %q, test clip %d samples", r.secret.s, r.cloud.got)
	}
	if strings.Contains(r.logs.String(), "tok_test") {
		t.Error("log holds the token")
	}
	// A new start reads it back from Credential Manager.
	again := newVoiceRig(ownerSession())
	again.secret.s = r.secret.s
	if st, _ := again.v.Status(); !st.Cloud {
		t.Error("saved key not read back")
	}
	st, err = r.v.Disconnect(ctx)
	if err != nil || st.Cloud || r.secret.s != "" {
		t.Errorf("after disconnect %+v %v %q", st, err, r.secret.s)
	}
}

func TestVoice_ConnectRefusals(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	tests := []struct {
		name    string
		session *Session
		form    VoiceKeyForm
		cloud   error
		save    error
		code    Code
		rule    string
	}{
		{"locked", lockedSession(), VoiceKeyForm{}, nil, nil, CodeLocked, ""},
		{"helper", helperSession(), VoiceKeyForm{}, nil, nil, CodeForbidden, ""},
		{"bad account", ownerSession(), VoiceKeyForm{Account: "bad"}, nil, nil, CodeValidation, ""},
		{"bad token", ownerSession(), VoiceKeyForm{Token: "bad"}, nil, nil, CodeValidation, ""},
		{"refused", ownerSession(), VoiceKeyForm{}, voice.ErrCloudRefused, nil, CodeRule, RuleVoiceCloudRefused},
		{"offline", ownerSession(), VoiceKeyForm{}, errors.New("no route"), nil, CodeRule, RuleVoiceCloudUnreachable},
		{"cannot save", ownerSession(), VoiceKeyForm{}, nil, errors.New("credential manager"), CodeStorageUnavailable, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newVoiceRig(tc.session)
			r.cloud.err, r.secret.err = tc.cloud, tc.save
			_, err := r.v.Connect(ctx, tc.form)
			var e *Error
			if !errors.As(err, &e) || e.Code != tc.code || e.Rule != tc.rule {
				t.Fatalf("err = %#v, want %s %q", err, tc.code, tc.rule)
			}
			if tc.code == CodeValidation && e.Fields[0].Field != map[string]string{"bad account": "account", "bad token": "token"}[tc.name] {
				t.Errorf("field = %s", e.Fields[0].Field)
			}
		})
	}
	if _, err := newVoiceRig(helperSession()).v.Disconnect(ctx); err == nil {
		t.Error("helper disconnect: want an error")
	}
	r := newVoiceRig(ownerSession())
	r.secret.err = errors.New("credential manager")
	if _, err := r.v.Disconnect(ctx); err == nil {
		t.Error("disconnect failure: want an error")
	}
}

func TestVoice_HearRefusals(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		session *Session
		local   fakeEngine
		form    HearForm
		code    Code
		rule    string
	}{
		{"locked", lockedSession(), fakeEngine{}, clip(8000), CodeLocked, ""},
		{"not base64", ownerSession(), fakeEngine{}, HearForm{Audio: "%%"}, CodeValidation, ""},
		{"odd bytes", ownerSession(), fakeEngine{}, HearForm{Audio: "AAAA"}, CodeValidation, ""},
		{"not installed", ownerSession(), fakeEngine{notReady: true}, clip(8000), CodeRule, RuleVoiceNotInstalled},
		{"engine missing", ownerSession(), fakeEngine{err: voice.ErrNotInstalled}, clip(8000), CodeRule, RuleVoiceNotInstalled},
		{"damaged", ownerSession(), fakeEngine{err: voice.ErrDamaged}, clip(8000), CodeRule, RuleVoiceDamaged},
		{"too short", ownerSession(), fakeEngine{err: voice.ErrTooShort}, clip(10), CodeRule, RuleVoiceNothing},
		{"silence", ownerSession(), fakeEngine{text: "  "}, clip(8000), CodeRule, RuleVoiceNothing},
		{"engine crashed", ownerSession(), fakeEngine{err: errors.New("exit 1")}, clip(8000), CodeStorageUnavailable, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := newVoiceRig(tc.session)
			*r.local = tc.local
			_, err := r.v.Hear(context.Background(), tc.form)
			var e *Error
			if !errors.As(err, &e) || e.Code != tc.code || e.Rule != tc.rule {
				t.Fatalf("err = %#v, want %s %q", err, tc.code, tc.rule)
			}
		})
	}
}

func TestVoice_StatusAndPrepare(t *testing.T) {
	t.Parallel()
	r := newVoiceRig(ownerSession())
	st, err := r.v.Status()
	if err != nil || !st.Ready || !st.Laptop || st.Cloud || st.Folder != `C:\shop\voice` {
		t.Errorf("status = %+v, %v", st, err)
	}
	r.v.Prepare()
	if r.local.warmed != 1 {
		t.Errorf("warmed %d times, want 1", r.local.warmed)
	}
	r.local.err = errors.New("disk")
	r.v.Prepare()
	r.local.err = nil
	if _, err := r.v.Connect(context.Background(), VoiceKeyForm{}); err != nil {
		t.Fatal(err)
	}
	r.v.Prepare()
	if r.local.warmed != 2 {
		t.Errorf("with Cloudflare the laptop model should wait: warmed %d", r.local.warmed)
	}
	if _, err := newVoiceRig(lockedSession()).v.Status(); err == nil {
		t.Error("locked: want an error")
	}
	// Saved keys that can't be used are left alone, not crashed on.
	for _, saved := range []string{"{", `{"account":"bad","token":"x"}`} {
		bad := newVoiceRig(ownerSession())
		bad.secret.s = saved
		if st, _ := bad.v.Status(); st.Cloud {
			t.Errorf("saved %q: want not connected", saved)
		}
	}
	broken := newVoiceRig(ownerSession())
	broken.secret.err = errors.New("credential manager")
	if st, _ := broken.v.Status(); st.Cloud {
		t.Error("unreadable key: want not connected")
	}
}

func TestVoice_Listen(t *testing.T) {
	t.Parallel()
	r := newVoiceRig(ownerSession())
	st, err := r.v.Listen(true)
	if err != nil || !st.Wake || !r.wake.on {
		t.Fatalf("listen on: %+v %v", st, err)
	}
	if st, _ := r.v.Status(); !st.Wake {
		t.Error("status should say listening")
	}
	if st, _ := r.v.Listen(false); st.Wake || r.wake.on {
		t.Error("listen off")
	}
	// Nothing to understand with: the listener stays off.
	r.local.notReady = true
	if st, _ := r.v.Listen(true); st.Wake {
		t.Error("not ready: want off")
	}
	locked := newVoiceRig(lockedSession())
	locked.wake.on = true
	if _, err := locked.v.Listen(true); err == nil || locked.wake.on {
		t.Error("locked: want an error and the listener off")
	}
}
