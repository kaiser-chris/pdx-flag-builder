package app

import (
	"strings"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/database"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/gui"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/render"
)

// Labels of the choices a preview of shields offers.
const (
	labelShield = "Shield"
	labelTier   = "Tier"
	labelTop    = "On Top"

	// labelTitleShield is the shield of a title, which belongs to no
	// government.
	labelTitleShield = "Title"
)

// defaultGovernment is the shield a preview starts in: that of the most
// common government, which draws the shield the game is best known for.
const defaultGovernment = "feudal_government"

// governmentSuffix is what every government's key of the game ends in, and
// what its name in a menu is better off without.
const governmentSuffix = "_government"

// governmentName is how a menu names a government: feudal_government is
// Feudal, landless_adventurer_government Landless Adventurer.
func governmentName(key string) string {
	if key == "" {
		return labelTitleShield
	}

	words := strings.Split(strings.TrimSuffix(key, governmentSuffix), "_")

	for index, word := range words {
		if word != "" {
			words[index] = strings.ToUpper(word[:1]) + word[1:]
		}
	}

	return strings.Join(words, " ")
}

// shieldChoice is what a preview's shields are drawn in. A government no
// longer among those read, as after the folders changed, draws the default
// one's shield where it sits.
func (a *App) shieldChoice(preview *preview) render.ShieldChoice {
	choice := render.ShieldChoice{Style: render.TitleStyle, Tier: preview.tier, Top: preview.top}

	if preview.government == "" {
		return choice
	}

	choice.Style = render.ShieldStyle{
		Government: preview.government,
		MaskScale:  pdx.Vec2{X: 1, Y: 1},
	}

	if government, ok := a.government(preview.government); ok {
		choice.Style.MaskOffset = pdx.Vec2{X: government.MaskOffset[0], Y: government.MaskOffset[1]}
		choice.Style.MaskScale = pdx.Vec2{X: government.MaskScale[0], Y: government.MaskScale[1]}
	}

	return choice
}

func (a *App) government(key string) (database.Government, bool) {
	for _, government := range a.state.library.governments {
		if government.Key == key {
			return government, true
		}
	}

	return database.Government{}, false
}

// shieldFields chooses what the shields are drawn in: whose shield, the tier
// of the title, and what sits on top. The game takes all of it from the
// realm; here it is the user's to try out.
func (a *App) shieldFields(preview *preview) {
	if preview.shields == nil {
		return
	}

	if gui.BeginCombo(labelShield, governmentName(preview.government)) {
		if gui.Selectable(labelTitleShield, preview.government == "", 0) {
			preview.government = ""
		}

		for _, government := range a.state.library.governments {
			if gui.Selectable(governmentName(government.Key), government.Key == preview.government, 0) {
				preview.government = government.Key
			}
		}

		imgui.EndCombo()
	}

	gui.Label(labelTier)

	for index, tier := range render.Tiers {
		if index > 0 {
			imgui.SameLine()
		}

		if gui.ToggleButton(tier.String(), tier == preview.tier) {
			preview.tier = tier
		}
	}

	if gui.BeginCombo(labelTop, preview.top.String()) {
		for _, top := range render.Tops {
			if gui.Selectable(top.String(), top == preview.top, 0) {
				preview.top = top
			}
		}

		imgui.EndCombo()
	}
}

// shieldRows shows the shields at every size the chosen style is drawn at,
// each cut from the corner of its target it was drawn in.
func (a *App) shieldRows(preview *preview, scale, column float32) {
	for index, size := range render.ShieldSizes {
		width, height := preview.shields.Used(index)
		if width == 0 || height == 0 {
			continue
		}

		drawnWidth, drawnHeight := float32(width)*scale, float32(height)*scale

		imgui.TableNextRow()

		imgui.TableNextColumn()
		imgui.SetCursorPosY(imgui.CursorPosY() + max((drawnHeight-imgui.TextLineHeight())/2, 0))
		imgui.TextUnformatted(size.Name)
		gui.Record(size.Name)

		imgui.TableNextColumn()
		imgui.SetCursorPosX(imgui.CursorPosX() + max((column-drawnWidth)/2, 0))

		target := preview.shields.Target(index)
		total := imgui.Vec2{X: float32(target.Texture.Width), Y: float32(target.Texture.Height)}

		// The target is filled from the bottom up, so the top of what was
		// drawn is at the top of the texture's far end.
		imgui.ImageV(a.window.Backend().CreateTextureFromTexture2D(target.Texture),
			imgui.Vec2{X: drawnWidth, Y: drawnHeight},
			imgui.Vec2{X: 0, Y: 1},
			imgui.Vec2{X: float32(width) / total.X, Y: 1 - float32(height)/total.Y})
		gui.Record(size.Name + " flag")

		sizeTooltip(size.Name, size.Size, size.Size)
	}
}
