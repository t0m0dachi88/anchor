//go:build windows

package keyboard

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

const (
	whKeyboardLL  = 13
	hcAction      = 0
	wmKeyDown     = 0x0100
	wmKeyUp       = 0x0101
	wmSysKeyDown  = 0x0104
	wmSysKeyUp    = 0x0105
	wmQuit        = 0x0012
	defaultBufLen = 64
)

type kbdllHookStruct struct {
	VKCode      uint32
	ScanCode    uint32
	Flags       uint32
	Time        uint32
	DwExtraInfo uintptr
}

type winMsg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      struct{ X, Y int32 }
	Private uint32
}

// Single process-wide callback pointer to avoid exhausting Go's Windows callback table
// and to prevent duplicate WH_KEYBOARD_LL registrations.
var (
	hookCallbackOnce sync.Once
	hookCallbackPtr  uintptr
	activeHook       atomic.Pointer[WindowsHook]
)

func getHookCallbackPtr() uintptr {
	hookCallbackOnce.Do(func() {
		hookCallbackPtr = syscall.NewCallback(lowLevelKeyboardProc)
	})
	return hookCallbackPtr
}

// lowLevelKeyboardProc is the Win32 WH_KEYBOARD_LL callback.
// It executes on the hook's dedicated OS thread and must never block or perform heavy work.
func lowLevelKeyboardProc(nCode int32, wParam uintptr, info *kbdllHookStruct) uintptr {
	if nCode != hcAction || info == nil {
		ret, _, _ := procCallNextHook.Call(0, uintptr(nCode), wParam, uintptr(unsafe.Pointer(info)))
		return ret
	}

	hook := activeHook.Load()
	if hook == nil {
		ret, _, _ := procCallNextHook.Call(0, uintptr(nCode), wParam, uintptr(unsafe.Pointer(info)))
		return ret
	}

	raw := RawKeyInput{
		VKCode:   info.VKCode,
		ScanCode: info.ScanCode,
		Flags:    info.Flags,
	}
	if hook.handleKeyMessage(wParam, raw) {
		// Returning a non-zero value suppresses the key event from reaching other applications.
		return 1
	}

	ret, _, _ := procCallNextHook.Call(0, uintptr(nCode), wParam, uintptr(unsafe.Pointer(info)))
	return ret
}

// WindowsHook owns a Windows WH_KEYBOARD_LL hook and its dedicated OS-thread message loop.
type WindowsHook struct {
	cfg HookConfig

	events         chan KeyEvent
	numLockSignals chan struct{}

	// suppressedMask tracks which interceptable numpad keys had their KEY_DOWN suppressed
	// so their matching KEY_UP is also suppressed cleanly (preventing stuck or orphaned keys)
	// and auto-repeat KEY_DOWN events do not emit duplicate detections.
	// Accessed exclusively on the single OS thread running the hook message loop.
	suppressedMask uint32

	mu       sync.Mutex
	running  atomic.Bool
	stopping atomic.Bool
	threadID uintptr
	done     chan struct{}
}

// NewHook creates a Windows low-level keyboard hook runner.
func NewHook(cfg HookConfig) HookRunner {
	bufLen := cfg.BufferSize
	if bufLen <= 0 {
		bufLen = defaultBufLen
	}
	return &WindowsHook{
		cfg:            cfg,
		events:         make(chan KeyEvent, bufLen),
		numLockSignals: make(chan struct{}, 8),
	}
}

// Events returns the buffered channel receiving intercepted numpad KeyEvents.
func (h *WindowsHook) Events() <-chan KeyEvent {
	return h.events
}

// NumLockSignals returns a coalesced signal channel notified whenever the physical
// Num Lock key is pressed or released.
func (h *WindowsHook) NumLockSignals() <-chan struct{} {
	return h.numLockSignals
}

// IsRunning reports whether the Windows keyboard hook is currently installed and alive.
func (h *WindowsHook) IsRunning() bool {
	return h.running.Load()
}

// Start installs the WH_KEYBOARD_LL hook on a dedicated OS-thread-locked goroutine
// and blocks until the hook is installed or fails.
func (h *WindowsHook) Start() error {
	h.mu.Lock()
	if h.running.Load() {
		h.mu.Unlock()
		return ErrAlreadyRunning
	}
	if !activeHook.CompareAndSwap(nil, h) {
		h.mu.Unlock()
		return ErrAlreadyRunning
	}

	done := make(chan struct{})
	h.done = done
	h.stopping.Store(false)
	h.threadID = 0
	h.suppressedMask = 0
	h.mu.Unlock()

	ready := make(chan error, 1)

	go func() {
		defer close(done)
		defer func() {
			h.running.Store(false)
			activeHook.CompareAndSwap(h, nil)
		}()

		// WH_KEYBOARD_LL callbacks are delivered to the installing thread's message loop.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		tid, _, _ := procGetCurrentTID.Call()
		h.mu.Lock()
		h.threadID = tid
		h.mu.Unlock()

		modHandle, _, _ := procGetModuleHandle.Call(0)
		hookHandle, _, installErr := procSetHookExW.Call(
			whKeyboardLL,
			getHookCallbackPtr(),
			modHandle,
			0,
		)
		if hookHandle == 0 {
			ready <- fmt.Errorf("install WH_KEYBOARD_LL hook failed: %v", installErr)
			return
		}
		defer func() {
			_, _, _ = procUnhookEx.Call(hookHandle)
		}()

		h.running.Store(true)
		ready <- nil

		var msg winMsg
		var loopErr error
		for {
			ret, _, callErr := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			status := int32(ret)
			if status == 0 {
				// Clean WM_QUIT shutdown.
				break
			}
			if status < 0 {
				loopErr = fmt.Errorf("keyboard hook message loop error: %v", callErr)
				break
			}
		}

		h.running.Store(false)
		activeHook.CompareAndSwap(h, nil)

		if !h.stopping.Load() && h.cfg.OnExit != nil {
			if loopErr == nil {
				loopErr = fmt.Errorf("keyboard hook message loop terminated unexpectedly")
			}
			h.cfg.OnExit(loopErr)
		}
	}()

	return <-ready
}

// Stop signals the hook's Win32 message loop to quit and waits for UnhookWindowsHookEx to finish.
func (h *WindowsHook) Stop() {
	h.mu.Lock()
	done := h.done
	tid := h.threadID
	if done == nil {
		h.mu.Unlock()
		return
	}
	h.stopping.Store(true)
	h.mu.Unlock()

	if tid != 0 {
		_, _, _ = procPostThreadW.Call(tid, wmQuit, 0, 0)
	}
	<-done

	h.mu.Lock()
	if h.done == done {
		h.done = nil
		h.threadID = 0
	}
	h.mu.Unlock()
}

// handleKeyMessage runs inside lowLevelKeyboardProc. It returns true ONLY when the
// key event should be suppressed from normal Windows processing.
func (h *WindowsHook) handleKeyMessage(wParam uintptr, raw RawKeyInput) bool {
	var eventType EventType
	switch wParam {
	case wmKeyDown, wmSysKeyDown:
		eventType = EventKeyDown
	case wmKeyUp, wmSysKeyUp:
		eventType = EventKeyUp
	default:
		return false
	}

	key, ok := IdentifyKey(raw)
	if !ok {
		return false
	}

	// Num Lock is never suppressed; signal the monitor goroutine to re-read its state.
	if !key.Interceptable {
		select {
		case h.numLockSignals <- struct{}{}:
		default:
		}
		return false
	}

	bit := uint32(1) << key.BitIndex

	if eventType == EventKeyUp {
		wasSuppressed := h.suppressedMask&bit != 0
		if !wasSuppressed {
			// KEY_DOWN was passed through to the OS, so KEY_UP must also pass through.
			return false
		}
		h.suppressedMask &^= bit
		h.emitKeyEvent(KeyEvent{
			KeyID:     key.ID,
			KeyLabel:  key.Label,
			EventType: EventKeyUp,
			Timestamp: time.Now(),
		})
		return true
	}

	// EventKeyDown: evaluate centralized eligibility with the live OS Num Lock state.
	liveNumLockOn := IsNumLockOn()
	eligible := h.cfg.IsEligible != nil && h.cfg.IsEligible(liveNumLockOn)
	if !eligible {
		return false
	}

	// Suppress auto-repeat KEY_DOWN without emitting duplicate logical key-down events.
	if h.suppressedMask&bit != 0 {
		return true
	}

	h.suppressedMask |= bit
	h.emitKeyEvent(KeyEvent{
		KeyID:     key.ID,
		KeyLabel:  key.Label,
		EventType: EventKeyDown,
		Timestamp: time.Now(),
	})
	return true
}

func (h *WindowsHook) emitKeyEvent(ev KeyEvent) {
	select {
	case h.events <- ev:
	default:
		// Never block the Windows hook callback if consumer falls behind.
	}
}
