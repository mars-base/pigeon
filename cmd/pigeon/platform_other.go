//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

// prepareDesktopLaunch is Windows-only: macOS and Linux have no console window
// to hide, and their terminals are always shared with the shell that started
// the process.
func prepareDesktopLaunch() bool { return false }

// openBrowser is only reached from a Windows double-click, but main.go
// references it on every platform.
func openBrowser(url string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}
	return exec.Command(opener, url).Start()
}

// messageBox is Windows-only. A fatal error reaches stderr through the default
// slog handler, which is visible on these platforms.
func messageBox(title, text string) {}
