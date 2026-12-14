package app

import (
	"context"
	"errors"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"

	"changeme/internal/capture"
	"changeme/internal/config"
	"changeme/internal/hotkey"
	"changeme/internal/keyboard"
	"changeme/internal/startup"
)

type fakeStartup struct {
	supported bool
	enabled   bool
	setErr    error
}

func (f *fakeStartup) Status() startup.Status {
	detail := "Disabled."
	if f.enabled {
		detail = "Enabled."
	}
	return startup.Status{
		Supported: f.supported,
		Enabled:   f.enabled,
		Detail:    detail,
	}
}

func (f *fakeStartup) SetEnabled(enabled bool) error {
	if f.setErr != nil {
		return f.setErr
	}
	f.enabled = enabled
	return nil
}

type fakeHotkeyRunner struct {
	shortcut  hotkey.Shortcut
	onTrigger func()
	startErr  error
	started   bool
	stopped   bool
}

func (f *fakeHotkeyRunner) Start() error {
	f.started = true
	return f.startErr
}

func (f *fakeHotkeyRunner) Stop() {
	f.stopped = true
}

type fakeKeyboardHook struct {
	cfg            keyboard.HookConfig
	events         chan keyboard.KeyEvent
	numLockSignals chan struct{}
	startErr       error
	running        atomic.Bool
	stopped        atomic.Bool
}

func newFakeKeyboardHook(cfg keyboard.HookConfig, startErr error) *fakeKeyboardHook {
	return &fakeKeyboardHook{
		cfg:            cfg,
		events:         make(chan keyboard.KeyEvent, 16),
		numLockSignals: make(chan struct{}, 8),
		startErr:       startErr,
	}
}

func (f *fakeKeyboardHook) Start() error {
	if f.startErr != nil {
		return f.startErr
	}
	f.running.Store(true)
	return nil
}

func (f *fakeKeyboardHook) Stop() {
	f.stopped.Store(true)
	f.running.Store(false)
}

func (f *fakeKeyboardHook) IsRunning() bool                  { return f.running.Load() }
func (f *fakeKeyboardHook) Events() <-chan keyboard.KeyEvent { return f.events }
func (f *fakeKeyboardHook) NumLockSignals() <-chan struct{}  { return f.numLockSignals }

func TestAnchorServiceProfilesAndPersistence(t *testing.T) {
	storePath := filepath.Join(t.TempDir(), "config.json")
	var mu sync.Mutex
	var emitted []AppState

	svc, err := NewAnchorService(Options{
		Store:       config.NewStore(storePath),
		Startup:     &fakeStartup{supported: true},
		ReadNumLock: func() bool { return true },
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			return newFakeKeyboardHook(cfg, nil)
		},
		EmitState: func(state AppState) {
			mu.Lock()
			emitted = append(emitted, state)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("NewAnchorService failed: %v", err)
	}

	state := svc.GetState()
	if len(state.Profiles) != 1 || state.ActiveProfile != config.DefaultProfileID {
		t.Fatalf("unexpected initial state: %+v", state)
	}
	if state.CaptureEnabled || state.CaptureReady {
		t.Fatalf("capture must be disabled on initial launch: %+v", state)
	}

	// Whitespace-only name must fail.
	if _, err := svc.CreateProfile("   "); err == nil {
		t.Fatal("expected error for blank profile name")
	}

	// Duplicate name (case-insensitive) must fail.
	if _, err := svc.CreateProfile("default"); err == nil {
		t.Fatal("expected error for duplicate profile name")
	}

	// Create and auto-select new profile.
	created, err := svc.CreateProfile("  Editing  ")
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}
	if len(created.Profiles) != 2 || created.Profiles[1].Name != "Editing" {
		t.Fatalf("unexpected profiles after create: %+v", created.Profiles)
	}
	editingID := created.Profiles[1].ID
	if created.ActiveProfile != editingID {
		t.Fatalf("expected newly created profile %q to be active, got %q", editingID, created.ActiveProfile)
	}

	// Select back to default.
	selected, err := svc.SelectProfile(config.DefaultProfileID)
	if err != nil {
		t.Fatalf("SelectProfile failed: %v", err)
	}
	if selected.ActiveProfile != config.DefaultProfileID {
		t.Fatalf("expected default active profile, got %q", selected.ActiveProfile)
	}

	// Unknown profile returns error.
	if _, err := svc.SelectProfile("does-not-exist"); err == nil {
		t.Fatal("expected error for unknown profile")
	}

	// Re-open store in a fresh service instance to verify JSON persistence.
	reloadedSvc, err := NewAnchorService(Options{
		Store:       config.NewStore(storePath),
		Startup:     &fakeStartup{supported: true},
		ReadNumLock: func() bool { return true },
	})
	if err != nil {
		t.Fatalf("reload service failed: %v", err)
	}
	reloaded := reloadedSvc.GetState()
	if len(reloaded.Profiles) != 2 || reloaded.Profiles[1].Name != "Editing" {
		t.Fatalf("profiles did not persist across restart: %+v", reloaded.Profiles)
	}
	if reloaded.ActiveProfile != config.DefaultProfileID {
		t.Fatalf("active profile did not persist: %q", reloaded.ActiveProfile)
	}

	mu.Lock()
	count := len(emitted)
	mu.Unlock()
	if count != 2 {
		t.Fatalf("expected 2 state events emitted, got %d", count)
	}
}

func TestAnchorServiceGlobalHotkeyHookAndKeyEvents(t *testing.T) {
	var hkRunner *fakeHotkeyRunner
	var kbHook *fakeKeyboardHook
	var numLockOn atomic.Bool
	numLockOn.Store(false) // Num Lock OFF

	var mu sync.Mutex
	var emittedStates []AppState
	var emittedKeys []capture.DetectedKeyEvent

	svc, err := NewAnchorService(Options{
		Store:               config.NewStore(filepath.Join(t.TempDir(), "config.json")),
		Startup:             &fakeStartup{supported: true},
		ReadNumLock:         func() bool { return numLockOn.Load() },
		NumLockPollInterval: 20 * time.Millisecond,
		HotkeyFactory: func(sc hotkey.Shortcut, onTrigger func()) HotkeyRunner {
			hkRunner = &fakeHotkeyRunner{shortcut: sc, onTrigger: onTrigger}
			return hkRunner
		},
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			kbHook = newFakeKeyboardHook(cfg, nil)
			return kbHook
		},
		EmitState: func(state AppState) {
			mu.Lock()
			emittedStates = append(emittedStates, state)
			mu.Unlock()
		},
		EmitKey: func(ev capture.DetectedKeyEvent) {
			mu.Lock()
			emittedKeys = append(emittedKeys, ev)
			mu.Unlock()
		},
	})
	if err != nil {
		t.Fatalf("NewAnchorService failed: %v", err)
	}

	if err := svc.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("ServiceStartup failed: %v", err)
	}
	if hkRunner == nil || !hkRunner.started {
		t.Fatal("expected hotkey runner to start")
	}
	if kbHook == nil || !kbHook.IsRunning() {
		t.Fatal("expected keyboard hook to start")
	}

	st := svc.GetState()
	if !st.HookRunning || !st.ShortcutRegistered || st.CaptureEnabled || st.CaptureReady {
		t.Fatalf("unexpected post-startup state: %+v", st)
	}

	// Simulate Ctrl+Shift+Space global hotkey toggle ON (with Num Lock OFF -> CaptureReady=true).
	hkRunner.onTrigger()
	st = svc.GetState()
	if !st.CaptureEnabled || !st.CaptureReady {
		t.Fatalf("expected CaptureEnabled=true and CaptureReady=true, got %+v", st)
	}

	// Dispatch a detected numpad key through the hook channel.
	kbHook.events <- keyboard.KeyEvent{
		KeyID:     keyboard.KeyEnter,
		KeyLabel:  "Enter",
		EventType: keyboard.EventKeyDown,
		Timestamp: time.Now(),
	}

	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := len(emittedKeys)
		mu.Unlock()
		if n > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}

	st = svc.GetState()
	if st.LastKeyID != "enter" || st.LastKeyLabel != "Enter" || st.LastEventType != "KEY_DOWN" || st.LastEventSeq == 0 {
		t.Fatalf("expected LastKey Enter KEY_DOWN in state, got %+v", st)
	}

	// Toggle capture OFF via UI method.
	state, err := svc.ToggleCapture()
	if err != nil {
		t.Fatalf("ToggleCapture failed: %v", err)
	}
	if state.CaptureEnabled || state.CaptureReady {
		t.Fatalf("expected capture disabled after toggle, got %+v", state)
	}

	if err := svc.ServiceShutdown(); err != nil {
		t.Fatalf("ServiceShutdown failed: %v", err)
	}
	if !hkRunner.stopped || !kbHook.stopped.Load() {
		t.Fatal("expected both hotkey runner and keyboard hook to stop on shutdown")
	}
}

func TestAnchorServiceStartupAndHookFailureSurfacedVisibly(t *testing.T) {
	st := &fakeStartup{supported: true, setErr: errors.New("registry denied")}
	svc, err := NewAnchorService(Options{
		Store:       config.NewStore(filepath.Join(t.TempDir(), "config.json")),
		Startup:     st,
		ReadNumLock: func() bool { return false },
		HotkeyFactory: func(sc hotkey.Shortcut, onTrigger func()) HotkeyRunner {
			return &fakeHotkeyRunner{shortcut: sc, onTrigger: onTrigger, startErr: errors.New("hotkey in use")}
		},
		HookFactory: func(cfg keyboard.HookConfig) keyboard.HookRunner {
			return newFakeKeyboardHook(cfg, errors.New("hook denied"))
		},
	})
	if err != nil {
		t.Fatalf("NewAnchorService failed: %v", err)
	}

	if err := svc.ServiceStartup(context.Background(), application.ServiceOptions{}); err != nil {
		t.Fatalf("ServiceStartup should not abort on hook/hotkey error, got %v", err)
	}
	defer func() { _ = svc.ServiceShutdown() }()

	state, _ := svc.SetCapture(true)
	if state.ShortcutRegistered || state.ShortcutError == "" {
		t.Fatalf("expected shortcut failure surfaced in state, got %+v", state)
	}
	if state.HookRunning || state.HookError == "" || state.CaptureReady {
		t.Fatalf("expected HookRunning=false, HookError populated, CaptureReady=false, got %+v", state)
	}

	if _, err := svc.SetStartWithWindows(true); err == nil {
		t.Fatal("expected startup error to propagate")
	}
	if svc.GetState().StartWithWindows {
		t.Fatal("expected StartWithWindows to remain false after error")
	}
}
