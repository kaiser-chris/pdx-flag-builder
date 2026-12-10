package app

import (
	"fmt"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// How finely a drag changes a value, per pixel the pointer moves.
const (
	dragFraction = 0.002
	dragDegrees  = 0.5
	dragDepth    = 0.05

	labelDepth = "Depth"
)

// selectedLayerBody edits whatever is selected in the layer list.
func (a *App) selectedLayerBody() {
	flag := a.state.flag
	if flag == nil {
		emptyState("No flag open.")

		return
	}

	layer, ok := a.state.selectedLayerValue()
	if !ok {
		a.coatOfArmsEditor(flag)

		return
	}

	gui.PushStrongFont()
	imgui.TextUnformatted(layerKind(layer))
	gui.PopFont()

	action := layerActions()

	// Several selected layers are edited one at a time; the list's own
	// commands act on them all.
	if more := len(a.state.layers.selection) - 1; more > 0 {
		imgui.TextDisabled(fmt.Sprintf("and %d more selected", more))
	}

	imgui.Spacing()

	a.layerInfoFields(layer)

	switch typed := layer.(type) {
	case *pdx.ColoredEmblem:
		a.textureField("Texture", typed.Texture, pickLayerTexture)
		a.maskField(&typed.Mask)

		sectionHeader("Colours")
		a.colorEditor("emblem", &typed.Colors, flag.Colors, layerColors)

		a.placementEditor(&typed.Instances)

	case *pdx.TexturedEmblem:
		a.textureField("Texture", typed.Texture, pickLayerTexture)
		a.maskField(&typed.Mask)
		a.placementEditor(&typed.Instances)

	case *pdx.SubFlag:
		a.parentField(typed)

		// The colours a sub flag fills in are handed to the coat of arms it
		// draws, in place of that one's own.
		sectionHeader("Colours")
		a.colorEditor("sub", &typed.Colors, flag.Colors, layerColors)

		a.subPlacementEditor(&typed.Instances)

	case *pdx.Group:
		imgui.TextDisabled(plural(pdx.Count(typed.Layers), "layer", "layers") + " in this group")

	case *pdx.Unreadable:
		dimmedWrapped("This hidden layer is commented out in its file, and could not be read back: " +
			typed.Reason + ". It is saved exactly as it is written, so fix it in the file.")
	}

	switch action {
	case duplicateLayer:
		a.duplicateLayers()
	case deleteLayer:
		a.removeLayers()
	}
}

// layerInfoFields edits what only the editor knows about a layer: its name,
// and whether it is shown.
func (a *App) layerInfoFields(layer pdx.Layer) {
	info := layer.Info()

	name := info.Name
	if gui.InputText(labelLayerName, pdx.DisplayName(layer), &name) {
		info.Name = name
		a.changed()
	}

	if _, unreadable := layer.(*pdx.Unreadable); unreadable {
		return
	}

	shown := !info.Hidden
	if gui.Checkbox(labelLayerShown, &shown) {
		info.Hidden = !shown
		a.changed()
	}
}

// layerActions draws the buttons that act on the layer as a whole, level with
// its name and over at the right, clear of the fields below them. A panel too
// narrow to hold them beside the name keeps them next to it rather than
// letting them fall off the edge.
func layerActions() layerAction {
	width := imgui.FrameHeight()*2 + imgui.CurrentStyle().ItemSpacing().X

	imgui.SameLine()
	imgui.SetCursorPosX(max(imgui.CursorPosX(), imgui.CursorPosX()+imgui.ContentRegionAvail().X-width))

	action := noLayerAction

	if gui.IconButton(labelDuplicateLayer, gui.IconCopy) {
		action = duplicateLayer
	}

	gui.Tooltip(tooltipDuplicate)

	imgui.SameLine()

	if gui.IconButton(labelDeleteLayer, gui.IconDelete) {
		action = deleteLayer
	}

	gui.Tooltip(tooltipRemove)

	return action
}

// coatOfArmsEditor edits what belongs to the coat of arms rather than a layer.
func (a *App) coatOfArmsEditor(flag *pdx.Flag) {
	gui.PushStrongFont()
	imgui.TextUnformatted(labelCoatOfArms)
	gui.PopFont()

	imgui.Spacing()

	// The name is the key the coat of arms is written under, which is also how
	// sub flags and the game refer to it.
	if gui.InputText("Name", "key the coat of arms is written under", &flag.Name) {
		a.changed()
	}

	a.textureField("Pattern", flag.Pattern, pickPattern)

	sectionHeader("Colours")
	a.colorEditor("flag", &flag.Colors, flag.Colors, flagColors)
}

// textureField shows a texture and offers to change it. It also says when the
// texture is not in any configured folder, since that is why a layer would
// not show up.
func (a *App) textureField(label, texture string, target pickerTarget) {
	gui.Label(label)

	if texture == "" {
		imgui.TextDisabled("none")
	} else {
		imgui.TextDisabled(texture)
	}

	imgui.SameLine()

	if gui.SmallButton("Change...##" + label) {
		a.choose(target, a.selectedPath())
	}

	if texture != "" {
		if _, found := a.state.library.set.Texture(texture); !found {
			imgui.TextDisabled("This texture was not found in the configured folders.")
		}
	}
}

func (a *App) parentField(sub *pdx.SubFlag) {
	gui.Label("Parent")
	imgui.TextDisabled(or(sub.Parent, "none"))
	imgui.SameLine()

	if gui.SmallButton("Change...##parent") {
		a.choose(pickLayerParent, a.selectedPath())
	}

	if sub.Parent != "" {
		if _, found := a.state.library.set.Flag(sub.Parent); !found {
			imgui.TextDisabled("This coat of arms was not found in the configured folders.")
		}
	}
}

// maskField restricts a coloured emblem to one colour of the pattern.
func (a *App) maskField(mask *int) {
	if !gui.BeginCombo("Mask", maskLabel(*mask)) {
		return
	}
	defer imgui.EndCombo()

	for value := range pdx.MaxMask + 1 {
		if gui.Selectable(maskLabel(value), value == *mask, 0) && value != *mask {
			*mask = value
			a.changed()
		}
	}
}

func maskLabel(mask int) string {
	if mask <= 0 {
		return "None"
	}

	return fmt.Sprintf("Pattern colour %d", mask)
}
