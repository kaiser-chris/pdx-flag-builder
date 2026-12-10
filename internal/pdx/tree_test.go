package pdx

import (
	"strings"
	"testing"
)

// emblem and group build trees for the tests by name alone.
func emblem(name string) *ColoredEmblem {
	return &ColoredEmblem{LayerInfo: LayerInfo{Name: name}, Texture: "ce_" + strings.ToLower(name) + ".dds"}
}

func group(name string, layers ...Layer) *Group {
	return &Group{LayerInfo: LayerInfo{Name: name}, Layers: layers}
}

func hidden[T Layer](layer T) T {
	layer.Info().Hidden = true

	return layer
}

// shape writes a tree as its names, a group's layers in brackets after it,
// so that a whole tree can be compared in one line.
func shape(layers []Layer) string {
	parts := make([]string, 0, len(layers))

	for _, layer := range layers {
		part := DisplayName(layer)
		if layer.Info().Hidden {
			part = "-" + part
		}

		if group, ok := layer.(*Group); ok {
			part += "[" + shape(group.Layers) + "]"
		}

		parts = append(parts, part)
	}

	return strings.Join(parts, " ")
}

// sample is a flag's tree: a border at the back, a hidden canton, a group of
// stars and a crest group in front with a shield, an eagle and a crown.
func sample() []Layer {
	return []Layer{
		emblem("Border"),
		hidden(emblem("Canton")),
		group("Stars", emblem("Ring")),
		group("Crest", emblem("Shield"), emblem("Eagle"), emblem("Crown")),
	}
}

func TestShapeOfTheSample(t *testing.T) {
	if got, want := shape(sample()), "Border -Canton Stars[Ring] Crest[Shield Eagle Crown]"; got != want {
		t.Fatalf("shape = %q, want %q", got, want)
	}
}

func TestAtAndPathOf(t *testing.T) {
	layers := sample()

	tests := []struct {
		at   Path
		want string
		ok   bool
	}{
		{Path{0}, "Border", true},
		{Path{3, 1}, "Eagle", true},
		{Path{2, 0}, "Ring", true},
		{Path{3}, "Crest", true},
		{Path{4}, "", false},
		{Path{0, 0}, "", false},
		{Path{3, 3}, "", false},
		{Path{}, "", false},
		{Path{-1}, "", false},
	}

	for _, test := range tests {
		layer, ok := At(layers, test.at)
		if ok != test.ok {
			t.Errorf("At(%v) found = %v, want %v", test.at, ok, test.ok)

			continue
		}

		if !ok {
			continue
		}

		if got := DisplayName(layer); got != test.want {
			t.Errorf("At(%v) = %s, want %s", test.at, got, test.want)
		}

		if back, found := PathOf(layers, layer); !found || !back.Equal(test.at) {
			t.Errorf("PathOf(At(%v)) = %v, %v", test.at, back, found)
		}
	}
}

func TestDrawnSkipsHiddenLayersAndHiddenGroups(t *testing.T) {
	layers := sample()

	hiddenCrest := layers[3].(*Group)
	hiddenCrest.Hidden = true

	if got, want := shape(Drawn(layers)), "Border Ring"; got != want {
		t.Errorf("drawn = %q, want %q", got, want)
	}

	// A layer keeps its own visibility inside a hidden group, so showing the
	// group again brings back exactly what was on.
	hiddenCrest.Layers[1].Info().Hidden = true
	hiddenCrest.Hidden = false

	if got, want := shape(Drawn(layers)), "Border Ring Shield Crown"; got != want {
		t.Errorf("drawn = %q, want %q", got, want)
	}

	if got := Count(layers); got != 6 {
		t.Errorf("count = %d, want 6: groups are not counted, hidden layers are", got)
	}
}

func TestRootsDropsLayersInsideSelectedGroups(t *testing.T) {
	roots := Roots([]Path{{3, 2}, {0}, {3}, {0}, {2, 0}})

	want := []Path{{0}, {2, 0}, {3}}
	if len(roots) != len(want) {
		t.Fatalf("roots = %v, want %v", roots, want)
	}

	for index := range want {
		if !roots[index].Equal(want[index]) {
			t.Fatalf("roots = %v, want %v", roots, want)
		}
	}
}

func TestInsertAndRemove(t *testing.T) {
	layers := sample()

	landed, ok := Insert(&layers, Path{3, 1}, emblem("Star"), emblem("Moon"))
	if !ok {
		t.Fatal("insert refused")
	}

	if got, want := shape(layers), "Border -Canton Stars[Ring] Crest[Shield Star Moon Eagle Crown]"; got != want {
		t.Errorf("after insert = %q, want %q", got, want)
	}

	if len(landed) != 2 || !landed[1].Equal(Path{3, 2}) {
		t.Errorf("landed = %v", landed)
	}

	// Past the end of a list is the end of it.
	if _, ok := Insert(&layers, Path{99}, emblem("Front")); !ok {
		t.Fatal("insert at the end refused")
	}

	removed := Remove(&layers, []Path{{3, 1}, {0}, {3, 2}, {4}})

	if got, want := shape(removed), "Border Star Moon Front"; got != want {
		t.Errorf("removed = %q, want %q", got, want)
	}

	if got, want := shape(layers), "-Canton Stars[Ring] Crest[Shield Eagle Crown]"; got != want {
		t.Errorf("after remove = %q, want %q", got, want)
	}

	if _, ok := Insert(&layers, Path{0, 0}, emblem("Nowhere")); ok {
		t.Error("inserting into a layer that is not a group was allowed")
	}
}

func TestMove(t *testing.T) {
	tests := []struct {
		name string
		from []Path
		to   Path
		want string
		ok   bool
	}{
		{"to the front", []Path{{0}}, Path{4}, "-Canton Stars[Ring] Crest[Shield Eagle Crown] Border", true},
		{"to the back", []Path{{3}}, Path{0}, "Crest[Shield Eagle Crown] Border -Canton Stars[Ring]", true},
		{"into a group", []Path{{0}}, Path{3, 1}, "-Canton Stars[Ring] Crest[Shield Border Eagle Crown]", true},
		{"out of a group", []Path{{3, 2}}, Path{0}, "Crown Border -Canton Stars[Ring] Crest[Shield Eagle]", true},
		{"several, keeping their order", []Path{{3, 2}, {0}}, Path{2, 1}, "-Canton Stars[Ring Border Crown] Crest[Shield Eagle]", true},
		{"a group with what it holds", []Path{{2}}, Path{3, 0}, "Border -Canton Crest[Stars[Ring] Shield Eagle Crown]", true},
		{"within the same list, later", []Path{{3, 0}}, Path{3, 2}, "Border -Canton Stars[Ring] Crest[Eagle Shield Crown]", true},
		{"a group into itself", []Path{{3}}, Path{3, 1}, "Border -Canton Stars[Ring] Crest[Shield Eagle Crown]", false},
		{"a group into its own group", []Path{{3}}, Path{3}, "Border -Canton Stars[Ring] Crest[Shield Eagle Crown]", true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			layers := sample()

			_, ok := Move(&layers, test.from, test.to)
			if ok != test.ok {
				t.Fatalf("moved = %v, want %v", ok, test.ok)
			}

			if got := shape(layers); got != test.want {
				t.Errorf("tree = %q, want %q", got, test.want)
			}
		})
	}
}

func TestGroupAndUngroup(t *testing.T) {
	layers := sample()

	at, ok := GroupLayers(&layers, []Path{{0}, {3, 1}}, "New")
	if !ok {
		t.Fatal("grouping refused")
	}

	// The group stands where the frontmost of its layers stood.
	if got, want := shape(layers), "-Canton Stars[Ring] Crest[Shield New[Border Eagle] Crown]"; got != want {
		t.Fatalf("after grouping = %q, want %q", got, want)
	}

	if !at.Equal(Path{2, 1}) {
		t.Errorf("group at %v, want /2/1", at)
	}

	landed, ok := Ungroup(&layers, at)
	if !ok {
		t.Fatal("ungrouping refused")
	}

	if got, want := shape(layers), "-Canton Stars[Ring] Crest[Shield Border Eagle Crown]"; got != want {
		t.Errorf("after ungrouping = %q, want %q", got, want)
	}

	if len(landed) != 2 || !landed[0].Equal(Path{2, 1}) || !landed[1].Equal(Path{2, 2}) {
		t.Errorf("landed = %v", landed)
	}

	if _, ok := Ungroup(&layers, Path{0}); ok {
		t.Error("ungrouping a layer that is not a group was allowed")
	}
}

func TestUniqueName(t *testing.T) {
	list := []Layer{emblem("Crown"), emblem("Crown copy"), emblem("Eagle")}

	tests := map[string]string{
		"Crown":  "Crown copy 2",
		"Eagle":  "Eagle copy",
		"Shield": "Shield",
		"":       "",
	}

	for name, want := range tests {
		if got := UniqueName(list, name); got != want {
			t.Errorf("UniqueName(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestDisplayNameFallsBackToWhatTheLayerDraws(t *testing.T) {
	tests := []struct {
		layer Layer
		want  string
	}{
		{&ColoredEmblem{Texture: "ce_star_05.dds"}, "ce_star_05"},
		{&TexturedEmblem{Texture: `gfx\te_border.tga`}, "te_border"},
		{&SubFlag{Parent: "FRA"}, "FRA"},
		{&Group{}, "Group"},
		{&ColoredEmblem{LayerInfo: LayerInfo{Name: "Star"}, Texture: "ce_star_05.dds"}, "Star"},
	}

	for _, test := range tests {
		if got := DisplayName(test.layer); got != test.want {
			t.Errorf("DisplayName(%#v) = %q, want %q", test.layer, got, test.want)
		}
	}
}

func TestCloneCopiesGroupsDeeply(t *testing.T) {
	flag := Flag{Layers: sample()}
	clone := flag.Clone()

	clone.Layers[3].(*Group).Layers[0].Info().Name = "Changed"

	if got := DisplayName(flag.Layers[3].(*Group).Layers[0]); got != "Shield" {
		t.Errorf("the original changed with its clone: %s", got)
	}
}
