package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
type State struct {
	Profiles           []Profile `json:"profiles"`
	ActiveProfile      string    `json:"activeProfile"`
	Capture            bool      `json:"capture"`
	Shortcut           string    `json:"shortcut"`
	LaunchBehavior     string    `json:"launchBehavior"`
	StartWithWindows   bool      `json:"startWithWindows"`
	StartupSupported   bool      `json:"startupSupported"`
	ShortcutRegistered bool      `json:"shortcutRegistered"`
}
type AnchorService struct {
	mu       sync.Mutex
	state    State
	path     string
	shortcut *shortcutManager
}

func newAnchorService() (*AnchorService, error) {
	dir, e := os.UserConfigDir()
	if e != nil {
		return nil, e
	}
	path := filepath.Join(dir, "Anchor", "config.json")
	s := &AnchorService{path: path, state: State{Profiles: []Profile{{ID: "default", Name: "Default"}}, ActiveProfile: "default", Shortcut: "Ctrl+Shift+Space", LaunchBehavior: "normal"}}
	if b, e := os.ReadFile(path); e == nil {
		var stored State
		if json.Unmarshal(b, &stored) == nil && len(stored.Profiles) > 0 {
			s.state.Profiles = stored.Profiles
			s.state.ActiveProfile = stored.ActiveProfile
			if stored.LaunchBehavior == "minimized" {
				s.state.LaunchBehavior = "minimized"
			}
			s.state.StartWithWindows = stored.StartWithWindows
		}
	}
	s.state.StartupSupported = startupSupported()
	s.state.StartWithWindows = startupEnabled()
	s.shortcut = newShortcutManager(func() { s.mu.Lock(); s.state.Capture = !s.state.Capture; s.mu.Unlock() })
	s.state.ShortcutRegistered = s.shortcut.Start() == nil
	return s, nil
}
func (s *AnchorService) GetState() State { s.mu.Lock(); defer s.mu.Unlock(); return s.state }
func (s *AnchorService) save() error {
	b, e := json.MarshalIndent(s.state, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(filepath.Dir(s.path), 0700); e != nil {
		return e
	}
	return os.WriteFile(s.path, b, 0600)
}
func (s *AnchorService) ToggleCapture() (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Capture = !s.state.Capture
	return s.state, nil
}
func (s *AnchorService) CreateProfile(name string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(name) == 0 || len(name) > 60 {
		return s.state, errors.New("profile name must be 1–60 characters")
	}
	p := Profile{ID: time.Now().Format("20060102150405.000000000"), Name: name}
	s.state.Profiles = append(s.state.Profiles, p)
	s.state.ActiveProfile = p.ID
	return s.state, s.save()
}
func (s *AnchorService) SelectProfile(id string) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.state.Profiles {
		if p.ID == id {
			s.state.ActiveProfile = id
			return s.state, s.save()
		}
	}
	return s.state, errors.New("profile not found")
}
func (s *AnchorService) SetStartWithWindows(enabled bool) (State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := setStartup(enabled); err != nil {
		return s.state, err
	}
	s.state.StartWithWindows = startupEnabled()
	return s.state, s.save()
}
func (s *AnchorService) Close() { s.shortcut.Stop() }
