package app

import (
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

var (
	plain        = stretchMode{}
	proportional = stretchMode{proportional: true}
	centred      = stretchMode{centred: true}
	both         = stretchMode{proportional: true, centred: true}
)

func about(got, want float32) bool {
	return abs32(got-want) < 1e-4
}

func aboutPoint(got, want pdx.Vec2) bool {
	return about(got.X, want.X) && about(got.Y, want.Y)
}

// dragDot drags a dot of a placement to a point of a flag twice as wide as
// it is high.
func dragDot(t *testing.T, placement canvasPlacement, handle [2]float32, to pdx.Vec2, mode stretchMode) canvasPlacement {
	t.Helper()

	view := canvasView{size: imgui.Vec2{X: 600, Y: 300}}

	across, down, ok := stretch(view, placement, handle, to, mode)
	if !ok {
		t.Fatal("the dot could not be dragged")
	}

	return stretched(placement, handle, across, down, mode)
}

func TestStretchModes(t *testing.T) {
	right, corner := [2]float32{1, 0}, [2]float32{1, 1}

	// The box runs from 0.3 to 0.7 across and from 0.4 to 0.6 down.
	start := canvasPlacement{centre: pdx.Vec2{X: 0.5, Y: 0.5}, scale: pdx.Vec2{X: 0.4, Y: 0.2}}

	tests := []struct {
		name          string
		handle        [2]float32
		to            pdx.Vec2
		mode          stretchMode
		centre, scale pdx.Vec2
	}{
		{"side", right, pdx.Vec2{X: 0.9, Y: 0.55}, plain, pdx.Vec2{X: 0.6, Y: 0.5}, pdx.Vec2{X: 0.6, Y: 0.2}},
		{"side, Shift", right, pdx.Vec2{X: 0.9, Y: 0.55}, proportional, pdx.Vec2{X: 0.6, Y: 0.5}, pdx.Vec2{X: 0.6, Y: 0.3}},
		{"side, Alt", right, pdx.Vec2{X: 0.9, Y: 0.55}, centred, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.8, Y: 0.2}},
		{"side, both", right, pdx.Vec2{X: 0.9, Y: 0.55}, both, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.8, Y: 0.4}},
		{"top, Shift", [2]float32{0, -1}, pdx.Vec2{X: 0.5, Y: 0.2}, proportional, pdx.Vec2{X: 0.5, Y: 0.4}, pdx.Vec2{X: 0.8, Y: 0.4}},
		{"corner", corner, pdx.Vec2{X: 0.9, Y: 0.8}, plain, pdx.Vec2{X: 0.6, Y: 0.6}, pdx.Vec2{X: 0.6, Y: 0.4}},
		{"corner, Shift", corner, pdx.Vec2{X: 0.9, Y: 0.7}, proportional, pdx.Vec2{X: 0.6, Y: 0.55}, pdx.Vec2{X: 0.6, Y: 0.3}},
		{"corner, Alt", corner, pdx.Vec2{X: 0.9, Y: 0.8}, centred, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.8, Y: 0.6}},
		{"corner, both", corner, pdx.Vec2{X: 0.9, Y: 0.7}, both, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.8, Y: 0.4}},
		{"through the middle, both", right, pdx.Vec2{X: 0.3, Y: 0.5}, both, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: -0.4, Y: -0.2}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := dragDot(t, start, test.handle, test.to, test.mode)

			if !aboutPoint(got.centre, test.centre) || !aboutPoint(got.scale, test.scale) {
				t.Errorf("middle %v, scale %v, want %v and %v", got.centre, got.scale, test.centre, test.scale)
			}
		})
	}
}

// Whatever the placement and the dot, the point held stays put, in proportion
// the dot lands on the pointer, and dragging a dot nowhere changes nothing.
func TestStretchHoldsItsPointForTurnedAndMirroredPlacements(t *testing.T) {
	for _, scale := range []pdx.Vec2{{X: 0.4, Y: 0.2}, {X: -0.4, Y: 0.2}, {X: 0.3, Y: -0.5}} {
		for _, rotation := range []float32{0, 30, 90, 200} {
			start := canvasPlacement{centre: pdx.Vec2{X: 0.4, Y: 0.6}, scale: scale, rotation: rotation}

			for _, mode := range []stretchMode{plain, proportional, centred, both} {
				for _, handle := range handles {
					if got := dragDot(t, start, handle, start.point(handle), mode); !aboutPoint(got.scale, start.scale) || !aboutPoint(got.centre, start.centre) {
						t.Errorf("%+v, dot %v, %+v: changed to %+v without moving", start, handle, mode, got)
					}

					held, dot := start.point(mode.held(handle)), start.point(handle)
					to := pdx.Vec2{X: held.X + (dot.X-held.X)*1.5, Y: held.Y + (dot.Y-held.Y)*1.5}
					got := dragDot(t, start, handle, to, mode)

					if !aboutPoint(got.point(mode.held(handle)), held) {
						t.Errorf("%+v, dot %v, %+v: the point held moved", start, handle, mode)
					}

					if mode.proportional && !aboutPoint(got.point(handle), to) {
						t.Errorf("%+v, dot %v, %+v: the dot is not at the pointer", start, handle, mode)
					}
				}
			}
		}
	}
}

func TestStretchInProportionStopsBothWaysAtTheLimits(t *testing.T) {
	start := canvasPlacement{centre: pdx.Vec2{X: 0.5, Y: 0.5}, scale: pdx.Vec2{X: 0.4, Y: 0.2}}

	for _, mode := range []stretchMode{proportional, both} {
		big := stretched(start, [2]float32{1, 0}, 100, 100, mode)
		if !aboutPoint(big.scale, pdx.Vec2{X: pdx.MaxScale, Y: pdx.MaxScale / 2.0}) {
			t.Errorf("biggest scale = %v, want both ways stopped together", big.scale)
		}

		small := stretched(start, [2]float32{1, 0}, 0, 0, mode)
		if !aboutPoint(small.scale, pdx.Vec2{X: minimumScale * 2, Y: minimumScale}) {
			t.Errorf("smallest scale = %v, want both ways stopped together", small.scale)
		}
	}

	// Past a limit the side held stays where it is too.
	wide := stretched(start, [2]float32{1, 0}, 100, 1, plain)
	if got := wide.point([2]float32{-1, 0}); !aboutPoint(got, pdx.Vec2{X: 0.3, Y: 0.5}) {
		t.Errorf("left side = %v, want it held at 0.3", got)
	}
}
