//go:build windows

package startup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

const (
	runRegistryPath = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValueName    = "Anchor"
)

// WindowsManager manages Anchor's per-user Windows login entry via the
// HKCU\Software\Microsoft\Windows\CurrentVersion\Run registry key.
type WindowsManager struct{}

// NewManager returns the Windows startup manager.
func NewManager() Manager {
	return &WindowsManager{}
}

// Status inspects the Windows Registry (and any legacy Startup folder entry)
// to report the real current startup state.
func (m *WindowsManager) Status() Status {
	enabled, viaLegacy := m.isEnabled()
	if enabled {
		if viaLegacy {
			return Status{
				Supported: true,
				Enabled:   true,
				Detail:    "Enabled via your Windows Startup folder. Toggle off and on again to migrate to the Windows Run registry key.",
			}
		}
		return Status{
			Supported: true,
			Enabled:   true,
			Detail:    "Enabled in Windows for your user account (HKCU Run registry entry).",
		}
	}

	return Status{
		Supported: true,
		Enabled:   false,
		Detail:    "Disabled. When enabled, Anchor adds a per-user Windows Run registry entry so it launches at sign-in.",
	}
}

// SetEnabled adds or removes Anchor's per-user Windows Run registry entry.
// It also removes any legacy Startup-folder batch script to prevent duplicate launches.
func (m *WindowsManager) SetEnabled(enabled bool) error {
	if !enabled {
		if err := deleteRunRegistryValue(); err != nil {
			return err
		}
		return removeLegacyStartupScript()
	}

	exePath, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable path: %w", err)
	}
	exePath = filepath.Clean(exePath)

	key, _, err := registry.CreateKey(registry.CURRENT_USER, runRegistryPath, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("open Windows Run registry key: %w", err)
	}
	defer key.Close()

	command := fmt.Sprintf(`"%s"`, exePath)
	if err := key.SetStringValue(runValueName, command); err != nil {
		return fmt.Errorf("write Windows Run registry value: %w", err)
	}

	// Clean up any legacy Startup-folder .cmd script so Anchor only starts once.
	_ = removeLegacyStartupScript()
	return nil
}

func (m *WindowsManager) isEnabled() (enabled bool, viaLegacy bool) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runRegistryPath, registry.QUERY_VALUE)
	if err == nil {
		defer key.Close()
		val, _, valErr := key.GetStringValue(runValueName)
		if valErr == nil && strings.TrimSpace(val) != "" {
			return true, false
		}
	}

	if path := legacyStartupScriptPath(); path != "" {
		if _, err := os.Stat(path); err == nil {
			return true, true
		}
	}
	return false, false
}

func deleteRunRegistryValue() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runRegistryPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("open Windows Run registry key: %w", err)
	}
	defer key.Close()

	if err := key.DeleteValue(runValueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("remove Windows Run registry value: %w", err)
	}
	return nil
}

func legacyStartupScriptPath() string {
	appData := os.Getenv("APPDATA")
	if appData == "" {
		return ""
	}
	return filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs", "Startup", "Anchor.cmd")
}

func removeLegacyStartupScript() error {
	path := legacyStartupScriptPath()
	if path == "" {
		return nil
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove legacy startup script: %w", err)
	}
	return nil
}
