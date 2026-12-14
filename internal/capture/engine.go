package capture

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"changeme/internal/keyboard"
)

const (
	defaultNumLockPollInterval   = 250 * time.Millisecond
	defaultNumLockSettleInterval = 20 * time.Millisecond
)

// IsCaptureEligible is the single centralized capture eligibility condition.
//
// Numpad interception is permitted ONLY when:
//  1. Anchor Capture Mode is ON,
//  2. Num Lock is OFF, and
//  3. The low-level keyboard hook is running.
func IsCaptureEligible(captureModeEnabled, numLockOn, hookRunning bool) bool {
	return captureModeEnabled && !numLockOn && hookRunning
}

// DetectedKeyEvent is the structured numpad event emitted to the application layer and UI.
type DetectedKeyEvent struct {
	KeyID     keyboard.KeyID     `json:"keyId"`
	KeyLabel  string             `json:"keyLabel"`
	EventType keyboard.EventType `json:"eventType"`
	Seq       uint64             `json:"seq"`
	Timestamp string             `json:"timestamp"`
}

// Status is a consistent snapshot of the capture engine's runtime state.
type Status struct {
	CaptureEnabled bool
	NumLockOn      bool
	HookRunning    bool
	HookError      string
	CaptureReady   bool
	LastEvent      *DetectedKeyEvent
}

// Options configures dependencies for Engine (with sensible production defaults).
type Options struct {
	HookFactory         func(cfg keyboard.HookConfig) keyboard.HookRunner
	ReadNumLock         func() bool
	NumLockPollInterval time.Duration
	OnStatusChange      func(status Status)
	OnKeyEvent          func(event DetectedKeyEvent)
}

// Engine owns capture mode state, Num Lock monitoring, keyboard hook lifecycle,
// centralized capture eligibility, and dispatched numpad events.
type Engine struct {
	hookFactory         func(cfg keyboard.HookConfig) keyboard.HookRunner
	readNumLock         func() bool
	numLockPollInterval time.Duration
	onStatusChange      func(status Status)
	onKeyEvent          func(event DetectedKeyEvent)

	// Atomic flags allow the Win32 WH_KEYBOARD_LL callback to evaluate eligibility
	// without acquiring any mutex.
	captureEnabled atomic.Bool
	numLockOn      atomic.Bool
	hookRunning    atomic.Bool

	syncSignal chan struct{}

	mu        sync.Mutex
	started   bool
	hook      keyboard.HookRunner
	hookError string
	lastEvent *DetectedKeyEvent
	eventSeq  uint64
	activeKey map[keyboard.KeyID]bool
	cancel    context.CancelFunc
	wg        sync.WaitGroup
}

// NewEngine creates a new capture Engine. Capture Mode always starts OFF.
func NewEngine(opts Options) *Engine {
	hookFactory := opts.HookFactory
	if hookFactory == nil {
		hookFactory = keyboard.NewHook
	}
	readNumLock := opts.ReadNumLock
	if readNumLock == nil {
		readNumLock = keyboard.IsNumLockOn
	}
	pollInterval := opts.NumLockPollInterval
	if pollInterval <= 0 {
		pollInterval = defaultNumLockPollInterval
	}

	e := &Engine{
		hookFactory:         hookFactory,
		readNumLock:         readNumLock,
		numLockPollInterval: pollInterval,
		onStatusChange:      opts.OnStatusChange,
		onKeyEvent:          opts.OnKeyEvent,
		syncSignal:          make(chan struct{}, 4),
		activeKey:           make(map[keyboard.KeyID]bool),
	}

	// Capture Mode is always OFF on launch; read initial Num Lock without altering it.
	e.captureEnabled.Store(false)
	e.numLockOn.Store(readNumLock())
	e.hookRunning.Store(false)

	return e
}

// CheckEligibilityLive is called by the low-level keyboard hook callback using the
// live OS Num Lock state. It is lock-free and never blocks.
func (e *Engine) CheckEligibilityLive(liveNumLockOn bool) bool {
	if e.numLockOn.Load() != liveNumLockOn {
		// Notify the background monitor to reconcile and push the Num Lock change to UI.
		select {
		case e.syncSignal <- struct{}{}:
		default:
		}
	}
	return IsCaptureEligible(e.captureEnabled.Load(), liveNumLockOn, e.hookRunning.Load())
}

// Start installs the keyboard hook and begins monitoring Num Lock and key events.
// Calling Start while already started is a safe no-op that avoids duplicate hook registration.
func (e *Engine) Start() error {
	e.mu.Lock()
	if e.started {
		e.mu.Unlock()
		return nil
	}
	e.started = true

	// Refresh initial Num Lock state before starting hook/monitor.
	e.numLockOn.Store(e.readNumLock())

	hook := e.hookFactory(keyboard.HookConfig{
		IsEligible: e.CheckEligibilityLive,
		OnExit:     e.handleUnexpectedHookExit,
	})
	e.hook = hook

	ctx, cancel := context.WithCancel(context.Background())
	e.cancel = cancel
	e.mu.Unlock()

	startErr := hook.Start()

	e.mu.Lock()
	if startErr != nil {
		e.hookRunning.Store(false)
		e.hookError = startErr.Error()
	} else {
		e.hookRunning.Store(true)
		e.hookError = ""
	}
	status := e.statusLocked()
	e.mu.Unlock()

	e.wg.Add(1)
	go e.runLoop(ctx, hook)

	e.notifyStatus(status)
	return startErr
}

// Stop cleanly unhooks the keyboard hook and waits for the background loop to exit.
func (e *Engine) Stop() {
	e.mu.Lock()
	if !e.started {
		e.mu.Unlock()
		return
	}
	cancel := e.cancel
	hook := e.hook
	e.started = false
	e.cancel = nil
	e.hook = nil
	e.hookRunning.Store(false)
	e.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if hook != nil {
		hook.Stop()
	}
	e.wg.Wait()
}

// SetCaptureEnabled sets Anchor Capture Mode explicitly and recalculates eligibility.
func (e *Engine) SetCaptureEnabled(enabled bool) Status {
	e.mu.Lock()
	e.captureEnabled.Store(enabled)
	e.numLockOn.Store(e.readNumLock())
	status := e.statusLocked()
	e.mu.Unlock()

	e.notifyStatus(status)
	return status
}

// ToggleCapture flips Anchor Capture Mode and recalculates eligibility immediately.
func (e *Engine) ToggleCapture() Status {
	e.mu.Lock()
	next := !e.captureEnabled.Load()
	e.captureEnabled.Store(next)
	e.numLockOn.Store(e.readNumLock())
	status := e.statusLocked()
	e.mu.Unlock()

	e.notifyStatus(status)
	return status
}

// Status returns a consistent point-in-time snapshot of the capture engine.
func (e *Engine) Status() Status {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.statusLocked()
}

func (e *Engine) statusLocked() Status {
	captureOn := e.captureEnabled.Load()
	numLockOn := e.numLockOn.Load()
	hookRunning := e.hookRunning.Load()

	var lastCopy *DetectedKeyEvent
	if e.lastEvent != nil {
		cp := *e.lastEvent
		lastCopy = &cp
	}

	return Status{
		CaptureEnabled: captureOn,
		NumLockOn:      numLockOn,
		HookRunning:    hookRunning,
		HookError:      e.hookError,
		CaptureReady:   IsCaptureEligible(captureOn, numLockOn, hookRunning),
		LastEvent:      lastCopy,
	}
}

func (e *Engine) runLoop(ctx context.Context, hook keyboard.HookRunner) {
	defer e.wg.Done()

	pollTicker := time.NewTicker(e.numLockPollInterval)
	defer pollTicker.Stop()

	var settleTimer *time.Timer
	var settleC <-chan time.Time

	stopSettle := func() {
		if settleTimer != nil {
			if !settleTimer.Stop() {
				select {
				case <-settleTimer.C:
				default:
				}
			}
			settleTimer = nil
			settleC = nil
		}
	}
	defer stopSettle()

	eventsCh := hook.Events()
	numLockCh := hook.NumLockSignals()

	for {
		select {
		case <-ctx.Done():
			return

		case ev, ok := <-eventsCh:
			if !ok {
				eventsCh = nil
				continue
			}
			e.processKeyEvent(ev)

		case _, ok := <-numLockCh:
			if !ok {
				numLockCh = nil
				continue
			}
			e.syncNumLock()
			// WH_KEYBOARD_LL fires on VK_NUMLOCK KEY_DOWN just before Windows flips the toggle bit;
			// re-check shortly after so the UI updates immediately even while the key is held.
			stopSettle()
			settleTimer = time.NewTimer(defaultNumLockSettleInterval)
			settleC = settleTimer.C

		case <-settleC:
			settleTimer = nil
			settleC = nil
			e.syncNumLock()

		case <-e.syncSignal:
			e.syncNumLock()

		case <-pollTicker.C:
			e.syncNumLock()
		}
	}
}

func (e *Engine) syncNumLock() {
	current := e.readNumLock()
	prev := e.numLockOn.Swap(current)
	if prev == current {
		return
	}

	e.mu.Lock()
	status := e.statusLocked()
	e.mu.Unlock()

	e.notifyStatus(status)
}

func (e *Engine) processKeyEvent(ev keyboard.KeyEvent) {
	e.mu.Lock()
	captureOn := e.captureEnabled.Load()
	numLockOn := e.numLockOn.Load()
	hookRunning := e.hookRunning.Load()
	eligible := IsCaptureEligible(captureOn, numLockOn, hookRunning)

	switch ev.EventType {
	case keyboard.EventKeyDown:
		if !eligible {
			e.mu.Unlock()
			return
		}
		e.activeKey[ev.KeyID] = true
	case keyboard.EventKeyUp:
		wasActive := e.activeKey[ev.KeyID]
		delete(e.activeKey, ev.KeyID)
		if !eligible && !wasActive {
			e.mu.Unlock()
			return
		}
	default:
		e.mu.Unlock()
		return
	}

	e.eventSeq++
	ts := ev.Timestamp
	if ts.IsZero() {
		ts = time.Now()
	}
	detected := DetectedKeyEvent{
		KeyID:     ev.KeyID,
		KeyLabel:  ev.KeyLabel,
		EventType: ev.EventType,
		Seq:       e.eventSeq,
		Timestamp: ts.Format(time.RFC3339Nano),
	}
	e.lastEvent = &detected
	status := e.statusLocked()
	e.mu.Unlock()

	if e.onKeyEvent != nil {
		e.onKeyEvent(detected)
	}
	e.notifyStatus(status)
}

func (e *Engine) handleUnexpectedHookExit(err error) {
	e.mu.Lock()
	e.hookRunning.Store(false)
	if err != nil {
		e.hookError = err.Error()
	} else {
		e.hookError = "keyboard hook stopped unexpectedly"
	}
	status := e.statusLocked()
	e.mu.Unlock()

	e.notifyStatus(status)
}

func (e *Engine) notifyStatus(status Status) {
	if e.onStatusChange != nil {
		e.onStatusChange(status)
	}
}
