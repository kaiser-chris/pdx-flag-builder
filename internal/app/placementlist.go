package app

import (
	"slices"
	"strconv"
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// The placements of a layer are listed under it in the layer list, one row
// each, the way an image editor lists what belongs to a layer. A row selects
// the placement on its own, for the flag preview to move, scale and turn, and
// is where the placement is named.

// Labels of the placement rows, which the interface tests click by name.
const (
	labelPlacementRow    = "##placement"
	labelFoldPlacements  = "##fold-placements"
	labelPlacementMenu   = "##placement-menu"
	menuRemovePlacement  = "Remove Placement"
	tooltipShowPlaced    = "Show the placements"
	tooltipHidePlaced    = "Fold the placements away"
	tooltipPlacementsRow = "A placement of the layer: drag it on the flag to move it"
)

// placementRef is one placement of one layer.
type placementRef struct {
	layer pdx.Path
	index int
}

func (p placementRef) equal(other placementRef) bool {
	return p.index == other.index && p.layer.Equal(other.layer)
}

// selectedPlacement reports whether a placement is selected on its own.
func (l *layerState) placementSelected(ref placementRef) bool {
	return slices.ContainsFunc(l.placements, ref.equal)
}

// renamingPlacementRef reports whether a placement's name is being typed.
func (l *layerState) renamingPlacementRef(ref placementRef) bool {
	return l.renamingPlacement != nil && l.renamingPlacement.equal(ref)
}

// selectPlacement makes one placement the selection, and the one the
// Selected Layer panel and the arrow keys work on.
func (a *App) selectPlacement(ref placementRef) {
	a.selectLayer(ref.layer)
	a.state.layers.placements = []placementRef{ref}
	a.state.selectedPlacement = ref.index
}

// clickPlacement selects as a click on a placement's row does: Ctrl adds or
// takes away the placement, Shift selects every placement of the same layer
// between the last one clicked and this one.
func (a *App) clickPlacement(ref placementRef, toggle, extend bool) {
	layers := &a.state.layers

	switch {
	case extend && len(layers.placements) > 0 && layers.placements[len(layers.placements)-1].layer.Equal(ref.layer):
		from := layers.placements[len(layers.placements)-1].index
		low, high := min(from, ref.index), max(from, ref.index)

		var chosen []placementRef
		for index := low; index <= high; index++ {
			chosen = append(chosen, placementRef{layer: ref.layer, index: index})
		}

		// The placement clicked from stays the last one, which is where
		// the next Shift+click selects from.
		if from == high {
			slices.Reverse(chosen)
		}

		a.selectLayer(ref.layer)
		layers.placements = chosen
		a.state.selectedPlacement = ref.index

	case toggle:
		if index := slices.IndexFunc(layers.placements, ref.equal); index >= 0 {
			layers.placements = slices.Delete(layers.placements, index, index+1)
		} else {
			layers.placements = append(layers.placements, ref)
		}

		// The layers selected are those the placements belong to, so that
		// the Selected Layer panel shows one of them.
		var paths []pdx.Path

		for _, chosen := range layers.placements {
			if !slices.ContainsFunc(paths, chosen.layer.Equal) {
				paths = append(paths, chosen.layer)
			}
		}

		chosen := layers.placements
		a.selectLayers(paths)
		layers.placements = chosen

		if len(chosen) > 0 {
			a.state.selectedPlacement = chosen[0].index
		}

	default:
		a.selectPlacement(ref)
	}
}

// prunePlacements drops selected placements that are no longer there, as
// after an undo, or a removal in the Selected Layer panel.
func (a *App) prunePlacements() {
	layers := &a.state.layers

	exists := func(ref placementRef) bool {
		layer, ok := pdx.At(a.state.flag.Layers, ref.layer)

		return ok && ref.index < len(pdx.PlacementNames(layer)) && layers.selected(ref.layer)
	}

	layers.placements = slices.DeleteFunc(layers.placements, func(ref placementRef) bool { return !exists(ref) })

	if layers.renamingPlacement != nil && !exists(*layers.renamingPlacement) {
		layers.renamingPlacement = nil
	}
}

// forgetPlacements drops the placements of a layer from the selection, since
// their numbers changed, as when one was moved up the list.
func (a *App) forgetPlacements(layer pdx.Path) {
	layers := &a.state.layers

	layers.placements = slices.DeleteFunc(layers.placements, func(ref placementRef) bool {
		return ref.layer.Equal(layer)
	})

	if layers.renamingPlacement != nil && layers.renamingPlacement.layer.Equal(layer) {
		layers.renamingPlacement = nil
	}
}

// placementList lists the placements of a layer under its row.
func (a *App) placementList(at pdx.Path, layer pdx.Layer, depth int, shown bool, height float32, act *func()) {
	for index, name := range pdx.PlacementNames(layer) {
		a.placementRow(placementRef{layer: at, index: index}, name, depth, shown, height, act)
	}
}

// placementRow draws one placement: set in under its layer, with its name.
func (a *App) placementRow(ref placementRef, name string, depth int, shown bool, height float32, act *func()) {
	imgui.PushIDStr(ref.layer.String() + "/" + strconv.Itoa(ref.index))
	defer imgui.PopID()

	// Where the eye of a layer is, and as far in again as a layer of a group
	// is set in, so that the placement reads as part of the layer above it.
	imgui.Dummy(imgui.Vec2{X: imgui.FrameHeight(), Y: height})
	imgui.SameLine()
	imgui.Dummy(imgui.Vec2{X: height * (layerIndent*float32(depth+1) + slotWidth/2), Y: height})
	imgui.SameLine()

	if a.state.layers.renamingPlacementRef(ref) {
		a.placementRenameField()

		return
	}

	if !shown {
		imgui.PushStyleVarFloat(imgui.StyleVarAlpha, imgui.CurrentStyle().Alpha()*dimmedAlpha)
	}

	clicked := gui.SelectableRow(pdx.PlacementName(name, ref.index)+labelPlacementRow,
		a.state.layers.placementSelected(ref), imgui.SelectableFlagsAllowDoubleClick, 0, height)

	if !shown {
		imgui.PopStyleVar()
	}

	if clicked {
		io := imgui.CurrentIO()
		toggle, extend := io.KeyCtrl(), io.KeyShift()

		if imgui.IsMouseDoubleClicked(imgui.MouseButtonLeft) {
			*act = func() {
				a.selectPlacement(ref)
				a.startPlacementRename(ref)
			}
		} else {
			*act = func() { a.clickPlacement(ref, toggle, extend) }
		}
	}

	gui.Tooltip(tooltipPlacementsRow)

	if imgui.BeginPopupContextItemV(labelPlacementMenu, imgui.PopupFlagsMouseButtonRight) {
		if !a.state.layers.placementSelected(ref) {
			a.selectPlacement(ref)
		}

		if gui.MenuItem(menuRename, "F2", len(a.state.layers.placements) == 1) {
			*act = func() { a.startPlacementRename(ref) }
		}

		if gui.MenuItem(menuRemovePlacement, "Del", true) {
			*act = a.removePlacements
		}

		imgui.EndPopup()
	}
}

// foldPlacementsButton folds the placements listed under a layer away, or
// shows them again. Like folding a group it is how the list is looked at, so
// it changes straight away and is not undone.
func foldPlacementsButton(info *pdx.LayerInfo) {
	icon, tooltip := gui.IconExpandMore, tooltipHidePlaced
	if info.PlacementsFolded {
		icon, tooltip = gui.IconChevronRight, tooltipShowPlaced
	}

	if gui.IconButton(labelFoldPlacements, icon) {
		info.PlacementsFolded = !info.PlacementsFolded
	}

	gui.Tooltip(tooltip)
}

// startPlacementRename puts a placement's name in a text field in its row.
func (a *App) startPlacementRename(ref placementRef) {
	layer, ok := pdx.At(a.state.flag.Layers, ref.layer)
	if !ok {
		return
	}

	names := pdx.PlacementNames(layer)
	if ref.index >= len(names) {
		return
	}

	layers := &a.state.layers
	layers.renaming = nil
	layers.renamingPlacement = &ref
	layers.renameText = pdx.PlacementName(names[ref.index], ref.index)
	layers.renameFocus = true

	// The row may be folded away; the name is typed where it can be seen.
	layer.Info().PlacementsFolded = false
}

// placementRenameField is the name of a placement being typed in its row.
// Enter or clicking elsewhere keeps it; Escape throws it away.
func (a *App) placementRenameField() {
	layers := &a.state.layers

	if layers.renameFocus {
		imgui.SetKeyboardFocusHere()

		layers.renameFocus = false
	}

	imgui.SetNextItemWidth(-1)

	entered := imgui.InputTextWithHint(labelRenameField, "", &layers.renameText,
		imgui.InputTextFlagsEnterReturnsTrue|imgui.InputTextFlagsAutoSelectAll, nil)
	gui.Record(labelRenameField)

	switch {
	case entered:
		a.finishPlacementRename(true)
	case imgui.IsItemDeactivated():
		a.finishPlacementRename(!imgui.IsKeyPressedBool(imgui.KeyEscape))
	}
}

// finishPlacementRename keeps what was typed, or throws it away. Typing the
// number it is called by anyway, or nothing, leaves it unnamed.
func (a *App) finishPlacementRename(keep bool) {
	layers := &a.state.layers
	ref := layers.renamingPlacement
	layers.renamingPlacement = nil

	if !keep || ref == nil || a.state.flag == nil {
		return
	}

	layer, ok := pdx.At(a.state.flag.Layers, ref.layer)
	if !ok {
		return
	}

	names := pdx.PlacementNames(layer)
	if ref.index >= len(names) {
		return
	}

	name := strings.TrimSpace(layers.renameText)
	if name == pdx.PlacementName("", ref.index) {
		name = ""
	}

	if name != names[ref.index] {
		pdx.SetPlacementName(layer, ref.index, name)
		a.changed()
	}
}

// removePlacements takes the selected placements off their layers. A layer
// left with none is drawn at the default placement, as one the file gives
// none is.
func (a *App) removePlacements() {
	flag := a.state.flag
	chosen := slices.Clone(a.state.layers.placements)

	if flag == nil || len(chosen) == 0 {
		return
	}

	// From the last back, so that removing one does not renumber the others.
	slices.SortFunc(chosen, func(first, second placementRef) int { return second.index - first.index })

	for _, ref := range chosen {
		layer, ok := pdx.At(flag.Layers, ref.layer)
		if !ok {
			continue
		}

		switch typed := layer.(type) {
		case *pdx.ColoredEmblem:
			typed.Instances = pdx.RemoveItem(typed.Instances, ref.index)
		case *pdx.TexturedEmblem:
			typed.Instances = pdx.RemoveItem(typed.Instances, ref.index)
		case *pdx.SubFlag:
			typed.Instances = pdx.RemoveItem(typed.Instances, ref.index)
		}
	}

	a.state.layers.placements = nil
	a.state.selectedPlacement = 0
	a.changed()
	a.setStatus("Removed %s", plural(len(chosen), "placement", "placements"))
}
