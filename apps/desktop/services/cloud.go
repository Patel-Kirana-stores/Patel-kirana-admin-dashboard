package services

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// Cloud sync rules the UI explains.
const (
	RuleCloudUnreachable = "cloud_unreachable"
)

// Cloud states the sidebar and Settings show.
const (
	CloudOff     = "off"
	CloudOK      = "ok"
	CloudFailing = "failing"
)

// CloudLink is this laptop's connection to the cloud database.
type CloudLink interface {
	// Connect opens the database, sets up its tables and keeps the
	// connection string in Windows Credential Manager.
	Connect(ctx context.Context, url string) error
	// Disconnect closes the connection and forgets the connection string.
	Disconnect() error
	Status() sync.Status
}

// CloudStore counts what is waiting to upload.
type CloudStore interface {
	PendingOps(ctx context.Context) (int64, error)
	RefusedOps(ctx context.Context) (int64, error)
}

// Cloud lets the owner connect this laptop to the cloud copy (ADR 0010).
type Cloud struct {
	link    CloudLink
	store   CloudStore
	session *Session
	log     *slog.Logger
}

// NewCloud returns the Cloud service.
func NewCloud(link CloudLink, store CloudStore, session *Session, log *slog.Logger) *Cloud {
	return &Cloud{link: link, store: store, session: session, log: log}
}

// CloudView is the state of cloud sync. The connection string never
// leaves Go.
type CloudView struct {
	State    string `json:"state"` // off | ok | failing
	Pending  int64  `json:"pending"`
	Refused  int64  `json:"refused"`
	LastSync string `json:"lastSync"` // RFC 3339, "" before the first upload
}

// Status returns the state of cloud sync. Anyone signed in may ask.
func (c *Cloud) Status(ctx context.Context) (CloudView, error) {
	if _, err := c.session.Actor(); err != nil {
		return CloudView{}, &Error{Code: CodeLocked, err: err}
	}
	return c.view(ctx)
}

func (c *Cloud) view(ctx context.Context) (CloudView, error) {
	pending, err := c.store.PendingOps(ctx)
	if err != nil {
		return CloudView{}, internalErr(ctx, c.log, "count pending", err)
	}
	refused, err := c.store.RefusedOps(ctx)
	if err != nil {
		return CloudView{}, internalErr(ctx, c.log, "count refused", err)
	}
	st := c.link.Status()
	v := CloudView{State: CloudOff, Pending: pending, Refused: refused}
	if st.Connected {
		v.State = CloudOK
		if st.Failing {
			v.State = CloudFailing
		}
	}
	if !st.LastSync.IsZero() {
		v.LastSync = st.LastSync.UTC().Format(time.RFC3339)
	}
	return v, nil
}

// Connect connects this laptop to the cloud database and starts uploading.
// Owner only.
func (c *Cloud) Connect(ctx context.Context, url string) (CloudView, error) {
	if err := c.owner(); err != nil {
		return CloudView{}, err
	}
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "postgres://") && !strings.HasPrefix(url, "postgresql://") {
		return CloudView{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "url", Code: "invalid"}}}
	}
	if err := c.link.Connect(ctx, url); err != nil {
		if errors.Is(err, postgres.ErrBadURL) {
			return CloudView{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "url", Code: "invalid"}}}
		}
		// The error can hold the host name; it goes to the log only.
		c.log.WarnContext(ctx, "cloud connect failed", "err", err)
		return CloudView{}, &Error{Code: CodeRule, Rule: RuleCloudUnreachable, err: err}
	}
	c.log.InfoContext(ctx, "cloud connected")
	return c.view(ctx)
}

// Disconnect stops uploading and forgets the connection string. Owner only.
func (c *Cloud) Disconnect(ctx context.Context) (CloudView, error) {
	if err := c.owner(); err != nil {
		return CloudView{}, err
	}
	if err := c.link.Disconnect(); err != nil {
		return CloudView{}, internalErr(ctx, c.log, "disconnect cloud", err)
	}
	c.log.InfoContext(ctx, "cloud disconnected")
	return c.view(ctx)
}

func (c *Cloud) owner() error {
	a, err := c.session.Actor()
	if err != nil {
		return &Error{Code: CodeLocked, err: err}
	}
	if err := a.RequireOwner(); err != nil {
		return fail(CodeForbidden, err)
	}
	return nil
}
