package startup

import "errors"

// ErrUnsupportedPlatform is returned when OS startup integration is unavailable.
var ErrUnsupportedPlatform = errors.New("start with Windows is only supported on Windows")

// Status describes the current, real state of OS login startup integration.
type Status struct {
	Supported bool
	Enabled   bool
	Detail    string
}

// Manager reads and updates the operating system's launch-at-login registration.
type Manager interface {
	Status() Status
	SetEnabled(enabled bool) error
}
