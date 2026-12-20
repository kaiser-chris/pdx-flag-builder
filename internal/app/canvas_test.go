//go:build uitest

package app

import (
	"math"
	"strings"
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// onScreen is where a point of the flag, in its fractions, is on screen.
func onScreen(application *App, x, y float32) imgui.Vec2 {
	return application.state.layers.canvas.view.toScreen(pdx.Vec2{X: x, Y: y})
}

// flagSize is how big the flag is drawn on screen.
func flagSize(application *App) imgui.Vec2 {
	return application.state.layers.canvas.view.size
}

func close(got, want float32) bool {
	return math.Abs(float64(got-want)) < 0.01
}

func emblemLayer(t *testing.T, application *App) *pdx.ColoredEmblem {
	t.Helper()

	emblem, ok := application.state.flag.Layers[0].(*pdx.ColoredEmblem)
	if !ok {
		t.Fatalf("layer 0 = %#v, want a coloured emblem", application.state.flag.Layers[0])
	}

	return emblem
}

func TestPlacementsAreListedAndNamedUnderTheirLayer(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	driver.Click(panelLayers, "Placement 1")

	if got := application.state.layers.placements; len(got) != 1 || got[0].index != 0 || !got[0].layer.Equal(pdx.Path{0}) {
		t.Fatalf("selected placements = %v, want the first of layer 0", got)
	}

	driver.Press(imgui.KeyF2)
	driver.Frames(2)
	driver.Type("Crest")
	driver.Press(imgui.KeyKeypadEnter)

	if got := emblemInstance(t, application, 0).Name; got != "Crest" {
		t.Fatalf("name = %q, want Crest", got)
	}

	if !driver.Exists(panelLayers, "Crest") || !driver.Exists(panelSelected, "Crest") {
		t.Error("the name is not shown in the layer list and on the placement's card")
	}

	if script := pdx.Script(*application.state.flag, "\n"); !strings.Contains(script, `instance = { # instance "Crest"`) {
		t.Errorf("the name is not written:\n%s", script)
	}

	// Folding the placements away takes their rows out of the list.
	driver.Click(panelLayers, labelFoldPlacements)

	if driver.Exists(panelLayers, "Crest") {
		t.Error("the placement is still listed once folded away")
	}
}

func TestDeleteRemovesTheSelectedPlacementsRatherThanTheLayer(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	emblem := emblemLayer(t, application)
	emblem.Instances = append(emblem.Instances, pdx.NewInstance())
	driver.Frames(2)

	driver.Click(panelLayers, "Placement 2")
	driver.Press(imgui.KeyDelete)

	if len(application.state.flag.Layers) != 1 || len(emblemLayer(t, application).Instances) != 1 {
		t.Fatalf("layers = %d, placements = %d, want the layer with one placement left",
			len(application.state.flag.Layers), len(emblemLayer(t, application).Instances))
	}
}

func TestDraggingABoxMovesThePlacement(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.4, 0.45), size.X*0.1, size.Y*0.2)

	instance := emblemInstance(t, application, 0)
	if !close(instance.Position.X, 0.6) || !close(instance.Position.Y, 0.7) || instance.Scale != (pdx.Vec2{X: 0.5, Y: 0.5}) {
		t.Fatalf("placement after the drag = %+v, want moved to 0.6, 0.7 at the same scale", instance)
	}

	// The whole drag is one step to undo.
	driver.Shortcut(imgui.ModCtrl, imgui.KeyZ)

	if got := emblemInstance(t, application, 0).Position; got != (pdx.Vec2{X: 0.5, Y: 0.5}) {
		t.Errorf("position after one undo = %v, want back where it was", got)
	}
}

func TestDraggingASideStretchesOneWayAndHoldsTheOtherSide(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	// The box runs from 0.25 to 0.75 each way; its right side goes to 0.875.
	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.75, 0.5), size.X*0.125, size.Y*0.1)

	instance := emblemInstance(t, application, 0)
	if !close(instance.Scale.X, 0.625) || instance.Scale.Y != 0.5 {
		t.Errorf("scale = %v, want stretched across to 0.625 and the same down", instance.Scale)
	}

	if !close(instance.Position.X, 0.5625) || instance.Position.Y != 0.5 {
		t.Errorf("position = %v, want the left side held at 0.25", instance.Position)
	}

	// The top goes up to 0.125, with the bottom held at 0.75.
	driver.DragAt(onScreen(application, instance.Position.X, 0.25), 0, -size.Y*0.125)

	instance = emblemInstance(t, application, 0)
	if !close(instance.Scale.Y, 0.625) || !close(instance.Position.Y, 0.4375) || !close(instance.Scale.X, 0.625) {
		t.Errorf("placement after stretching the top = %+v", instance)
	}
}

func TestDraggingACornerStretchesBothWays(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.75, 0.75), size.X*0.25, size.Y*0.125)

	instance := emblemInstance(t, application, 0)
	if !close(instance.Scale.X, 0.75) || !close(instance.Scale.Y, 0.625) {
		t.Errorf("scale = %v, want 0.75 across and 0.625 down", instance.Scale)
	}

	if !close(instance.Position.X, 0.625) || !close(instance.Position.Y, 0.5625) {
		t.Errorf("position = %v, want the top left corner held at 0.25, 0.25", instance.Position)
	}
}

func TestDraggingJustOutsideADotTurnsThePlacement(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	// From just right of the dot on the right side round to straight below
	// the middle is a quarter turn clockwise.
	start := onScreen(application, 0.75, 0.5)
	start.X += 12

	below := onScreen(application, 0.5, 0.9)
	driver.DragAt(start, below.X-start.X, below.Y-start.Y)

	instance := emblemInstance(t, application, 0)
	if !close(instance.Rotation, 90) {
		t.Errorf("rotation = %v, want a quarter turn", instance.Rotation)
	}

	if instance.Position != (pdx.Vec2{X: 0.5, Y: 0.5}) || instance.Scale != (pdx.Vec2{X: 0.5, Y: 0.5}) {
		t.Errorf("turning moved or stretched it: %+v", instance)
	}
}

func TestSelectedPlacementsAreStretchedByTheSameShare(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	emblem := emblemLayer(t, application)
	emblem.Instances = []pdx.Instance{
		{Position: pdx.Vec2{X: 0.25, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
		{Position: pdx.Vec2{X: 0.75, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
	}

	selectLayer(t, application, driver, 0)

	if got := len(application.canvasPlacements()); got != 2 {
		t.Fatalf("boxes = %d, want one for each placement of the selected layer", got)
	}

	// The second one's right side, from 0.85 out to 0.95, makes it half as
	// wide again.
	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.85, 0.5), size.X*0.1, 0)

	first, second := emblemInstance(t, application, 0), emblemInstance(t, application, 1)

	if !close(second.Scale.X, 0.3) || !close(second.Position.X, 0.8) {
		t.Errorf("the placement dragged = %+v, want 0.3 wide from 0.65", second)
	}

	if !close(first.Scale.X, 0.3) || !close(first.Position.X, 0.3) || first.Scale.Y != 0.2 {
		t.Errorf("the other placement = %+v, want as much wider, held at its own left side", first)
	}
}

func TestWorkingALayerWithoutPlacementWritesTheDefaultOne(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	emblemLayer(t, application).Instances = nil
	selectLayer(t, application, driver, 0)

	// Its box is the whole flag.
	placements := application.canvasPlacements()
	if len(placements) != 1 || !placements[0].implied || placements[0].scale != pdx.DefaultScale {
		t.Fatalf("boxes = %+v, want the default placement", placements)
	}

	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.3, 0.3), size.X*0.1, 0)

	instances := emblemLayer(t, application).Instances
	if len(instances) != 1 || !close(instances[0].Position.X, 0.6) || instances[0].Scale != pdx.DefaultScale {
		t.Fatalf("placements = %+v, want the default one written out and moved", instances)
	}
}

func TestClickingTheFlagSelectsWhatIsUnderThePointer(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	if selectedIndex(application) != noSelection {
		t.Fatal("a layer is selected to begin with")
	}

	driver.ClickAt(onScreen(application, 0.5, 0.5))

	if got := selectedIndex(application); got != 0 {
		t.Fatalf("selected = %d, want the emblem clicked", got)
	}

	// A click on nothing selects nothing, and changes nothing.
	driver.ClickAt(onScreen(application, 0.05, 0.05))

	if got := selectedIndex(application); got != noSelection || application.state.modified {
		t.Errorf("selected = %d, modified = %v after a click beside the emblem", got, application.state.modified)
	}
}

func TestTheLayerListPreviewWaitsForTheDragToFinish(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	size := flagSize(application)
	start := onScreen(application, 0.4, 0.45)

	driver.PressAt(start)
	driver.MoveTo(imgui.Vec2{X: start.X + size.X*0.1, Y: start.Y})

	// The flag follows the drag as it goes.
	if got := emblemInstance(t, application, 0).Position; !close(got.X, 0.6) {
		t.Fatalf("position in the middle of the drag = %v, want 0.6 across already", got)
	}

	// The layer's preview in the list waits until it is let go of.
	settled := func() float32 {
		layer := application.state.flag.Layers[0]

		return application.settledLayer(pdx.Path{0}, layer).(*pdx.ColoredEmblem).Instances[0].Position.X
	}

	if got := settled(); got != 0.5 {
		t.Errorf("the list's preview in the middle of the drag shows it at %v, want 0.5 still", got)
	}

	driver.ReleaseMouse()

	if got := settled(); !close(got, 0.6) {
		t.Errorf("the list's preview once let go of shows it at %v, want 0.6", got)
	}
}

func TestClickingBesideTheFlagSelectsNothing(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	view := application.state.layers.canvas.view
	if view.room.X >= view.low.X && view.room.Y >= view.low.Y {
		t.Skip("the panel has no room beside the flag")
	}

	selectLayer(t, application, driver, 0)

	// In the panel's dark background, beside the flag.
	driver.ClickAt(imgui.Vec2{X: (view.room.X + view.low.X) / 2, Y: (view.room.Y + view.low.Y) / 2})

	if got := selectedIndex(application); got != noSelection {
		t.Errorf("selected = %d after a click in the background, want nothing", got)
	}
}

func TestDraggingBesideTheBoxesMovesWhatIsSelected(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	emblem := emblemLayer(t, application)
	emblem.Instances = []pdx.Instance{
		{Position: pdx.Vec2{X: 0.3, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
		{Position: pdx.Vec2{X: 0.7, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
	}
	driver.Frames(2)

	driver.Click(panelLayers, "Placement 1")

	// Pressed on the other placement and dragged, it is the selected one
	// that moves, and the selection stays as it was.
	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.7, 0.45), size.X*0.1, 0)

	first, second := emblemInstance(t, application, 0), emblemInstance(t, application, 1)
	if !close(first.Position.X, 0.4) || second.Position.X != 0.7 {
		t.Errorf("positions = %v and %v, want the selected one moved to 0.4 and the other left at 0.7",
			first.Position.X, second.Position.X)
	}

	if got := application.state.layers.placements; len(got) != 1 || got[0].index != 0 {
		t.Errorf("selected placements = %v, want still only the first", got)
	}

	// Clicked rather than dragged, the other placement is selected.
	driver.ClickAt(onScreen(application, 0.7, 0.45))

	if got := application.state.layers.placements; len(got) != 1 || got[0].index != 1 {
		t.Errorf("selected placements after a click = %v, want the second", got)
	}
}

func TestDraggingOnNothingWithNothingSelectedChangesNothing(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	size := flagSize(application)
	driver.DragAt(onScreen(application, 0.05, 0.05), size.X*0.1, size.Y*0.1)

	if application.state.modified || selectedIndex(application) != noSelection {
		t.Errorf("modified = %v, selected = %d after dragging over nothing", application.state.modified, selectedIndex(application))
	}
}

func TestShiftAndAltStretchInProportionAndAboutTheMiddle(t *testing.T) {
	tests := []struct {
		name            string
		keys            []imgui.Key
		position, scale pdx.Vec2
	}{
		{"Shift", []imgui.Key{imgui.ModShift}, pdx.Vec2{X: 0.5625, Y: 0.5}, pdx.Vec2{X: 0.625, Y: 0.625}},
		{"Alt", []imgui.Key{imgui.ModAlt}, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.75, Y: 0.5}},
		{"both", []imgui.Key{imgui.ModShift, imgui.ModAlt}, pdx.Vec2{X: 0.5, Y: 0.5}, pdx.Vec2{X: 0.75, Y: 0.75}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			application, driver := startApp(t)
			openFixture(t, application, driver, "TST_emblem")
			selectLayer(t, application, driver, 0)

			// The right side, from 0.75 out to 0.875.
			driver.Hold(test.keys...)
			driver.DragAt(onScreen(application, 0.75, 0.5), flagSize(application).X*0.125, 0)
			driver.Release(test.keys...)

			got := emblemInstance(t, application, 0)
			if !close(got.Position.X, test.position.X) || !close(got.Position.Y, test.position.Y) ||
				!close(got.Scale.X, test.scale.X) || !close(got.Scale.Y, test.scale.Y) {
				t.Errorf("placement = %+v, want at %v, scaled %v", got, test.position, test.scale)
			}
		})
	}
}

func TestAltTakesEffectInTheMiddleOfADrag(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	driver.PressAt(onScreen(application, 0.75, 0.5))
	driver.MoveTo(onScreen(application, 0.875, 0.5))

	driver.Hold(imgui.ModAlt)
	driver.Frames(2)

	if got := emblemInstance(t, application, 0); !close(got.Scale.X, 0.75) || !close(got.Position.X, 0.5) {
		t.Errorf("placement with Alt pressed = %+v, want stretched about its middle", got)
	}

	driver.Release(imgui.ModAlt)
	driver.Frames(2)

	if got := emblemInstance(t, application, 0); !close(got.Scale.X, 0.625) || !close(got.Position.X, 0.5625) {
		t.Errorf("placement with Alt let go of = %+v, want its left side held again", got)
	}

	driver.ReleaseMouse()
}

func TestAltHoldsTheMiddleOfEveryPlacement(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	emblemLayer(t, application).Instances = []pdx.Instance{
		{Position: pdx.Vec2{X: 0.25, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
		{Position: pdx.Vec2{X: 0.75, Y: 0.5}, Scale: pdx.Vec2{X: 0.2, Y: 0.2}},
	}
	selectLayer(t, application, driver, 0)

	driver.Hold(imgui.ModAlt)
	driver.DragAt(onScreen(application, 0.85, 0.5), flagSize(application).X*0.05, 0)
	driver.Release(imgui.ModAlt)

	for index, middle := range []float32{0.25, 0.75} {
		if got := emblemInstance(t, application, index); !close(got.Scale.X, 0.3) || !close(got.Position.X, middle) {
			t.Errorf("placement %d = %+v, want 0.3 wide about %v", index, got, middle)
		}
	}
}

func TestAltHoldsTheMiddleOfASubFlag(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	sub := &pdx.SubFlag{Instances: []pdx.SubInstance{{Offset: pdx.Vec2{X: 0.25, Y: 0.25}, Scale: pdx.Vec2{X: 0.5, Y: 0.5}}}}
	application.state.flag.Layers[0] = sub
	driver.Frames(2)
	selectLayer(t, application, driver, 0)

	driver.Hold(imgui.ModAlt)
	driver.DragAt(onScreen(application, 0.75, 0.5), flagSize(application).X*0.125, 0)
	driver.Release(imgui.ModAlt)

	got := application.state.flag.Layers[0].(*pdx.SubFlag).Instances[0]
	if !close(got.Offset.X, 0.125) || !close(got.Offset.Y, 0.25) || !close(got.Scale.X, 0.75) || !close(got.Scale.Y, 0.5) {
		t.Errorf("sub flag = %+v, want stretched about its middle", got)
	}
}

func TestLettingGoOfAltAfterADragLeavesTheKeyboardWhereItWas(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	selectLayer(t, application, driver, 0)

	// As the keyboard sends it: the key itself along with the modifier.
	driver.PressAt(onScreen(application, 0.75, 0.5))
	driver.Hold(imgui.ModAlt, imgui.KeyLeftAlt)
	driver.MoveTo(onScreen(application, 0.875, 0.5))
	driver.ReleaseMouse()
	driver.Release(imgui.ModAlt, imgui.KeyLeftAlt)
	driver.Frames(2)

	if layer := imgui.CurrentContext().NavLayer(); layer != imgui.NavLayerMain {
		t.Errorf("the keyboard is on layer %v, want it left off the menu", layer)
	}

	// The arrow keys still move the placement.
	before := emblemInstance(t, application, 0).Position.X
	driver.Press(imgui.KeyRightArrow)

	if got := emblemInstance(t, application, 0).Position.X; !nearly(got, before+nudgeStep) {
		t.Errorf("position after Right = %v, want one step from %v", got, before)
	}
}
