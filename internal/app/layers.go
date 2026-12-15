package app

import (
	"slices"
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// layerState is what the layer list keeps between frames: what is selected,
// renamed and dragged, and what was copied.
type layerState struct {
	// selection holds the selected layers, the one the Selected Layer panel
	// edits first. Empty means the coat of arms itself, the background row.
	selection []pdx.Path

	// placements are placements selected on their own, in the layer list or
	// on the flag, each of a selected layer. Empty means the selected layers
	// as a whole, every placement of them.
	placements []placementRef

	// anchor is where a Shift+click selects from: the row last clicked
	// without Shift.
	anchor pdx.Path

	// rows are the layer rows in the order they were last drawn, front first,
	// which is what a range selection runs along.
	rows []pdx.Path

	// renaming is the layer whose name is being typed, renameText what has
	// been typed so far, and renameFocus whether the field still has to take
	// the keyboard.
	renaming    pdx.Path
	renameText  string
	renameFocus bool

	// renamingPlacement is the placement whose name is being typed, in
	// renameText as for a layer.
	renamingPlacement *placementRef

	// canvas is what the mouse is doing to the placements on the flag.
	canvas canvasDrag

	// dragging are the layers being dragged in the list.
	dragging []pdx.Path

	// focused is whether the layer list or the preview had the keyboard this
	// frame, which is when the layer shortcuts apply.
	focused bool

	// clipboard holds what was copied or cut. It outlives the flag it came
	// from, so that layers can be taken from one flag to another.
	clipboard *layerClipboard

	// wrote is the text copying last put on the system clipboard. While the
	// system clipboard still holds it, what is pasted is clipboard itself.
	wrote string

	// system is what the system clipboard held when it was last looked at,
	// and read whether it is layers, perhaps copied in another instance of
	// the editor. checked is when it was looked at.
	system     string
	fromSystem *layerClipboard
	checked    float64

	// previews are the flags the previews of the layers are drawn from, by
	// the key they are drawn under.
	previews map[string]*pdx.Flag

	// paste is a paste waiting for an answer on colours, and colorChoice the
	// answer to give without asking, once one was asked to be remembered.
	paste       *pendingPaste
	colorChoice pasteColors
}

// layerClipboard is what was copied: the layers themselves, and the flag they
// came from, for the colours they may take from it.
type layerClipboard struct {
	layers []pdx.Layer

	flag   string
	origin string
	colors pdx.Colors

	// label says what was copied, for the status bar and the menus.
	label string
}

type pendingPaste struct {
	into     bool
	remember bool
}

// pasteColors is how layers pasted into another flag take their colours.
type pasteColors int

const (
	askColors pasteColors = iota
	useFlagColors
	keepOwnColors
)

func (l *layerState) first() (pdx.Path, bool) {
	if len(l.selection) == 0 {
		return nil, false
	}

	return l.selection[0], true
}

func (l *layerState) selected(at pdx.Path) bool {
	return slices.ContainsFunc(l.selection, at.Equal)
}

// reset forgets what belongs to the flag that was open. The clipboard is
// kept, which is what lets layers move between flags.
func (l *layerState) reset() {
	l.selection = nil
	l.anchor = nil
	l.rows = nil
	l.renaming = nil
	l.dragging = nil
	l.placements = nil
	l.renamingPlacement = nil
	l.canvas = canvasDrag{}
	l.paste = nil
}

// selectLayer makes one layer the selection, or the coat of arms for a nil
// path, and shows it in the Selected Layer panel.
func (a *App) selectLayer(at pdx.Path) {
	layers := &a.state.layers

	if first, ok := layers.first(); !ok || !first.Equal(at) || len(layers.selection) != 1 {
		a.state.selectedPlacement = 0
	}

	layers.placements = nil
	layers.selection = nil
	if at != nil {
		layers.selection = []pdx.Path{at}
	}

	layers.anchor = at
	a.state.showSelected = true
}

// selectLayers makes several layers the selection.
func (a *App) selectLayers(paths []pdx.Path) {
	if len(paths) == 0 {
		a.selectLayer(nil)

		return
	}

	a.selectLayer(paths[0])
	a.state.layers.selection = slices.Clone(paths)
}

// clickRow selects as a click on a row does: Ctrl adds or takes away the row,
// Shift selects every row between the last one clicked and this one.
func (a *App) clickRow(at pdx.Path, toggle, extend bool) {
	layers := &a.state.layers

	switch {
	case extend && layers.anchor != nil:
		from := slices.IndexFunc(layers.rows, layers.anchor.Equal)
		to := slices.IndexFunc(layers.rows, at.Equal)

		if from < 0 || to < 0 {
			a.selectLayer(at)

			return
		}

		if from > to {
			from, to = to, from
		}

		layers.placements = nil
		anchor := layers.anchor
		layers.selection = slices.Clone(layers.rows[from : to+1])
		layers.anchor = anchor
		a.state.showSelected = true

	case toggle:
		layers.placements = nil

		if index := slices.IndexFunc(layers.selection, at.Equal); index >= 0 {
			layers.selection = slices.Delete(layers.selection, index, index+1)
		} else {
			layers.selection = append(layers.selection, at)
		}

		layers.anchor = at
		a.state.showSelected = true

	default:
		a.selectLayer(at)
	}
}

// pruneSelection drops selected layers that are no longer there, as after an
// undo that took them away.
func (a *App) pruneSelection() {
	layers := &a.state.layers

	if a.state.flag == nil {
		layers.reset()

		return
	}

	layers.selection = slices.DeleteFunc(layers.selection, func(at pdx.Path) bool {
		_, ok := pdx.At(a.state.flag.Layers, at)

		return !ok
	})

	if layers.renaming != nil {
		if _, ok := pdx.At(a.state.flag.Layers, layers.renaming); !ok {
			layers.renaming = nil
		}
	}

	a.prunePlacements()
}

// roots is the selection to act on as a whole, in the order it is drawn in.
func (a *App) roots() []pdx.Path {
	return pdx.Roots(a.state.layers.selection)
}

// abovePath is where a layer added now goes: in front of the first selected
// layer, in its group, or in front of everything when nothing is selected.
func (a *App) abovePath() pdx.Path {
	if at, ok := a.state.layers.first(); ok {
		return at.Parent().Child(at.Last() + 1)
	}

	return pdx.Path{len(a.state.flag.Layers)}
}

// addLayer puts a new layer in front of the selected one and selects it.
func (a *App) addLayer(layer pdx.Layer) {
	landed, ok := pdx.Insert(&a.state.flag.Layers, a.abovePath(), layer)
	if !ok {
		return
	}

	a.selectLayer(landed[0])
}

// newGroup puts the selected layers into a new group, or starts an empty one
// when nothing is selected, and has its name typed straight away.
func (a *App) newGroup() {
	flag := a.state.flag
	if flag == nil {
		return
	}

	roots := a.roots()

	var at pdx.Path

	if len(roots) == 0 {
		group := &pdx.Group{LayerInfo: pdx.LayerInfo{Name: pdx.UniqueName(flag.Layers, "Group")}}

		landed, ok := pdx.Insert(&flag.Layers, pdx.Path{len(flag.Layers)}, group)
		if !ok {
			return
		}

		at = landed[0]
	} else {
		list, _ := pdx.ListAt(&flag.Layers, roots[len(roots)-1].Parent())

		landed, ok := pdx.GroupLayers(&flag.Layers, roots, pdx.UniqueName(*list, "Group"))
		if !ok {
			return
		}

		at = landed
	}

	a.selectLayer(at)
	a.startRename(at)
	a.changed()
	a.setStatus("Grouped %s", plural(len(roots), "layer", "layers"))
}

// ungroup puts the layers of the selected group where the group was.
func (a *App) ungroup() {
	at, ok := a.state.layers.first()
	if !ok {
		return
	}

	landed, ok := pdx.Ungroup(&a.state.flag.Layers, at)
	if !ok {
		return
	}

	a.selectLayers(landed)
	a.changed()
}

// duplicateLayers puts a copy of each selected layer directly in front of it
// and selects the copies, since those are the ones further changes are meant
// for.
func (a *App) duplicateLayers() {
	flag := a.state.flag
	roots := a.roots()

	if flag == nil || len(roots) == 0 {
		return
	}

	copies := make([]pdx.Layer, 0, len(roots))

	// From the front back, so that inserting one copy does not move the
	// layers the others are to go in front of.
	for index := len(roots) - 1; index >= 0; index-- {
		at := roots[index]

		layer, ok := pdx.At(flag.Layers, at)
		if !ok {
			continue
		}

		list, _ := pdx.ListAt(&flag.Layers, at.Parent())

		duplicate := pdx.CloneLayer(layer)
		duplicate.Info().Name = pdx.UniqueName(*list, layer.Info().Name)

		pdx.Insert(&flag.Layers, at.Parent().Child(at.Last()+1), duplicate)
		copies = append(copies, duplicate)
	}

	a.selectLayers(pathsOf(flag.Layers, copies))
	a.changed()
}

// removeLayers drops the selected layers. There is no confirmation: undo
// brings them back.
func (a *App) removeLayers() {
	// Placements selected on their own are what is meant, not their layers.
	if len(a.state.layers.placements) > 0 {
		a.removePlacements()

		return
	}

	roots := a.roots()
	if a.state.flag == nil || len(roots) == 0 {
		return
	}

	pdx.Remove(&a.state.flag.Layers, roots)

	a.selectLayer(nil)
	a.changed()
	a.setStatus("Deleted %s", plural(len(roots), "layer", "layers"))
}

// copyLayers puts the selected layers on the clipboard, and their script on
// the system's, from where it can be pasted into a file.
func (a *App) copyLayers(cut bool) {
	flag := a.state.flag
	roots := a.roots()

	if flag == nil || len(roots) == 0 {
		return
	}

	layers := make([]pdx.Layer, 0, len(roots))

	for _, at := range roots {
		if layer, ok := pdx.At(flag.Layers, at); ok {
			layers = append(layers, pdx.CloneLayer(layer))
		}
	}

	clipboard := &layerClipboard{
		layers: layers,
		flag:   flag.Name,
		origin: flag.Origin.Path,
		colors: slices.Clone(flag.Colors),
		label:  describeLayers(layers),
	}

	a.state.layers.clipboard = clipboard

	text := pdx.ClipboardText(pdx.Clipping{
		Layers: layers, Flag: flag.Name, File: flag.Origin.Path, Colors: clipboard.colors,
	})

	imgui.SetClipboardText(text)

	a.state.layers.wrote = text
	a.state.layers.system = text
	a.state.layers.fromSystem = nil

	if cut {
		pdx.Remove(&flag.Layers, roots)
		a.selectLayer(nil)
		a.changed()
		a.setStatus("Cut %s", clipboard.label)

		return
	}

	a.setStatus("Copied %s", clipboard.label)
}

// clipboardCheckInterval is how often, in seconds, the system clipboard is
// looked at to tell whether there is something to paste. Reading it is a
// call into the system, too slow to make every frame.
const clipboardCheckInterval = 0.5

// currentClipboard is what pasting would paste: the layers copied last,
// whether in this instance of the editor or in another one, which leaves
// them on the system clipboard. fresh looks at the system clipboard now,
// rather than at what it held a moment ago.
func (a *App) currentClipboard(fresh bool) *layerClipboard {
	layers := &a.state.layers

	if now := imgui.Time(); fresh || now-layers.checked >= clipboardCheckInterval {
		layers.checked = now

		if text := imgui.ClipboardText(); text != layers.system {
			layers.system = text
			layers.fromSystem = nil

			if text != layers.wrote {
				if clipping, ok := pdx.ReadClipboard(text); ok {
					layers.fromSystem = &layerClipboard{
						layers: clipping.Layers,
						flag:   clipping.Flag,
						origin: clipping.File,
						colors: clipping.Colors,
						label:  describeLayers(clipping.Layers),
					}
				}
			}
		}
	}

	// Copying something else since, text say, leaves the layers copied here
	// to be pasted.
	if layers.fromSystem != nil {
		return layers.fromSystem
	}

	return layers.clipboard
}

// canPaste reports whether there is something to paste, and canPasteInto
// whether it can go into the selected layer, which needs to be a group.
func (a *App) canPaste() bool {
	return a.state.flag != nil && a.currentClipboard(false) != nil
}

func (a *App) canPasteInto() bool {
	if !a.canPaste() {
		return false
	}

	layer, ok := a.state.selectedLayerValue()
	if !ok {
		return false
	}

	_, group := layer.(*pdx.Group)

	return group
}

// paste puts copies of what was copied in front of the selected layer, or at
// the top of the selected group. Layers that take colours from the flag they
// came from ask first, when they go into another flag.
func (a *App) paste(into bool) {
	// The system clipboard is looked at now: what was copied in another
	// window a moment ago may not have been seen yet.
	clipboard := a.currentClipboard(true)
	if a.state.flag == nil || clipboard == nil || into && !a.canPasteInto() {
		return
	}

	// What is pasted is what the colour question, if it comes, is about.
	a.state.layers.clipboard = clipboard

	flag := a.state.flag

	for _, layer := range clipboard.layers {
		if pdx.DrawsFlag([]pdx.Layer{layer}, flag.Name) {
			a.setStatus("Not pasted: %s would draw %s inside itself", clipboard.label, flag.Name)

			return
		}
	}

	fromElsewhere := clipboard.flag != flag.Name || clipboard.origin != flag.Origin.Path

	// Script copied out of a file does not say what its colours were, so
	// there is nothing to keep.
	if fromElsewhere && clipboard.colors != nil && pdx.UsesFlagColors(clipboard.layers) {
		switch a.state.layers.colorChoice {
		case useFlagColors:
			a.pasteLayers(into, false)
		case keepOwnColors:
			a.pasteLayers(into, true)
		default:
			a.state.layers.paste = &pendingPaste{into: into}
			a.state.popup = popupPasteColors
		}

		return
	}

	a.pasteLayers(into, false)
}

// pasteLayers pastes, once it is settled where the colours come from.
func (a *App) pasteLayers(into, keepColors bool) {
	clipboard := a.state.layers.clipboard
	flag := a.state.flag

	if clipboard == nil || flag == nil {
		return
	}

	to := a.abovePath()

	if into {
		at, _ := a.state.layers.first()

		group, ok := a.state.selectedLayerValue()
		if !ok {
			return
		}

		to = at.Child(len(group.(*pdx.Group).Layers))
		group.(*pdx.Group).Collapsed = false
	}

	list, ok := pdx.ListAt(&flag.Layers, to.Parent())
	if !ok {
		return
	}

	pasted := pdx.CloneLayers(clipboard.layers)

	if keepColors {
		pdx.KeepFlagColors(pasted, clipboard.colors)
	}

	for _, layer := range pasted {
		layer.Info().Name = pdx.UniqueName(*list, layer.Info().Name)
	}

	landed, ok := pdx.Insert(&flag.Layers, to, pasted...)
	if !ok {
		return
	}

	a.selectLayers(landed)
	a.changed()
	a.setStatus("Pasted %s", clipboard.label)
}

// moveLayers takes layers to where to addresses, as the tree stands before
// the move, and keeps them selected.
func (a *App) moveLayers(from []pdx.Path, to pdx.Path) {
	landed, ok := pdx.Move(&a.state.flag.Layers, from, to)
	if !ok {
		a.setStatus("A group cannot go inside itself")

		return
	}

	a.selectLayers(landed)
	a.changed()
}

// moveSelected moves the first selected layer one step forward, towards the
// front, or back. At the edge of a group it steps out of the group.
func (a *App) moveSelected(forward bool) {
	at, ok := a.state.layers.first()
	if a.state.flag == nil || !ok {
		return
	}

	list, ok := pdx.ListAt(&a.state.flag.Layers, at.Parent())
	if !ok {
		return
	}

	var to pdx.Path

	switch {
	case forward && at.Last() < len(*list)-1:
		to = at.Parent().Child(at.Last() + 2)
	case forward && len(at) > 1:
		to = at.Parent().Parent().Child(at.Parent().Last() + 1)
	case !forward && at.Last() > 0:
		to = at.Parent().Child(at.Last() - 1)
	case !forward && len(at) > 1:
		to = at.Parent()
	default:
		return
	}

	a.moveLayers([]pdx.Path{at}, to)
}

// canMove reports whether the first selected layer can move forward or back.
func (a *App) canMove(forward bool) bool {
	at, ok := a.state.layers.first()
	if a.state.flag == nil || !ok {
		return false
	}

	list, ok := pdx.ListAt(&a.state.flag.Layers, at.Parent())
	if !ok {
		return false
	}

	if forward {
		return at.Last() < len(*list)-1 || len(at) > 1
	}

	return at.Last() > 0 || len(at) > 1
}

// setHidden hides or shows the selected layers.
func (a *App) setHidden(hidden bool) {
	for _, at := range a.roots() {
		a.setLayerHidden(at, hidden)
	}
}

func (a *App) setLayerHidden(at pdx.Path, hidden bool) {
	layer, ok := pdx.At(a.state.flag.Layers, at)
	if !ok {
		return
	}

	// An unreadable layer has nothing to show.
	if _, unreadable := layer.(*pdx.Unreadable); unreadable {
		return
	}

	if layer.Info().Hidden != hidden {
		layer.Info().Hidden = hidden
		a.changed()
	}
}

// startRename puts a layer's name in a text field in its row.
func (a *App) startRename(at pdx.Path) {
	layer, ok := pdx.At(a.state.flag.Layers, at)
	if !ok {
		return
	}

	layers := &a.state.layers
	layers.renamingPlacement = nil
	layers.renaming = at
	layers.renameText = pdx.DisplayName(layer)
	layers.renameFocus = true
}

// finishRename keeps what was typed, or throws it away.
func (a *App) finishRename(keep bool) {
	layers := &a.state.layers
	at := layers.renaming
	layers.renaming = nil

	if !keep || at == nil || a.state.flag == nil {
		return
	}

	layer, ok := pdx.At(a.state.flag.Layers, at)
	if !ok {
		return
	}

	name := strings.TrimSpace(layers.renameText)

	// Typing nothing, or the name it already shows, leaves an unnamed layer
	// unnamed: it keeps being called after what it draws.
	if name == pdx.DisplayName(layer) && layer.Info().Name == "" {
		return
	}

	if name != layer.Info().Name {
		layer.Info().Name = name
		a.changed()
	}
}

// pathsOf finds where each of the layers is now.
func pathsOf(root []pdx.Layer, layers []pdx.Layer) []pdx.Path {
	paths := make([]pdx.Path, 0, len(layers))

	for _, layer := range layers {
		if at, ok := pdx.PathOf(root, layer); ok {
			paths = append(paths, at)
		}
	}

	slices.SortFunc(paths, pdx.ComparePaths)

	return paths
}

// describeLayers names what was copied, for the status bar.
func describeLayers(layers []pdx.Layer) string {
	if len(layers) != 1 {
		return plural(len(layers), "layer", "layers")
	}

	name := pdx.DisplayName(layers[0])

	if group, ok := layers[0].(*pdx.Group); ok {
		return name + " (" + plural(pdx.Count(group.Layers), "layer", "layers") + ")"
	}

	return name
}

// selectedPath is the first selected layer, or nil for the coat of arms.
func (a *App) selectedPath() pdx.Path {
	at, _ := a.state.layers.first()

	return at
}
