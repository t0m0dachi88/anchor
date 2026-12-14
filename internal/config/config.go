package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	// DefaultProfileID is the stable identifier of the built-in profile.
	DefaultProfileID = "default"
	// DefaultProfileName is the display name of the built-in profile.
	DefaultProfileName = "Default"
	// DefaultShortcut is the default global shortcut to toggle capture mode.
	DefaultShortcut = "Ctrl+Shift+Space"
	// LaunchBehaviorNormal opens the main window normally on startup.
	LaunchBehaviorNormal = "normal"
)

// Profile represents a named Anchor numpad configuration.
type Profile struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Config contains only persistent user settings stored in local JSON.
// Ephemeral runtime state (such as capture mode or hotkey registration status)
// is intentionally excluded.
type Config struct {
	Profiles       []Profile `json:"profiles"`
	ActiveProfile  string    `json:"activeProfile"`
	Shortcut       string    `json:"shortcut"`
	LaunchBehavior string    `json:"launchBehavior"`
}

// DefaultConfig returns a valid Phase 1 configuration with a built-in Default profile.
func DefaultConfig() Config {
	return Config{
		Profiles: []Profile{
			{ID: DefaultProfileID, Name: DefaultProfileName},
		},
		ActiveProfile:  DefaultProfileID,
		Shortcut:       DefaultShortcut,
		LaunchBehavior: LaunchBehaviorNormal,
	}
}

// DefaultPath resolves the per-user JSON configuration path (e.g. %APPDATA%\Anchor\config.json).
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(dir, "Anchor", "config.json"), nil
}

// Store handles reading and writing Config to a local JSON file.
type Store struct {
	path string
}

// NewStore creates a Store backed by the given file path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Path returns the backing JSON file path.
func (s *Store) Path() string {
	return s.path
}

// Load reads and normalizes the configuration from disk.
// When the file does not exist yet, it returns DefaultConfig() with a nil error.
func (s *Store) Load() (Config, error) {
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return DefaultConfig(), fmt.Errorf("read config file: %w", err)
	}

	var stored Config
	if err := json.Unmarshal(raw, &stored); err != nil {
		return DefaultConfig(), fmt.Errorf("parse config file: %w", err)
	}

	return Normalize(stored), nil
}

// Save persists a normalized copy of cfg to disk atomically.
func (s *Store) Save(cfg Config) error {
	normalized := Normalize(cfg)
	data, err := json.MarshalIndent(normalized, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}

	tmpPath := s.path + ".tmp"
	if err := os.WriteFile(tmpPath, data, 0o600); err != nil {
		return fmt.Errorf("write temporary config file: %w", err)
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace config file: %w", err)
	}
	return nil
}

// Normalize repairs missing defaults, invalid profile entries, or a dangling active profile ID.
func Normalize(cfg Config) Config {
	clean := make([]Profile, 0, len(cfg.Profiles))
	seen := make(map[string]struct{}, len(cfg.Profiles))

	for _, p := range cfg.Profiles {
		id := strings.TrimSpace(p.ID)
		name := strings.TrimSpace(p.Name)
		if id == "" || name == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		clean = append(clean, Profile{ID: id, Name: name})
	}

	if len(clean) == 0 {
		clean = []Profile{{ID: DefaultProfileID, Name: DefaultProfileName}}
	}

	activeValid := false
	for _, p := range clean {
		if p.ID == cfg.ActiveProfile {
			activeValid = true
			break
		}
	}
	activeID := cfg.ActiveProfile
	if !activeValid {
		activeID = clean[0].ID
	}

	shortcut := strings.TrimSpace(cfg.Shortcut)
	if shortcut == "" {
		shortcut = DefaultShortcut
	}

	// Phase 1 supports standard window launch only.
	launchBehavior := LaunchBehaviorNormal

	return Config{
		Profiles:       clean,
		ActiveProfile:  activeID,
		Shortcut:       shortcut,
		LaunchBehavior: launchBehavior,
	}
}
