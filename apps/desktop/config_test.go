package main

import (
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	t.Parallel()
	abs := filepath.Join(t.TempDir(), "pks")
	local := t.TempDir()
	tests := []struct {
		name    string
		env     map[string]string
		wantDir string
		wantErr bool
	}{
		{"override", map[string]string{"PKS_DATA_DIR": abs, "LOCALAPPDATA": local}, abs, false},
		{"local app data", map[string]string{"LOCALAPPDATA": local}, filepath.Join(local, appFolder), false},
		{"nothing set", map[string]string{}, "", true},
		{"relative override", map[string]string{"PKS_DATA_DIR": "data"}, "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := loadConfig(func(k string) string { return tt.env[k] })
			if (err != nil) != tt.wantErr {
				t.Fatalf("loadConfig() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if cfg.DataDir != tt.wantDir ||
				cfg.DBPath != filepath.Join(tt.wantDir, "data", "store.db") ||
				cfg.LogPath != filepath.Join(tt.wantDir, "logs", "store-manager.log") {
				t.Fatalf("loadConfig() = %+v", cfg)
			}
		})
	}
}
