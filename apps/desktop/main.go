// Command StoreManager is the Patel Kirana Stores counter app: a Wails v3
// window over the local SQLite database. This file only wires things
// together; the rules live in internal/.
package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/logfile"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/store/sqlite"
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
	err = runApp(cfg, log, wailsLog)
	if err != nil {
		log.Error("app stopped with an error", "err", err)
	}
	return errors.Join(err, logs.Close())
}

func runApp(cfg Config, log, wailsLog *slog.Logger) (err error) {
	ctx := context.Background()
	start := time.Now()
	db, err := sqlite.Open(ctx, cfg.DBPath)
	if err != nil {
		return fmt.Errorf("open local database: %w", err)
	}
	defer func() {
		closeCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err = errors.Join(err, db.Close(closeCtx))
	}()
	log.Info("started", "version", version, "db_open_ms", time.Since(start).Milliseconds())

	app := application.New(application.Options{
		Name:        brand,
		Description: "Prices and khata for the counter",
		Services: []application.Service{
			application.NewService(services.NewApp(db, version, log)),
		},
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
		BackgroundColour: application.NewRGB(0xFA, 0xF8, 0xF6), // --page
		URL:              "/",
	})
	if err := app.Run(); err != nil {
		return fmt.Errorf("run window: %w", err)
	}
	log.Info("stopped")
	return nil
}
