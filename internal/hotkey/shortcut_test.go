package hotkey

import "testing"

func TestParseValidShortcuts(t *testing.T) {
	tests := []struct {
		input     string
		wantLabel string
		wantMods  Modifiers
		wantKey   uint32
	}{
		{
			input:     "Ctrl+Shift+Space",
			wantLabel: "Ctrl+Shift+Space",
			wantMods:  ModControl | ModShift,
			wantKey:   0x20,
		},
		{
			input:     "  shift + control + space  ",
			wantLabel: "Ctrl+Shift+Space",
			wantMods:  ModControl | ModShift,
			wantKey:   0x20,
		},
		{
			input:     "Alt+F8",
			wantLabel: "Alt+F8",
			wantMods:  ModAlt,
			wantKey:   0x77,
		},
		{
			input:     "Ctrl+Alt+k",
			wantLabel: "Ctrl+Alt+K",
			wantMods:  ModControl | ModAlt,
			wantKey:   'K',
		},
	}

	for _, tc := range tests {
		got, err := Parse(tc.input)
		if err != nil {
			t.Errorf("Parse(%q) unexpected error: %v", tc.input, err)
			continue
		}
		if got.Label != tc.wantLabel || got.Modifiers != tc.wantMods || got.KeyCode != tc.wantKey {
			t.Errorf("Parse(%q) = %+v, want Label=%q Mods=%#x Key=%#x", tc.input, got, tc.wantLabel, tc.wantMods, tc.wantKey)
		}
	}
}

func TestParseInvalidShortcuts(t *testing.T) {
	invalid := []string{
		"",
		"Space",
		"Ctrl+Shift",
		"Ctrl+Ctrl+Space",
		"Ctrl+Space+A",
		"Ctrl+UnknownKey",
		"Ctrl++Space",
	}

	for _, spec := range invalid {
		if _, err := Parse(spec); err == nil {
			t.Errorf("Parse(%q) expected error, got nil", spec)
		}
	}
}
