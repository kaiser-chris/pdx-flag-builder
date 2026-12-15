package database

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// write creates a file and every folder leading to it.
func write(t *testing.T, path, contents string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

// victoriaFolder builds the folder layout Victoria 3 uses.
func victoriaFolder(t *testing.T) string {
	t.Helper()

	root := t.TempDir()

	write(t, filepath.Join(root, "common", "named_colors", "00_colors.txt"), `
		colors = {
			red = rgb { 255 0 0 }
		}
	`)

	write(t, filepath.Join(root, "common", "coat_of_arms", "coat_of_arms", "01_flags.txt"), `
		ABS = {
			pattern = "pattern_solid.tga"
			color1 = "red"
			colored_emblem = { texture = "ce_solid.dds" }
		}
		ZZZ = {
			pattern = "pattern_solid.tga"
		}
	`)

	write(t, filepath.Join(root, "gfx", "coat_of_arms", "patterns", "pattern_solid.tga"), "")
	write(t, filepath.Join(root, "gfx", "coat_of_arms", "colored_emblems", "ce_solid.dds"), "")
	write(t, filepath.Join(root, "gfx", "coat_of_arms", "colored_emblems", "notes.txt"), "")

	return root
}

func TestDetect(t *testing.T) {
	victoria := victoriaFolder(t)
	if got := Detect(victoria); got != GameVictoria3 {
		t.Errorf("Detect(victoria) = %v, want Victoria 3", got)
	}

	europa := t.TempDir()
	write(t, filepath.Join(europa, "main_menu", "common", "named_colors", "colors.txt"), "colors = {}")
	if got := Detect(europa); got != GameEuropaUniversalis5 {
		t.Errorf("Detect(europa) = %v, want Europa Universalis 5", got)
	}

	crusader := t.TempDir()
	write(t, filepath.Join(crusader, "common", "landed_titles", "00_landed_titles.txt"), "")
	if got := Detect(crusader); got != GameCrusaderKings3 {
		t.Errorf("Detect(crusader) = %v, want Crusader Kings 3", got)
	}

	// The install folder, which holds the game in a folder called game.
	install := t.TempDir()
	write(t, filepath.Join(install, "game", "common", "landed_titles", "00_landed_titles.txt"), "")
	write(t, filepath.Join(install, "game", "common", "coat_of_arms", "coat_of_arms", "01.txt"), "")
	if got := Detect(install); got != GameCrusaderKings3 {
		t.Errorf("Detect(crusader install) = %v, want Crusader Kings 3", got)
	}

	// A mod of Crusader Kings 3 has none of the game's folders, only its
	// descriptor.
	crusaderMod := t.TempDir()
	write(t, filepath.Join(crusaderMod, "descriptor.mod"), "name = \"mod\"")
	write(t, filepath.Join(crusaderMod, "common", "coat_of_arms", "coat_of_arms", "01.txt"), "")
	if got := Detect(crusaderMod); got != GameCrusaderKings3 {
		t.Errorf("Detect(crusader mod) = %v, want Crusader Kings 3", got)
	}

	if got := Detect(t.TempDir()); got != GameUnknown {
		t.Errorf("Detect(empty) = %v, want Unknown", got)
	}
}

func TestLoad(t *testing.T) {
	database, err := Load(Folder{Name: "game", Path: victoriaFolder(t)})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(database.Problems) != 0 {
		t.Errorf("unexpected problems: %v", database.Problems)
	}

	if len(database.Flags) != 2 {
		t.Fatalf("got %d flags, want 2", len(database.Flags))
	}

	// Flags come back sorted, and each one knows where it came from.
	if database.Flags[0].Name != "ABS" || database.Flags[1].Name != "ZZZ" {
		t.Errorf("flags = %q %q, want ABS ZZZ", database.Flags[0].Name, database.Flags[1].Name)
	}
	if database.Flags[0].Origin.Database != "game" || database.Flags[0].Origin.File != "01_flags.txt" {
		t.Errorf("origin = %+v", database.Flags[0].Origin)
	}

	if _, ok := database.Palette["red"]; !ok {
		t.Error("the named colour red is missing")
	}

	// Only image files count as textures.
	if len(database.Textures) != 2 {
		t.Fatalf("got %d textures, want 2: %+v", len(database.Textures), database.Textures)
	}

	pattern, ok := findTexture(database.Textures, "pattern_solid.tga")
	if !ok || pattern.Kind != PatternTexture {
		t.Errorf("pattern_solid.tga = %+v, want a pattern", pattern)
	}

	emblem, ok := findTexture(database.Textures, "ce_solid.dds")
	if !ok || emblem.Kind != ColoredEmblemTexture {
		t.Errorf("ce_solid.dds = %+v, want a coloured emblem", emblem)
	}
}

func TestLoadMissingFolder(t *testing.T) {
	if _, err := Load(Folder{Name: "gone", Path: filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Error("loading a folder that does not exist succeeded")
	}
}

func TestLoadReportsBrokenFile(t *testing.T) {
	root := victoriaFolder(t)
	write(t, filepath.Join(root, "common", "coat_of_arms", "coat_of_arms", "02_broken.txt"), `BAD = { pattern =`)

	database, err := Load(Folder{Name: "game", Path: root})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if len(database.Problems) == 0 {
		t.Error("a broken file was not reported")
	}

	// Damage costs only what it touches: the flags of the good file are all
	// there, and so is as much of the broken one as could be read, which is
	// how the games read their own files.
	names := make([]string, 0, len(database.Flags))
	for _, flag := range database.Flags {
		names = append(names, flag.Name)
	}

	if len(names) != 3 || names[0] != "ABS" || names[1] != "BAD" || names[2] != "ZZZ" {
		t.Errorf("flags = %v, want ABS, BAD and ZZZ", names)
	}
}

func TestSetPrecedence(t *testing.T) {
	game := victoriaFolder(t)

	mod := t.TempDir()
	write(t, filepath.Join(mod, "common", "coat_of_arms", "coat_of_arms", "01_flags.txt"), `
		ABS = { pattern = "pattern_overridden.tga" }
	`)

	set, problems := LoadAll([]Folder{{Name: "game", Path: game}, {Name: "mod", Path: mod}})
	if len(problems) != 0 {
		t.Errorf("unexpected problems: %v", problems)
	}

	if len(set) != 2 {
		t.Fatalf("got %d databases, want 2", len(set))
	}

	// A folder configured later wins, which is how a mod overrides the game.
	flag, ok := set.Flag("ABS")
	if !ok {
		t.Fatal("ABS is missing")
	}
	if flag.Pattern != "pattern_overridden.tga" {
		t.Errorf("pattern = %q, want the one from the mod", flag.Pattern)
	}

	if set.FlagCount() != 3 {
		t.Errorf("FlagCount = %d, want 3", set.FlagCount())
	}

	if _, ok := set.Texture("ce_solid.dds"); !ok {
		t.Error("a texture from the game folder is missing")
	}

	if _, ok := set.Palette()["red"]; !ok {
		t.Error("the merged palette lost the game colours")
	}
}

func findTexture(textures []Texture, name string) (Texture, bool) {
	for _, texture := range textures {
		if texture.Name == name {
			return texture, true
		}
	}

	return Texture{}, false
}

// A mod is read on top of the folders before it, the way the games load one,
// so a mod that only changes part of a flag shows the whole flag. The game
// keeps its own version, because both folders are listed side by side.
func TestModsAreReadOnTopOfTheGame(t *testing.T) {
	game := victoriaFolder(t)

	mod := t.TempDir()
	write(t, filepath.Join(mod, "common", "coat_of_arms", "coat_of_arms", "02_mod.txt"), `
		INJECT:ABS = { color1 = "mod_blue" }
	`)
	write(t, filepath.Join(mod, "common", "named_colors", "01_mod_colors.txt"), `
		colors = { mod_blue = rgb { 0 0 255 } }
	`)

	set, problems := LoadAll([]Folder{{Name: "game", Path: game}, {Name: "mod", Path: mod}})
	if len(problems) != 0 {
		t.Errorf("unexpected problems: %v", problems)
	}

	// The mod lists the one flag it changes, with the pattern it inherited
	// from the game and the colour it set itself.
	if len(set[1].Flags) != 1 || set[1].Flags[0].Name != "ABS" {
		t.Fatalf("the mod lists %+v, want only the flag it changes", set[1].Flags)
	}

	changed := set[1].Flags[0]
	if changed.Pattern != "pattern_solid.tga" {
		t.Errorf("pattern = %q, want the one from the game", changed.Pattern)
	}

	if color, _ := changed.Colors.Get("color1"); color.Value.Describe() != "mod_blue" {
		t.Errorf("color1 = %v, want the mod's colour", color.Value)
	}

	// It is written back to the mod's own file, not to the game's.
	if changed.Origin.File != "02_mod.txt" || changed.Origin.Database != "mod" {
		t.Errorf("origin = %+v, want the mod's file", changed.Origin)
	}

	// The game's own version is still listed under the game.
	if first, _ := set[0].Flags[0].Colors.Get("color1"); first.Value.Describe() != "red" {
		t.Errorf("the game's ABS = %v, want it untouched", first.Value)
	}
}

func TestLoadReadsTheLayoutComments(t *testing.T) {
	root := victoriaFolder(t)
	write(t, filepath.Join(root, "common", "coat_of_arms", "coat_of_arms", "03_layout.txt"), "LAY = {\n"+
		"\tpattern = \"pattern_solid.tga\"\n"+
		"\n"+
		"\t# group \"Crest\" {\n"+
		"\tcolored_emblem = { # layer \"Shield\"\n"+
		"\t\ttexture = \"ce_solid.dds\"\n"+
		"\t}\n"+
		"\t# colored_emblem = { # layer \"Moon\"\n"+
		"\t# \ttexture = \"ce_solid.dds\"\n"+
		"\t# }\n"+
		"\t# } group \"Crest\n"+
		"}\n")

	database, err := Load(Folder{Name: "game", Path: root})
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	var layers []pdx.Layer

	for _, flag := range database.Flags {
		if flag.Name == "LAY" {
			layers = flag.Layers
		}
	}

	if len(layers) != 1 {
		t.Fatalf("layers = %#v, want one group", layers)
	}

	crest, ok := layers[0].(*pdx.Group)
	if !ok || crest.Name != "Crest" || len(crest.Layers) != 2 {
		t.Fatalf("group = %#v", layers[0])
	}

	if shield := crest.Layers[0].Info(); shield.Name != "Shield" || shield.Hidden {
		t.Errorf("shield = %+v", shield)
	}

	if moon := crest.Layers[1].Info(); moon.Name != "Moon" || !moon.Hidden {
		t.Errorf("moon = %+v", moon)
	}

	// The closing comment lost its closing quote, which is reported with the
	// line it is on in the file.
	found := false

	for _, problem := range database.Problems {
		if strings.Contains(problem.Message, "LAY: line 11:") && strings.Contains(problem.Message, "no closing quote") {
			found = true
		}
	}

	if !found {
		t.Errorf("the broken comment was not reported: %v", database.Problems)
	}
}

// TestSetGame takes a mod that gives no sign of its game, and so reads as
// Victoria 3, for whatever game it is listed with.
func TestSetGame(t *testing.T) {
	tests := []struct {
		name  string
		games []Game
		want  Game
	}{
		{"empty", nil, GameUnknown},
		{"victoria", []Game{GameVictoria3, GameUnknown}, GameVictoria3},
		{"crusader with a plain mod", []Game{GameCrusaderKings3, GameVictoria3}, GameCrusaderKings3},
		{"plain mod listed first", []Game{GameVictoria3, GameCrusaderKings3}, GameCrusaderKings3},
		{"europa", []Game{GameEuropaUniversalis5}, GameEuropaUniversalis5},
	}

	for _, test := range tests {
		var set Set
		for _, game := range test.games {
			set = append(set, &Database{Game: game})
		}

		if got := set.Game(); got != test.want {
			t.Errorf("%s: Game() = %v, want %v", test.name, got, test.want)
		}
	}
}

// TestGovernments reads how each government draws its realm's coat of arms,
// with the defaults for what a government leaves out, and lets a mod replace
// one of the game's.
func TestGovernments(t *testing.T) {
	game := victoriaFolder(t)
	write(t, filepath.Join(game, "common", "governments", "00_governments.txt"), `
		feudal_government = { realm_mask_offset = { 0.0 0.01 } realm_mask_scale = { 1 1 } }
		nomad_government = { realm_mask_offset = { 0 0.12 } realm_mask_scale = { 0.8 0.8 } }
		plain_government = { }
	`)

	mod := t.TempDir()
	write(t, filepath.Join(mod, "common", "governments", "01_mod.txt"), `
		nomad_government = { realm_mask_scale = { 0.5 0.5 } }
	`)

	set, _ := LoadAll([]Folder{{Name: "game", Path: game}, {Name: "mod", Path: mod}})

	governments := set.Governments()
	if len(governments) != 3 {
		t.Fatalf("governments = %+v, want three", governments)
	}

	if feudal := governments[0]; feudal.Key != "feudal_government" || feudal.MaskOffset != [2]float32{0, 0.01} {
		t.Errorf("feudal = %+v", feudal)
	}

	if nomad := governments[1]; nomad.MaskScale != [2]float32{0.5, 0.5} || nomad.MaskOffset != [2]float32{} {
		t.Errorf("nomad = %+v, want the mod's, which gives no offset", nomad)
	}

	if plain := governments[2]; plain.MaskScale != [2]float32{1, 1} {
		t.Errorf("plain = %+v, want the default scale", plain)
	}
}

// TestCrusaderKingsReadsItsOwnWay reads the coats of arms of Crusader Kings 3
// the way that game does, the depth of a placement and the coats of arms
// written as another one's key, and a mod on top of it that does not say
// which game it is for the same way.
func TestCrusaderKingsReadsItsOwnWay(t *testing.T) {
	game := t.TempDir()
	write(t, filepath.Join(game, "common", "landed_titles", "00_landed_titles.txt"), "")
	write(t, filepath.Join(game, "common", "coat_of_arms", "coat_of_arms", "00_titles.txt"), `
		c_agder = { pattern = "pattern_solid.dds" colored_emblem = { texture = "ce_solid.dds" instance = { depth = 2 } } }
	`)

	mod := t.TempDir()
	write(t, filepath.Join(mod, "common", "coat_of_arms", "coat_of_arms", "01_mod.txt"), `
		d_agder = c_agder
	`)

	set, problems := LoadAll([]Folder{{Name: "game", Path: game}, {Name: "mod", Path: mod}})
	if len(problems) > 0 {
		t.Fatalf("problems = %v, want none", problems)
	}

	alias, ok := set.Flag("d_agder")
	if !ok {
		t.Fatal("the mod's alias is not among the flags")
	}

	if alias.Pattern != "pattern_solid.dds" || len(alias.Layers) != 1 {
		t.Fatalf("d_agder = %+v, want the drawing of c_agder", alias)
	}

	if depth := alias.Layers[0].(*pdx.ColoredEmblem).Instances[0].Depth; depth != 2 {
		t.Errorf("depth = %v, want 2", depth)
	}
}

// TestEmblemCategories lists the emblems of Crusader Kings 3 under the
// categories of its designer, as the topmost folder has them: a mod can hide
// an emblem of the game, which keeps the category it gives, and move another
// to a category of its own; one it gives no category has none.
func TestEmblemCategories(t *testing.T) {
	game := t.TempDir()
	write(t, filepath.Join(game, "common", "landed_titles", "00_landed_titles.txt"), "")
	write(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "ce_lion.dds"), "")
	write(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "ce_lis.dds"), "")
	write(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "ce_cross.dds"), "")
	write(t, filepath.Join(game, "gfx", "coat_of_arms", "colored_emblems", "50_designer.txt"), `
		ce_lion.dds = { category = animals }
		ce_lis.dds = { category = abstract }
		ce_cross.dds = { category = crosses_and_knots }
	`)

	mod := t.TempDir()
	write(t, filepath.Join(mod, "gfx", "coat_of_arms", "colored_emblems", "60_mod.txt"), `
		ce_lis.dds = { category = royal_symbols }
		ce_cross.dds = { visible = no }
		ce_lion.dds = { visible = no category = animals }
	`)

	set, problems := LoadAll([]Folder{{Name: "game", Path: game}, {Name: "mod", Path: mod}})
	if len(problems) > 0 {
		t.Fatalf("problems = %v, want none", problems)
	}

	if got, want := strings.Join(set.EmblemCategories(), " "), "animals royal_symbols"; got != want {
		t.Errorf("categories = %s, want %s", got, want)
	}

	for name, want := range map[string]string{"ce_lion.dds": "animals", "ce_lis.dds": "royal_symbols", "ce_cross.dds": ""} {
		if texture, ok := set.Texture(name); !ok || texture.Category != want {
			t.Errorf("%s = %+v, want the category %q", name, texture, want)
		}
	}

	victoria, _ := LoadAll([]Folder{{Name: "game", Path: victoriaFolder(t)}})
	if got := victoria.EmblemCategories(); len(got) != 0 {
		t.Errorf("Victoria 3 categories = %v, want none", got)
	}
}
