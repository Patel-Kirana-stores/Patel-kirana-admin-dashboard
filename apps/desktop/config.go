package main

import (
	"errors"
	"fmt"
	"path/filepath"
)

// appFolder is the folder name under %LOCALAPPDATA%. It is per-user, so the
// database and logs are only readable by the signed-in Windows user.
const appFolder = "PatelKiranaStores"

// Config is the desktop app's configuration, read once at startup.
type Config struct {
	DataDir   string // holds the database and logs
	DBPath    string
	LogPath   string
	BackupDir string
}

// loadConfig reads the environment through getenv. PKS_DATA_DIR overrides
// the data folder (development and E2E tests); otherwise it is
// %LOCALAPPDATA%\PatelKiranaStores.
func loadConfig(getenv func(string) string) (Config, error) {
	dir := getenv("PKS_DATA_DIR")
	if dir == "" {
		local := getenv("LOCALAPPDATA")
		if local == "" {
			return Config{}, errors.New("config: LOCALAPPDATA is not set")
		}
		dir = filepath.Join(local, appFolder)
	}
	if !filepath.IsAbs(dir) {
		return Config{}, fmt.Errorf("config: data folder %q is not an absolute path", dir)
	}
	dir = filepath.Clean(dir)
	return Config{
		DataDir: dir,
		DBPath:  filepath.Join(dir, "data", "store.db"),
		LogPath: filepath.Join(dir, "logs", "store-manager.log"),
		// Kept beside the data so a backup copies the same user-only folder.
		BackupDir: filepath.Join(dir, "backups"),
	}, nil
}
