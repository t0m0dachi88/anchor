//go:build !windows

package hotkey

// Manager is a no-op stub on non-Windows platforms.
type Manager struct{}

// NewManager creates a non-Windows stub hotkey manager.
func NewManager(_ Shortcut, _ func()) *Manager {
	return &Manager{}
}

// Start reports that global shortcuts are unsupported on this platform.
func (m *Manager) Start() error {
	return ErrUnsupportedPlatform
}

// Stop is a no-op on non-Windows platforms.
func (m *Manager) Stop() {}
