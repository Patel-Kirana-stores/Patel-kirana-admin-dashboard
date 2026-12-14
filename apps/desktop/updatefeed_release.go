//go:build production && !server

package main

// releaseFeed is where installed builds look for signed releases (ADR
// 0016): the latest GitHub release's latest.json.
const releaseFeed = "https://github.com/Patel-Kirana-stores/Patel-kirana-admin-dashboard/releases/latest/download/latest.json"
