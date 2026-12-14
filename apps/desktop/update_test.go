package main

import (
	"encoding/json"
	"log/slog"
	"os"
	"regexp"
	"testing"
)

// The version lives in three files; a release must change them together.
func TestVersion_MatchesTheBuildFiles(t *testing.T) {
	t.Parallel()
	cfg, err := os.ReadFile("build/config.yml")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^\s*version:\s*"([^"]+)"`).FindSubmatch(cfg)
	if m == nil || string(m[1]) != version {
		t.Fatalf("build/config.yml version = %q, main.go %q", m, version)
	}
	raw, err := os.ReadFile("build/windows/info.json")
	if err != nil {
		t.Fatal(err)
	}
	var info struct {
		Fixed struct {
			FileVersion    string `json:"file_version"`
			ProductVersion string `json:"product_version"`
		} `json:"fixed"`
		Info map[string]map[string]string `json:"info"`
	}
	if err := json.Unmarshal(raw, &info); err != nil {
		t.Fatal(err)
	}
	if info.Fixed.FileVersion != version || info.Fixed.ProductVersion != version {
		t.Fatalf("info.json file_version = %q, main.go %q", info.Fixed.FileVersion, version)
	}
	for lang, kv := range info.Info {
		if kv["ProductVersion"] != version || kv["FileVersion"] != version {
			t.Fatalf("info.json %s ProductVersion = %q, main.go %q", lang, kv["ProductVersion"], version)
		}
	}
}

func TestUpdateSource_OffWithoutAFeed(t *testing.T) {
	t.Parallel()
	log := slog.New(slog.DiscardHandler)
	if updateSource(`C:\app\StoreManager.exe`, log) != nil {
		t.Fatal("updates on with no feed")
	}
	if executable(log) == "" {
		t.Fatal("no executable path")
	}
}
