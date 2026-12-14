package hotkey

import (
	"errors"
	"fmt"
	"strings"
)

// Modifiers represents Win32 RegisterHotKey modifier bitflags.
type Modifiers uint32

const (
	ModAlt      Modifiers = 0x0001
	ModControl  Modifiers = 0x0002
	ModShift    Modifiers = 0x0004
	ModWin      Modifiers = 0x0008
	ModNoRepeat Modifiers = 0x4000
)

// ErrUnsupportedPlatform is returned when global hotkeys are not implemented on the host OS.
var ErrUnsupportedPlatform = errors.New("global shortcuts are only supported on Windows")

// Shortcut is a parsed, platform-ready global hotkey specification.
// Keeping Shortcut structured allows future phases to let users customize bindings.
type Shortcut struct {
	Label     string
	Modifiers Modifiers
	KeyCode   uint32
}

var namedKeys = map[string]struct {
	code  uint32
	label string
}{
	"space":  {code: 0x20, label: "Space"},
	"enter":  {code: 0x0D, label: "Enter"},
	"return": {code: 0x0D, label: "Enter"},
	"tab":    {code: 0x09, label: "Tab"},
	"esc":    {code: 0x1B, label: "Esc"},
	"escape": {code: 0x1B, label: "Esc"},
	"f1":     {code: 0x70, label: "F1"},
	"f2":     {code: 0x71, label: "F2"},
	"f3":     {code: 0x72, label: "F3"},
	"f4":     {code: 0x73, label: "F4"},
	"f5":     {code: 0x74, label: "F5"},
	"f6":     {code: 0x75, label: "F6"},
	"f7":     {code: 0x76, label: "F7"},
	"f8":     {code: 0x77, label: "F8"},
	"f9":     {code: 0x78, label: "F9"},
	"f10":    {code: 0x79, label: "F10"},
	"f11":    {code: 0x7A, label: "F11"},
	"f12":    {code: 0x7B, label: "F12"},
}

// Parse converts a human-readable shortcut specification (such as "Ctrl+Shift+Space")
// into a Shortcut containing Win32 modifier flags, a virtual-key code, and a canonical label.
func Parse(spec string) (Shortcut, error) {
	trimmed := strings.TrimSpace(spec)
	if trimmed == "" {
		return Shortcut{}, errors.New("shortcut specification cannot be empty")
	}

	parts := strings.Split(trimmed, "+")
	var mods Modifiers
	var keyCode uint32
	var keyLabel string

	for _, rawPart := range parts {
		token := strings.ToLower(strings.TrimSpace(rawPart))
		if token == "" {
			return Shortcut{}, fmt.Errorf("invalid shortcut %q: empty token", spec)
		}

		switch token {
		case "ctrl", "control":
			if mods&ModControl != 0 {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: duplicate Ctrl modifier", spec)
			}
			mods |= ModControl
		case "shift":
			if mods&ModShift != 0 {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: duplicate Shift modifier", spec)
			}
			mods |= ModShift
		case "alt":
			if mods&ModAlt != 0 {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: duplicate Alt modifier", spec)
			}
			mods |= ModAlt
		case "win", "super", "meta":
			if mods&ModWin != 0 {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: duplicate Win modifier", spec)
			}
			mods |= ModWin
		default:
			if keyCode != 0 {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: multiple primary keys", spec)
			}
			code, label, ok := parsePrimaryKey(token)
			if !ok {
				return Shortcut{}, fmt.Errorf("invalid shortcut %q: unsupported key %q", spec, rawPart)
			}
			keyCode = code
			keyLabel = label
		}
	}

	if mods == 0 {
		return Shortcut{}, fmt.Errorf("invalid shortcut %q: at least one modifier is required", spec)
	}
	if keyCode == 0 {
		return Shortcut{}, fmt.Errorf("invalid shortcut %q: primary key is required", spec)
	}

	return Shortcut{
		Label:     formatCanonical(mods, keyLabel),
		Modifiers: mods,
		KeyCode:   keyCode,
	}, nil
}

func parsePrimaryKey(token string) (uint32, string, bool) {
	if entry, ok := namedKeys[token]; ok {
		return entry.code, entry.label, true
	}
	if len(token) == 1 {
		ch := token[0]
		if ch >= 'a' && ch <= 'z' {
			upper := ch - 'a' + 'A'
			return uint32(upper), string(upper), true
		}
		if ch >= '0' && ch <= '9' {
			return uint32(ch), string(ch), true
		}
	}
	return 0, "", false
}

func formatCanonical(mods Modifiers, keyLabel string) string {
	parts := make([]string, 0, 5)
	if mods&ModControl != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ModShift != 0 {
		parts = append(parts, "Shift")
	}
	if mods&ModAlt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ModWin != 0 {
		parts = append(parts, "Win")
	}
	parts = append(parts, keyLabel)
	return strings.Join(parts, "+")
}
