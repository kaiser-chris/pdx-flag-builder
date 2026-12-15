package pdx

import (
	"strings"
	"testing"
)

// layout reads one definition the way the database does: the parser library
// reads the layers the game sees, and ReadLayout arranges them by the
// comments.
func layout(t *testing.T, source string) ([]Layer, []LayoutProblem) {
	t.Helper()

	flags := readFlags(source)
	if len(flags) != 1 {
		t.Fatalf("read %d flags, want 1", len(flags))
	}

	return ReadLayout(source, flags[0].Layers)
}

// tabs lets the definitions below be written with readable indentation: each
// run of four spaces at the start of a line becomes a tab, as in the files.
func tabs(text string) string {
	lines := strings.Split(strings.TrimPrefix(text, "\n"), "\n")

	for index, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		lines[index] = strings.Repeat("\t", (len(line)-len(trimmed))/4) + trimmed
	}

	return strings.Join(lines, "\n")
}

func TestLayoutRoundTrip(t *testing.T) {
	crest := group("Crest", emblem("Shield"), hidden(emblem("Eagle")), emblem("Crown"))
	stars := hidden(group("Stars", emblem("Ring"), hidden(emblem("Moon")), group("Inner", emblem("Dot"))))

	canton := &SubFlag{LayerInfo: LayerInfo{Name: "Canton \"FR\"", Hidden: true}, Parent: "FRA",
		Instances: []SubInstance{{Scale: Vec2{X: 0.5, Y: 0.5}, Offset: Vec2{X: 0.25}}}}

	border := &TexturedEmblem{Texture: "te_border.dds", Mask: 2}

	flag := Flag{
		Name:    "ROUND",
		Pattern: "pattern_solid.tga",
		Layers:  []Layer{border, canton, stars, crest, group("")},
	}

	source := Script(flag, "\n")

	layers, problems := layout(t, source)

	for _, problem := range problems {
		t.Errorf("unexpected problem: %s", problem)
	}

	want := `te_border -Canton "FR" -Stars[Ring -Moon Inner[Dot]] Crest[Shield -Eagle Crown] Group[]`
	if got := shape(layers); got != want {
		t.Errorf("read back %q,\n want %q\nfrom:\n%s", got, want, source)
	}

	// What a hidden layer holds comes back too, not only its name.
	sub, ok := layers[1].(*SubFlag)
	if !ok || sub.Parent != "FRA" || len(sub.Instances) != 1 || sub.Instances[0].Offset.X != 0.25 {
		t.Errorf("hidden sub flag = %#v", layers[1])
	}

	if again := Script(Flag{Name: "ROUND", Pattern: "pattern_solid.tga", Layers: layers}, "\n"); again != source {
		t.Errorf("writing it again changed it:\n%s\nwant:\n%s", again, source)
	}
}

func TestScriptWritesTheAgreedComments(t *testing.T) {
	flag := Flag{
		Name: "MARKS",
		Layers: []Layer{
			&TexturedEmblem{LayerInfo: LayerInfo{Name: "Gold border"}, Texture: "te_border.dds"},
			&SubFlag{LayerInfo: LayerInfo{Name: "Canton", Hidden: true}, Parent: "FRA"},
			&Group{LayerInfo: LayerInfo{Name: "Crest"}, Layers: []Layer{
				&ColoredEmblem{LayerInfo: LayerInfo{Name: "Shield"}, Texture: "ce_shield.dds"},
			}},
			&Group{LayerInfo: LayerInfo{Name: "Stars", Hidden: true}, Layers: []Layer{
				&ColoredEmblem{Texture: "ce_star.dds"},
				&ColoredEmblem{LayerInfo: LayerInfo{Hidden: true}, Texture: "ce_moon.dds"},
			}},
		},
	}

	want := tabs(`
MARKS = {

    textured_emblem = { # layer "Gold border"
        texture = "te_border.dds"
    }

    # sub = { # layer "Canton"
    #     parent = "FRA"
    # }

    # group "Crest" {
    colored_emblem = { # layer "Shield"
        texture = "ce_shield.dds"
    }
    # } group "Crest"

    # group "Stars" hidden {
    # colored_emblem = {
    #     texture = "ce_star.dds"
    # }

    # colored_emblem = { # layer hidden
    #     texture = "ce_moon.dds"
    # }
    # } group "Stars"
}`)

	// The commented lines are written "\t# " and then their own indentation,
	// which tabs() above cannot spell: put the tabs where they belong.
	want = strings.ReplaceAll(want, "\t#     ", "\t# \t")

	if got := Script(flag, "\n"); got != want {
		t.Errorf("script:\n%s\nwant:\n%s", got, want)
	}
}

func TestLayoutOfAFileWithoutComments(t *testing.T) {
	source := tabs(`
PLAIN = {
    pattern = "pattern_solid.tga"
    # an author's note that is no marker
    colored_emblem = { # the eagle
        texture = "ce_eagle.dds"
    }
    textured_emblem = { texture = "te_border.dds" }
}`)

	layers, problems := layout(t, source)

	if len(problems) != 0 {
		t.Errorf("problems = %v", problems)
	}

	if got, want := shape(layers), "ce_eagle te_border"; got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}
}

func TestLayoutThatDoesNotMatchTheLayersIsLeftFlat(t *testing.T) {
	source := tabs(`
INJECTED = {
    # group "Crest" {
    colored_emblem = { # layer "Shield"
        texture = "ce_shield.dds"
    }
    # } group "Crest"
}`)

	// Another file injected a second layer, which this text does not have.
	flat := []Layer{&ColoredEmblem{Texture: "ce_shield.dds"}, &ColoredEmblem{Texture: "ce_star.dds"}}

	layers, problems := ReadLayout(source, flat)

	if got, want := shape(layers), "ce_shield ce_star"; got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}

	if len(problems) != 0 {
		t.Errorf("problems = %v", problems)
	}

	if layers, _ := ReadLayout("", flat); shape(layers) != "ce_shield ce_star" {
		t.Error("an empty source changed the layers")
	}
}

// TestBrokenHandEdits covers the mistakes a person makes editing the comments
// by hand, which the game never complains about. Each is repaired where it is
// and reported.
func TestBrokenHandEdits(t *testing.T) {
	tests := []struct {
		name    string
		body    string
		want    string
		problem string
	}{
		// Names.
		{
			name:    "name without a closing quote",
			body:    `colored_emblem = { # layer "Shield` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want:    "Shield",
			problem: "no closing quote",
		},
		{
			name:    "name without an opening quote",
			body:    `colored_emblem = { # layer Shield"` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want:    "Shield",
			problem: "no opening quote",
		},
		{
			name:    "name without quotes",
			body:    `colored_emblem = { # layer Big Shield` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want:    "Big Shield",
			problem: "not in quotes",
		},
		{
			name: "empty name",
			body: `colored_emblem = { # layer ""` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want: "ce_shield",
		},
		{
			name: "escaped quote in a name",
			body: `colored_emblem = { # layer "The \"Old\" Shield"` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want: `The "Old" Shield`,
		},
		{
			name:    "misspelled layer",
			body:    `colored_emblem = { # layr "Shield"` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want:    "Shield",
			problem: `"layr" should be "layer"`,
		},
		{
			name:    "text after the name",
			body:    `colored_emblem = { # layer "Shield" blue` + "\n" + `    texture = "ce_shield.dds"` + "\n}",
			want:    "Shield",
			problem: "text after the name",
		},

		// Groups.
		{
			name:    "group opening without a brace",
			body:    `# group "Crest"` + "\n" + emblemText("Shield") + "\n" + `# } group "Crest"`,
			want:    "Crest[Shield]",
			problem: "has no {",
		},
		{
			name: "group opening without a name",
			body: `# group {` + "\n" + emblemText("Shield") + "\n" + `# } group`,
			want: "Group[Shield]",
		},
		{
			name:    "group never closed",
			body:    `# group "Crest" {` + "\n" + emblemText("Shield"),
			want:    "Crest[Shield]",
			problem: `group "Crest" is never closed`,
		},
		{
			name: "nested group never closed",
			body: `# group "Crest" {` + "\n" + `# group "Inner" {` + "\n" + emblemText("Shield") + "\n" +
				`# } group "Crest"` + "\n" + emblemText("Border"),
			want:    "Crest[Inner[Shield]] Border",
			problem: `group "Inner" is never closed`,
		},
		{
			name:    "closing without an opening",
			body:    emblemText("Shield") + "\n" + `# } group "Crest"`,
			want:    "Shield",
			problem: "has no start",
		},
		{
			name: "closing naming another group",
			body: `# group "Crest" {` + "\n" + emblemText("Shield") + "\n" + `# } group "Cerst"` + "\n" +
				emblemText("Border"),
			want:    "Crest[Shield] Border",
			problem: "does not match",
		},
		{
			name:    "closing without its brace",
			body:    `# group "Crest" {` + "\n" + emblemText("Shield") + "\n" + `# group "Crest"` + "\n" + emblemText("Border"),
			want:    "Crest[Shield] Border",
			problem: "has no }",
		},
		{
			name:    "misspelled group",
			body:    `# gruop "Crest" {` + "\n" + emblemText("Shield") + "\n" + `# } group "Crest"`,
			want:    "Crest[Shield]",
			problem: `"gruop" should be "group"`,
		},
		{
			name:    "misspelled hidden",
			body:    `# group "Crest" hiden {` + "\n" + commented(emblemText("Shield")) + "\n" + `# } group "Crest"`,
			want:    "-Crest[Shield]",
			problem: `"hiden" should be "hidden"`,
		},
		{
			name: "an author's comment about a group",
			body: `# group of stars below` + "\n" + emblemText("Shield"),
			want: "Shield",
		},

		// Hidden layers.
		{
			name:    "hidden layer missing its closing brace",
			body:    `# colored_emblem = { # layer "Moon"` + "\n" + `#     texture = "ce_moon.dds"` + "\n" + emblemText("Shield"),
			want:    "-Moon Shield",
			problem: "missing 1 closing brace",
		},
		{
			name:    "hidden layer with a closing brace too many",
			body:    `# colored_emblem = { # layer "Moon"` + "\n" + `#     texture = "ce_moon.dds"` + "\n" + `# }}`,
			want:    "-Moon",
			problem: "too many",
		},
		{
			name: "hidden layer with a line that lost its hash",
			body: `# colored_emblem = { # layer "Moon"` + "\n" + `    texture = "ce_moon.dds"` + "\n" + `# }` + "\n" +
				emblemText("Shield"),
			want:    "-Moon Shield",
			problem: "missing 1 closing brace",
		},
		{
			name:    "hidden layer that runs into the next one",
			body:    `# colored_emblem = { # layer "Moon"` + "\n" + `#     texture = "ce_moon.dds"` + "\n" + `# colored_emblem = { # layer "Sun"` + "\n" + `#     texture = "ce_sun.dds"` + "\n" + `# }`,
			want:    "-Moon -Sun",
			problem: "missing 1 closing brace",
		},
		{
			name:    "hidden layer that is not script",
			body:    `# colored_emblem = { # layer "Moon"` + "\n" + `#     texture = = = {` + "\n" + `# }` + "\n" + `# }`,
			want:    "-Moon",
			problem: "cannot be read",
		},
		{
			name: "hidden layer commented out twice",
			body: `## colored_emblem = { # layer "Moon"` + "\n" + `#     texture = "ce_moon.dds"` + "\n" + `# }`,
			want: "-Moon",
		},
		{
			name:    "drawn layer in a hidden group",
			body:    `# group "Crest" hidden {` + "\n" + emblemText("Shield") + "\n" + `# } group "Crest"`,
			want:    "-Crest[Shield]",
			problem: "drawn by the game although its group is hidden",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := "BROKEN = {\n" + indent(test.body) + "\n}"

			layers, problems := layout(t, source)

			if got := shape(layers); got != test.want {
				t.Errorf("layers = %q, want %q\nfrom:\n%s", got, test.want, source)
			}

			if test.problem == "" {
				for _, problem := range problems {
					t.Errorf("unexpected problem: %s", problem)
				}

				return
			}

			found := false

			for _, problem := range problems {
				if strings.Contains(problem.Message, test.problem) {
					found = true
				}
			}

			if !found {
				t.Errorf("no problem saying %q among %v", test.problem, problems)
			}
		})
	}
}

func TestUnreadableHiddenLayerIsWrittenBackAsItWas(t *testing.T) {
	broken := "\t# colored_emblem = { # layer \"Moon\"\n\t#     texture = = = {\n\t# }\n\t# }"
	source := "BROKEN = {\n\tpattern = \"pattern_solid.tga\"\n\n" + broken + "\n}"

	layers, _ := layout(t, source)

	unreadable, ok := layers[0].(*Unreadable)
	if !ok {
		t.Fatalf("layer = %#v, want it kept as unreadable", layers[0])
	}

	if !unreadable.Hidden || unreadable.Name != "Moon" {
		t.Errorf("unreadable = %+v", unreadable)
	}

	written := Script(Flag{Name: "BROKEN", Pattern: "pattern_solid.tga", Layers: layers}, "\n")
	if !strings.Contains(written, broken+"\n") {
		t.Errorf("written:\n%s\ndoes not hold the broken layer as it was:\n%s", written, broken)
	}

	if Count(layers) != 0 || len(Drawn(layers)) != 0 {
		t.Error("an unreadable layer counts as one that draws")
	}
}

// emblemText is a drawn coloured emblem named name, as a line of script.
func emblemText(name string) string {
	return `colored_emblem = { # layer "` + name + `"` + "\n" +
		`    texture = "ce_` + strings.ToLower(name) + `.dds"` + "\n}"
}

// commented comments every line of a text out.
func commented(text string) string {
	return "# " + strings.ReplaceAll(text, "\n", "\n# ")
}

// indent puts a definition's body one tab in, as the files do.
func indent(body string) string {
	lines := strings.Split(body, "\n")
	for index, line := range lines {
		lines[index] = "\t" + strings.ReplaceAll(line, "    ", "\t")
	}

	return strings.Join(lines, "\n")
}

func TestPlacementNamesRoundTrip(t *testing.T) {
	lion := &ColoredEmblem{LayerInfo: LayerInfo{Name: "Lions"}, Texture: "ce_lion.dds", Instances: []Instance{
		{Name: "Left \"lion\"", Position: Vec2{X: 0.25, Y: 0.5}, Scale: DefaultScale},
		{Position: Vec2{X: 0.5, Y: 0.5}, Scale: DefaultScale},
		{Name: "Right", Position: Vec2{X: 0.75, Y: 0.5}, Scale: DefaultScale},
	}}

	moon := &TexturedEmblem{LayerInfo: LayerInfo{Hidden: true}, Texture: "te_moon.dds", Instances: []Instance{
		{Name: "Crescent", Position: DefaultPosition, Scale: DefaultScale},
	}}

	canton := &SubFlag{Parent: "FRA", Instances: []SubInstance{{Name: "Canton", Scale: Vec2{X: 0.5, Y: 0.5}}}}

	flag := Flag{Name: "NAMED", Layers: []Layer{lion, moon, canton}}
	source := Script(flag, "\n")

	if !strings.Contains(source, "instance = { # instance \"Right\"") {
		t.Errorf("the name is not written after the placement's brace:\n%s", source)
	}

	layers, problems := layout(t, source)

	for _, problem := range problems {
		t.Errorf("unexpected problem: %s", problem)
	}

	if got := PlacementNames(layers[0]); strings.Join(got, "|") != "Left \"lion\"||Right" {
		t.Errorf("names of the shown layer's placements = %q", got)
	}

	if got := PlacementNames(layers[1]); len(got) != 1 || got[0] != "Crescent" {
		t.Errorf("names of the hidden layer's placements = %q", got)
	}

	if got := PlacementNames(layers[2]); len(got) != 1 || got[0] != "Canton" {
		t.Errorf("names of the sub flag's placements = %q", got)
	}

	if again := Script(Flag{Name: "NAMED", Layers: layers}, "\n"); again != source {
		t.Errorf("writing it again changed it:\n%s\nwant:\n%s", again, source)
	}
}

func TestAPlacementCommentOfTheAuthorsOwnIsNoName(t *testing.T) {
	layers, problems := layout(t, tabs(`
NOTE = {
    colored_emblem = {
        texture = "ce_lion.dds"
        instance = { # instance of the lion
            position = { 0.5 0.5 }
        }
    }
}`))

	if len(problems) != 0 {
		t.Errorf("problems = %v, want none", problems)
	}

	if got := PlacementNames(layers[0]); len(got) != 1 || got[0] != "" {
		t.Errorf("names = %q, want one unnamed placement", got)
	}
}

func TestPlacementName(t *testing.T) {
	if got := PlacementName("", 2); got != "Placement 3" {
		t.Errorf("unnamed = %q", got)
	}

	if got := PlacementName("Crown", 2); got != "Crown" {
		t.Errorf("named = %q", got)
	}
}
