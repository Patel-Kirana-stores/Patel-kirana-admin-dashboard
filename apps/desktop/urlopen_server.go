//go:build server

package main

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
)

// urlOpener in the server-mode build (Playwright and click-throughs only)
// opens nothing, so testing can never start a real WhatsApp chat. The link
// is not logged: it holds a phone number and the message.
func urlOpener(_ func() *application.App, log *slog.Logger) services.URLOpener {
	return func(string) error {
		log.Info("server mode: WhatsApp link not opened")
		return nil
	}
}
