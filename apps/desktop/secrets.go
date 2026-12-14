//go:build !server

package main

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// keyringSecrets keeps one secret (the cloud connection string, the voice
// key) in Windows Credential Manager, readable only by this Windows user.
type keyringSecrets struct{ user string }

const keyringService = "Patel Kirana Stores"

// Names of the saved secrets.
const (
	secretCloud = "cloud database"
	secretVoice = "voice cloudflare"
)

func newSecrets(name string) secretStore { return keyringSecrets{user: name} }

func (k keyringSecrets) Get() (string, error) {
	s, err := keyring.Get(keyringService, k.user)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("credential manager: %w", err)
	}
	return s, nil
}

func (k keyringSecrets) Set(secret string) error {
	if err := keyring.Set(keyringService, k.user, secret); err != nil {
		return fmt.Errorf("credential manager: %w", err)
	}
	return nil
}

func (k keyringSecrets) Delete() error {
	err := keyring.Delete(keyringService, k.user)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("credential manager: %w", err)
	}
	return nil
}
