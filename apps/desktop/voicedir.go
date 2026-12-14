package main

import (
	"os"
	"path/filepath"

	"github.com/designnectar03-cmyk/patel-kirana-stores/apps/desktop/services"
	"github.com/designnectar03-cmyk/patel-kirana-stores/internal/voice"
)

// voiceLang is the language the speech engine listens for. Hindi also
// catches Marathi and Hinglish entries; the prompt keeps names in English
// letters and amounts in digits (ADR 0011).
const voiceLang = "hi"

// speechEngine finds the speech engine: a "voice" folder beside
// StoreManager.exe (copied with it to the shop laptop), else one in the
// data folder. When neither has it, Settings shows where to put it.
func speechEngine(cfg Config) *voice.Engine {
	var dirs []string
	if exe, err := os.Executable(); err == nil {
		dirs = append(dirs, filepath.Join(filepath.Dir(exe), "voice"))
	}
	dirs = append(dirs, filepath.Join(cfg.DataDir, "voice"))
	for _, d := range dirs {
		if e := voice.NewEngine(d, voiceLang); e.Ready() {
			return e
		}
	}
	return voice.NewEngine(dirs[0], voiceLang)
}

// newCloudVoice makes the Cloudflare voice from a saved or typed key
// (ADR 0012).
func newCloudVoice(account, token string) (services.CloudVoice, error) {
	c, err := voice.NewCloudflare(account, token, voiceLang, voice.CloudflareAPI)
	if err != nil {
		return nil, err
	}
	return c, nil
}
