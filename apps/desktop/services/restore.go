package services

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/restore"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// Restore rules the UI explains.
const (
	RuleNotFresh       = "not_fresh"       // this laptop already holds a shop
	RuleCloudEmpty     = "cloud_empty"     // no shop in that cloud database
	RuleCloudBroken    = "cloud_broken"    // the cloud copy breaks the khata's rules
	RuleRestorePending = "restore_pending" // a restore waits for the restart
)

// RestoreCloud lists and reads shops in a cloud database.
type RestoreCloud interface {
	ListShops(ctx context.Context, url string) ([]postgres.CloudShop, error)
	restore.Cloud
}

// RestoreLocal says whether this laptop's database is still empty.
type RestoreLocal interface {
	Fresh(ctx context.Context) (bool, error)
}

// Restore brings a shop back from the cloud copy onto a new laptop (ADR
// 0015). It works only on the first-run screen, before anything is
// entered, and needs nobody signed in: knowing the cloud database's
// connection string is the proof of ownership.
type Restore struct {
	cloud   RestoreCloud
	local   RestoreLocal
	paths   restore.Paths
	device  ids.DeviceID
	secrets SecretStore
	restart func()
	now     func() time.Time
	log     *slog.Logger
}

// RestoreConfig is what NewRestore needs.
type RestoreConfig struct {
	Cloud   RestoreCloud
	Local   RestoreLocal
	Paths   restore.Paths
	Device  ids.DeviceID
	Secrets SecretStore // where the connection string is kept for syncing
	Restart func()      // closes the app and opens it again
	Now     func() time.Time
	Log     *slog.Logger
}

// NewRestore returns the Restore service.
func NewRestore(c RestoreConfig) *Restore {
	return &Restore{cloud: c.Cloud, local: c.Local, paths: c.Paths, device: c.Device, secrets: c.Secrets, restart: c.Restart, now: c.Now, log: c.Log}
}

// RestoreState tells the first-run screen what it may offer.
type RestoreState struct {
	CanRestore bool `json:"canRestore"` // the laptop is empty
	Pending    bool `json:"pending"`    // a restore waits for the restart
}

// State reports whether a restore can start.
func (r *Restore) State(ctx context.Context) (RestoreState, error) {
	fresh, err := r.local.Fresh(ctx)
	if err != nil {
		return RestoreState{}, internalErr(ctx, r.log, "check for an empty shop", err)
	}
	pending := restore.Pending(r.paths)
	return RestoreState{CanRestore: fresh && !pending, Pending: pending}, nil
}

// CloudShopView is one shop found in the cloud.
type CloudShopView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Customers int64  `json:"customers"`
	Entries   int64  `json:"entries"`
	LastEntry string `json:"lastEntry"` // RFC 3339; "" when the khata is empty
}

// Shops lists the shops in the cloud database at url.
func (r *Restore) Shops(ctx context.Context, url string) ([]CloudShopView, error) {
	url, err := r.ready(ctx, url)
	if err != nil {
		return nil, err
	}
	shops, err := r.cloud.ListShops(ctx, url)
	if err != nil {
		return nil, r.cloudErr(ctx, "list cloud shops", err)
	}
	out := make([]CloudShopView, len(shops))
	for i, s := range shops {
		out[i] = CloudShopView{ID: s.ID.String(), Name: s.Name, Customers: s.Customers, Entries: s.Entries, LastEntry: rfc3339OrEmpty(s.LastEntry)}
	}
	return out, nil
}

// RestoreResult is what was brought back.
type RestoreResult struct {
	Customers int    `json:"customers"`
	Entries   int    `json:"entries"`
	Products  int    `json:"products"`
	Balance   string `json:"balance"` // everyone's khata together, "₹12,340"
}

// Run restores the shop with id from the cloud at url, keeps the
// connection string for syncing, and leaves the restored copy ready for
// the restart.
func (r *Restore) Run(ctx context.Context, url, id string) (RestoreResult, error) {
	url, err := r.ready(ctx, url)
	if err != nil {
		return RestoreResult{}, err
	}
	store, err := ids.Parse[ids.StoreID](id)
	if err != nil {
		return RestoreResult{}, &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "store", Code: "invalid"}}, err: err}
	}
	start := r.now()
	t, err := restore.Prepare(ctx, r.cloud, url, store, r.paths, r.device, start)
	if err != nil {
		return RestoreResult{}, r.cloudErr(ctx, "restore from the cloud", err)
	}
	if err := r.secrets.Set(url); err != nil {
		return RestoreResult{}, internalErr(ctx, r.log, "save cloud connection", err)
	}
	r.log.InfoContext(ctx, "restore ready", "customers", t.Customers, "entries", t.Entries, "products", t.Products,
		"ms", r.now().Sub(start).Milliseconds())
	return RestoreResult{Customers: t.Customers, Entries: t.Entries, Products: t.Products, Balance: t.Balance.String()}, nil
}

// Restart closes the app and opens it again, which puts a ready restore
// in place.
func (r *Restore) Restart(ctx context.Context) error {
	if !restore.Pending(r.paths) {
		return fail(CodeRule, errors.New("services: no restore is waiting"))
	}
	r.log.InfoContext(ctx, "restarting to finish the restore")
	r.restart()
	return nil
}

// ready checks the connection string and that this laptop is empty.
func (r *Restore) ready(ctx context.Context, url string) (string, error) {
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "postgres://") && !strings.HasPrefix(url, "postgresql://") {
		return "", &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "url", Code: "invalid"}}}
	}
	st, err := r.State(ctx)
	if err != nil {
		return "", err
	}
	if st.Pending {
		return "", &Error{Code: CodeRule, Rule: RuleRestorePending}
	}
	if !st.CanRestore {
		return "", &Error{Code: CodeRule, Rule: RuleNotFresh}
	}
	return url, nil
}

func (r *Restore) cloudErr(ctx context.Context, what string, err error) error {
	switch {
	case errors.Is(err, restore.ErrLocal):
		return internalErr(ctx, r.log, what, err)
	case errors.Is(err, postgres.ErrBadURL):
		return &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "url", Code: "invalid"}}, err: err}
	case errors.Is(err, postgres.ErrNoCloudCopy):
		return &Error{Code: CodeRule, Rule: RuleCloudEmpty, err: err}
	case errors.Is(err, sync.ErrSnapshot), errors.Is(err, restore.ErrMismatch):
		r.log.ErrorContext(ctx, what, "err", err)
		return &Error{Code: CodeRule, Rule: RuleCloudBroken, err: err}
	}
	// The error can hold the host name; it goes to the log only.
	r.log.WarnContext(ctx, what, "err", err)
	return &Error{Code: CodeRule, Rule: RuleCloudUnreachable, err: err}
}
