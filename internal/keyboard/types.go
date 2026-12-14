package keyboard

import "errors"

// ErrUnsupportedPlatform is returned on non-Windows operating systems.
var ErrUnsupportedPlatform = errors.New("global numpad hook is only supported on Windows")

// ErrAlreadyRunning is returned if Start is called while a hook is already active.
var ErrAlreadyRunning = errors.New("keyboard hook is already running")

// EligibilityFunc evaluates whether numpad interception is currently permitted.
// It is called synchronously inside the low-level keyboard hook callback, so
// implementations must be lock-free and non-blocking.
type EligibilityFunc func(liveNumLockOn bool) bool

// HookConfig supplies callbacks and channel sizing for the keyboard hook.
type HookConfig struct {
	// IsEligible checks centralized capture eligibility for a numpad event.
	IsEligible EligibilityFunc
	// OnExit is called if the hook message loop exits unexpectedly while running.
	OnExit func(err error)
	// BufferSize configures the buffered KeyEvent channel capacity (default 64).
	BufferSize int
}

// HookRunner defines the lifecycle interface of the platform keyboard hook.
type HookRunner interface {
	Start() error
	Stop()
	IsRunning() bool
	Events() <-chan KeyEvent
	NumLockSignals() <-chan struct{}
}
