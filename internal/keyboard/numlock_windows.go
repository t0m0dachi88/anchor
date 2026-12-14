//go:build windows

package keyboard

import "syscall"

var (
	user32DLL        = syscall.NewLazyDLL("user32.dll")
	procGetKeyState  = user32DLL.NewProc("GetKeyState")
	procSetHookExW   = user32DLL.NewProc("SetWindowsHookExW")
	procUnhookEx     = user32DLL.NewProc("UnhookWindowsHookEx")
	procCallNextHook = user32DLL.NewProc("CallNextHookEx")
	procGetMessageW  = user32DLL.NewProc("GetMessageW")
	procPostThreadW  = user32DLL.NewProc("PostThreadMessageW")

	kernel32DLL         = syscall.NewLazyDLL("kernel32.dll")
	procGetCurrentTID   = kernel32DLL.NewProc("GetCurrentThreadId")
	procGetModuleHandle = kernel32DLL.NewProc("GetModuleHandleW")
)

// IsNumLockOn returns true when Windows reports the Num Lock toggle state is ON.
// It reads the low-order toggle bit (0x0001) returned by GetKeyState(VK_NUMLOCK),
// without modifying the Num Lock state.
func IsNumLockOn() bool {
	ret, _, _ := procGetKeyState.Call(uintptr(VKNumLock))
	return (uint16(ret) & 0x0001) != 0
}
