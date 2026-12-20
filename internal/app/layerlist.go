package app

import (
	"fmt"
	"slices"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// The layer list works like the one of an image editor: the layer in front
// is at the top, an eye beside each layer hides it, groups fold away, and
// layers are dragged to restack them. The coat of arms itself, its pattern
// and colours, is the background row at the bottom, which never moves.

// Labels of the layer list, which the interface tests click by name.
const (
	labelCoatOfArms = "Coat of Arms"
	labelBackground = "Background"
	labelAddLayer   = "Add Layer"

	labelEye         = "##eye"
	labelFold        = "##fold"
	labelRowMenu     = "##row-menu"
	labelRenameField = "##rename"

	labelNewGroup        = "##new-group"
	labelDuplicateLayers = "##duplicate-layers"
	labelCopyLayers      = "##copy-layers"
	labelPasteLayers     = "##paste-layers"
	labelDeleteLayers    = "##delete-layers"

	labelLayerName  = "Name"
	labelLayerShown = "Shown"
)

// The commands of a layer's context menu, and of the Layer menu.
const (
	menuLayer          = "Layer"
	menuRename         = "Rename"
	menuDuplicate      = "Duplicate"
	menuCut            = "Cut"
	menuCopy           = "Copy"
	menuPasteAbove     = "Paste Above"
	menuPasteIntoGroup = "Paste Into Group"
	menuGroup          = "Group Selection"
	menuUngroup        = "Ungroup"
	menuForward        = "Bring Forward"
	menuBackward       = "Send Backward"
	menuHide           = "Hide"
	menuShow           = "Show"
	menuDelete         = "Delete"
)

// What the buttons of the list are for, which an icon on its own does not
// say. They name shortcuts, which depend on the system.
var (
	tooltipNewGroup  = "Group the selected layers (" + keys.shortcut("G") + "), or start an empty group"
	tooltipDuplicate = "Duplicate (" + keys.shortcut("J") + ")"
	tooltipCopy      = "Copy (" + keys.shortcut("C") + ")"
	tooltipPaste     = "Paste above the selection (" + keys.shortcut("V") + ")"
)

const (
	tooltipRemove = "Delete (Del)"
	tooltipHide   = "Hide"
	tooltipShow   = "Show"
)

// Labels of the buttons that act on the layer being edited.
const (
	labelDuplicateLayer = "##duplicate-layer"
	labelDeleteLayer    = "##delete-layer"
)

// layerAction is what the buttons beside a layer's name ask for. The list it
// belongs to is changed once the layer has been drawn, never while it is.
type layerAction int

const (
	noLayerAction layerAction = iota
	duplicateLayer
	deleteLayer
)

// payloadLayers is the kind of drag and drop that carries layers of the list.
const payloadLayers = "LAYERS"

// layerIndent is how far a group's layers are set in, in rows' heights.
const layerIndent = 0.75

// dimmedAlpha is how faint a layer that is not drawn is listed.
const dimmedAlpha = 0.45

// layersBody lists the coat of arms and its layers, and edits the list.
func (a *App) layersBody() {
	flag := a.state.flag

	if flag == nil {
		emptyState(
			"No flag open.",
			"Pick one in the flag database",
			"or start a new one from the File menu.",
		)

		return
	}

	title := flag.Name
	if a.state.modified {
		// The usual marker for a document with unsaved changes.
		title += " *"
	}

	gui.PushStrongFont()
	imgui.TextUnformatted(title)
	gui.PopFont()

	if flag.Origin.File != "" {
		imgui.TextDisabled(fmt.Sprintf("%s / %s", flag.Origin.Database, flag.Origin.File))
	} else {
		imgui.TextDisabled("not saved to a file yet")
	}

	imgui.Spacing()

	// The list is changed once it has been drawn, never while it is being
	// walked: whatever a row asks for waits here.
	var act func()

	a.layerToolbar(&act)

	imgui.Separator()

	// Every row is as tall as the buttons in it, the background too, with its
	// label in the middle, so that the list reads evenly.
	height := imgui.FrameHeight()

	imgui.PushStyleVarVec2(imgui.StyleVarSelectableTextAlign, imgui.Vec2{Y: 0.5})
	imgui.PushStyleVarVec2(imgui.StyleVarItemSpacing, imgui.Vec2{X: imgui.CurrentStyle().ItemSpacing().X, Y: gui.Scaled(2)})

	var rows []pdx.Path

	a.layerList(flag.Layers, nil, 0, true, height, &rows, &act)
	a.state.layers.rows = rows

	a.backgroundRow(height, &act)

	imgui.PopStyleVarV(2)

	if act != nil {
		act()
	}
}

// layerToolbar holds the commands of the list: adding layers and groups, and
// what acts on the selection.
func (a *App) layerToolbar(act *func()) {
	a.addLayerMenu()

	selected := len(a.state.layers.selection) > 0

	imgui.SameLine()

	if gui.IconButton(labelNewGroup, gui.IconNewFolder) {
		*act = a.newGroup
	}

	gui.Tooltip(tooltipNewGroup)

	imgui.BeginDisabledV(!selected)

	imgui.SameLine()

	if gui.IconButton(labelDuplicateLayers, gui.IconDuplicate) {
		*act = a.duplicateLayers
	}

	gui.Tooltip(tooltipDuplicate)

	imgui.SameLine()

	if gui.IconButton(labelCopyLayers, gui.IconCopy) {
		*act = func() { a.copyLayers(false) }
	}

	gui.Tooltip(tooltipCopy)

	imgui.EndDisabled()

	imgui.SameLine()
	imgui.BeginDisabledV(!a.canPaste())

	if gui.IconButton(labelPasteLayers, gui.IconPaste) {
		*act = func() { a.paste(false) }
	}

	gui.Tooltip(tooltipPaste)

	imgui.EndDisabled()

	imgui.SameLine()
	imgui.BeginDisabledV(!selected)

	if gui.IconButton(labelDeleteLayers, gui.IconDelete) {
		*act = a.removeLayers
	}

	gui.Tooltip(tooltipRemove)

	imgui.EndDisabled()
}

func (a *App) addLayerMenu() {
	if gui.Button(labelAddLayer) {
		imgui.OpenPopupStr("##add-layer")
	}

	if !imgui.BeginPopup("##add-layer") {
		return
	}
	defer imgui.EndPopup()

	if gui.MenuItem("Colored Emblem...", "", true) {
		a.choose(pickNewColoredEmblem, noLayer)
	}

	if gui.MenuItem("Textured Emblem...", "", true) {
		a.choose(pickNewTexturedEmblem, noLayer)
	}

	if gui.MenuItem("Sub Flag...", "", true) {
		a.choose(pickNewSubFlag, noLayer)
	}
}

// layerList draws a list of layers front first, which is the opposite of the
// order they are drawn in, and the layers of each open group under it.
func (a *App) layerList(layers []pdx.Layer, parent pdx.Path, depth int, parentShown bool, height float32,
	rows *[]pdx.Path, act *func(),
) {
	for index := len(layers) - 1; index >= 0; index-- {
		at := parent.Child(index)
		layer := layers[index]

		*rows = append(*rows, at)

		a.layerRow(at, layer, depth, parentShown, height, act)

		if len(pdx.PlacementNames(layer)) > 0 && !layer.Info().PlacementsFolded {
			a.placementList(at, layer, depth, parentShown && !layer.Info().Hidden, height, act)
		}

		if group, ok := layer.(*pdx.Group); ok && !group.Collapsed {
			a.layerList(group.Layers, at, depth+1, parentShown && !group.Hidden, height, rows, act)
		}
	}
}

// layerRow draws one layer: its eye, the arrow of a group, its name, and how
// many times it is placed.
func (a *App) layerRow(at pdx.Path, layer pdx.Layer, depth int, parentShown bool, height float32, act *func()) {
	imgui.PushIDStr(at.String())
	defer imgui.PopID()

	info := layer.Info()
	shown := parentShown && !info.Hidden

	a.eyeButton(at, layer, parentShown, act)

	imgui.SameLine()

	if depth > 0 {
		imgui.Dummy(imgui.Vec2{X: height * layerIndent * float32(depth), Y: height})
		imgui.SameLine()
	}

	a.layerSlot(at, layer, shown, height)

	imgui.SameLine()

	if a.state.layers.renaming.Equal(at) && a.state.layers.renaming != nil {
		a.renameField()

		return
	}

	badge := ""
	if count := layer.InstanceCount(); count > 1 {
		badge = fmt.Sprintf("×%d", count)
	}

	spacing := imgui.CurrentStyle().ItemSpacing().X

	width := imgui.ContentRegionAvail().X
	if badge != "" {
		width -= imgui.CalcTextSize(badge).X + spacing
	}

	// A layer with placements of its own lists them under it, and has a
	// button at the end of its row to fold them away.
	foldable := len(pdx.PlacementNames(layer)) > 0
	if foldable {
		width -= imgui.FrameHeight() + spacing
	}

	if !shown {
		imgui.PushStyleVarFloat(imgui.StyleVarAlpha, imgui.CurrentStyle().Alpha()*dimmedAlpha)
	}

	clicked := gui.SelectableRow(pdx.DisplayName(layer)+"##row", a.state.layers.selected(at),
		imgui.SelectableFlagsAllowDoubleClick, width, height)

	if !shown {
		imgui.PopStyleVar()
	}

	if clicked {
		io := imgui.CurrentIO()
		toggle, extend := io.KeyCtrl(), io.KeyShift()

		if imgui.IsMouseDoubleClicked(imgui.MouseButtonLeft) {
			*act = func() {
				a.selectLayer(at)
				a.startRename(at)
			}
		} else {
			*act = func() { a.clickRow(at, toggle, extend) }
		}
	}

	gui.Tooltip(describeLayer(layer))

	a.layerDragSource(at, layer)
	a.layerDropTarget(at, layer, act)
	a.layerContextMenu(at, act)

	if badge != "" {
		imgui.SameLine()
		imgui.AlignTextToFramePadding()
		imgui.TextDisabled(badge)
	}

	if foldable {
		imgui.SameLine()
		foldPlacementsButton(info)
	}
}

// eyeButton hides and shows a layer. Its eye is dimmed while a group around
// the layer hides it anyway, so that showing the group again brings back
// exactly what was on.
func (a *App) eyeButton(at pdx.Path, layer pdx.Layer, parentShown bool, act *func()) {
	info := layer.Info()
	colors := imgui.CurrentStyle().Colors()

	// An unreadable layer is shown by nothing, so there is nothing to show
	// or hide: the warning beside its name says why.
	if _, ok := layer.(*pdx.Unreadable); ok {
		imgui.Dummy(imgui.Vec2{X: imgui.FrameHeight(), Y: imgui.FrameHeight()})

		return
	}

	icon, tooltip := gui.IconVisible, tooltipHide
	if info.Hidden {
		icon, tooltip = gui.IconHidden, tooltipShow
	}

	color := colors[imgui.ColText]
	if info.Hidden || !parentShown {
		color = colors[imgui.ColTextDisabled]
	}

	if gui.IconButtonColored(labelEye, icon, color) {
		hidden := !info.Hidden
		*act = func() { a.setLayerHidden(at, hidden) }
	}

	gui.Tooltip(tooltip)
}

// renameField is the name of a layer being typed in its row. Enter or
// clicking elsewhere keeps it; Escape throws it away.
func (a *App) renameField() {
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
		a.finishRename(true)
	case imgui.IsItemDeactivated():
		a.finishRename(!imgui.IsKeyPressedBool(imgui.KeyEscape))
	}
}

// layerDragSource lets a row be dragged, taking the selection along when the
// row is part of it.
func (a *App) layerDragSource(at pdx.Path, layer pdx.Layer) {
	if !imgui.BeginDragDropSourceV(0) {
		return
	}
	defer imgui.EndDragDropSource()

	layers := &a.state.layers

	if !layers.selected(at) {
		a.selectLayer(at)
	}

	layers.dragging = pdx.Roots(layers.selection)

	imgui.SetDragDropPayload(payloadLayers, 0, 0)

	if len(layers.dragging) == 1 {
		imgui.TextUnformatted(pdx.DisplayName(layer))
	} else {
		imgui.TextUnformatted(plural(len(layers.dragging), "layer", "layers"))
	}
}

// layerDropTarget takes dragged layers. The upper half of a row puts them in
// front of it and the lower half behind it; the middle of a group's row puts
// them into the group, in front of what is in it.
func (a *App) layerDropTarget(at pdx.Path, layer pdx.Layer, act *func()) {
	if !imgui.BeginDragDropTarget() {
		return
	}
	defer imgui.EndDragDropTarget()

	payload := imgui.AcceptDragDropPayloadV(payloadLayers,
		imgui.DragDropFlagsAcceptBeforeDelivery|imgui.DragDropFlagsAcceptNoDrawDefaultRect)
	if payload == nil || payload.CData == nil {
		return
	}

	dragging := a.state.layers.dragging

	// Nothing can be dropped onto itself, nor a group into what it holds.
	for _, moving := range dragging {
		if moving.Contains(at) {
			return
		}
	}

	low, high := imgui.ItemRectMin(), imgui.ItemRectMax()
	where := (imgui.MousePos().Y - low.Y) / max(high.Y-low.Y, 1)

	draw := imgui.WindowDrawList()
	color := imgui.ColorU32Col(imgui.ColSeparatorActive)
	thickness := gui.Scaled(2)

	var to pdx.Path

	group, isGroup := layer.(*pdx.Group)

	switch {
	case isGroup && where > 0.25 && where < 0.75:
		to = at.Child(len(group.Layers))
		draw.AddRectV(low, high, color, gui.Scaled(3), thickness, 0)

	case where <= 0.5:
		to = at.Parent().Child(at.Last() + 1)
		draw.AddRectFilled(imgui.Vec2{X: low.X, Y: low.Y - thickness/2}, imgui.Vec2{X: high.X, Y: low.Y + thickness/2}, color)

	default:
		to = at
		draw.AddRectFilled(imgui.Vec2{X: low.X, Y: high.Y - thickness/2}, imgui.Vec2{X: high.X, Y: high.Y + thickness/2}, color)
	}

	if payload.IsDelivery() {
		*act = func() { a.moveLayers(dragging, to) }
	}
}

// layerContextMenu opens on a right click on a row, which also selects the
// row when it is not part of the selection already.
func (a *App) layerContextMenu(at pdx.Path, act *func()) {
	if !imgui.BeginPopupContextItemV(labelRowMenu, imgui.PopupFlagsMouseButtonRight) {
		return
	}
	defer imgui.EndPopup()

	if !a.state.layers.selected(at) {
		a.selectLayer(at)
	}

	a.layerMenuItems(act)
}

// layerMenuItems are the commands on the selected layers, in a row's context
// menu and in the Layer menu.
func (a *App) layerMenuItems(act *func()) {
	selection := a.state.layers.selection
	selected := len(selection) > 0
	one := len(selection) == 1

	layer, _ := a.state.selectedLayerValue()
	_, isGroup := layer.(*pdx.Group)

	if gui.MenuItem(menuRename, "F2", one) {
		at := selection[0]
		*act = func() { a.startRename(at) }
	}

	if gui.MenuItem(menuDuplicate, keys.shortcut("J"), selected) {
		*act = a.duplicateLayers
	}

	imgui.Separator()

	if gui.MenuItem(menuCut, keys.shortcut("X"), selected) {
		*act = func() { a.copyLayers(true) }
	}

	if gui.MenuItem(menuCopy, keys.shortcut("C"), selected) {
		*act = func() { a.copyLayers(false) }
	}

	if gui.MenuItem(menuPasteAbove, keys.shortcut("V"), a.canPaste()) {
		*act = func() { a.paste(false) }
	}

	if gui.MenuItem(menuPasteIntoGroup, keys.shortcut("Shift+V"), a.canPasteInto()) {
		*act = func() { a.paste(true) }
	}

	imgui.Separator()

	if gui.MenuItem(menuGroup, keys.shortcut("G"), true) {
		*act = a.newGroup
	}

	if gui.MenuItem(menuUngroup, keys.shortcut("Shift+G"), one && isGroup) {
		*act = a.ungroup
	}

	imgui.Separator()

	if gui.MenuItem(menuForward, keys.shortcut("]"), a.canMove(true)) {
		*act = func() { a.moveSelected(true) }
	}

	if gui.MenuItem(menuBackward, keys.shortcut("["), a.canMove(false)) {
		*act = func() { a.moveSelected(false) }
	}

	imgui.Separator()

	hidden := selected && layer != nil && layer.Info().Hidden

	label := menuHide
	if hidden {
		label = menuShow
	}

	if gui.MenuItem(label, "", selected) {
		*act = func() { a.setHidden(!hidden) }
	}

	if gui.MenuItem(menuDelete, "Del", selected) {
		*act = a.removeLayers
	}
}

// layerMenu is the Layer menu of the menu bar.
func (a *App) layerMenu() {
	if !gui.BeginMenu(menuLayer) {
		return
	}

	var act func()

	if a.state.flag != nil {
		a.layerMenuItems(&act)
	} else {
		imgui.TextDisabled("No flag open.")
	}

	imgui.EndMenu()

	if act != nil {
		act()
	}
}

// backgroundRow is the coat of arms itself: its pattern and its colours,
// always at the back. Dropping layers on it puts them at the very back.
func (a *App) backgroundRow(height float32, act *func()) {
	imgui.Separator()

	colors := imgui.CurrentStyle().Colors()

	gui.IconText(gui.IconLock, colors[imgui.ColTextDisabled])
	imgui.SameLine()

	// The background's picture is the pattern in the flag's colours, the
	// flag with none of its layers.
	if flag := a.state.flag; flag != nil {
		a.previewSlot(pdx.Flag{Name: flag.Name, Pattern: flag.Pattern, Colors: slices.Clone(flag.Colors)}, true, height)
	}

	imgui.SameLine()

	if gui.SelectableRow(labelBackground+"##background", len(a.state.layers.selection) == 0, 0, 0, height) {
		*act = func() { a.selectLayer(nil) }
	}

	gui.Tooltip("The coat of arms itself: its pattern and colours, always at the back")

	if !imgui.BeginDragDropTarget() {
		return
	}
	defer imgui.EndDragDropTarget()

	payload := imgui.AcceptDragDropPayloadV(payloadLayers, imgui.DragDropFlagsAcceptBeforeDelivery)
	if payload != nil && payload.CData != nil && payload.IsDelivery() {
		dragging := a.state.layers.dragging
		*act = func() { a.moveLayers(dragging, pdx.Path{0}) }
	}
}

// layerShortcuts are the keyboard shortcuts of the layer list. They work
// while the list or the preview has the keyboard, and never while a text
// field is being typed in, which has shortcuts of its own.
func (a *App) layerShortcuts() {
	io := imgui.CurrentIO()

	if a.state.flag == nil || io.WantTextInput() || a.state.popupWasOpen || !a.state.layers.focused {
		return
	}

	ctrl, shift := io.KeyCtrl(), io.KeyShift()
	pressed := imgui.IsKeyPressedBool

	switch {
	case ctrl && pressed(imgui.KeyC):
		a.copyLayers(false)
	case ctrl && pressed(imgui.KeyX):
		a.copyLayers(true)
	case ctrl && pressed(imgui.KeyV):
		a.paste(shift)
	case ctrl && pressed(imgui.KeyJ):
		a.duplicateLayers()
	case ctrl && shift && pressed(imgui.KeyG):
		a.ungroup()
	case ctrl && pressed(imgui.KeyG):
		a.newGroup()
	case ctrl && pressed(imgui.KeyRightBracket):
		a.moveSelected(true)
	case ctrl && pressed(imgui.KeyLeftBracket):
		a.moveSelected(false)
	case !ctrl && pressed(imgui.KeyF2):
		if placements := a.state.layers.placements; len(placements) == 1 {
			a.startPlacementRename(placements[0])

			break
		}

		if at, ok := a.state.layers.first(); ok {
			a.startRename(at)
		}
	case !ctrl && keys.deletePressed():
		a.removeLayers()
	}
}

// slotWidth is how wide the picture beside a layer's name is, in rows'
// heights: a group's fold arrow and folder take two, and a layer's preview,
// which has the proportions of a flag, is centred in the same width so that
// the names line up.
const slotWidth = 2

// layerSlot draws what is beside a layer's name: the fold arrow and a folder
// for a group, a warning for an unreadable layer, and a preview of the layer
// on its flag for the rest.
func (a *App) layerSlot(at pdx.Path, layer pdx.Layer, shown bool, height float32) {
	colors := imgui.CurrentStyle().Colors()

	switch typed := layer.(type) {
	case *pdx.Group:
		icon := gui.IconExpandMore
		if typed.Collapsed {
			icon = gui.IconChevronRight
		}

		// Folding is how the list is looked at, not an edit, so it changes
		// straight away and is not undone.
		if gui.IconButton(labelFold, icon) {
			typed.Collapsed = !typed.Collapsed
		}

		imgui.SameLine()

		color := colors[imgui.ColText]
		if !shown {
			color = colors[imgui.ColTextDisabled]
		}

		gui.IconText(gui.IconFolder, color)

	case *pdx.Unreadable:
		imgui.Dummy(imgui.Vec2{X: height * (slotWidth - 1) / 2, Y: height})
		imgui.SameLine()
		gui.IconText(gui.IconWarning, colors[imgui.ColText])
		gui.Tooltip("Commented out and unreadable: " + typed.Reason)
		imgui.SameLine()
		imgui.Dummy(imgui.Vec2{X: height * (slotWidth - 1) / 2, Y: height})

	default:
		a.previewSlot(a.layerAlone(a.settledLayer(at, layer)), shown, height)
	}
}

// settledLayer is a layer as its preview in the list shows it: as it was
// before the change under way, such as a placement being dragged on the flag
// or a field being dragged across, until that change is finished. The flag
// preview follows every step of it; the list's small previews would only be
// drawn again for each one.
//
// What it was is the flag undo would go back to. A layer that is not where
// it was, or not of the same kind, is shown as it is.
func (a *App) settledLayer(at pdx.Path, layer pdx.Layer) pdx.Layer {
	history := &a.state.history

	if !history.dirty || !imgui.IsAnyItemActive() {
		return layer
	}

	settled, ok := pdx.At(history.stable.Layers, at)
	if !ok || layerKind(settled) != layerKind(layer) || pdx.DisplayName(settled) != pdx.DisplayName(layer) {
		return layer
	}

	return settled
}

// layerAlone is the open flag with nothing but one layer on it, shown and
// unnamed, which is what its preview is drawn from.
func (a *App) layerAlone(layer pdx.Layer) pdx.Flag {
	flag := a.state.flag

	alone := pdx.CloneLayer(layer)
	alone.Info().Hidden = false
	alone.Info().Name = ""

	return pdx.Flag{
		Name:    flag.Name,
		Pattern: flag.Pattern,
		Colors:  slices.Clone(flag.Colors),
		Layers:  []pdx.Layer{alone},
	}
}

// maxPreviews bounds how many previews of layers are kept, which grows by one
// for every change made to a layer while it is being edited.
const maxPreviews = 256

// layerPreview returns the flag a preview is drawn from, and the key it is
// drawn under. The key is the flag's script, so that a layer that is changed
// gets a new preview, and one that is not keeps the one it has.
func (a *App) layerPreview(flag pdx.Flag) (string, *pdx.Flag) {
	key := "layer|" + pdx.Script(flag, "\n")

	previews := &a.state.layers.previews
	if kept, ok := (*previews)[key]; ok {
		return key, kept
	}

	if *previews == nil || len(*previews) >= maxPreviews {
		*previews = map[string]*pdx.Flag{}
	}

	(*previews)[key] = &flag

	return key, &flag
}

// previewSlot draws a preview of a flag in the middle of the slot beside a
// name, framed, and faint when what it shows is hidden. It stays empty until
// the preview has been drawn.
func (a *App) previewSlot(flag pdx.Flag, shown bool, height float32) {
	imgui.Dummy(imgui.Vec2{X: height * slotWidth, Y: height})

	low, high := imgui.ItemRectMin(), imgui.ItemRectMax()
	// The preview has the proportions of the game's coats of arms.
	width := height * a.painter.Shape().Aspect()
	low.X += (high.X - low.X - width) / 2
	high.X = low.X + width

	thumbnail, ready := a.thumbnails.Flag(a.layerPreview(flag))
	if !ready {
		return
	}

	tint := imgui.Vec4{X: 1, Y: 1, Z: 1, W: 1}
	if !shown {
		tint.W = dimmedAlpha
	}

	draw := imgui.WindowDrawList()
	draw.AddImageV(a.atlasRef(thumbnail), low, high,
		imgui.Vec2{X: thumbnail.U0, Y: thumbnail.V0},
		imgui.Vec2{X: thumbnail.U1, Y: thumbnail.V1},
		imgui.ColorConvertFloat4ToU32(tint))
	draw.AddRect(low, high, imgui.ColorU32Col(imgui.ColBorder))
}
