package app

import "testing"

// A Mac's shortcuts use the Command key, every other system's Control.
func TestShortcutNamesTheKeyOfTheSystem(t *testing.T) {
	for system, want := range map[string]string{
		"darwin":  "Cmd+Shift+S",
		"linux":   "Ctrl+Shift+S",
		"windows": "Ctrl+Shift+S",
	} {
		if got := keysOn(system).shortcut("Shift+S"); got != want {
			t.Errorf("shortcut on %s = %q, want %q", system, got, want)
		}
	}
}
