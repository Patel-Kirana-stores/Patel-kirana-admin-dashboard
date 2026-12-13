package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"strings"
	stdsync "sync"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
)

// secretStore keeps the cloud connection string: Windows Credential Manager
// in the real app (AGENTS.md §5.5), memory in the server-mode test build.
type secretStore interface {
	Get() (string, error) // "" when nothing is saved
	Set(secret string) error
	Delete() error
}

// cloudLink is this laptop's connection to the cloud database. The sync
// worker asks it for the connection on every round, so the owner can
// connect or disconnect without a restart.
type cloudLink struct {
	who     postgres.Identity
	secrets secretStore
	worker  *sync.Worker

	mu    stdsync.Mutex
	cloud *postgres.Cloud
}

// current is the open connection, or nil (as an interface) when there is none.
func (l *cloudLink) current() sync.Cloud {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.cloud == nil {
		return nil
	}
	return l.cloud
}

func (l *cloudLink) swap(c *postgres.Cloud) {
	l.mu.Lock()
	old := l.cloud
	l.cloud = c
	l.mu.Unlock()
	if old != nil {
		old.Close()
	}
}

// Connect opens the cloud database, saves the connection string and wakes
// the worker. Nothing is saved unless the database answered.
func (l *cloudLink) Connect(ctx context.Context, url string) error {
	c, err := postgres.Open(ctx, url, l.who)
	if err != nil {
		return err
	}
	if err := l.secrets.Set(url); err != nil {
		c.Close()
		return fmt.Errorf("save connection string: %w", err)
	}
	l.swap(c)
	l.worker.Wake()
	return nil
}

// Disconnect closes the connection and forgets the connection string.
func (l *cloudLink) Disconnect() error {
	l.swap(nil)
	if err := l.secrets.Delete(); err != nil {
		return fmt.Errorf("forget connection string: %w", err)
	}
	return nil
}

// Status is the worker's view of sync.
func (l *cloudLink) Status() sync.Status { return l.worker.Status() }

// resume connects at startup with the saved connection string (or
// PKS_DATABASE_URL for development). It runs in the background: the shop
// opens at once, and a failure is retried by the worker's next round only
// after the owner reconnects, so it is logged.
func (l *cloudLink) resume(ctx context.Context, getenv func(string) string, log *slog.Logger) {
	url := strings.TrimSpace(getenv("PKS_DATABASE_URL"))
	if url == "" {
		saved, err := l.secrets.Get()
		if err != nil {
			log.Warn("read saved cloud connection", "err", err)
			return
		}
		url = saved
	}
	if url == "" {
		log.Info("cloud sync not set up")
		return
	}
	c, err := postgres.Open(ctx, url, l.who)
	if err != nil {
		log.Warn("cloud connect at start failed", "err", err)
		return
	}
	l.swap(c)
	l.worker.Wake()
	log.Info("cloud connected")
}

// deviceName is how this laptop appears in the cloud's devices table.
func deviceName() string {
	name, err := os.Hostname()
	if err != nil || name == "" {
		return "Counter laptop"
	}
	if len(name) > 60 {
		name = name[:60]
	}
	return name
}
