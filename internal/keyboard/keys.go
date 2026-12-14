package keyboard

import "time"

// KeyID uniquely identifies a physical numpad key.
type KeyID string

const (
	KeyNumLock  KeyID = "numlock"
	KeyDivide   KeyID = "divide"
	KeyMultiply KeyID = "multiply"
	KeySubtract KeyID = "subtract"
	KeyAdd      KeyID = "add"
	KeyEnter    KeyID = "enter"
	KeyDecimal  KeyID = "decimal"
	Key0        KeyID = "0"
	Key1        KeyID = "1"
	Key2        KeyID = "2"
	Key3        KeyID = "3"
	Key4        KeyID = "4"
	Key5        KeyID = "5"
	Key6        KeyID = "6"
	Key7        KeyID = "7"
	Key8        KeyID = "8"
	Key9        KeyID = "9"
)

// EventType distinguishes key-down and key-up transitions.
type EventType string

const (
	EventKeyDown EventType = "KEY_DOWN"
	EventKeyUp   EventType = "KEY_UP"
)

// Win32 virtual-key codes relevant to physical numpad identification.
const (
	VKReturn   uint32 = 0x0D
	VKClear    uint32 = 0x0C
	VKPrior    uint32 = 0x21 // Page Up (Numpad 9 with Num Lock OFF)
	VKNext     uint32 = 0x22 // Page Down (Numpad 3 with Num Lock OFF)
	VKEnd      uint32 = 0x23 // End (Numpad 1 with Num Lock OFF)
	VKHome     uint32 = 0x24 // Home (Numpad 7 with Num Lock OFF)
	VKLeft     uint32 = 0x25 // Left (Numpad 4 with Num Lock OFF)
	VKUp       uint32 = 0x26 // Up (Numpad 8 with Num Lock OFF)
	VKRight    uint32 = 0x27 // Right (Numpad 6 with Num Lock OFF)
	VKDown     uint32 = 0x28 // Down (Numpad 2 with Num Lock OFF)
	VKInsert   uint32 = 0x2D // Insert (Numpad 0 with Num Lock OFF)
	VKDelete   uint32 = 0x2E // Delete (Numpad . with Num Lock OFF)
	VKNumpad0  uint32 = 0x60
	VKNumpad1  uint32 = 0x61
	VKNumpad2  uint32 = 0x62
	VKNumpad3  uint32 = 0x63
	VKNumpad4  uint32 = 0x64
	VKNumpad5  uint32 = 0x65
	VKNumpad6  uint32 = 0x66
	VKNumpad7  uint32 = 0x67
	VKNumpad8  uint32 = 0x68
	VKNumpad9  uint32 = 0x69
	VKMultiply uint32 = 0x6A
	VKAdd      uint32 = 0x6B
	VKSubtract uint32 = 0x6D
	VKDecimal  uint32 = 0x6E
	VKDivide   uint32 = 0x6F
	VKNumLock  uint32 = 0x90
)

// Hardware Set-1 scan codes for physical numpad keys.
const (
	ScanEnter    uint32 = 0x1C // Numpad Enter has LLKHF_EXTENDED=1; main Enter has 0
	ScanDivide   uint32 = 0x35 // Numpad / has LLKHF_EXTENDED=1; main / has 0
	ScanMultiply uint32 = 0x37 // Numpad * has LLKHF_EXTENDED=0; PrintScreen has 1
	ScanNumLock  uint32 = 0x45
	ScanNumpad7  uint32 = 0x47 // Extended=0 for numpad, Extended=1 for dedicated Home
	ScanNumpad8  uint32 = 0x48 // Extended=0 for numpad, Extended=1 for dedicated Up
	ScanNumpad9  uint32 = 0x49 // Extended=0 for numpad, Extended=1 for dedicated PgUp
	ScanSubtract uint32 = 0x4A
	ScanNumpad4  uint32 = 0x4B // Extended=0 for numpad, Extended=1 for dedicated Left
	ScanNumpad5  uint32 = 0x4C
	ScanNumpad6  uint32 = 0x4D // Extended=0 for numpad, Extended=1 for dedicated Right
	ScanAdd      uint32 = 0x4E
	ScanNumpad1  uint32 = 0x4F // Extended=0 for numpad, Extended=1 for dedicated End
	ScanNumpad2  uint32 = 0x50 // Extended=0 for numpad, Extended=1 for dedicated Down
	ScanNumpad3  uint32 = 0x51 // Extended=0 for numpad, Extended=1 for dedicated PgDn
	ScanNumpad0  uint32 = 0x52 // Extended=0 for numpad, Extended=1 for dedicated Insert
	ScanDecimal  uint32 = 0x53 // Extended=0 for numpad, Extended=1 for dedicated Delete
)

// KBDLLHOOKSTRUCT flag bitmasks.
const (
	FlagExtended uint32 = 0x01
	FlagInjected uint32 = 0x10
	FlagAltDown  uint32 = 0x20
	FlagUp       uint32 = 0x80
)

// RawKeyInput holds the low-level fields extracted from Windows KBDLLHOOKSTRUCT.
type RawKeyInput struct {
	VKCode   uint32
	ScanCode uint32
	Flags    uint32
}

// KeyInfo describes a recognized physical numpad key.
type KeyInfo struct {
	ID            KeyID
	Label         string
	BitIndex      uint8 // 0..16 bit position for lock-free pressed-key tracking
	Interceptable bool  // Num Lock is recognized for state monitoring but never swallowed
}

// KeyEvent is dispatched from the keyboard hook to the capture engine.
type KeyEvent struct {
	KeyID     KeyID     `json:"keyId"`
	KeyLabel  string    `json:"keyLabel"`
	EventType EventType `json:"eventType"`
	Timestamp time.Time `json:"timestamp"`
}

// IdentifyKey maps a raw low-level keyboard event to a physical numpad key.
//
// It requires matching scan codes, virtual-key codes, and extended-key flags so that:
//   - Top-row number keys (0-9) are never matched.
//   - Dedicated navigation keys (Home, End, Arrows, Insert, Delete, PgUp, PgDn), which
//     carry LLKHF_EXTENDED=1, are never confused with Num Lock OFF numpad keys (LLKHF_EXTENDED=0).
//   - Main Enter (LLKHF_EXTENDED=0) is never confused with Numpad Enter (LLKHF_EXTENDED=1).
//   - Main '/' (VK_OEM_2, extended=0) and PrintScreen (VK_SNAPSHOT, extended=1) are never matched.
//   - Synthetic injected events (LLKHF_INJECTED) are ignored.
func IdentifyKey(raw RawKeyInput) (KeyInfo, bool) {
	// Ignore synthetically injected keyboard events.
	if raw.Flags&FlagInjected != 0 {
		return KeyInfo{}, false
	}

	extended := raw.Flags&FlagExtended != 0

	// Num Lock: always recognized for state tracking, never intercepted/swallowed.
	if raw.VKCode == VKNumLock {
		return KeyInfo{
			ID:            KeyNumLock,
			Label:         "Num Lock",
			BitIndex:      0,
			Interceptable: false,
		}, true
	}

	// Extended numpad keys: Numpad Enter and Numpad Divide.
	if extended {
		switch {
		case raw.VKCode == VKReturn && raw.ScanCode == ScanEnter:
			return KeyInfo{ID: KeyEnter, Label: "Enter", BitIndex: 1, Interceptable: true}, true
		case raw.VKCode == VKDivide && raw.ScanCode == ScanDivide:
			return KeyInfo{ID: KeyDivide, Label: "/", BitIndex: 2, Interceptable: true}, true
		default:
			// All dedicated navigation keys (Insert/Delete/Home/End/PgUp/PgDn/Arrows)
			// and PrintScreen have extended=true and intentionally fall through here.
			return KeyInfo{}, false
		}
	}

	// Non-extended physical numpad keys: verify both scan code and valid VK pair
	// (covering both Num Lock ON and Num Lock OFF virtual-key translations).
	switch raw.ScanCode {
	case ScanMultiply:
		if raw.VKCode == VKMultiply {
			return KeyInfo{ID: KeyMultiply, Label: "*", BitIndex: 3, Interceptable: true}, true
		}
	case ScanSubtract:
		if raw.VKCode == VKSubtract {
			return KeyInfo{ID: KeySubtract, Label: "-", BitIndex: 4, Interceptable: true}, true
		}
	case ScanAdd:
		if raw.VKCode == VKAdd {
			return KeyInfo{ID: KeyAdd, Label: "+", BitIndex: 5, Interceptable: true}, true
		}
	case ScanNumpad0:
		if raw.VKCode == VKNumpad0 || raw.VKCode == VKInsert {
			return KeyInfo{ID: Key0, Label: "0", BitIndex: 6, Interceptable: true}, true
		}
	case ScanNumpad1:
		if raw.VKCode == VKNumpad1 || raw.VKCode == VKEnd {
			return KeyInfo{ID: Key1, Label: "1", BitIndex: 7, Interceptable: true}, true
		}
	case ScanNumpad2:
		if raw.VKCode == VKNumpad2 || raw.VKCode == VKDown {
			return KeyInfo{ID: Key2, Label: "2", BitIndex: 8, Interceptable: true}, true
		}
	case ScanNumpad3:
		if raw.VKCode == VKNumpad3 || raw.VKCode == VKNext {
			return KeyInfo{ID: Key3, Label: "3", BitIndex: 9, Interceptable: true}, true
		}
	case ScanNumpad4:
		if raw.VKCode == VKNumpad4 || raw.VKCode == VKLeft {
			return KeyInfo{ID: Key4, Label: "4", BitIndex: 10, Interceptable: true}, true
		}
	case ScanNumpad5:
		if raw.VKCode == VKNumpad5 || raw.VKCode == VKClear {
			return KeyInfo{ID: Key5, Label: "5", BitIndex: 11, Interceptable: true}, true
		}
	case ScanNumpad6:
		if raw.VKCode == VKNumpad6 || raw.VKCode == VKRight {
			return KeyInfo{ID: Key6, Label: "6", BitIndex: 12, Interceptable: true}, true
		}
	case ScanNumpad7:
		if raw.VKCode == VKNumpad7 || raw.VKCode == VKHome {
			return KeyInfo{ID: Key7, Label: "7", BitIndex: 13, Interceptable: true}, true
		}
	case ScanNumpad8:
		if raw.VKCode == VKNumpad8 || raw.VKCode == VKUp {
			return KeyInfo{ID: Key8, Label: "8", BitIndex: 14, Interceptable: true}, true
		}
	case ScanNumpad9:
		if raw.VKCode == VKNumpad9 || raw.VKCode == VKPrior {
			return KeyInfo{ID: Key9, Label: "9", BitIndex: 15, Interceptable: true}, true
		}
	case ScanDecimal:
		if raw.VKCode == VKDecimal || raw.VKCode == VKDelete {
			return KeyInfo{ID: KeyDecimal, Label: ".", BitIndex: 16, Interceptable: true}, true
		}
	}

	return KeyInfo{}, false
}
