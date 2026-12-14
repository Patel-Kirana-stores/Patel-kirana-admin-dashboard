// Command StoreManager is the Patel Kirana Stores counter app: a Wails v3
// window over the local SQLite database. This file only wires things
// together; the rules live in internal/.
package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/auth"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/backup"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/catalog"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/customers"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/ids"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/logfile"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/restore"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/postgres"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
	pksync "github.com/designnectar03-cmyk/patel-kirana-stores/internal/sync"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

// version matches info.version in build/config.yml.
const version = "0.1.0"

// brand is shown in the window title; DESIGN.md §2 says always in full.
const brand = "Patel Kirana Stores"

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Patel Kirana Stores couldn't start:", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig(os.Getenv)
	if err != nil {
		return err
	}
	logs, err := logfile.Open(cfg.LogPath, logfile.DefaultMaxSize, logfile.DefaultKeep)
	if err != nil {
		return err
	}
	log := slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelInfo}))
	// Wails logs every asset request at Info; keep only its warnings.
	wailsLog := slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelWarn}))
	var again atomic.Bool
	err = runApp(cfg, &again, log, wailsLog)
	if err != nil {
		log.Error("app stopped with an error", "err", err)
	}
	if err == nil && again.Load() {
		err = relaunch()
		log.Info("relaunched to finish the restore", "ok", err == nil)
	}
	return errors.Join(err, logs.Close())
}

func runApp(cfg Config, again *atomic.Bool, log, wailsLog *slog.Logger) (err error) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	start := time.Now()
	// A restore from the cloud (ADR 0015) takes the database's place before
	// anything opens it.
	aside, err := restore.Apply(restore.PathsFor(cfg.DBPath), time.Now())
	if err != nil {
		return fmt.Errorf("finish the restore: %w", err)
	}
	if aside != "" {
		log.Info("restore applied", "old_database", aside)
	}
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open local database: %w", err)
	}
	var wg sync.WaitGroup
	var link *cloudLink
	defer func() {
		// Stop the background loops before closing what they use.
		stop()
		wg.Wait()
		if link != nil {
			link.swap(nil)
		}
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = errors.Join(err, db.Close(closeCtx))
	}()
	var app *application.App
	open := openers{
		folder: func(dir string) error { return app.Env.OpenFileManager(dir, false) },
		url:    urlOpener(func() *application.App { return app }, log),
	}
	open.restart = func() {
		again.Store(true)
		if a := application.Get(); a != nil {
			a.Quit()
		}
	}
	w, err := newServices(ctx, db, cfg, open, log)
	if err != nil {
		return err
	}
	if w.exe != "" {
		update.Tidy(w.exe)
	}
	link = w.cloud
	wg.Go(func() { w.backups.Run(ctx, time.Hour, log) })
	wg.Go(func() { w.session.Run(ctx, services.FlushEvery, log) })
	wg.Go(func() { w.cloud.resume(ctx, os.Getenv, log) })
	wg.Go(func() { w.cloud.worker.Run(ctx, time.After) })
	wg.Go(func() { w.wake.Run(ctx, time.After) })
	wg.Go(func() { w.updates.Run(ctx, time.After) })
	log.Info("started", "version", version, "products", w.products, "customers", w.customers,
		"startup_ms", time.Since(start).Milliseconds())

	app = application.New(application.Options{
		Name:         brand,
		Description:  "Prices and khata for the counter",
		Services:     w.services,
		Assets:       application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		MarshalError: services.MarshalError,
		Logger:       wailsLog,
		LogLevel:     slog.LevelWarn,
		// Two copies writing one database would be safe but confusing.
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "store.patelkirana.manager"},
	})
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            brand,
		Width:            1366,
		Height:           768,
		MinWidth:         1024,
		MinHeight:        640,
		BackgroundColour: application.NewRGB(0xFF, 0xFF, 0xFF), // --page
		URL:              "/",
		// Voice entry (ADR 0011) needs the microphone; the window shows only
		// the app's own pages, so it gets it without a prompt and nothing else.
		Permissions: map[application.PermissionType]application.Permission{
			application.PermissionMicrophone:    application.PermissionAllow,
			application.PermissionCamera:        application.PermissionDeny,
			application.PermissionGeolocation:   application.PermissionDeny,
			application.PermissionNotifications: application.PermissionDeny,
		},
	})
	if err := app.Run(); err != nil {
		return fmt.Errorf("run window: %w", err)
	}
	// A downloaded update takes over from the next start (ADR 0016).
	if w.updates.State().Ready {
		if err := w.updates.Install(ctx); err != nil {
			log.Error("install update on exit", "err", err)
		}
	}
	log.Info("stopped")
	return nil
}

// openers show things outside the app: a folder in Explorer, a WhatsApp
// link, and the app itself again after a restore.
type openers struct {
	folder  services.FolderOpener
	url     services.URLOpener
	restart func()
}

// wiring is what newServices builds.
type wiring struct {
	services  []application.Service
	backups   *backup.Backups
	session   *services.Session
	cloud     *cloudLink
	wake      *voice.Wake
	updates   *services.Updates
	exe       string
	products  int
	customers int
}

// newServices loads this laptop's identity, the catalogue and the khata,
// and returns the Wails services. A session still within its limits
// carries on; otherwise the app starts at the sign-in screen.
func newServices(ctx context.Context, db *sqlite.DB, cfg Config, open openers, log *slog.Logger) (wiring, error) {
	id, err := db.Bootstrap(ctx, time.Now())
	if err != nil {
		return wiring{}, fmt.Errorf("load identity: %w", err)
	}
	session := services.NewSession(db, time.Now)
	cat, err := catalog.Open(ctx, db, catalog.Config{
		Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte],
	})
	if err != nil {
		return wiring{}, fmt.Errorf("load catalogue: %w", err)
	}
	khata, err := customers.Open(ctx, db, customers.Config{
		Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte],
	})
	if err != nil {
		return wiring{}, fmt.Errorf("load khata: %w", err)
	}
	access, err := auth.NewAccess(db, auth.Config{
		Store: id.Store, Device: id.Device, Now: time.Now, NewID: ids.New[[16]byte],
		Rand: rand.Reader, Hash: auth.DefaultHashParams,
	})
	if err != nil {
		return wiring{}, fmt.Errorf("set up owner login: %w", err)
	}
	if err := resume(ctx, db, session, id.Store, log); err != nil {
		return wiring{}, err
	}
	backups := backup.New(db, cfg.BackupDir, india, time.Now)
	link := &cloudLink{
		who: postgres.Identity{
			Store: id.Store, StoreName: brand, Device: id.Device, DeviceName: deviceName(),
			Owner: id.Owner, OwnerName: cmp.Or(id.OwnerName, "Owner"),
		},
		secrets: newSecrets(secretCloud),
	}
	link.worker = pksync.NewWorker(db, link.current, time.Now, log)
	wake := voice.NewWake(func() {
		if a := application.Get(); a != nil {
			a.Event.Emit(services.EventWake)
		}
	}, log)
	exe := executable(log)
	updates := services.NewUpdates(updateSource(exe, log), exe, version, session, open.restart, time.Now, log)
	return wiring{
		services: []application.Service{
			application.NewService(services.NewApp(db, session, version, log)),
			application.NewService(services.NewAccess(access, db, id.Store, session, time.Now, log)),
			application.NewService(services.NewCatalog(cat, db, id.Store, session, time.Now, log)),
			application.NewService(services.NewKhata(khata, db, id.Store, session, time.Now, log)),
			application.NewService(services.NewMessages(khata, db, open.url, session, time.Now, log)),
			application.NewService(services.NewSettings(db, backups, open.folder, session, time.Now, log)),
			application.NewService(services.NewCloud(link, db, session, log)),
			application.NewService(services.NewVoice(speechEngine(cfg), khata, newSecrets(secretVoice), newCloudVoice, wake, session, time.Now, log)),
			application.NewService(services.NewRestore(services.RestoreConfig{
				Cloud: postgres.Reader{}, Local: db, Paths: restore.PathsFor(cfg.DBPath), Device: id.Device,
				Secrets: newSecrets(secretCloud), Restart: open.restart, Now: time.Now, Log: log,
			})),
			application.NewService(updates),
		},
		backups:   backups,
		cloud:     link,
		wake:      wake,
		updates:   updates,
		exe:       exe,
		session:   session,
		products:  cat.Count(),
		customers: khata.Totals().Active,
	}, nil
}

// resume picks up the owner's saved session, if it is still live.
func resume(ctx context.Context, db *sqlite.DB, session *services.Session, store ids.StoreID, log *slog.Logger) error {
	owner, err := db.Owner(ctx, store)
	if err != nil {
		return fmt.Errorf("read owner: %w", err)
	}
	ok, err := session.Resume(ctx, owner)
	if err != nil {
		return fmt.Errorf("resume session: %w", err)
	}
	log.Info("session", "resumed", ok, "expired", session.Expired())
	return nil
}

// india names backup files by the shop's calendar day. India has no
// daylight saving, so a fixed zone is exact.
var india = time.FixedZone("IST", 5*3600+30*60)
