package capture

import (
	"errors"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"changeme/internal/keyboard"
)

type mockHook struct {
	cfg            keyboard.HookConfig
	events         chan keyboard.KeyEvent
	numLockSignals chan struct{}
	startErr       error
	running        atomic.Bool
	startCount     atomic.Int32
	stopCount      atomic.Int32
}

func newMockHook(cfg keyboard.HookConfig, startErr error) *mockHook {
	return &mockHook{
		cfg:            cfg,
		events:         make(chan keyboard.KeyEvent, 16),
		numLockSignals: make(chan struct{}, 8),
		startErr:       startErr,
	}
}

func (m *mockHook) Start() error {
	m.startCount.Add(1)
	if m.startErr != nil {
		return m.startErr
	}
	m.running.Store(true)
	return nil
}

func (m *mockHook) Stop() {
	m.stopCount.Add(1)
	m.running.Store(false)
}

func (m *mockHook) IsRunning() bool                  { return m.running.Load() }
func (m *mockHook) Events() <-chan keyboard.KeyEvent { return m.events }
func (m *mockHook) NumLockSignals() <-chan struct{}  { return m.numLockSignals }

func TestIsCaptureEligibleTruthTable(t *testing.T) {
	tests := []struct {
		captureOn   bool
		numLockOn   bool
		hookRunning bool
		want        bool
	}{
		{false, true, true, false},
		{true, true, true, false},
		{false, false, true, false},
		{true, false, true, true}, // ONLY valid combination
		{false, true, false, false},
		{true, true, false, false},
		{false, false, false, false},
		{true, false, false, false},
	}

	for _, tc := range tests {
		got := IsCaptureEligible(tc.captureOn, tc.numLockOn, tc.hookRunning)
		if got != tc.want {
			t.Errorf("IsCaptureEligible(capture=%v, numLock=%v, hook=%v) = %v, want %v",
				tc.captureOn, tc.numLockOn, tc.hookRunning, got, tc.want)
		}
	}
}

func TestEngineLifecycleEligibilityAndTransitions(t *testing.T) {
	beforeGoroutines := runtime.NumGoroutine()

	var numLockOn atomic.Bool
	numLockOn.Store(true) // Start with Num Lock ON

	var hook *mockHook
	var mu sync.Mutex
	var keyEvents []DetectedKeyEvent

	engine := NewEngine(Options{
		ReadNumLock:         func() bool { return numLockOn.Load() },
		NumLockPollInterval: 15 * time.Millisecond,
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			hook = newMockHook(cfg, nil)
			return hook
		},
		OnKeyEvent: func(ev DetectedKeyEvent) {
			mu.Lock()
			keyEvents = append(keyEvents, ev)
			mu.Unlock()
		},
	})

	// Scenario 1: Launch Anchor -> capture mode MUST be OFF.
	initial := engine.Status()
	if initial.CaptureEnabled || initial.CaptureReady {
		t.Fatalf("expected CaptureEnabled=false and CaptureReady=false on launch, got %+v", initial)
	}

	if err := engine.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	// Duplicate Start must not install a second hook.
	if err := engine.Start(); err != nil {
		t.Fatalf("second Start failed: %v", err)
	}
	if hook.startCount.Load() != 1 {
		t.Fatalf("expected exactly 1 hook start, got %d", hook.startCount.Load())
	}

	// Scenario 2: Num Lock ON + capture OFF -> not eligible.
	if engine.CheckEligibilityLive(true) || engine.Status().CaptureReady {
		t.Fatal("must not be eligible when Num Lock is ON and capture is OFF")
	}

	// Scenario 3: Num Lock ON + capture ON -> not eligible.
	st := engine.SetCaptureEnabled(true)
	if st.CaptureReady || engine.CheckEligibilityLive(true) {
		t.Fatal("must not be eligible when Num Lock is ON even if capture is ON")
	}

	// Scenario 7: Turn Num Lock OFF while capture is active -> eligible immediately.
	numLockOn.Store(false)
	hook.numLockSignals <- struct{}{}

	waitForCondition(t, 300*time.Millisecond, func() bool {
		s := engine.Status()
		return !s.NumLockOn && s.CaptureReady
	}, "expected CaptureReady=true after Num Lock turned OFF")

	// Scenario 5: Num Lock OFF + capture ON -> numpad events detected and dispatched.
	hook.events <- keyboard.KeyEvent{KeyID: keyboard.Key7, KeyLabel: "7", EventType: keyboard.EventKeyDown, Timestamp: time.Now()}
	hook.events <- keyboard.KeyEvent{KeyID: keyboard.Key7, KeyLabel: "7", EventType: keyboard.EventKeyUp, Timestamp: time.Now()}

	waitForCondition(t, 300*time.Millisecond, func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(keyEvents) == 2
	}, "expected 2 dispatched key events")

	st = engine.Status()
	if st.LastEvent == nil || st.LastEvent.KeyID != keyboard.Key7 || st.LastEvent.EventType != keyboard.EventKeyUp {
		t.Fatalf("unexpected LastEvent: %+v", st.LastEvent)
	}

	// Scenario 6: Turn Num Lock ON while capture is active -> interception stops immediately.
	numLockOn.Store(true)
	hook.numLockSignals <- struct{}{}
	waitForCondition(t, 300*time.Millisecond, func() bool {
		s := engine.Status()
		return s.NumLockOn && !s.CaptureReady
	}, "expected CaptureReady=false immediately after Num Lock turned ON")

	// Scenario 8: Turn Num Lock OFF then toggle capture OFF -> stops immediately.
	numLockOn.Store(false)
	hook.numLockSignals <- struct{}{}
	waitForCondition(t, 300*time.Millisecond, func() bool { return engine.Status().CaptureReady }, "expected CaptureReady=true")

	st = engine.ToggleCapture()
	if st.CaptureEnabled || st.CaptureReady {
		t.Fatalf("expected CaptureEnabled=false and CaptureReady=false after toggle OFF, got %+v", st)
	}

	// Scenario 12: Stopping engine removes hook and leaks no goroutines.
	engine.Stop()
	if hook.stopCount.Load() != 1 {
		t.Fatalf("expected hook.Stop() called once, got %d", hook.stopCount.Load())
	}

	waitForCondition(t, 500*time.Millisecond, func() bool {
		return runtime.NumGoroutine() <= beforeGoroutines
	}, "expected goroutine count to return to baseline after Stop")
}

func TestEngineHookInstallFailureAndUnexpectedExit(t *testing.T) {
	// 1. Install failure -> CaptureReady must remain NO.
	failEngine := NewEngine(Options{
		ReadNumLock: func() bool { return false },
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			return newMockHook(cfg, errors.New("SetWindowsHookExW denied"))
		},
	})
	if err := failEngine.Start(); err == nil {
		t.Fatal("expected Start to return hook install error")
	}
	defer failEngine.Stop()

	st := failEngine.SetCaptureEnabled(true)
	if st.HookRunning || st.CaptureReady || st.HookError == "" {
		t.Fatalf("expected HookRunning=false, CaptureReady=false, and non-empty HookError, got %+v", st)
	}

	// 2. Unexpected termination while running -> CaptureReady flips to NO visibly.
	var liveHook *mockHook
	exitEngine := NewEngine(Options{
		ReadNumLock: func() bool { return false },
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			liveHook = newMockHook(cfg, nil)
			return liveHook
		},
	})
	if err := exitEngine.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	defer exitEngine.Stop()

	if st := exitEngine.SetCaptureEnabled(true); !st.CaptureReady {
		t.Fatalf("expected CaptureReady=true before unexpected exit, got %+v", st)
	}

	liveHook.cfg.OnExit(errors.New("hook terminated unexpectedly"))

	st = exitEngine.Status()
	if st.HookRunning || st.CaptureReady || st.HookError == "" {
		t.Fatalf("expected CaptureReady=false and visible HookError after unexpected exit, got %+v", st)
	}
}

func waitForCondition(t *testing.T, timeout time.Duration, cond func() bool, msg string) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal(msg)
}
