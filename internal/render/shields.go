package render

import (
	"fmt"
	"image"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-flag-builder-go/assets"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// ShieldSize is one of the sizes Crusader Kings 3 draws a coat of arms at, as
// its interface lays one out in gui/shared/coat_of_arms.gui: a shield, and
// above it whatever the realm wears on top, a crown or the badge of a kind of
// realm that has none.
//
// A realm's shield fills its box and is cut to the shape of the government's
// mask; its frame is drawn over it, at the same size, and the bar of the
// title's tier over its top edge. A title's shield is smaller than its box,
// and its frame goes round it.
type ShieldSize struct {
	// Name is what the size is called here.
	Name string

	// Size is what the game's files call the size: the size of the realm
	// frames, which are named after it, and of a title's coat of arms.
	Size int32

	// Box is the size of a realm's shield, coat of arms and frame alike.
	Box int32

	// TopWidth and TopHeight are the crown, and the badges drawn in its place.
	TopWidth, TopHeight int32

	// Spacing is the room between what is on top and the shield.
	Spacing int32

	// TierRaise is how far above the shield's top the bar of the tier is
	// drawn, which is what makes it sit on the shield's upper edge.
	TierRaise int32

	// Shading is how strongly the grey of the mask shades the coat of arms.
	Shading float32

	// TitleBox is the box of a title's frame, around a coat of arms of Size.
	// Zero for a size the game draws no title's coat of arms at.
	TitleBox int32

	// TitleSpacing is the room between a title's crown and its frame, which
	// is less than none: the crown sits on the frame.
	TitleSpacing int32
}

// realmShading is how strongly the game shades every realm's coat of arms
// but the smallest with its mask: @overlay_alpha.
const realmShading = 0.4

// ShieldSizes are the sizes of Crusader Kings 3, largest first.
var ShieldSizes = []ShieldSize{
	{Name: "Huge", Size: 115, Box: 128, TopWidth: 128, TopHeight: 80, Spacing: 2, TierRaise: 14, Shading: realmShading},
	{
		Name: "Big", Size: 86, Box: 96, TopWidth: 96, TopHeight: 60, Spacing: 4, TierRaise: 14, Shading: realmShading,
		TitleBox: 96, TitleSpacing: -3,
	},
	{
		Name: "Medium", Size: 62, Box: 64, TopWidth: 64, TopHeight: 40, Spacing: 3, TierRaise: 9, Shading: realmShading,
		TitleBox: 72, TitleSpacing: -3,
	},
	{
		Name: "Small", Size: 44, Box: 52, TopWidth: 52, TopHeight: 32, Spacing: 3, TierRaise: 7, Shading: realmShading,
		TitleBox: 52, TitleSpacing: -3,
	},
	{
		Name: "Tiny", Size: 28, Box: 32, TopWidth: 32, TopHeight: 22, Spacing: 2, TierRaise: 6, Shading: 1,
		TitleBox: 36, TitleSpacing: -4,
	},
}

// Tier is the rank of a title, which picks the crown and the bar on top of a
// shield. The strips hold one picture per tier side by side, the first empty.
type Tier int

const (
	TierBarony Tier = iota + 1
	TierCounty
	TierDuchy
	TierKingdom
	TierEmpire
	TierHegemony
)

// Tiers are the tiers, lowest first.
var Tiers = []Tier{TierBarony, TierCounty, TierDuchy, TierKingdom, TierEmpire, TierHegemony}

func (t Tier) String() string {
	switch t {
	case TierBarony:
		return "Barony"
	case TierCounty:
		return "County"
	case TierDuchy:
		return "Duchy"
	case TierKingdom:
		return "Kingdom"
	case TierEmpire:
		return "Empire"
	case TierHegemony:
		return "Hegemony"
	}

	return "None"
}

// Top is what a shield wears above it: the crown of its tier, or the badge
// the game draws instead for a realm that is not ruled from a throne.
type Top int

const (
	TopNone Top = iota
	TopCrown
	TopMerchant
	TopAdventurer
	TopMercenary
	TopHolyOrder
	TopEcclesiastic
	TopCardinal
)

// Tops are the choices, in the order a menu lists them.
var Tops = []Top{TopNone, TopCrown, TopMerchant, TopAdventurer, TopMercenary, TopHolyOrder, TopEcclesiastic, TopCardinal}

func (t Top) String() string {
	switch t {
	case TopCrown:
		return "Crown"
	case TopMerchant:
		return "Merchant"
	case TopAdventurer:
		return "Landless Adventurer"
	case TopMercenary:
		return "Mercenary"
	case TopHolyOrder:
		return "Holy Order"
	case TopEcclesiastic:
		return "Ecclesiastic"
	case TopCardinal:
		return "Cardinal"
	}

	return "None"
}

// file is the picture of a top at a size, which for the crown holds one per
// tier.
func (t Top) file(size int32) string {
	prefix := map[Top]string{
		TopCrown:        "crown_strip",
		TopMerchant:     "merchant_topframe",
		TopAdventurer:   "landless_adventurer_topframe",
		TopMercenary:    "mercenary_topframe",
		TopHolyOrder:    "holyorder_topframe",
		TopEcclesiastic: "ecclesiastic_topframe",
		TopCardinal:     "cardinal_topframe",
	}[t]

	if prefix == "" {
		return ""
	}

	return fmt.Sprintf("%s_%d.dds", prefix, size)
}

// ShieldStyle is how a coat of arms is framed: as the realm of a government,
// or as a title.
type ShieldStyle struct {
	// Government is the key of the government whose shield a realm is drawn
	// in, or empty for a title.
	Government string

	// MaskOffset and MaskScale are where the coat of arms sits in the
	// shield, as the government gives them.
	MaskOffset, MaskScale pdx.Vec2
}

// TitleStyle is the shield of a title, which the game draws in the lists of
// titles. Its offset and scale are the macros DefaultCoATitleMaskOffset and
// DefaultCoATitleMaskScale of data_binding/tgp_data_bindings.txt.
var TitleStyle = ShieldStyle{MaskOffset: pdx.Vec2{Y: 0.04}, MaskScale: pdx.Vec2{X: 0.9, Y: 0.9}}

// Title reports whether the style is a title's rather than a realm's.
func (s ShieldStyle) Title() bool {
	return s.Government == ""
}

// The pictures of the shields, below gfx/interface: the realm frames are
// named after the government, and _default stands in for a government that
// has none of its own, as feudal_government does.
const (
	realmFrameFolder  = "gfx/interface/icons/realm_frames"
	realmDefault      = "_default"
	titleMask         = "title_mask.dds"
	tierBarFilePrefix = "topframe"
)

func realmMask(government string) string { return government + "_mask.dds" }

func realmFrame(government string, size int32) string {
	return fmt.Sprintf("%s_%d_frame.dds", government, size)
}

func realmShadow(government string, size int32) string {
	return fmt.Sprintf("%s_%d_shadow.dds", government, size)
}

func titleFrame(size int32) string { return fmt.Sprintf("title_%d.dds", size) }

func tierBar(size int32) string { return fmt.Sprintf("%s_%d.dds", tierBarFilePrefix, size) }

// ShieldChoice is what the user picked to see a coat of arms in.
type ShieldChoice struct {
	Style ShieldStyle
	Tier  Tier
	Top   Top
}

// Shields draws a coat of arms the way Crusader Kings 3 draws a realm's or a
// title's: at each of its sizes, cut to a shield and framed, with a crown or
// a badge on top.
type Shields struct {
	painter  *Painter
	textures *Textures
	resolve  func(name string) (string, bool)

	canvas  *Canvas
	targets []rl.RenderTexture2D

	// used is how much of each target the last drawing took, from its top
	// left corner.
	used [][2]int32

	shader     rl.Shader
	coatOfArms int32
	offset     int32
	scale      int32
	shading    int32
}

// NewShields allocates one target per size, large enough for any style. It
// requires an active OpenGL context.
func NewShields(painter *Painter, textures *Textures, resolve func(name string) (string, bool)) (*Shields, error) {
	source, err := assets.Read(assets.ShaderShield)
	if err != nil {
		return nil, err
	}

	shader := rl.LoadShaderFromMemory("", string(source))
	if shader.ID == 0 {
		return nil, fmt.Errorf("the shield shader did not compile")
	}

	shields := &Shields{
		painter:    painter,
		textures:   textures,
		resolve:    resolve,
		canvas:     NewCanvas(painter),
		shader:     shader,
		coatOfArms: rl.GetShaderLocation(shader, "coatOfArms"),
		offset:     rl.GetShaderLocation(shader, "coatOffset"),
		scale:      rl.GetShaderLocation(shader, "coatScale"),
		shading:    rl.GetShaderLocation(shader, "shading"),
	}

	for _, size := range ShieldSizes {
		box := max(size.Box, size.TitleBox, size.TopWidth)
		target := rl.LoadRenderTexture(box, size.TopHeight+max(size.Spacing, size.TierRaise)+box)
		rl.SetTextureFilter(target.Texture, rl.FilterBilinear)

		shields.targets = append(shields.targets, target)
		shields.used = append(shields.used, [2]int32{})
	}

	return shields, nil
}

// Draw composes a coat of arms at every size, in a choice of shield. Passing
// nil leaves them empty. It has to run while raylib drawing is active.
func (s *Shields) Draw(flag *pdx.Flag, choice ShieldChoice) {
	if flag != nil {
		s.canvas.Draw(*flag)
	}

	for index, size := range ShieldSizes {
		rl.BeginTextureMode(s.targets[index])
		rl.ClearBackground(rl.Blank)

		s.used[index] = [2]int32{}

		if flag != nil {
			s.used[index] = s.drawShield(size, choice)
		}

		rl.EndTextureMode()
	}
}

// layout is where the parts of a shield go in its target.
type layout struct {
	width, height int32

	// top is the crown or badge, box the frame, coat the coat of arms.
	top, box, coat rl.Rectangle
}

// shieldLayout lays a shield out the way the game's widgets stack it: what is
// on top, the spacing, then the box, all centred on one another.
func shieldLayout(size ShieldSize, choice ShieldChoice, topWidth, topHeight float32) (layout, bool) {
	box, coat, spacing := float32(size.Box), float32(size.Box), float32(size.Spacing)

	if choice.Style.Title() {
		if size.TitleBox == 0 {
			return layout{}, false
		}

		box, coat, spacing = float32(size.TitleBox), float32(size.Size), float32(size.TitleSpacing)
	}

	width := max(box, topWidth)

	// The box starts below what is on top, and low enough that the bar of a
	// realm's tier, which rises above it, stays in the picture.
	boxTop := float32(0)
	if topHeight > 0 {
		boxTop = topHeight + spacing
	}

	if !choice.Style.Title() {
		boxTop = max(boxTop, float32(size.TierRaise))
	}

	placed := layout{
		width:  int32(width),
		height: int32(boxTop + box),
		top:    rl.Rectangle{X: (width - topWidth) / 2, Width: topWidth, Height: topHeight},
		box:    rl.Rectangle{X: (width - box) / 2, Y: boxTop, Width: box, Height: box},
	}

	placed.coat = rl.Rectangle{
		X: placed.box.X + (box-coat)/2, Y: placed.box.Y + (box-coat)/2,
		Width: coat, Height: coat,
	}

	return placed, true
}

// drawShield draws one size into the target that is bound, and returns how
// much of it it took.
func (s *Shields) drawShield(size ShieldSize, choice ShieldChoice) [2]int32 {
	top, topSource, hasTop := s.top(size, choice)

	var topWidth, topHeight float32
	if hasTop {
		topWidth, topHeight = float32(size.TopWidth), float32(size.TopHeight)

		// The badges of a merchant is drawn at the size it was painted at.
		if choice.Top == TopMerchant {
			topWidth, topHeight = topSource.Width, topSource.Height
		}
	}

	placed, ok := shieldLayout(size, choice, topWidth, topHeight)
	if !ok {
		return [2]int32{}
	}

	style := choice.Style

	if !style.Title() {
		if shadow, ok := s.realmPart(style.Government, realmShadow, size.Size); ok {
			drawTexture(shadow, tierFrame(shadow, size.Box, size.Box, choice.Tier), placed.box, rl.Vector2{}, 0, rl.White)
		}
	}

	s.drawCoat(placed.coat, style, size)

	var frame rl.Texture2D

	if style.Title() {
		frame, ok = s.textures.Get(titleFrame(size.Size))
	} else {
		frame, ok = s.realmPart(style.Government, realmFrame, size.Size)
	}

	// A frame may hold one picture per tier, as the bars do; the game's own
	// hold one for every tier.
	if ok {
		drawTexture(frame, tierFrame(frame, size.Box, size.Box, choice.Tier), placed.box, rl.Vector2{}, 0, rl.White)
	}

	// The bar of the tier sits over the shield's top edge.
	if !style.Title() {
		if bar, ok := s.textures.Get(tierBar(size.Size)); ok {
			destination := placed.box
			destination.Y -= float32(size.TierRaise)

			drawTexture(bar, tierFrame(bar, size.Box, size.Box, choice.Tier), destination, rl.Vector2{}, 0, rl.White)
		}
	}

	if hasTop {
		drawTexture(top, topSource, placed.top, rl.Vector2{}, 0, rl.White)
	}

	return [2]int32{placed.width, placed.height}
}

// top is the picture worn above the shield, and the part of it to draw.
func (s *Shields) top(size ShieldSize, choice ShieldChoice) (rl.Texture2D, rl.Rectangle, bool) {
	texture, ok := s.textures.Get(choice.Top.file(size.Size))
	if !ok {
		return rl.Texture2D{}, rl.Rectangle{}, false
	}

	if choice.Top == TopCrown {
		return texture, tierFrame(texture, size.TopWidth, size.TopHeight, choice.Tier), true
	}

	return texture, wholeTexture(texture), true
}

// tierFrame is the picture of a tier in a strip that holds one per tier side
// by side. A strip of fewer takes the last it has.
func tierFrame(strip rl.Texture2D, width, height int32, tier Tier) rl.Rectangle {
	count := max(strip.Width/max(width, 1), 1)
	index := min(int32(tier), count-1)

	// The strips are painted at the size of the largest screens and drawn
	// smaller; the frame is found by its share of the strip.
	frameWidth := float32(strip.Width) / float32(count)

	return rl.Rectangle{X: float32(index) * frameWidth, Width: frameWidth, Height: float32(strip.Height)}
}

// realmPart finds a picture of a government's shield, or the default one's
// for a government that has none of its own.
func (s *Shields) realmPart(government string, name func(string, int32) string, size int32) (rl.Texture2D, bool) {
	file := name(government, size)
	if _, ok := s.resolve(file); !ok {
		file = name(realmDefault, size)
	}

	return s.textures.Get(file)
}

// drawCoat draws the coat of arms through the shield's mask.
func (s *Shields) drawCoat(area rl.Rectangle, style ShieldStyle, size ShieldSize) {
	maskName, shading := titleMask, float32(0)

	if !style.Title() {
		maskName, shading = realmMask(style.Government), size.Shading
		if _, ok := s.resolve(maskName); !ok {
			maskName = realmMask(realmDefault)
		}
	}

	mask, ok := s.textures.Get(maskName)
	if !ok {
		// Without its mask the shield has no shape, so the coat of arms is
		// drawn square, as it was composed.
		drawTexture(s.canvas.Texture(), s.canvas.Source(), area, rl.Vector2{}, 0, rl.White)

		return
	}

	rl.BeginShaderMode(s.shader)
	rl.SetShaderValueTexture(s.shader, s.coatOfArms, s.canvas.Texture())
	rl.SetShaderValue(s.shader, s.offset, []float32{style.MaskOffset.X, style.MaskOffset.Y}, rl.ShaderUniformVec2)
	rl.SetShaderValue(s.shader, s.scale, []float32{style.MaskScale.X, style.MaskScale.Y}, rl.ShaderUniformVec2)
	rl.SetShaderValue(s.shader, s.shading, []float32{shading}, rl.ShaderUniformFloat)

	drawTexture(mask, wholeTexture(mask), area, rl.Vector2{}, 0, rl.White)

	rl.EndShaderMode()
}

// Target is the picture of the size at an index of ShieldSizes.
func (s *Shields) Target(index int) rl.RenderTexture2D {
	return s.targets[index]
}

// Used is how much of a target the last drawing took, from its top left.
// Zero for a size the style is not drawn at.
func (s *Shields) Used(index int) (width, height int32) {
	return s.used[index][0], s.used[index][1]
}

// Image reads a size back from the GPU, cropped to what was drawn.
func (s *Shields) Image(index int) *image.RGBA {
	whole := readBack(s.targets[index].Texture, false)

	width, height := s.Used(index)

	cropped, ok := whole.SubImage(image.Rect(0, 0, int(width), int(height))).(*image.RGBA)
	if !ok {
		return whole
	}

	return cropped
}

// Unload releases what the shields hold on the graphics card.
func (s *Shields) Unload() {
	s.canvas.Unload()

	for _, target := range s.targets {
		rl.UnloadRenderTexture(target)
	}

	rl.UnloadShader(s.shader)
}
