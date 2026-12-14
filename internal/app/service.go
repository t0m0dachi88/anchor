package app

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/pkg/application"

	"changeme/internal/capture"
	"changeme/internal/config"
	"changeme/internal/hotkey"
	"changeme/internal/keyboard"
	"changeme/internal/startup"
)

const (
	// EventStateChanged is emitted to the frontend whenever application or capture state changes.
	EventStateChanged = "anchor:state"

	// EventKeyDetected is emitted whenever an eligible numpad key-down or key-up is captured.
	EventKeyDetected = "anchor:key"

	// AppearanceDark is the only supported appearance theme.
	AppearanceDark = "dark"

	maxProfileNameRunes = 60
)

// HotkeyRunner abstracts global shortcut lifecycle management for testability.
type HotkeyRunner interface {
	Start() error
	Stop()
}

// AppState is the read-only snapshot exposed to the frontend via Wails bindings and events.
type AppState struct {
	Profiles           []config.Profile `json:"profiles"`
	ActiveProfile      string           `json:"activeProfile"`
	CaptureEnabled     bool             `json:"captureEnabled"`
	NumLockOn          bool             `json:"numLockOn"`
	HookRunning        bool             `json:"hookRunning"`
	HookError          string           `json:"hookError"`
	CaptureReady       bool             `json:"captureReady"`
	LastKeyID          string           `json:"lastKeyId"`
	LastKeyLabel       string           `json:"lastKeyLabel"`
	LastEventType      string           `json:"lastEventType"`
	LastEventSeq       uint64           `json:"lastEventSeq"`
	LastEventAt        string           `json:"lastEventAt"`
	Shortcut           string           `json:"shortcut"`
	ShortcutRegistered bool             `json:"shortcutRegistered"`
	ShortcutError      string           `json:"shortcutError"`
	LaunchBehavior     string           `json:"launchBehavior"`
	StartWithWindows   bool             `json:"startWithWindows"`
	StartupSupported   bool             `json:"startupSupported"`
	StartupDetail      string           `json:"startupDetail"`
	Appearance         string           `json:"appearance"`
}

// Options configures optional dependencies for AnchorService (primarily for unit tests).
type Options struct {
	Store               *config.Store
	Startup             startup.Manager
	HotkeyFactory       func(shortcut hotkey.Shortcut, onTrigger func()) HotkeyRunner
	HookFactory         func(cfg keyboard.HookConfig) keyboard.HookRunner
	ReadNumLock         func() bool
	NumLockPollInterval time.Duration
	EmitState           func(state AppState)
	EmitKey             func(event capture.DetectedKeyEvent)
}

// AnchorService coordinates application state, profile persistence, capture engine,
// global shortcut registration, and Windows startup integration.
type AnchorService struct {
	mu                 sync.Mutex
	store              *config.Store
	startup            startup.Manager
	hotkeyFactory      func(shortcut hotkey.Shortcut, onTrigger func()) HotkeyRunner
	emitState          func(state AppState)
	emitKey            func(event capture.DetectedKeyEvent)
	capture            *capture.Engine
	cfg                config.Config
	hotkeyRunner       HotkeyRunner
	shortcutRegistered bool
	shortcutError      string
}

// NewAnchorService constructs an AnchorService with production defaults unless overridden in opts.
func NewAnchorService(opts Options) (*AnchorService, error) {
	store := opts.Store
	if store == nil {
		path, err := config.DefaultPath()
		if err != nil {
			return nil, err
		}
		store = config.NewStore(path)
	}

	cfg, err := store.Load()
	if err != nil {
		log.Printf("warning: failed to load %s, using defaults: %v", store.Path(), err)
		cfg = config.DefaultConfig()
	}

	startupMgr := opts.Startup
	if startupMgr == nil {
		startupMgr = startup.NewManager()
	}

	hkFactory := opts.HotkeyFactory
	if hkFactory == nil {
		hkFactory = func(sc hotkey.Shortcut, onTrigger func()) HotkeyRunner {
			return hotkey.NewManager(sc, onTrigger)
		}
	}

	emitStateFn := opts.EmitState
	if emitStateFn == nil {
		emitStateFn = func(state AppState) {
			if wailsApp := application.Get(); wailsApp != nil && wailsApp.Event != nil {
				wailsApp.Event.Emit(EventStateChanged, state)
			}
		}
	}

	emitKeyFn := opts.EmitKey
	if emitKeyFn == nil {
		emitKeyFn = func(event capture.DetectedKeyEvent) {
			if wailsApp := application.Get(); wailsApp != nil && wailsApp.Event != nil {
				wailsApp.Event.Emit(EventKeyDetected, event)
			}
		}
	}

	svc := &AnchorService{
		store:         store,
		startup:       startupMgr,
		hotkeyFactory: hkFactory,
		emitState:     emitStateFn,
		emitKey:       emitKeyFn,
		cfg:           cfg,
	}

	svc.capture = capture.NewEngine(capture.Options{
		HookFactory:         opts.HookFactory,
		ReadNumLock:         opts.ReadNumLock,
		NumLockPollInterval: opts.NumLockPollInterval,
		OnStatusChange: func(status capture.Status) {
			svc.emit(svc.buildState(status))
		},
		OnKeyEvent: func(event capture.DetectedKeyEvent) {
			if svc.emitKey != nil {
				svc.emitKey(event)
			}
		},
	})

	return svc, nil
}

// ServiceStartup is invoked automatically by Wails v3 during application startup.
// It installs the global numpad capture hook and registers the global shortcut without
// aborting launch if either fails; failures are surfaced visibly in AppState.
func (s *AnchorService) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	if err := s.capture.Start(); err != nil {
		log.Printf("warning: global numpad hook failed to start: %v", err)
	}
	s.startHotkey()
	s.emit(s.GetState())
	return nil
}

// ServiceShutdown is invoked automatically by Wails v3 when the application exits.
// It removes the global keyboard hook and unregisters the global shortcut cleanly.
func (s *AnchorService) ServiceShutdown() error {
	s.capture.Stop()

	s.mu.Lock()
	runner := s.hotkeyRunner
	s.hotkeyRunner = nil
	s.shortcutRegistered = false
	s.mu.Unlock()

	if runner != nil {
		runner.Stop()
	}
	return nil
}

func (s *AnchorService) startHotkey() {
	s.mu.Lock()
	rawShortcut := s.cfg.Shortcut
	s.mu.Unlock()

	parsed, err := hotkey.Parse(rawShortcut)
	if err != nil {
		s.mu.Lock()
		s.shortcutRegistered = false
		s.shortcutError = err.Error()
		s.mu.Unlock()
		return
	}

	runner := s.hotkeyFactory(parsed, s.handleGlobalHotkey)
	if err := runner.Start(); err != nil {
		s.mu.Lock()
		s.cfg.Shortcut = parsed.Label
		s.shortcutRegistered = false
		s.shortcutError = err.Error()
		s.mu.Unlock()
		return
	}

	s.mu.Lock()
	s.cfg.Shortcut = parsed.Label
	s.hotkeyRunner = runner
	s.shortcutRegistered = true
	s.shortcutError = ""
	s.mu.Unlock()
}

func (s *AnchorService) handleGlobalHotkey() {
	// Capture engine updates eligibility immediately and fires OnStatusChange -> emitState.
	s.capture.ToggleCapture()
}

// GetState returns the current application and capture state snapshot.
func (s *AnchorService) GetState() AppState {
	return s.buildState(s.capture.Status())
}

// ToggleCapture flips Anchor Capture Mode and recalculates capture eligibility immediately.
func (s *AnchorService) ToggleCapture() (AppState, error) {
	status := s.capture.ToggleCapture()
	return s.buildState(status), nil
}

// SetCapture explicitly enables or disables Anchor Capture Mode.
func (s *AnchorService) SetCapture(enabled bool) (AppState, error) {
	status := s.capture.SetCaptureEnabled(enabled)
	return s.buildState(status), nil
}

// CreateProfile validates, persists, and activates a new profile.
func (s *AnchorService) CreateProfile(name string) (AppState, error) {
	trimmed := strings.TrimSpace(name)
	count := utf8.RuneCountInString(trimmed)
	if count == 0 || count > maxProfileNameRunes {
		return s.GetState(), fmt.Errorf("profile name must be between 1 and %d characters", maxProfileNameRunes)
	}

	s.mu.Lock()
	for _, existing := range s.cfg.Profiles {
		if strings.EqualFold(existing.Name, trimmed) {
			s.mu.Unlock()
			return s.GetState(), fmt.Errorf("a profile named %q already exists", trimmed)
		}
	}

	newID := s.nextProfileIDLocked()
	nextProfiles := make([]config.Profile, len(s.cfg.Profiles)+1)
	copy(nextProfiles, s.cfg.Profiles)
	nextProfiles[len(s.cfg.Profiles)] = config.Profile{
		ID:   newID,
		Name: trimmed,
	}

	nextCfg := s.cfg
	nextCfg.Profiles = nextProfiles
	nextCfg.ActiveProfile = newID

	if err := s.store.Save(nextCfg); err != nil {
		s.mu.Unlock()
		return s.GetState(), fmt.Errorf("save profile: %w", err)
	}

	s.cfg = nextCfg
	s.mu.Unlock()

	state := s.GetState()
	s.emit(state)
	return state, nil
}

// SelectProfile switches the active profile and persists the selection to local JSON.
func (s *AnchorService) SelectProfile(id string) (AppState, error) {
	targetID := strings.TrimSpace(id)
	if targetID == "" {
		return s.GetState(), errors.New("profile id is required")
	}

	s.mu.Lock()
	found := false
	for _, p := range s.cfg.Profiles {
		if p.ID == targetID {
			found = true
			break
		}
	}
	if !found {
		s.mu.Unlock()
		return s.GetState(), errors.New("profile not found")
	}

	if s.cfg.ActiveProfile == targetID {
		s.mu.Unlock()
		return s.GetState(), nil
	}

	nextCfg := s.cfg
	nextCfg.ActiveProfile = targetID
	if err := s.store.Save(nextCfg); err != nil {
		s.mu.Unlock()
		return s.GetState(), fmt.Errorf("save active profile: %w", err)
	}

	s.cfg = nextCfg
	s.mu.Unlock()

	state := s.GetState()
	s.emit(state)
	return state, nil
}

// SetStartWithWindows toggles Anchor's Windows sign-in startup registration and
// returns the verified OS state.
func (s *AnchorService) SetStartWithWindows(enabled bool) (AppState, error) {
	if err := s.startup.SetEnabled(enabled); err != nil {
		return s.GetState(), err
	}
	state := s.GetState()
	s.emit(state)
	return state, nil
}

func (s *AnchorService) nextProfileIDLocked() string {
	now := time.Now().UnixNano()
	for {
		candidate := fmt.Sprintf("profile-%d", now)
		collision := false
		for _, p := range s.cfg.Profiles {
			if p.ID == candidate {
				collision = true
				break
			}
		}
		if !collision {
			return candidate
		}
		now++
	}
}

func (s *AnchorService) buildState(capStatus capture.Status) AppState {
	s.mu.Lock()
	profiles := make([]config.Profile, len(s.cfg.Profiles))
	copy(profiles, s.cfg.Profiles)
	activeProfile := s.cfg.ActiveProfile
	shortcut := s.cfg.Shortcut
	launchBehavior := s.cfg.LaunchBehavior
	shortcutRegistered := s.shortcutRegistered
	shortcutError := s.shortcutError
	s.mu.Unlock()

	st := s.startup.Status()

	var lastKeyID, lastKeyLabel, lastEventType, lastEventAt string
	var lastEventSeq uint64
	if capStatus.LastEvent != nil {
		lastKeyID = string(capStatus.LastEvent.KeyID)
		lastKeyLabel = capStatus.LastEvent.KeyLabel
		lastEventType = string(capStatus.LastEvent.EventType)
		lastEventSeq = capStatus.LastEvent.Seq
		lastEventAt = capStatus.LastEvent.Timestamp
	}

	return AppState{
		Profiles:           profiles,
		ActiveProfile:      activeProfile,
		CaptureEnabled:     capStatus.CaptureEnabled,
		NumLockOn:          capStatus.NumLockOn,
		HookRunning:        capStatus.HookRunning,
		HookError:          capStatus.HookError,
		CaptureReady:       capStatus.CaptureReady,
		LastKeyID:          lastKeyID,
		LastKeyLabel:       lastKeyLabel,
		LastEventType:      lastEventType,
		LastEventSeq:       lastEventSeq,
		LastEventAt:        lastEventAt,
		Shortcut:           shortcut,
		ShortcutRegistered: shortcutRegistered,
		ShortcutError:      shortcutError,
		LaunchBehavior:     launchBehavior,
		StartWithWindows:   st.Enabled,
		StartupSupported:   st.Supported,
		StartupDetail:      st.Detail,
		Appearance:         AppearanceDark,
	}
}

func (s *AnchorService) emit(state AppState) {
	if s.emitState != nil {
		s.emitState(state)
	}
}
