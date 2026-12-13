//go:build !server

package main

import (
	"errors"
	"fmt"

	"github.com/zalando/go-keyring"
)

// keyringSecrets keeps the cloud connection string in Windows Credential
// Manager, readable only by this Windows user.
type keyringSecrets struct{}

const (
	keyringService = "Patel Kirana Stores"
	keyringUser    = "cloud database"
)

func newSecrets() secretStore { return keyringSecrets{} }

func (keyringSecrets) Get() (string, error) {
	s, err := keyring.Get(keyringService, keyringUser)
	if errors.Is(err, keyring.ErrNotFound) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("credential manager: %w", err)
	}
	return s, nil
}

func (keyringSecrets) Set(secret string) error {
	if err := keyring.Set(keyringService, keyringUser, secret); err != nil {
		return fmt.Errorf("credential manager: %w", err)
	}
	return nil
}

func (keyringSecrets) Delete() error {
	err := keyring.Delete(keyringService, keyringUser)
	if err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("credential manager: %w", err)
	}
	return nil
}
