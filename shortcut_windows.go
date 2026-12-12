//go:build windows

package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var registerHotKey = user32.NewProc("RegisterHotKey")
var unregisterHotKey = user32.NewProc("UnregisterHotKey")
var getMessage = user32.NewProc("GetMessageW")
var postThreadMessage = user32.NewProc("PostThreadMessageW")
var kernel32 = syscall.NewLazyDLL("kernel32.dll")
var getCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}
type shortcutManager struct {
	stop     chan struct{}
	threadID chan uintptr
	done     chan struct{}
	toggle   func()
}

func newShortcutManager(fn func()) *shortcutManager {
	return &shortcutManager{stop: make(chan struct{}), threadID: make(chan uintptr, 1), done: make(chan struct{}), toggle: fn}
}
func (s *shortcutManager) Start() error {
	ready := make(chan error, 1)
	go func() {
		defer close(s.done) // Windows message loop must remain on one OS thread.
		lockThread()
		defer unlockThread()
		id, _, _ := getCurrentThreadID.Call()
		s.threadID <- id
		ok, _, _ := registerHotKey.Call(0, 0xA11, 0x0002|0x0004|0x4000, 0x20)
		if ok == 0 {
			ready <- errors.New("Ctrl+Shift+Space is unavailable (already registered or denied)")
			return
		}
		defer unregisterHotKey.Call(0, 0xA11)
		ready <- nil
		var m msg
		for {
			ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
			if int32(ret) <= 0 {
				return
			}
			if m.Message == 0x0312 && m.WParam == 0xA11 {
				s.toggle()
			}
		}
	}()
	return <-ready
}
func (s *shortcutManager) Stop() {
	select {
	case <-s.done:
		return
	default:
	}
	select {
	case id := <-s.threadID:
		postThreadMessage.Call(id, 0x0012, 0, 0)
	default:
	}
}
func startupSupported() bool { return true }
func startupEnabled() bool   { _, err := os.Stat(startupPath()); return err == nil }
func setStartup(on bool) error {
	path := startupPath()
	if !on {
		if e := os.Remove(path); e != nil && !os.IsNotExist(e) {
			return e
		}
		return nil
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	return os.WriteFile(path, []byte("@echo off\r\nstart \"\" \""+exe+"\"\r\n"), 0600)
}
func startupPath() string {
	return os.Getenv("APPDATA") + `\Microsoft\Windows\Start Menu\Programs\Startup\Anchor.cmd`
}
