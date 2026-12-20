package app

import (
	"runtime"

	"github.com/AllenDang/cimgui-go/imgui"
)

// keyNames are the keys that are called something else on a Mac. Dear ImGui
// swaps Command and Control there, so what the application reads as Ctrl is the
// Command key, and the interface has to call it that.
type keyNames struct {
	command, option, quit string

	// backspaceDeletes has Backspace delete what is selected as Delete does.
	// The key a Mac's keyboard calls delete is Backspace, and the one the
	// application reads as Delete is missing from most of them.
	backspaceDeletes bool
}

var keys = keysOn(runtime.GOOS)

func keysOn(system string) keyNames {
	if system == "darwin" {
		return keyNames{command: "Cmd", option: "Option", quit: "Cmd+Q", backspaceDeletes: true}
	}

	return keyNames{command: "Ctrl", option: "Alt", quit: "Alt+F4"}
}

// shortcut names a keyboard shortcut as it is pressed on this system.
func (k keyNames) shortcut(key string) string {
	return k.command + "+" + key
}

// deletePressed reports whether the key that deletes what is selected was
// pressed this frame.
func (k keyNames) deletePressed() bool {
	return imgui.IsKeyPressedBool(imgui.KeyDelete) ||
		k.backspaceDeletes && imgui.IsKeyPressedBool(imgui.KeyBackspace)
}
