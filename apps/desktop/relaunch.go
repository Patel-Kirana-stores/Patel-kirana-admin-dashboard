//go:build !server

package main

import (
	"fmt"
	"os"
	"os/exec"
)

// relaunch starts this program again after the window has closed, so a
// restore from the cloud takes effect without the owner finding the icon.
func relaunch() error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find the app: %w", err)
	}
	// Our own path, no arguments: nothing from outside reaches the command.
	cmd := exec.Command(exe) //nolint:gosec,noctx // see above; the new app outlives this one
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start the app again: %w", err)
	}
	return cmd.Process.Release()
}
