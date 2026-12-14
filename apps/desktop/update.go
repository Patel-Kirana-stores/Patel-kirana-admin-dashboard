package main

import (
	"crypto/ed25519"
	"encoding/base64"
	"log/slog"
	"os"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/update"
)

// releaseKey checks every update before it is installed (ADR 0016). It is
// the public half; the private half stays on the owner's release laptop.
const releaseKey = "huSHB0eN7amZPnY0GU0yE+C4H4qslGqzqrZs+UD0JVY="

// updateFeed is the https address of the signed feed file: the GitHub
// release feed in production builds, empty (updates off) otherwise. A
// build can point elsewhere with -ldflags "-X main.updateFeed=https://…".
var updateFeed = releaseFeed

// updateSource returns where updates come from, or nil when this build
// has no feed or isn't an installed exe.
func updateSource(exe string, log *slog.Logger) services.UpdateSource {
	if updateFeed == "" || exe == "" {
		return nil
	}
	key, err := base64.StdEncoding.DecodeString(releaseKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		log.Error("release key is malformed; updates are off")
		return nil
	}
	return &update.Checker{HTTP: update.Client(), Feed: updateFeed, Key: key, Current: version}
}

// executable is this program's path, or "" when it can't be found.
func executable(log *slog.Logger) string {
	exe, err := os.Executable()
	if err != nil {
		log.Warn("can't find the app's own path; updates are off", "err", err)
		return ""
	}
	return exe
}
