//go:build !windows

package keyboard

// StubHook is a non-Windows stub implementing HookRunner.
type StubHook struct {
	events         chan KeyEvent
	numLockSignals chan struct{}
}

// NewHook returns a stub keyboard hook on non-Windows platforms.
func NewHook(_ HookConfig) HookRunner {
	return &StubHook{
		events:         make(chan KeyEvent),
		numLockSignals: make(chan struct{}),
	}
}

func (s *StubHook) Start() error                    { return ErrUnsupportedPlatform }
func (s *StubHook) Stop()                           {}
func (s *StubHook) IsRunning() bool                 { return false }
func (s *StubHook) Events() <-chan KeyEvent         { return s.events }
func (s *StubHook) NumLockSignals() <-chan struct{} { return s.numLockSignals }
