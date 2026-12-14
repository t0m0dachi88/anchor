package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreLoadMissingFileReturnsDefault(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "Anchor", "config.json"))

	cfg, err := store.Load()
	if err != nil {
		t.Fatalf("expected nil error for missing file, got %v", err)
	}
	if len(cfg.Profiles) != 1 || cfg.Profiles[0].ID != DefaultProfileID {
		t.Fatalf("expected default profile, got %+v", cfg.Profiles)
	}
	if cfg.ActiveProfile != DefaultProfileID {
		t.Fatalf("expected active profile %q, got %q", DefaultProfileID, cfg.ActiveProfile)
	}
	if cfg.Shortcut != DefaultShortcut {
		t.Fatalf("expected shortcut %q, got %q", DefaultShortcut, cfg.Shortcut)
	}
	if cfg.LaunchBehavior != LaunchBehaviorNormal {
		t.Fatalf("expected launch behavior %q, got %q", LaunchBehaviorNormal, cfg.LaunchBehavior)
	}
}

func TestStoreSaveAndReload(t *testing.T) {
	store := NewStore(filepath.Join(t.TempDir(), "Anchor", "config.json"))

	want := Config{
		Profiles: []Profile{
			{ID: DefaultProfileID, Name: DefaultProfileName},
			{ID: "work", Name: "Work"},
		},
		ActiveProfile:  "work",
		Shortcut:       "Ctrl+Shift+Space",
		LaunchBehavior: LaunchBehaviorNormal,
	}

	if err := store.Save(want); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	got, err := store.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if len(got.Profiles) != 2 || got.Profiles[1].Name != "Work" {
		t.Fatalf("unexpected profiles after reload: %+v", got.Profiles)
	}
	if got.ActiveProfile != "work" {
		t.Fatalf("expected active profile 'work', got %q", got.ActiveProfile)
	}
}

func TestNormalizeRepairsDanglingActiveProfileAndInvalidEntries(t *testing.T) {
	got := Normalize(Config{
		Profiles: []Profile{
			{ID: "", Name: "Invalid"},
			{ID: "p1", Name: "  Streaming  "},
			{ID: "p1", Name: "Duplicate ID"},
		},
		ActiveProfile:  "missing-id",
		Shortcut:       "",
		LaunchBehavior: "unsupported",
	})

	if len(got.Profiles) != 1 || got.Profiles[0].ID != "p1" || got.Profiles[0].Name != "Streaming" {
		t.Fatalf("unexpected normalized profiles: %+v", got.Profiles)
	}
	if got.ActiveProfile != "p1" {
		t.Fatalf("expected fallback active profile 'p1', got %q", got.ActiveProfile)
	}
	if got.Shortcut != DefaultShortcut {
		t.Fatalf("expected default shortcut, got %q", got.Shortcut)
	}
	if got.LaunchBehavior != LaunchBehaviorNormal {
		t.Fatalf("expected normal launch behavior, got %q", got.LaunchBehavior)
	}
}

func TestStoreLoadInvalidJSONReturnsErrorAndDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte("{not-json"), 0o600); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}

	store := NewStore(path)
	cfg, err := store.Load()
	if err == nil {
		t.Fatal("expected error for invalid JSON")
	}
	if cfg.ActiveProfile != DefaultProfileID {
		t.Fatalf("expected default fallback config, got %+v", cfg)
	}
}
