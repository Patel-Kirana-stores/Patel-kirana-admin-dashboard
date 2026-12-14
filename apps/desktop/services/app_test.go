package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/testutil"
)

func TestApp_InfoFromRealDatabase(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "store.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	app := NewApp(db, ownerSession(), "0.1.0", slog.New(slog.DiscardHandler))
	got, err := app.Info(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got != (AppInfo{Version: "0.1.0", PendingUploads: 0}) {
		t.Fatalf("Info() = %+v", got)
	}
	me, err := app.Me()
	if err != nil || me != (Me{ID: testutil.ID[ids.PersonID](1).String(), Name: "Owner", Role: auth.RoleOwner}) {
		t.Fatalf("Me() = %+v, %v", me, err)
	}
	locked := NewApp(db, NewSession(&memSessions{}, func() time.Time { return testutil.T0 }), "0.1.0", slog.New(slog.DiscardHandler))
	if _, err := locked.Me(); string(MarshalError(err)) != `{"code":"locked"}` {
		t.Fatalf("locked Me() err = %v", err)
	}
}

type brokenStore struct{}

func (brokenStore) PendingOps(context.Context) (int64, error) {
	return 0, fmt.Errorf("query outbox at C:\\Users\\someone\\store.db: %w", errors.New("disk I/O error"))
}

func TestApp_InfoHidesStorageErrorsBehindACode(t *testing.T) {
	t.Parallel()
	var logs bytes.Buffer
	app := NewApp(brokenStore{}, ownerSession(), "0.1.0", slog.New(slog.NewJSONHandler(&logs, nil)))
	_, err := app.Info(context.Background())
	var e *Error
	if !errors.As(err, &e) || e.Code != CodeStorageUnavailable {
		t.Fatalf("Info() error = %v, want storage_unavailable", err)
	}
	ui := string(MarshalError(err))
	if ui != `{"code":"storage_unavailable"}` {
		t.Fatalf("UI sees %s", ui)
	}
	if !strings.Contains(logs.String(), "disk I/O error") {
		t.Fatalf("cause not logged: %s", logs.String())
	}
}

func TestMarshalError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"service error", fail(CodeStorageUnavailable, errors.New("x")), `{"code":"storage_unavailable"}`},
		{"wrapped service error", fmt.Errorf("ctx: %w", fail(CodeInternal, nil)), `{"code":"internal"}`},
		{"raw error never leaks", errors.New("SELECT * FROM secrets"), `{"code":"internal"}`},
		{"odd code is still valid JSON", &Error{Code: "quote\"code"}, `{"code":"quote\"code"}`},
		{"field details", &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "selling", Code: "required"}}},
			`{"code":"validation","fields":[{"field":"selling","code":"required"}]}`},
		{"import details", &Error{Code: CodeImport, Import: "missing_column", Line: 1, Column: "name"},
			`{"code":"import","import":"missing_column","line":1,"column":"name"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := string(MarshalError(tt.err)); got != tt.want {
				t.Fatalf("MarshalError() = %s, want %s", got, tt.want)
			}
		})
	}
	if e := fail(CodeInternal, errors.ErrUnsupported); !errors.Is(e, errors.ErrUnsupported) || e.Error() != "internal" {
		t.Fatalf("Error/Unwrap wrong: %v", e)
	}
}

// Wails' server mode encodes a returned error with encoding/json instead of
// MarshalError; the shape must be the same and the cause must not leak.
func TestError_MarshalJSONMatchesMarshalError(t *testing.T) {
	t.Parallel()
	e := &Error{Code: CodeValidation, Fields: []FieldIssue{{Field: "login", Code: "login_format"}}, Wait: 3, err: errors.New("SELECT secret")}
	got, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(MarshalError(e)) || strings.Contains(string(got), "secret") || !strings.Contains(string(got), `"code":"validation"`) {
		t.Fatalf("json = %s, MarshalError = %s", got, MarshalError(e))
	}
}
