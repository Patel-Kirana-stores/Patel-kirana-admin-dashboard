package services

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

type fakeLink struct {
	url        string
	connectErr error
	dropErr    error
	status     sync.Status
}

func (l *fakeLink) Connect(_ context.Context, url string) error {
	if l.connectErr != nil {
		return l.connectErr
	}
	l.url, l.status.Connected = url, true
	return nil
}

func (l *fakeLink) Disconnect() error {
	if l.dropErr != nil {
		return l.dropErr
	}
	l.url, l.status = "", sync.Status{}
	return nil
}

func (l *fakeLink) Status() sync.Status { return l.status }

type fakeCounts struct {
	pending, refused int64
	err, refusedErr  error
}

func (f fakeCounts) PendingOps(context.Context) (int64, error) { return f.pending, f.err }
func (f fakeCounts) RefusedOps(context.Context) (int64, error) { return f.refused, f.refusedErr }

const testCloudURL = //nolint:gosec // a made-up URL to prove it is never logged
"postgresql://user:secret-password@db.example.com:5432/postgres"

func TestCloud_ConnectShowsStateAndNeverLogsTheURL(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	link := &fakeLink{}
	c := NewCloud(link, fakeCounts{pending: 3}, ownerSession(), slog.New(slog.NewJSONHandler(&logs, nil)))
	ctx := context.Background()
	v, err := c.Status(ctx)
	if err != nil || v.State != CloudOff || v.Pending != 3 || v.LastSync != "" {
		t.Fatalf("before = %+v, %v", v, err)
	}
	v, err = c.Connect(ctx, "  "+testCloudURL+"\n")
	if err != nil || v.State != CloudOK || link.url != testCloudURL {
		t.Fatalf("connect = %+v, %v (url %q)", v, err, link.url)
	}
	link.status.Failing = true
	link.status.LastSync = time.Date(2026, 12, 13, 9, 30, 0, 0, time.UTC)
	v, _ = c.Status(ctx) //nolint:errcheck // checked by value
	if v.State != CloudFailing || v.LastSync != "2026-12-13T09:30:00Z" {
		t.Errorf("failing = %+v", v)
	}
	v, err = c.Disconnect(ctx)
	if err != nil || v.State != CloudOff || link.url != "" {
		t.Errorf("disconnect = %+v, %v", v, err)
	}
	if strings.Contains(logs.String(), "secret-password") || strings.Contains(logs.String(), "example.com") {
		t.Errorf("log leaks the connection string: %s", logs.String())
	}
}

func TestCloud_Refusals(t *testing.T) {
	t.Parallel()
	helper := signedIn(auth.Actor{Person: testutil.ID[ids.PersonID](2), Role: auth.RoleHelper}, "Helper")
	locked := NewSession(&memSessions{}, func() time.Time { return testutil.T0 })
	quiet := slog.New(slog.DiscardHandler)
	var logs bytes.Buffer
	unreachable := NewCloud(&fakeLink{connectErr: fmt.Errorf("reach database: dial tcp db.example.com: %w", errors.New("timeout"))},
		fakeCounts{}, ownerSession(), slog.New(slog.NewJSONHandler(&logs, nil)))
	tests := []struct {
		name  string
		call  func() error
		code  Code
		field string
		rule  string
	}{
		{"locked status", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{}, locked, quiet).Status(context.Background())
			return err
		}, CodeLocked, "", ""},
		{"locked connect", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{}, locked, quiet).Connect(context.Background(), testCloudURL)
			return err
		}, CodeLocked, "", ""},
		{"helper connect", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{}, helper, quiet).Connect(context.Background(), testCloudURL)
			return err
		}, CodeForbidden, "", ""},
		{"helper disconnect", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{}, helper, quiet).Disconnect(context.Background())
			return err
		}, CodeForbidden, "", ""},
		{"not a postgres url", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{}, ownerSession(), quiet).Connect(context.Background(), "https://supabase.com")
			return err
		}, CodeValidation, "url", ""},
		{"unreadable url", func() error {
			_, err := NewCloud(&fakeLink{connectErr: postgres.ErrBadURL}, fakeCounts{}, ownerSession(), quiet).Connect(context.Background(), "postgres://::")
			return err
		}, CodeValidation, "url", ""},
		{"unreachable", func() error { _, err := unreachable.Connect(context.Background(), testCloudURL); return err }, CodeRule, "", RuleCloudUnreachable},
		{"disconnect fails", func() error {
			_, err := NewCloud(&fakeLink{dropErr: errors.New("x")}, fakeCounts{}, ownerSession(), quiet).Disconnect(context.Background())
			return err
		}, CodeStorageUnavailable, "", ""},
		{"counts unreadable", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{err: errors.New("x")}, ownerSession(), quiet).Status(context.Background())
			return err
		}, CodeStorageUnavailable, "", ""},
		{"refused unreadable", func() error {
			_, err := NewCloud(&fakeLink{}, fakeCounts{refusedErr: errors.New("x")}, ownerSession(), quiet).Status(context.Background())
			return err
		}, CodeStorageUnavailable, "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var e *Error
			if err := tc.call(); !errors.As(err, &e) || e.Code != tc.code || e.Rule != tc.rule {
				t.Fatalf("err = %#v, want code %s rule %q", err, tc.code, tc.rule)
			}
			if tc.field != "" && (len(e.Fields) != 1 || e.Fields[0].Field != tc.field) {
				t.Errorf("fields = %v", e.Fields)
			}
		})
	}
	if !strings.Contains(logs.String(), "cloud connect failed") {
		t.Errorf("unreachable should be logged: %s", logs.String())
	}
}
