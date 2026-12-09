//go:build windows

package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	user32   = syscall.NewLazyDLL("user32.dll")

	procGetConsoleProcessList = kernel32.NewProc("GetConsoleProcessList")
	procGetConsoleWindow      = kernel32.NewProc("GetConsoleWindow")
	procShowWindow            = user32.NewProc("ShowWindow")
	procShellExecuteW         = shell32.NewProc("ShellExecuteW")
	procMessageBoxW           = user32.NewProc("MessageBoxW")
)

const (
	swHide       = 0
	swShowNormal = 1
	mbOK         = 0x00000000
	mbIconError  = 0x00000010
)

// prepareDesktopLaunch reports whether this process was started by a
// double-click rather than from a terminal, and hides the console window when
// it was. A double-clicked pigeon.exe gets a console to itself; one launched
// from cmd.exe shares that shell's console, and hiding it would take the
// user's terminal away with it.
func prepareDesktopLaunch() bool {
	var pids [8]uint32
	n, _, _ := procGetConsoleProcessList.Call(
		uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	if n != 1 {
		return false
	}
	hwnd, _, _ := procGetConsoleWindow.Call()
	if hwnd == 0 {
		return false
	}
	procShowWindow.Call(hwnd, swHide)
	return true
}

// openBrowser opens url in the default browser. ShellExecute is what `start`
// does under the hood, without the extra cmd.exe window.
func openBrowser(url string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(url)
	if err != nil {
		return err
	}
	r, _, _ := procShellExecuteW.Call(
		0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(file)), 0, 0, swShowNormal)
	if r <= 32 {
		return fmt.Errorf("ShellExecute failed with code %d", r)
	}
	return nil
}

// messageBox shows a native dialog — the only way to reach a user whose
// console window is hidden.
func messageBox(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	s, _ := syscall.UTF16PtrFromString(text)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(t)),
		mbOK|mbIconError)
}
