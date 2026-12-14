//go:build !windows

package keyboard

// IsNumLockOn returns false on non-Windows platforms.
func IsNumLockOn() bool {
	return false
}
