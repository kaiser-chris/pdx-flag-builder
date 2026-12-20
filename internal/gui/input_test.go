package gui

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// A shortcut read as Ctrl is the Command key on a Mac, and the Control key
// everywhere else. Dear ImGui swaps the two where it is told to behave as on a
// Mac, which any system can tell it.
func TestShortcutsUseTheKeyOfTheSystem(t *testing.T) {
	for _, test := range []struct {
		name string
		mac  bool
		key  int32
		want bool
	}{
		{"Control", false, rl.KeyLeftControl, true},
		{"the Windows key", false, rl.KeyLeftSuper, false},
		{"Command on a Mac", true, rl.KeyLeftSuper, true},
		{"the right Command on a Mac", true, rl.KeyRightSuper, true},
		{"Control on a Mac", true, rl.KeyLeftControl, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			imgui.CreateContext()
			defer imgui.DestroyContext()

			io := imgui.CurrentIO()
			io.SetIniFilename("")
			io.SetConfigMacOSXBehaviors(test.mac)
			io.SetBackendFlags(io.BackendFlags() | imgui.BackendFlagsRendererHasTextures)
			io.SetDisplaySize(imgui.Vec2{X: 640, Y: 480})

			var in input
			in.sendKeys(io, func(key int32) bool { return key == test.key })

			imgui.NewFrame()
			defer imgui.EndFrame()

			if got := io.KeyCtrl(); got != test.want {
				t.Errorf("Ctrl is %v, want %v", got, test.want)
			}
		})
	}
}
