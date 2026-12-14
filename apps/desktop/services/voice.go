package services

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

// Voice rules the UI explains.
const (
	RuleVoiceNotInstalled     = "voice_not_installed"
	RuleVoiceDamaged          = "voice_damaged"
	RuleVoiceNothing          = "voice_nothing_heard"
	RuleVoiceTooLong          = "voice_too_long"
	RuleVoiceCloudRefused     = "voice_cloud_refused"
	RuleVoiceCloudLimit       = "voice_cloud_limit"
	RuleVoiceCloudUnreachable = "voice_cloud_unreachable"
)

// Where a clip was understood.
const (
	EngineCloud  = "cloud"
	EngineLaptop = "laptop"
)

// Transcriber turns a clip into text.
type Transcriber interface {
	Transcribe(ctx context.Context, pcm []int16, prompt string) (string, error)
}

// SpeechEngine is the speech model on this laptop.
type SpeechEngine interface {
	Transcriber
	Ready() bool
	Dir() string
	Warm() error
}

// CloudVoice is the same model on Cloudflare (ADR 0012).
type CloudVoice interface {
	Transcriber
	Account() string
	Token() string
}

// WakeSwitch turns the wake-phrase ("PKS") listener on and off (ADR 0013).
type WakeSwitch interface {
	Set(on bool)
	On() bool
}

// EventWake tells the screen the wake phrase was said.
const EventWake = "voice:wake"

// NewCloudVoice checks an account ID and token and makes a CloudVoice.
type NewCloudVoice func(account, token string) (CloudVoice, error)

// SecretStore keeps one secret in Windows Credential Manager.
type SecretStore interface {
	Get() (string, error)
	Set(secret string) error
	Delete() error
}

// CustomerLister lists customers for matching a spoken name.
type CustomerLister interface {
	List(q customers.Query) []customers.Row
}

// Voice turns spoken entries into filled-in khata entries (ADR 0011,
// 0012). It never saves: the person checks them and confirms.
type Voice struct {
	local    SpeechEngine
	khata    CustomerLister
	secrets  SecretStore
	newCloud NewCloudVoice
	wake     WakeSwitch
	session  *Session
	now      func() time.Time
	log      *slog.Logger

	mu     sync.Mutex
	loaded bool
	cloud  CloudVoice
}

// NewVoice returns the Voice service.
func NewVoice(local SpeechEngine, khata CustomerLister, secrets SecretStore, newCloud NewCloudVoice, wake WakeSwitch,
	session *Session, now func() time.Time, log *slog.Logger,
) *Voice {
	return &Voice{local: local, khata: khata, secrets: secrets, newCloud: newCloud, wake: wake, session: session, now: now, log: log}
}

// savedKey is how the Cloudflare key is kept in Credential Manager.
type savedKey struct {
	Account string `json:"account"`
	Token   string `json:"token"`
}

// cloudVoice is the connected Cloudflare voice, read from Credential
// Manager on first use; nil when not set up.
func (v *Voice) cloudVoice() CloudVoice {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.loaded {
		return v.cloud
	}
	v.loaded = true
	raw, err := v.secrets.Get()
	if err != nil {
		v.log.Warn("read saved voice key", "err", err)
		return nil
	}
	if raw == "" {
		return nil
	}
	var k savedKey
	if err := json.Unmarshal([]byte(raw), &k); err != nil {
		v.log.Warn("saved voice key unreadable")
		return nil
	}
	c, err := v.newCloud(k.Account, k.Token)
	if err != nil {
		v.log.Warn("saved voice key not valid")
		return nil
	}
	v.cloud = c
	return c
}

func (v *Voice) setCloud(c CloudVoice) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.loaded, v.cloud = true, c
}

// VoiceStatus says how voice entry works here.
type VoiceStatus struct {
	Ready   bool   `json:"ready"`   // either way works
	Laptop  bool   `json:"laptop"`  // the voice folder is installed
	Cloud   bool   `json:"cloud"`   // Cloudflare is connected
	Account string `json:"account"` // last 4 of the Cloudflare account ID
	Folder  string `json:"folder"`  // where the voice folder goes
	Wake    bool   `json:"wake"`    // listening for the wake phrase
}

// Status reports how voice entry works here.
func (v *Voice) Status() (VoiceStatus, error) {
	if _, err := v.session.Actor(); err != nil {
		return VoiceStatus{}, &Error{Code: CodeLocked, err: err}
	}
	st := VoiceStatus{Laptop: v.local.Ready(), Folder: v.local.Dir(), Wake: v.wake.On()}
	if c := v.cloudVoice(); c != nil {
		st.Cloud = true
		st.Account = c.Account()[len(c.Account())-4:]
	}
	st.Ready = st.Laptop || st.Cloud
	return st, nil
}

// Listen switches the wake-phrase listener on or off. It runs only while
// someone is signed in and voice entry can work.
func (v *Voice) Listen(on bool) (VoiceStatus, error) {
	st, err := v.Status()
	if err != nil {
		v.wake.Set(false)
		return VoiceStatus{}, err
	}
	v.wake.Set(on && st.Ready)
	st.Wake = v.wake.On()
	return st, nil
}

// Prepare gets the laptop model ready while the person speaks. With
// Cloudflare connected the laptop model is only a backup, so it waits.
func (v *Voice) Prepare() {
	if _, err := v.session.Actor(); err != nil || v.cloudVoice() != nil || !v.local.Ready() {
		return
	}
	if err := v.local.Warm(); err != nil {
		v.log.Warn("voice warm-up failed", "err", err)
	}
}

// VoiceKeyForm is a Cloudflare account ID and API token as typed.
type VoiceKeyForm struct {
	Account string `json:"account"`
	Token   string `json:"token"`
}

// Connect checks a Cloudflare key with one second of silence and saves it
// in Credential Manager. Owner only.
func (v *Voice) Connect(ctx context.Context, f VoiceKeyForm) (VoiceStatus, error) {
	if err := v.owner(); err != nil {
		return VoiceStatus{}, err
	}
	c, err := v.newCloud(f.Account, f.Token)
	switch {
	case errors.Is(err, voice.ErrBadAccount):
		return VoiceStatus{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "account", Code: "invalid"}}}
	case err != nil:
		return VoiceStatus{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "token", Code: "invalid"}}}
	}
	tctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if _, err := c.Transcribe(tctx, make([]int16, voice.SampleRate), ""); err != nil {
		return VoiceStatus{}, v.cloudErr(ctx, "voice connect failed", err)
	}
	key, err := json.Marshal(savedKey{Account: c.Account(), Token: c.Token()})
	if err != nil {
		return VoiceStatus{}, internalErr(ctx, v.log, "encode voice key", err)
	}
	if err := v.secrets.Set(string(key)); err != nil {
		return VoiceStatus{}, internalErr(ctx, v.log, "save voice key", err)
	}
	v.setCloud(c)
	v.log.InfoContext(ctx, "voice cloud connected")
	return v.Status()
}

// Disconnect forgets the Cloudflare key. Owner only.
func (v *Voice) Disconnect(ctx context.Context) (VoiceStatus, error) {
	if err := v.owner(); err != nil {
		return VoiceStatus{}, err
	}
	if err := v.secrets.Delete(); err != nil {
		return VoiceStatus{}, internalErr(ctx, v.log, "forget voice key", err)
	}
	v.setCloud(nil)
	v.log.InfoContext(ctx, "voice cloud disconnected")
	return v.Status()
}

func (v *Voice) owner() error {
	a, err := v.session.Actor()
	if err != nil {
		return &Error{Code: CodeLocked, err: err}
	}
	if err := a.RequireOwner(); err != nil {
		return fail(CodeForbidden, err)
	}
	return nil
}

func (v *Voice) cloudErr(ctx context.Context, msg string, err error) error {
	switch {
	case errors.Is(err, voice.ErrCloudRefused):
		return &Error{Code: CodeRule, Rule: RuleVoiceCloudRefused, err: err}
	case errors.Is(err, voice.ErrCloudLimit):
		return &Error{Code: CodeRule, Rule: RuleVoiceCloudLimit, err: err}
	}
	v.log.WarnContext(ctx, msg, "err", err)
	return &Error{Code: CodeRule, Rule: RuleVoiceCloudUnreachable, err: err}
}
