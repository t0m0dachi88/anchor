//go:build !windows

package startup

// StubManager reports that Windows startup integration is unavailable on non-Windows platforms.
type StubManager struct{}

// NewManager returns the non-Windows stub startup manager.
func NewManager() Manager {
	return &StubManager{}
}

// Status reports that startup integration is unsupported on this OS.
func (m *StubManager) Status() Status {
	return Status{
		Supported: false,
		Enabled:   false,
		Detail:    "Available only in the Windows desktop build.",
	}
}

// SetEnabled returns ErrUnsupportedPlatform.
func (m *StubManager) SetEnabled(_ bool) error {
	return ErrUnsupportedPlatform
}
