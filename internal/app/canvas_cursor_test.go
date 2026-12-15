package app

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"
)

func TestResizeCursorFollowsTheDot(t *testing.T) {
	tests := []struct {
		name         string
		across, down float32
		want         imgui.MouseCursor
	}{
		{"right side", 10, 0, imgui.MouseCursorResizeEW},
		{"left side", -10, 0, imgui.MouseCursorResizeEW},
		{"top", 0, -10, imgui.MouseCursorResizeNS},
		{"bottom", 0, 10, imgui.MouseCursorResizeNS},
		{"bottom right", 10, 10, imgui.MouseCursorResizeNWSE},
		{"top left", -10, -10, imgui.MouseCursorResizeNWSE},
		{"top right", 10, -10, imgui.MouseCursorResizeNESW},
		{"bottom left", -10, 10, imgui.MouseCursorResizeNESW},
	}

	for _, test := range tests {
		if got := resizeCursor(test.across, test.down); got != test.want {
			t.Errorf("%s: cursor = %v, want %v", test.name, got, test.want)
		}
	}
}
