//go:build server

package main

// relaunch does nothing in the test server build: the test opens it again.
func relaunch() error { return nil }
