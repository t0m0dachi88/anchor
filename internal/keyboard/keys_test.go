package keyboard

import "testing"

func TestIdentifyNumpadKeysNumLockOnAndOff(t *testing.T) {
	tests := []struct {
		name              string
		raw               RawKeyInput
		wantID            KeyID
		wantLabel         string
		wantInterceptable bool
	}{
		// Num Lock key (recognized, never swallowed)
		{name: "Num Lock", raw: RawKeyInput{VKCode: VKNumLock, ScanCode: ScanNumLock, Flags: FlagExtended}, wantID: KeyNumLock, wantLabel: "Num Lock", wantInterceptable: false},

		// Operators & Numpad Enter
		{name: "Numpad /", raw: RawKeyInput{VKCode: VKDivide, ScanCode: ScanDivide, Flags: FlagExtended}, wantID: KeyDivide, wantLabel: "/", wantInterceptable: true},
		{name: "Numpad *", raw: RawKeyInput{VKCode: VKMultiply, ScanCode: ScanMultiply, Flags: 0}, wantID: KeyMultiply, wantLabel: "*", wantInterceptable: true},
		{name: "Numpad -", raw: RawKeyInput{VKCode: VKSubtract, ScanCode: ScanSubtract, Flags: 0}, wantID: KeySubtract, wantLabel: "-", wantInterceptable: true},
		{name: "Numpad +", raw: RawKeyInput{VKCode: VKAdd, ScanCode: ScanAdd, Flags: 0}, wantID: KeyAdd, wantLabel: "+", wantInterceptable: true},
		{name: "Numpad Enter", raw: RawKeyInput{VKCode: VKReturn, ScanCode: ScanEnter, Flags: FlagExtended}, wantID: KeyEnter, wantLabel: "Enter", wantInterceptable: true},

		// Digits & Decimal with Num Lock ON
		{name: "Numpad 0 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad0, ScanCode: ScanNumpad0}, wantID: Key0, wantLabel: "0", wantInterceptable: true},
		{name: "Numpad 1 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad1, ScanCode: ScanNumpad1}, wantID: Key1, wantLabel: "1", wantInterceptable: true},
		{name: "Numpad 2 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad2, ScanCode: ScanNumpad2}, wantID: Key2, wantLabel: "2", wantInterceptable: true},
		{name: "Numpad 3 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad3, ScanCode: ScanNumpad3}, wantID: Key3, wantLabel: "3", wantInterceptable: true},
		{name: "Numpad 4 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad4, ScanCode: ScanNumpad4}, wantID: Key4, wantLabel: "4", wantInterceptable: true},
		{name: "Numpad 5 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad5, ScanCode: ScanNumpad5}, wantID: Key5, wantLabel: "5", wantInterceptable: true},
		{name: "Numpad 6 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad6, ScanCode: ScanNumpad6}, wantID: Key6, wantLabel: "6", wantInterceptable: true},
		{name: "Numpad 7 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad7, ScanCode: ScanNumpad7}, wantID: Key7, wantLabel: "7", wantInterceptable: true},
		{name: "Numpad 8 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad8, ScanCode: ScanNumpad8}, wantID: Key8, wantLabel: "8", wantInterceptable: true},
		{name: "Numpad 9 (NumLock ON)", raw: RawKeyInput{VKCode: VKNumpad9, ScanCode: ScanNumpad9}, wantID: Key9, wantLabel: "9", wantInterceptable: true},
		{name: "Numpad . (NumLock ON)", raw: RawKeyInput{VKCode: VKDecimal, ScanCode: ScanDecimal}, wantID: KeyDecimal, wantLabel: ".", wantInterceptable: true},

		// Digits & Decimal with Num Lock OFF (non-extended navigation VKs)
		{name: "Numpad 0 (NumLock OFF / Insert)", raw: RawKeyInput{VKCode: VKInsert, ScanCode: ScanNumpad0}, wantID: Key0, wantLabel: "0", wantInterceptable: true},
		{name: "Numpad 1 (NumLock OFF / End)", raw: RawKeyInput{VKCode: VKEnd, ScanCode: ScanNumpad1}, wantID: Key1, wantLabel: "1", wantInterceptable: true},
		{name: "Numpad 2 (NumLock OFF / Down)", raw: RawKeyInput{VKCode: VKDown, ScanCode: ScanNumpad2}, wantID: Key2, wantLabel: "2", wantInterceptable: true},
		{name: "Numpad 3 (NumLock OFF / PgDn)", raw: RawKeyInput{VKCode: VKNext, ScanCode: ScanNumpad3}, wantID: Key3, wantLabel: "3", wantInterceptable: true},
		{name: "Numpad 4 (NumLock OFF / Left)", raw: RawKeyInput{VKCode: VKLeft, ScanCode: ScanNumpad4}, wantID: Key4, wantLabel: "4", wantInterceptable: true},
		{name: "Numpad 5 (NumLock OFF / Clear)", raw: RawKeyInput{VKCode: VKClear, ScanCode: ScanNumpad5}, wantID: Key5, wantLabel: "5", wantInterceptable: true},
		{name: "Numpad 6 (NumLock OFF / Right)", raw: RawKeyInput{VKCode: VKRight, ScanCode: ScanNumpad6}, wantID: Key6, wantLabel: "6", wantInterceptable: true},
		{name: "Numpad 7 (NumLock OFF / Home)", raw: RawKeyInput{VKCode: VKHome, ScanCode: ScanNumpad7}, wantID: Key7, wantLabel: "7", wantInterceptable: true},
		{name: "Numpad 8 (NumLock OFF / Up)", raw: RawKeyInput{VKCode: VKUp, ScanCode: ScanNumpad8}, wantID: Key8, wantLabel: "8", wantInterceptable: true},
		{name: "Numpad 9 (NumLock OFF / PgUp)", raw: RawKeyInput{VKCode: VKPrior, ScanCode: ScanNumpad9}, wantID: Key9, wantLabel: "9", wantInterceptable: true},
		{name: "Numpad . (NumLock OFF / Delete)", raw: RawKeyInput{VKCode: VKDelete, ScanCode: ScanDecimal}, wantID: KeyDecimal, wantLabel: ".", wantInterceptable: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := IdentifyKey(tc.raw)
			if !ok {
				t.Fatalf("expected key %s to be recognized, got ok=false", tc.name)
			}
			if got.ID != tc.wantID || got.Label != tc.wantLabel || got.Interceptable != tc.wantInterceptable {
				t.Fatalf("got %+v, want ID=%q Label=%q Interceptable=%v", got, tc.wantID, tc.wantLabel, tc.wantInterceptable)
			}
		})
	}
}

func TestIdentifyRejectsMainKeyboardAndNavigationKeys(t *testing.T) {
	rejected := []struct {
		name string
		raw  RawKeyInput
	}{
		// Top-row number keys 0-9
		{name: "Top-row 1", raw: RawKeyInput{VKCode: 0x31, ScanCode: 0x02}},
		{name: "Top-row 2", raw: RawKeyInput{VKCode: 0x32, ScanCode: 0x03}},
		{name: "Top-row 3", raw: RawKeyInput{VKCode: 0x33, ScanCode: 0x04}},
		{name: "Top-row 4", raw: RawKeyInput{VKCode: 0x34, ScanCode: 0x05}},
		{name: "Top-row 5", raw: RawKeyInput{VKCode: 0x35, ScanCode: 0x06}},
		{name: "Top-row 6", raw: RawKeyInput{VKCode: 0x36, ScanCode: 0x07}},
		{name: "Top-row 7", raw: RawKeyInput{VKCode: 0x37, ScanCode: 0x08}},
		{name: "Top-row 8", raw: RawKeyInput{VKCode: 0x38, ScanCode: 0x09}},
		{name: "Top-row 9", raw: RawKeyInput{VKCode: 0x39, ScanCode: 0x0A}},
		{name: "Top-row 0", raw: RawKeyInput{VKCode: 0x30, ScanCode: 0x0B}},

		// Dedicated navigation cluster keys (extended=1)
		{name: "Dedicated Insert", raw: RawKeyInput{VKCode: VKInsert, ScanCode: ScanNumpad0, Flags: FlagExtended}},
		{name: "Dedicated Delete", raw: RawKeyInput{VKCode: VKDelete, ScanCode: ScanDecimal, Flags: FlagExtended}},
		{name: "Dedicated Home", raw: RawKeyInput{VKCode: VKHome, ScanCode: ScanNumpad7, Flags: FlagExtended}},
		{name: "Dedicated End", raw: RawKeyInput{VKCode: VKEnd, ScanCode: ScanNumpad1, Flags: FlagExtended}},
		{name: "Dedicated Page Up", raw: RawKeyInput{VKCode: VKPrior, ScanCode: ScanNumpad9, Flags: FlagExtended}},
		{name: "Dedicated Page Down", raw: RawKeyInput{VKCode: VKNext, ScanCode: ScanNumpad3, Flags: FlagExtended}},
		{name: "Dedicated Up Arrow", raw: RawKeyInput{VKCode: VKUp, ScanCode: ScanNumpad8, Flags: FlagExtended}},
		{name: "Dedicated Down Arrow", raw: RawKeyInput{VKCode: VKDown, ScanCode: ScanNumpad2, Flags: FlagExtended}},
		{name: "Dedicated Left Arrow", raw: RawKeyInput{VKCode: VKLeft, ScanCode: ScanNumpad4, Flags: FlagExtended}},
		{name: "Dedicated Right Arrow", raw: RawKeyInput{VKCode: VKRight, ScanCode: ScanNumpad6, Flags: FlagExtended}},

		// Main keyboard Enter, slash, minus, plus, PrintScreen, Space, letters
		{name: "Main Enter", raw: RawKeyInput{VKCode: VKReturn, ScanCode: ScanEnter, Flags: 0}},
		{name: "Main /", raw: RawKeyInput{VKCode: 0xBF, ScanCode: ScanDivide, Flags: 0}},
		{name: "Main -", raw: RawKeyInput{VKCode: 0xBD, ScanCode: 0x0C, Flags: 0}},
		{name: "Main +", raw: RawKeyInput{VKCode: 0xBB, ScanCode: 0x0D, Flags: 0}},
		{name: "PrintScreen", raw: RawKeyInput{VKCode: 0x2C, ScanCode: ScanMultiply, Flags: FlagExtended}},
		{name: "Spacebar", raw: RawKeyInput{VKCode: 0x20, ScanCode: 0x39, Flags: 0}},
		{name: "Letter A", raw: RawKeyInput{VKCode: 0x41, ScanCode: 0x1E, Flags: 0}},

		// Synthetically injected numpad key
		{name: "Injected Numpad 5", raw: RawKeyInput{VKCode: VKClear, ScanCode: ScanNumpad5, Flags: FlagInjected}},
	}

	for _, tc := range rejected {
		t.Run(tc.name, func(t *testing.T) {
			if got, ok := IdentifyKey(tc.raw); ok {
				t.Fatalf("expected %s to be rejected, but identified as %+v", tc.name, got)
			}
		})
	}
}
