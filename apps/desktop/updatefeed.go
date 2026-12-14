//go:build !production || server

package main

// releaseFeed is empty in dev and test builds: they never look for updates
// and never replace their own exe.
const releaseFeed = ""
