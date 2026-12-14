//go:build server

package main

import stdsync "sync"

// memorySecrets keeps the connection string in memory: the server-mode test
// build never writes to Windows Credential Manager.
type memorySecrets struct {
	mu stdsync.Mutex
	s  string
}

// Names of the saved secrets.
const (
	secretCloud = "cloud database"
	secretVoice = "voice cloudflare"
)

func newSecrets(string) secretStore { return &memorySecrets{} }

func (m *memorySecrets) Get() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.s, nil
}

func (m *memorySecrets) Set(secret string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.s = secret
	return nil
}

func (m *memorySecrets) Delete() error { return m.Set("") }
