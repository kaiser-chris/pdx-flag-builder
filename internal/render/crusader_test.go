package render

import (
	"strings"
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// TestDrawOrderKeepsTheFileOrderWithoutDepth draws layers that give no depth
// as written, a layer at a time, as Victoria 3's are.
func TestDrawOrderKeepsTheFileOrderWithoutDepth(t *testing.T) {
	first := &pdx.ColoredEmblem{Texture: "a", Instances: []pdx.Instance{pdx.NewInstance(), pdx.NewInstance()}}
	second := &pdx.ColoredEmblem{Texture: "b"}

	order := drawOrder([]pdx.Layer{first, second})

	if len(order) != 2 || order[0].layer != first || order[1].layer != second {
		t.Fatalf("order = %+v, want the two layers as written", order)
	}

	if len(order[0].instances) != 2 || len(order[1].instances) != 1 {
		t.Errorf("instances = %d and %d, want both of the first and the default of the second",
			len(order[0].instances), len(order[1].instances))
	}
}

// TestDrawOrderFollowsDepth is Crusader Kings 3's ho_benedictine_order: a
// mount written after two letters is drawn behind them, and a placement of an
// emblem can go behind another layer while its sibling stays in front.
func TestDrawOrderFollowsDepth(t *testing.T) {
	at := func(depth float32) pdx.Instance {
		instance := pdx.NewInstance()
		instance.Depth = depth

		return instance
	}

	cross := &pdx.ColoredEmblem{Texture: "cross", Instances: []pdx.Instance{at(4)}}
	letters := &pdx.ColoredEmblem{Texture: "letters", Instances: []pdx.Instance{at(1), at(3.5)}}
	mount := &pdx.ColoredEmblem{Texture: "mount", Instances: []pdx.Instance{at(3)}}
	front := &pdx.ColoredEmblem{Texture: "front"}

	order := drawOrder([]pdx.Layer{cross, letters, mount, front})

	var got []string
	for _, step := range order {
		got = append(got, step.layer.(*pdx.ColoredEmblem).Texture)
	}

	want := []string{"cross", "letters", "mount", "letters", "front"}
	if len(got) != len(want) {
		t.Fatalf("order = %v, want %v", got, want)
	}

	for index := range want {
		if got[index] != want[index] {
			t.Fatalf("order = %v, want %v", got, want)
		}
	}

	if order[1].instances[0].Depth != 3.5 || order[3].instances[0].Depth != 1 {
		t.Errorf("the letters are drawn at depths %v and %v, want 3.5 then 1",
			order[1].instances[0].Depth, order[3].instances[0].Depth)
	}
}

func TestShapeFit(t *testing.T) {
	width, height := ShieldShape.Fit(60, 40)
	if width != 40 || height != 40 {
		t.Errorf("a shield in 60 by 40 = %v by %v, want 40 by 40", width, height)
	}

	width, height = BannerShape.Fit(60, 60)
	if width != 60 || height != 40 {
		t.Errorf("a banner in 60 by 60 = %v by %v, want 60 by 40", width, height)
	}
}

// TestCrusaderKingsFiles lists the default shield of a realm, the shield of a
// title, and the tiers' bars and crowns, each where the game keeps it, and
// none of the cloth the game does not hang a coat of arms on.
func TestCrusaderKingsFiles(t *testing.T) {
	paths := map[string]bool{}
	for _, file := range CrusaderKings3.Files() {
		paths[file.Path] = true
	}

	for _, want := range []string{
		"gfx/interface/icons/realm_frames/_default_mask.dds",
		"gfx/interface/icons/realm_frames/_default_115_frame.dds",
		"gfx/interface/icons/realm_frames/_default_28_shadow.dds",
		"gfx/interface/coat_of_arms/title_mask.dds",
		"gfx/interface/coat_of_arms/title_86.dds",
		"gfx/interface/coat_of_arms/topframe_62.dds",
		"gfx/interface/coat_of_arms/crown_strip_44.dds",
	} {
		if !paths[want] {
			t.Errorf("files = %v, want %s among them", paths, want)
		}
	}

	for path := range paths {
		if strings.Contains(path, ClothFolder) {
			t.Errorf("files hold %s, want none of the cloth", path)
		}
	}

	// The title has no shield at the largest size.
	if paths["gfx/interface/coat_of_arms/title_115.dds"] {
		t.Error("files hold title_115.dds, which the game does not have")
	}
}

// TestShieldLayout places a realm's shield below its crown, low enough for the
// bar of its tier, and a title's coat of arms inside its frame with its crown
// sitting on the frame.
func TestShieldLayout(t *testing.T) {
	tiny := ShieldSizes[len(ShieldSizes)-1]

	realm := ShieldChoice{Style: ShieldStyle{Government: "feudal_government"}, Tier: TierKingdom, Top: TopCrown}

	placed, ok := shieldLayout(tiny, realm, 32, 22)
	if !ok {
		t.Fatal("the realm is not drawn at the smallest size")
	}

	if placed.box != (rl.Rectangle{Y: 24, Width: 32, Height: 32}) || placed.coat != placed.box {
		t.Errorf("realm box = %+v, coat = %+v, want both 32 square below the crown and its spacing", placed.box, placed.coat)
	}

	placed, _ = shieldLayout(tiny, ShieldChoice{Style: realm.Style}, 0, 0)
	if placed.box.Y != float32(tiny.TierRaise) {
		t.Errorf("realm without a top starts at %v, want %v, room for the tier's bar", placed.box.Y, tiny.TierRaise)
	}

	placed, _ = shieldLayout(tiny, ShieldChoice{Style: TitleStyle, Top: TopCrown}, 32, 22)
	if placed.box != (rl.Rectangle{Y: 18, Width: 36, Height: 36}) {
		t.Errorf("title box = %+v, want 36 square overlapping the crown by 4", placed.box)
	}

	if placed.coat != (rl.Rectangle{X: 4, Y: 22, Width: 28, Height: 28}) {
		t.Errorf("title coat = %+v, want 28 square in the middle of its frame", placed.coat)
	}

	if _, ok := shieldLayout(ShieldSizes[0], ShieldChoice{Style: TitleStyle}, 0, 0); ok {
		t.Error("a title is drawn at the largest size, which the game has none at")
	}
}
