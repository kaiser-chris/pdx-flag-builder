package app

import (
	"math"
	"slices"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// The flag preview is also where placements are worked with the mouse, the
// way an image editor transforms what is selected. Each selected placement
// has a box drawn around it, with a dot at each corner and in the middle of
// each side:
//
//   - dragging a dot on a side stretches the placement across, or up and
//     down, with the opposite side held where it is;
//   - dragging a corner stretches it both ways, with the opposite corner
//     held;
//   - with Shift either keeps its proportions, and with Alt either holds its
//     middle where it is rather than the opposite side or corner;
//   - dragging just outside a dot turns it about its middle, with Shift in
//     steps of fifteen degrees;
//   - dragging anywhere else in a box moves it.
//
// Several placements selected are worked together: they move by as much,
// are stretched by the same share as the one whose dot is dragged, and turn
// by as many degrees. Clicking a placement selects it, and clicking nothing
// selects nothing; dragging from outside the boxes moves what is selected,
// which is how a placement that lies under another is moved.
//
// A layer the file gives no placement is drawn at the default one, which
// covers the whole flag. Its box does too, and working it writes that
// placement out first, as the arrow keys do.

// labelCanvas is the invisible button over the flag preview that takes the
// mouse, which the interface tests drag by name.
const labelCanvas = "##canvas"

// Sizes of the box, in pixels at an interface scale of one.
const (
	// handleRadius is how big a dot is drawn, and handleReach how near to its
	// middle the pointer has to be to take hold of it.
	handleRadius = 4
	handleReach  = 7

	// turnReach is how far out from a dot turning takes hold, outside the box.
	turnReach = 22

	// turnLeeway is how much further out turning keeps hold once the pointer
	// is where it takes hold.
	turnLeeway = 4

	// dashLength is the length of a dash of the box, and of the gap after it.
	dashLength = 4
)

// minimumScale keeps a placement from being stretched down to nothing, which
// could not be taken hold of again, nor turned.
const minimumScale = 0.005

// turnStep is the angle Shift turns in steps of, in degrees.
const turnStep = 15

// dragKind is what a drag on the flag does.
type dragKind int

const (
	dragNone dragKind = iota
	dragMove
	dragScale
	dragTurn

	// dragUndecided is a press outside the boxes that is not yet a click or
	// a drag: let go of where it was, it is a click, which selects what is
	// under the pointer; moved, it moves what is selected.
	dragUndecided
)

// canvasDrag is a drag under way on the flag: what it does, where it began,
// and the placements it works as they were when it began, which each frame
// of the drag starts again from.
type canvasDrag struct {
	kind dragKind

	// handle is the dot dragged, as a corner or the middle of a side of a
	// box running from -1 to 1 each way.
	handle [2]float32

	// active is the placement whose dot is dragged, among those in start.
	active int

	// mouse is where the pointer was when the drag began, in the flag's
	// fractions.
	mouse pdx.Vec2

	start []canvasPlacement

	// view is where the flag was on screen last frame.
	view canvasView

	// turning is whether the pointer was where a press would turn a
	// placement, last frame. Turning reaches a little further out while it
	// is, so that the pointer does not flicker between the two at the edge.
	turning bool
}

// reset ends a drag, keeping what is known of the pointer and the flag.
func (d *canvasDrag) reset() {
	*d = canvasDrag{view: d.view, turning: d.turning}
}

// canvasPlacement is a placement as the flag preview works it: where its
// middle is, how far it is stretched each way and how far it is turned.
// A sub flag's placement is placed by its corner rather than its middle and
// cannot be turned, which the values here hide.
type canvasPlacement struct {
	ref placementRef

	centre   pdx.Vec2
	scale    pdx.Vec2
	rotation float32

	// sub is set for a sub flag's placement, implied for a layer that has no
	// placement of its own yet.
	sub     bool
	implied bool
}

// canvasView is where the flag is on screen.
type canvasView struct {
	low  imgui.Vec2
	size imgui.Vec2

	// room is the part of the panel around the flag, where the mouse works
	// it: the dots of a box at the edge of the flag reach out past it.
	room     imgui.Vec2
	roomSize imgui.Vec2
}

// toScreen turns a point in the flag's fractions into a point on screen.
func (v canvasView) toScreen(point pdx.Vec2) imgui.Vec2 {
	return imgui.Vec2{X: v.low.X + point.X*v.size.X, Y: v.low.Y + point.Y*v.size.Y}
}

// fromScreen turns a point on screen into the flag's fractions.
func (v canvasView) fromScreen(point imgui.Vec2) pdx.Vec2 {
	return pdx.Vec2{X: (point.X - v.low.X) / v.size.X, Y: (point.Y - v.low.Y) / v.size.Y}
}

// point is where a point of a placement's own box lands on the flag, the box
// running from -1 to 1 each way. The games turn an emblem inside its own
// picture, and stretch it to the flag after, which is the order here too.
func (p canvasPlacement) point(local [2]float32) pdx.Vec2 {
	turned := turn(local, p.rotation)

	return pdx.Vec2{
		X: p.centre.X + p.scale.X*turned[0]/2,
		Y: p.centre.Y + p.scale.Y*turned[1]/2,
	}
}

// local is where a point of the flag is in a placement's own box: inside it
// when both lie between -1 and 1.
func (p canvasPlacement) local(point pdx.Vec2) [2]float32 {
	unstretched := [2]float32{
		2 * (point.X - p.centre.X) / p.scale.X,
		2 * (point.Y - p.centre.Y) / p.scale.Y,
	}

	return turn(unstretched, -p.rotation)
}

// contains reports whether a point of the flag lies inside the box.
func (p canvasPlacement) contains(point pdx.Vec2) bool {
	local := p.local(point)

	return abs32(local[0]) <= 1 && abs32(local[1]) <= 1
}

// turn turns a point clockwise by degrees, on a screen whose y runs down.
func turn(point [2]float32, degrees float32) [2]float32 {
	sin, cos := math.Sincos(float64(degrees) * math.Pi / 180)

	return [2]float32{
		point[0]*float32(cos) - point[1]*float32(sin),
		point[0]*float32(sin) + point[1]*float32(cos),
	}
}

// handles are the dots of a box: its corners, and the middles of its sides.
var handles = [][2]float32{
	{-1, -1}, {0, -1}, {1, -1},
	{1, 0}, {1, 1}, {0, 1},
	{-1, 1}, {-1, 0},
}

// corners are the corners of a box, in the order they are outlined in.
var corners = [][2]float32{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}

// placementOf reads one placement of a layer as the flag preview works it,
// the default for a layer that has none of its own.
func placementOf(layer pdx.Layer, ref placementRef) (canvasPlacement, bool) {
	placement := canvasPlacement{ref: ref}

	switch typed := layer.(type) {
	case *pdx.ColoredEmblem, *pdx.TexturedEmblem:
		instances := emblemInstances(typed)
		placement.implied = len(instances) == 0

		instance := pdx.NewInstance()

		switch {
		case ref.index < len(instances):
			instance = instances[ref.index]
		case !placement.implied || ref.index != 0:
			return placement, false
		}

		placement.centre = instance.Position
		placement.scale = instance.Scale
		placement.rotation = instance.Rotation

	case *pdx.SubFlag:
		placement.sub = true
		placement.implied = len(typed.Instances) == 0

		instance := pdx.NewSubInstance()

		switch {
		case ref.index < len(typed.Instances):
			instance = typed.Instances[ref.index]
		case !placement.implied || ref.index != 0:
			return placement, false
		}

		placement.scale = instance.Scale
		placement.centre = pdx.Vec2{
			X: instance.Offset.X + instance.Scale.X/2,
			Y: instance.Offset.Y + instance.Scale.Y/2,
		}

	default:
		return placement, false
	}

	return placement, true
}

func emblemInstances(layer pdx.Layer) []pdx.Instance {
	switch typed := layer.(type) {
	case *pdx.ColoredEmblem:
		return typed.Instances
	case *pdx.TexturedEmblem:
		return typed.Instances
	}

	return nil
}

func emblemInstancesOf(layer pdx.Layer) *[]pdx.Instance {
	switch typed := layer.(type) {
	case *pdx.ColoredEmblem:
		return &typed.Instances
	case *pdx.TexturedEmblem:
		return &typed.Instances
	}

	return nil
}

// limited keeps a placement within the limits of the fields.
func (p canvasPlacement) limited() canvasPlacement {
	p.centre = pdx.Vec2{
		X: clampTo(p.centre.X, pdx.MinPosition, pdx.MaxPosition),
		Y: clampTo(p.centre.Y, pdx.MinPosition, pdx.MaxPosition),
	}
	p.scale = pdx.Vec2{
		X: clampTo(p.scale.X, pdx.MinScale, pdx.MaxScale),
		Y: clampTo(p.scale.Y, pdx.MinScale, pdx.MaxScale),
	}
	p.rotation = clampTo(p.rotation, -pdx.MaxRotation, pdx.MaxRotation)

	return p
}

// write puts a placement as the flag preview worked it back into its layer,
// within the limits of the fields, and reports whether that changed it. A
// layer drawn at the default placement gets it written out first.
func (p canvasPlacement) write(layer pdx.Layer) bool {
	p = p.limited()
	centre, scale := p.centre, p.scale

	if sub, ok := layer.(*pdx.SubFlag); ok {
		if len(sub.Instances) == 0 {
			sub.Instances = append(sub.Instances, pdx.NewSubInstance())
		}

		if p.ref.index >= len(sub.Instances) {
			return false
		}

		instance := &sub.Instances[p.ref.index]
		offset := pdx.Vec2{
			X: clampTo(centre.X-scale.X/2, pdx.MinPosition, pdx.MaxPosition),
			Y: clampTo(centre.Y-scale.Y/2, pdx.MinPosition, pdx.MaxPosition),
		}

		changed := instance.Offset != offset || instance.Scale != scale
		instance.Offset, instance.Scale = offset, scale

		return changed
	}

	instances := emblemInstancesOf(layer)
	if instances == nil {
		return false
	}

	if len(*instances) == 0 {
		*instances = append(*instances, pdx.NewInstance())
	}

	if p.ref.index >= len(*instances) {
		return false
	}

	instance := &(*instances)[p.ref.index]
	rotation := p.rotation

	changed := instance.Position != centre || instance.Scale != scale || instance.Rotation != rotation
	instance.Position, instance.Scale, instance.Rotation = centre, scale, rotation

	return changed
}

// canvasPlacements are the placements the flag preview works: those selected
// on their own, or else every placement of the selected layers, and of the
// layers in the selected groups. Only what is drawn has a box.
func (a *App) canvasPlacements() []canvasPlacement {
	flag := a.state.flag
	if flag == nil {
		return nil
	}

	layers := &a.state.layers

	var chosen []canvasPlacement

	pdx.Walk(flag.Layers, func(at pdx.Path, layer pdx.Layer, shown bool) {
		if !shown {
			return
		}

		if len(layers.placements) > 0 {
			for _, ref := range layers.placements {
				if ref.layer.Equal(at) {
					if placement, ok := placementOf(layer, ref); ok {
						chosen = append(chosen, placement)
					}
				}
			}

			return
		}

		if !slices.ContainsFunc(layers.selection, func(selected pdx.Path) bool { return selected.Contains(at) }) {
			return
		}

		count := max(len(pdx.PlacementNames(layer)), 1)

		for index := range count {
			if placement, ok := placementOf(layer, placementRef{layer: at, index: index}); ok {
				chosen = append(chosen, placement)
			}
		}
	})

	return chosen
}

// placementUnder finds the placement drawn in front at a point of the flag,
// of every layer that is drawn, for a click to select.
func (a *App) placementUnder(point pdx.Vec2) (canvasPlacement, bool) {
	// Off the flag nothing is drawn, whatever is placed there, so a click
	// there is on nothing.
	if point.X < 0 || point.X > 1 || point.Y < 0 || point.Y > 1 {
		return canvasPlacement{}, false
	}

	var drawn []canvasPlacement

	pdx.Walk(a.state.flag.Layers, func(at pdx.Path, layer pdx.Layer, shown bool) {
		if !shown {
			return
		}

		for index := range max(len(pdx.PlacementNames(layer)), 1) {
			if placement, ok := placementOf(layer, placementRef{layer: at, index: index}); ok {
				drawn = append(drawn, placement)
			}
		}
	})

	for index := len(drawn) - 1; index >= 0; index-- {
		if drawn[index].contains(point) {
			return drawn[index], true
		}
	}

	return canvasPlacement{}, false
}

// canvasTool draws the boxes of the placements being worked over the flag,
// and works them with the mouse. view is where the flag is on screen.
func (a *App) canvasTool(view canvasView) {
	a.state.layers.canvas.view = view

	if a.state.flag == nil || view.size.X <= 0 || view.size.Y <= 0 {
		a.state.layers.canvas = canvasDrag{view: view}

		return
	}

	imgui.SetCursorScreenPos(view.room)
	imgui.InvisibleButton(labelCanvas, view.roomSize)
	gui.Record(labelCanvas)

	hovered, active := imgui.IsItemHovered(), imgui.IsItemActive()
	mouse := imgui.MousePos()

	drag := &a.state.layers.canvas
	placements := a.canvasPlacements()

	switch {
	case imgui.IsItemActivated():
		a.startCanvasDrag(view, placements, mouse)
		placements = a.canvasPlacements()

	case active && drag.kind == dragUndecided:
		if imgui.IsMouseDraggingV(imgui.MouseButtonLeft, -1) {
			a.decideCanvasDrag()
			a.continueCanvasDrag(view, mouse)
			placements = a.canvasPlacements()
		}

	case active && drag.kind != dragNone:
		a.continueCanvasDrag(view, mouse)
		placements = a.canvasPlacements()

	case imgui.IsItemDeactivated() && drag.kind == dragUndecided:
		a.canvasClick()
		drag.reset()
		placements = a.canvasPlacements()

	case !active:
		drag.reset()
	}

	draw := imgui.WindowDrawList()
	for _, placement := range placements {
		drawBox(draw, view, placement)
	}

	switch {
	case active && drag.kind != dragNone && drag.kind != dragUndecided:
		a.canvasCursor(view, drag.kind, drag.handle, drag.start[drag.active], mouse)

	case hovered && !active:
		kind, handle, placement := a.canvasHit(view, placements, mouse)
		drag.turning = kind == dragTurn

		if kind != dragNone {
			a.canvasCursor(view, kind, handle, placement, mouse)
		}

	default:
		drag.turning = false
	}
}

// canvasHit works out what pressing the mouse at a point would do: take hold
// of a dot of one of the boxes, turn one, or move them. Dots are looked for
// first, the ones of the box in front first, and then the boxes themselves.
func (a *App) canvasHit(view canvasView, placements []canvasPlacement, mouse imgui.Vec2) (dragKind, [2]float32, canvasPlacement) {
	reach := gui.Scaled(handleReach)
	turnFrom := gui.Scaled(turnReach)
	if a.state.layers.canvas.turning {
		turnFrom += gui.Scaled(turnLeeway)
	}
	point := view.fromScreen(mouse)

	for index := len(placements) - 1; index >= 0; index-- {
		placement := placements[index]

		for _, handle := range handles {
			if screenDistance(view.toScreen(placement.point(handle)), mouse) <= reach {
				return dragScale, handle, placement
			}
		}
	}

	for index := len(placements) - 1; index >= 0; index-- {
		placement := placements[index]
		if placement.sub || placement.contains(point) {
			continue
		}

		for _, handle := range handles {
			if screenDistance(view.toScreen(placement.point(handle)), mouse) <= turnFrom {
				return dragTurn, handle, placement
			}
		}
	}

	for index := len(placements) - 1; index >= 0; index-- {
		if placements[index].contains(point) {
			return dragMove, [2]float32{}, placements[index]
		}
	}

	return dragNone, [2]float32{}, canvasPlacement{}
}

// startCanvasDrag decides what a press of the mouse on the flag does. A press
// on none of the boxes selects the placement under the pointer, with Ctrl
// adding it to the placements selected, and starts moving them.
func (a *App) startCanvasDrag(view canvasView, placements []canvasPlacement, mouse imgui.Vec2) {
	drag := &a.state.layers.canvas
	drag.reset()

	kind, handle, hit := a.canvasHit(view, placements, mouse)

	if kind == dragNone {
		drag.kind = dragUndecided
		drag.mouse = view.fromScreen(mouse)

		return
	}

	drag.kind = kind
	drag.handle = handle
	drag.mouse = view.fromScreen(mouse)
	drag.start = placements
	drag.active = max(slices.IndexFunc(placements, func(placement canvasPlacement) bool {
		return placement.ref.equal(hit.ref)
	}), 0)

	if len(placements) == 0 {
		drag.reset()

		return
	}

	// The placement taken hold of is the one the Selected Layer panel and
	// the arrow keys work on, when it belongs to the layer they show.
	if first, ok := a.state.layers.first(); ok && first.Equal(hit.ref.layer) {
		a.state.selectedPlacement = hit.ref.index
	}
}

// decideCanvasDrag settles what a press outside the boxes was, once the
// pointer has moved far enough to be a drag. It moves what is selected,
// wherever it was pressed, which is how placements that lie under others
// are moved. With nothing selected it selects what is under the pointer, and
// moves that.
func (a *App) decideCanvasDrag() {
	drag := &a.state.layers.canvas
	pressed := drag.mouse

	placements := a.canvasPlacements()
	if len(placements) == 0 {
		under, found := a.placementUnder(pressed)
		if !found {
			drag.reset()

			return
		}

		a.pickPlacement(under, false)
		placements = a.canvasPlacements()
	}

	drag.reset()
	drag.kind = dragMove
	drag.mouse = pressed
	drag.start = placements
}

// canvasClick is a press outside the boxes let go of without moving: it
// selects what is under the pointer, with Ctrl adding it to what is
// selected, and a click on nothing selects nothing, as in an image editor.
func (a *App) canvasClick() {
	drag := &a.state.layers.canvas
	ctrl := imgui.CurrentIO().KeyCtrl()

	under, found := a.placementUnder(drag.mouse)

	switch {
	case found:
		a.pickPlacement(under, ctrl)
	case !ctrl:
		a.selectLayer(nil)
	}
}

// pickPlacement selects a placement clicked on the flag. A layer drawn once
// is selected as a whole, the way its row in the layer list would be.
func (a *App) pickPlacement(placement canvasPlacement, add bool) {
	layer, ok := pdx.At(a.state.flag.Layers, placement.ref.layer)
	if !ok {
		return
	}

	whole := len(pdx.PlacementNames(layer)) <= 1

	switch {
	case add && whole && len(a.state.layers.placements) == 0:
		a.clickRow(placement.ref.layer, true, false)
	case add && !whole:
		a.clickPlacement(placement.ref, true, false)
	case whole:
		a.selectLayer(placement.ref.layer)
	default:
		a.selectPlacement(placement.ref)
	}
}

// continueCanvasDrag works the placements by where the pointer has got to,
// starting each frame from how they were when the drag began.
func (a *App) continueCanvasDrag(view canvasView, mouse imgui.Vec2) {
	drag := &a.state.layers.canvas
	point := view.fromScreen(mouse)
	io := imgui.CurrentIO()
	shift := io.KeyShift()

	worked := slices.Clone(drag.start)

	switch drag.kind {
	case dragMove:
		moveBy := pdx.Vec2{X: point.X - drag.mouse.X, Y: point.Y - drag.mouse.Y}

		for index := range worked {
			worked[index].centre.X += moveBy.X
			worked[index].centre.Y += moveBy.Y
		}

	case dragScale:
		claimAlt()

		mode := stretchMode{proportional: shift, centred: io.KeyAlt()}

		across, down, ok := stretch(view, drag.start[drag.active], drag.handle, point, mode)
		if !ok {
			return
		}

		for index := range worked {
			worked[index] = stretched(worked[index], drag.handle, across, down, mode)
		}

	case dragTurn:
		active := drag.start[drag.active]
		from, to := active.local(drag.mouse), active.local(point)

		degrees := float32((math.Atan2(float64(to[1]), float64(to[0])) -
			math.Atan2(float64(from[1]), float64(from[0]))) * 180 / math.Pi)

		for index := range worked {
			if worked[index].sub {
				continue
			}

			worked[index].rotation = turned(worked[index].rotation, degrees, shift)
		}
	}

	changed := false

	for _, placement := range worked {
		layer, ok := pdx.At(a.state.flag.Layers, placement.ref.layer)
		if ok && placement.write(layer) {
			changed = true
		}
	}

	if changed {
		a.changed()
	}
}

// claimAlt keeps Dear ImGui from taking Alt, held while a dot is dragged, for
// the tap of Alt that moves the keyboard to a window's menu, which it would
// when Alt is let go of after the mouse button.
func claimAlt() {
	imgui.SetItemKeyOwner(imgui.KeyLeftAlt)
	imgui.SetItemKeyOwner(imgui.KeyRightAlt)
}

// stretchMode is how dragging a dot stretches a placement, which the keys
// held down choose.
type stretchMode struct {
	// proportional stretches by the same share across and down, whichever dot
	// is dragged.
	proportional bool

	// centred holds the middle of the placement where it is, rather than the
	// dot opposite the one dragged.
	centred bool
}

// held is the point of a placement's own box that stays where it is while a
// dot is dragged.
func (m stretchMode) held(handle [2]float32) [2]float32 {
	if m.centred {
		return [2]float32{}
	}

	return [2]float32{-handle[0], -handle[1]}
}

// stretch works out by what share a placement is stretched across and down
// when one of its dots is dragged to a point of the flag, with the point the
// mode holds left where it is.
//
// The games stretch a placement along the flag's own width and height after
// turning it, so a turned placement's dots do not move straight out from its
// middle as it is stretched. A dot on a side stretches whichever way moves
// it most, which for a placement that is not turned is across for the left
// and right sides and down for the top and the bottom; a corner stretches
// both ways. In proportion, either stretches by the same share both ways.
func stretch(view canvasView, placement canvasPlacement, handle [2]float32, point pdx.Vec2, mode stretchMode) (across, down float32, ok bool) {
	anchor := placement.point(mode.held(handle))
	reach := placement.point(handle)

	// What the dot spans from the one held, and what the pointer does, in
	// pixels, so that the two ways weigh alike on a flag that is not square.
	spans := [2]float32{(reach.X - anchor.X) * view.size.X, (reach.Y - anchor.Y) * view.size.Y}
	wants := [2]float32{(point.X - anchor.X) * view.size.X, (point.Y - anchor.Y) * view.size.Y}

	length := float32(math.Hypot(float64(spans[0]), float64(spans[1])))
	if length < 1e-3 {
		return 0, 0, false
	}

	share := func(axis int) (float32, bool) {
		if abs32(spans[axis]) < length*0.2 {
			return 0, false
		}

		return wants[axis] / spans[axis], true
	}

	if mode.proportional {
		// The share of the dot's span the pointer has got to along it.
		factor := (wants[0]*spans[0] + wants[1]*spans[1]) / (length * length)

		return factor, factor, true
	}

	if handle[0] == 0 || handle[1] == 0 {
		axis := 0
		if abs32(spans[1]) > abs32(spans[0]) {
			axis = 1
		}

		factor, _ := share(axis)
		if axis == 0 {
			return factor, 1, true
		}

		return 1, factor, true
	}

	across, acrossOK := share(0)
	down, downOK := share(1)

	switch {
	case !acrossOK:
		across = down
	case !downOK:
		down = across
	}

	return across, down, true
}

// stretched stretches a placement by shares across and down, holding the
// point of its box the mode holds where it is.
func stretched(placement canvasPlacement, handle [2]float32, across, down float32, mode stretchMode) canvasPlacement {
	held := mode.held(handle)
	anchor := placement.point(held)

	if mode.proportional {
		across = shareWithin(placement.scale, across)
		down = across
	}

	placement.scale.X = limitedScale(placement.scale.X * across)
	placement.scale.Y = limitedScale(placement.scale.Y * down)

	// The middle is as far from the point held as that is from the middle,
	// now that the box is another size.
	offset := turn(held, placement.rotation)
	placement.centre = pdx.Vec2{
		X: anchor.X - placement.scale.X*offset[0]/2,
		Y: anchor.Y - placement.scale.Y*offset[1]/2,
	}

	return placement
}

// shareWithin keeps a share both ways of a scale are stretched by to what
// neither way goes past its limits with, so that the two stay in proportion.
// A placement too long and thin for both limits is kept to the bigger one.
func shareWithin(scale pdx.Vec2, share float32) float32 {
	longer := max(abs32(scale.X), abs32(scale.Y))
	shorter := min(abs32(scale.X), abs32(scale.Y))

	size := abs32(share)
	if shorter > 0 {
		size = max(size, minimumScale/shorter)
	}

	if longer > 0 {
		size = min(size, pdx.MaxScale/longer)
	}

	if share < 0 {
		return -size
	}

	return size
}

// limitedScale keeps a scale within the limits of the fields, and away from
// nothing.
func limitedScale(scale float32) float32 {
	return clampTo(keepAway(scale), pdx.MinScale, pdx.MaxScale)
}

// keepAway keeps a scale from nothing, on the side of nothing it is on.
func keepAway(scale float32) float32 {
	if abs32(scale) >= minimumScale {
		return scale
	}

	if scale < 0 {
		return -minimumScale
	}

	return minimumScale
}

// turned is a rotation turned on by degrees, kept within a turn either way,
// and with snap in steps of turnStep.
func turned(rotation, degrees float32, snap bool) float32 {
	rotation += degrees

	if snap {
		rotation = float32(math.Round(float64(rotation)/turnStep) * turnStep)
	}

	for rotation > pdx.MaxRotation {
		rotation -= 360
	}

	for rotation < -pdx.MaxRotation {
		rotation += 360
	}

	return rotation
}

// drawBox outlines a placement in dashes, with its dots and a mark at its
// middle.
func drawBox(draw *imgui.DrawList, view canvasView, placement canvasPlacement) {
	light := imgui.ColorU32Vec4(imgui.Vec4{X: 1, Y: 1, Z: 1, W: 0.9})
	dark := imgui.ColorU32Vec4(imgui.Vec4{W: 0.9})

	for index, corner := range corners {
		next := corners[(index+1)%len(corners)]
		dashedLine(draw, view.toScreen(placement.point(corner)), view.toScreen(placement.point(next)), light, dark)
	}

	radius := gui.Scaled(handleRadius)

	for _, handle := range handles {
		at := view.toScreen(placement.point(handle))
		draw.AddCircleFilled(at, radius, light)
		draw.AddCircleV(at, radius, dark, 0, 1)
	}

	// The mark at the middle is white, on a dark edge for a light flag.
	middle := view.toScreen(placement.centre)

	for _, pass := range []struct {
		color     uint32
		thickness float32
	}{{dark, 3}, {light, 1}} {
		draw.AddCircleV(middle, radius, pass.color, 0, pass.thickness)
		draw.AddLineArgs(imgui.Vec2{X: middle.X - radius, Y: middle.Y}, imgui.Vec2{X: middle.X + radius, Y: middle.Y}, pass.color, pass.thickness)
		draw.AddLineArgs(imgui.Vec2{X: middle.X, Y: middle.Y - radius}, imgui.Vec2{X: middle.X, Y: middle.Y + radius}, pass.color, pass.thickness)
	}
}

// dashedLine draws a line of dark dashes over a light one, which shows over
// a flag of any colour.
func dashedLine(draw *imgui.DrawList, from, to imgui.Vec2, light, dark uint32) {
	draw.AddLine(from, to, light)

	length := screenDistance(from, to)
	dash := gui.Scaled(dashLength)

	if length <= 0 {
		return
	}

	step := imgui.Vec2{X: (to.X - from.X) / length, Y: (to.Y - from.Y) / length}

	for along := float32(0); along < length; along += dash * 2 {
		end := min(along+dash, length)
		draw.AddLine(
			imgui.Vec2{X: from.X + step.X*along, Y: from.Y + step.Y*along},
			imgui.Vec2{X: from.X + step.X*end, Y: from.Y + step.Y*end},
			dark)
	}
}

// canvasCursor shows what a drag does in the pointer: arrows along the way a
// dot stretches, a cross of arrows for moving, and a curved arrow for
// turning, which the system has no pointer for and is drawn instead.
func (a *App) canvasCursor(view canvasView, kind dragKind, handle [2]float32, placement canvasPlacement, mouse imgui.Vec2) {
	switch kind {
	case dragMove:
		imgui.SetMouseCursor(imgui.MouseCursorResizeAll)

	case dragScale:
		from := view.toScreen(placement.centre)
		to := view.toScreen(placement.point(handle))
		imgui.SetMouseCursor(resizeCursor(to.X-from.X, to.Y-from.Y))

	case dragTurn:
		gui.HideCursor()
		drawTurnCursor(imgui.ForegroundDrawListViewportPtr(), mouse)
	}
}

// resizeCursor is the pointer with arrows closest to a direction on screen.
func resizeCursor(across, down float32) imgui.MouseCursor {
	angle := math.Atan2(float64(down), float64(across)) * 180 / math.Pi

	// Which of the four lines through the middle the direction is nearest,
	// either way along it.
	switch step := int(math.Round(angle/45)+8) % 4; step {
	case 0:
		return imgui.MouseCursorResizeEW
	case 1:
		return imgui.MouseCursorResizeNWSE
	case 2:
		return imgui.MouseCursorResizeNS
	default:
		return imgui.MouseCursorResizeNESW
	}
}

// drawTurnCursor draws a curved arrow at the pointer, dark on a light edge.
func drawTurnCursor(draw *imgui.DrawList, at imgui.Vec2) {
	radius := gui.Scaled(7)
	light := imgui.ColorU32Vec4(imgui.Vec4{X: 1, Y: 1, Z: 1, W: 1})
	dark := imgui.ColorU32Vec4(imgui.Vec4{W: 1})

	for _, pass := range []struct {
		color     uint32
		thickness float32
	}{{light, gui.Scaled(4)}, {dark, gui.Scaled(1.5)}} {
		draw.PathClear()
		draw.PathArcToV(at, radius, math.Pi*0.15, math.Pi*1.6, 16)
		draw.PathStrokeV(pass.color, pass.thickness, 0)

		// The head of the arrow, at the end the arc turns towards.
		tip := imgui.Vec2{X: at.X + radius*float32(math.Cos(math.Pi*1.6)), Y: at.Y + radius*float32(math.Sin(math.Pi*1.6))}
		size := gui.Scaled(4)
		draw.AddTriangleFilled(
			imgui.Vec2{X: tip.X - size, Y: tip.Y - size*0.2},
			imgui.Vec2{X: tip.X + size, Y: tip.Y - size*0.6},
			imgui.Vec2{X: tip.X + size*0.2, Y: tip.Y + size},
			pass.color)
	}
}

func screenDistance(from, to imgui.Vec2) float32 {
	return float32(math.Hypot(float64(to.X-from.X), float64(to.Y-from.Y)))
}

func abs32(value float32) float32 {
	return float32(math.Abs(float64(value)))
}
