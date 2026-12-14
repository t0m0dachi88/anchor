//go:build windows

package hotkey

import (
	"fmt"
	"runtime"
	"sync"
	"syscall"
	"unsafe"
)

const (
	hotkeyID = 0xA11
	wmHotKey = 0x0312
	wmQuit   = 0x0012
)

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	procRegisterHotKey = user32.NewProc("RegisterHotKey")
	procUnregisterKey  = user32.NewProc("UnregisterHotKey")
	procGetMessageW    = user32.NewProc("GetMessageW")
	procPostThreadMsgW = user32.NewProc("PostThreadMessageW")

	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentThreadID = kernel32.NewProc("GetCurrentThreadId")
)

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

// Manager registers a single Windows global hotkey using RegisterHotKey
// with MOD_NOREPEAT on a dedicated OS-thread-locked message loop.
// It does not install any keyboard hook and does not intercept regular typing.
type Manager struct {
	shortcut  Shortcut
	onTrigger func()

	mu       sync.Mutex
	started  bool
	threadID uintptr
	done     chan struct{}
	stopOnce sync.Once
}

// NewManager creates a global hotkey manager for the given parsed Shortcut.
func NewManager(shortcut Shortcut, onTrigger func()) *Manager {
	return &Manager{
		shortcut:  shortcut,
		onTrigger: onTrigger,
		done:      make(chan struct{}),
	}
}

// Start registers the configured global shortcut and begins listening for WM_HOTKEY events.
func (m *Manager) Start() error {
	m.mu.Lock()
	if m.started {
		m.mu.Unlock()
		return nil
	}
	m.started = true
	m.mu.Unlock()

	ready := make(chan error, 1)

	go func() {
		defer close(m.done)

		// Win32 RegisterHotKey and GetMessageW are bound to the calling OS thread.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := procGetCurrentThreadID.Call()
		m.mu.Lock()
		m.threadID = tid
		m.mu.Unlock()

		flags := uintptr(m.shortcut.Modifiers | ModNoRepeat)
		ok, _, callErr := procRegisterHotKey.Call(0, hotkeyID, flags, uintptr(m.shortcut.KeyCode))
		if ok == 0 {
			ready <- fmt.Errorf("%s could not be registered (%v; it may already be in use by another application)", m.shortcut.Label, callErr)
			return
		}
		defer procUnregisterKey.Call(0, hotkeyID)

		ready <- nil

		var msg winMsg
		for {
			ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(ret) <= 0 {
				return
			}
			if msg.Message == wmHotKey && msg.WParam == hotkeyID && m.onTrigger != nil {
				m.onTrigger()
			}
		}
	}()

	return <-ready
}

// Stop signals the Win32 message loop to exit and waits for UnregisterHotKey to complete.
func (m *Manager) Stop() {
	m.stopOnce.Do(func() {
		m.mu.Lock()
		started := m.started
		tid := m.threadID
		m.mu.Unlock()

		if !started {
			return
		}
		if tid != 0 {
			_, _, _ = procPostThreadMsgW.Call(tid, wmQuit, 0, 0)
		}
		<-m.done
	})
}
