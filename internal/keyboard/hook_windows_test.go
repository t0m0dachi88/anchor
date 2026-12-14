//go:build windows

package keyboard

import (
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestWindowsHookInstallDuplicateAndCleanShutdown(t *testing.T) {
	beforeGoroutines := runtime.NumGoroutine()

	hook := NewHook(HookConfig{
		IsEligible: func(bool) bool { return false },
	})

	if err := hook.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}
	if !hook.IsRunning() {
		t.Fatal("expected hook.IsRunning() == true after Start")
	}

	// Duplicate Start on same instance must fail.
	if err := hook.Start(); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning on duplicate Start, got %v", err)
	}

	// Duplicate Start on a second instance must also fail.
	second := NewHook(HookConfig{
		IsEligible: func(bool) bool { return false },
	})
	if err := second.Start(); !errors.Is(err, ErrAlreadyRunning) {
		t.Fatalf("expected ErrAlreadyRunning for second hook instance, got %v", err)
	}

	hook.Stop()
	if hook.IsRunning() {
		t.Fatal("expected hook.IsRunning() == false after Stop")
	}

	// Calling Stop a second time must be a safe no-op.
	hook.Stop()

	// Allow runtime scheduler a moment to settle and verify no goroutine leak.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= beforeGoroutines {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if after := runtime.NumGoroutine(); after > beforeGoroutines {
		t.Fatalf("goroutine leak detected: before=%d after=%d", beforeGoroutines, after)
	}
}

func TestWindowsHookSuppressionAndStuckKeySafety(t *testing.T) {
	eligible := false
	h := NewHook(HookConfig{
		IsEligible: func(bool) bool { return eligible },
	}).(*WindowsHook)

	numpad5 := RawKeyInput{VKCode: VKClear, ScanCode: ScanNumpad5, Flags: 0}
	numLock := RawKeyInput{VKCode: VKNumLock, ScanCode: ScanNumLock, Flags: FlagExtended}

	// 1. Not eligible -> KEY_DOWN and KEY_UP pass through without events.
	if h.handleKeyMessage(wmKeyDown, numpad5) {
		t.Fatal("must not suppress KEY_DOWN when ineligible")
	}
	if h.handleKeyMessage(wmKeyUp, numpad5) {
		t.Fatal("must not suppress KEY_UP when ineligible")
	}
	if len(h.events) != 0 {
		t.Fatalf("expected 0 events when ineligible, got %d", len(h.events))
	}

	// 2. Press while ineligible, then become eligible before release -> KEY_UP must STILL pass through (no stuck key).
	if h.handleKeyMessage(wmKeyDown, numpad5) {
		t.Fatal("must not suppress KEY_DOWN when ineligible")
	}
	eligible = true
	if h.handleKeyMessage(wmKeyUp, numpad5) {
		t.Fatal("must pass through KEY_UP when matching KEY_DOWN was not suppressed")
	}

	// 3. Eligible -> KEY_DOWN suppressed & dispatched; repeat suppressed without duplicate event; KEY_UP suppressed & dispatched.
	if !h.handleKeyMessage(wmKeyDown, numpad5) {
		t.Fatal("expected KEY_DOWN suppression when eligible")
	}
	if !h.handleKeyMessage(wmKeyDown, numpad5) {
		t.Fatal("expected auto-repeat KEY_DOWN suppression")
	}
	if len(h.events) != 1 {
		t.Fatalf("expected 1 KEY_DOWN event (auto-repeat deduplicated), got %d", len(h.events))
	}

	// Even if eligibility turns OFF while key is held, matching KEY_UP must still be suppressed & cleared.
	eligible = false
	if !h.handleKeyMessage(wmKeyUp, numpad5) {
		t.Fatal("expected matching KEY_UP suppression to prevent orphaned release")
	}
	if len(h.events) != 2 {
		t.Fatalf("expected KEY_DOWN + KEY_UP events, got %d", len(h.events))
	}

	ev1 := <-h.events
	ev2 := <-h.events
	if ev1.KeyID != Key5 || ev1.EventType != EventKeyDown {
		t.Fatalf("unexpected first event: %+v", ev1)
	}
	if ev2.KeyID != Key5 || ev2.EventType != EventKeyUp {
		t.Fatalf("unexpected second event: %+v", ev2)
	}

	// 4. Num Lock is NEVER suppressed even when eligible, and signals NumLockSignals.
	eligible = true
	if h.handleKeyMessage(wmKeyDown, numLock) {
		t.Fatal("Num Lock key must never be suppressed")
	}
	select {
	case <-h.numLockSignals:
	default:
		t.Fatal("expected NumLockSignals notification on Num Lock key event")
	}
}
