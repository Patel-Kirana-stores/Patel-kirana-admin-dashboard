//go:build !server

package main

import (
	"log/slog"

	"github.com/wailsapp/wails/v3/pkg/application"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
)

// urlOpener opens links in Windows' default handler: a wa.me link opens
// WhatsApp with the message typed in. app is read late because the Wails
// app is created after the services.
func urlOpener(app func() *application.App, _ *slog.Logger) services.URLOpener {
	return func(url string) error { return app().Browser.OpenURL(url) }
}
