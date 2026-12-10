package pdx

import (
	"reflect"
	"strings"
	"testing"
)

func TestClipboardRoundTrip(t *testing.T) {
	crown := emblem("Crown")
	crown.Colors = Colors{{Slot: "color1", Value: SlotColor{Slot: "color2"}}}

	clipping := Clipping{
		Layers: []Layer{group("Crest", emblem("Shield"), hidden(crown)), emblem("")},
		Flag:   `GATE "ME"`,
		File:   `C:\mods\400_gate_countries.txt`,
		Colors: Colors{
			{Slot: "color1", Value: NamedColor{Name: "blue"}},
			{Slot: "color2", Value: RGBColor{R: 255, G: 200, B: 0}},
		},
	}

	text := ClipboardText(clipping)

	// Pasted into a file by hand, the header is only comments.
	for line := range strings.Lines(text) {
		if line == "\n" {
			break
		}

		if !strings.HasPrefix(line, "# ") {
			t.Errorf("header line %q is not a comment", line)
		}
	}

	got, ok := ReadClipboard(strings.ReplaceAll(text, "\n", "\r\n"))
	if !ok {
		t.Fatalf("the clipboard text was not read back:\n%s", text)
	}

	if got.Flag != clipping.Flag || got.File != clipping.File {
		t.Errorf("came from %q in %q, want %q in %q", got.Flag, got.File, clipping.Flag, clipping.File)
	}

	if !reflect.DeepEqual(got.Colors, clipping.Colors) {
		t.Errorf("colours = %#v, want %#v", got.Colors, clipping.Colors)
	}

	if got, want := shape(got.Layers), shape(clipping.Layers); got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}

	if _, ok := got.Layers[0].(*Group).Layers[1].(*ColoredEmblem).Colors[0].Value.(SlotColor); !ok {
		t.Error("the hidden crown lost its reference to the flag's colour")
	}
}

func TestClipboardWithoutColours(t *testing.T) {
	got, ok := ReadClipboard(ClipboardText(Clipping{Layers: []Layer{emblem("Star")}, Flag: "NEW"}))
	if !ok {
		t.Fatal("not read back")
	}

	// Known to have none, which is not the same as not knowing.
	if got.Colors == nil || len(got.Colors) != 0 {
		t.Errorf("colours = %#v, want an empty list", got.Colors)
	}
}

func TestClipboardTakesScriptFromAFile(t *testing.T) {
	layers := "\tcolored_emblem = { # layer \"Star\"\n\t\ttexture = \"ce_star.dds\"\n\t}\n" +
		"\ttextured_emblem = {\n\t\ttexture = \"te_crow.dds\"\n\t}\n"

	got, ok := ReadClipboard(layers)
	if !ok {
		t.Fatal("layers copied out of a file were not read")
	}

	if got.Flag != "" || got.Colors != nil {
		t.Errorf("came from %q with colours %v, want nothing known about where", got.Flag, got.Colors)
	}

	if got, want := shape(got.Layers), "Star te_crow"; got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}

	whole := "ABC = {\n\tpattern = \"pattern_solid.tga\"\n\tcolor1 = \"red\"\n" + layers + "}\n"

	got, ok = ReadClipboard(whole)
	if !ok {
		t.Fatal("a whole coat of arms was not read")
	}

	if got.Flag != "ABC" || len(got.Colors) != 1 || len(got.Layers) != 2 {
		t.Errorf("got %q with %d colours and %d layers, want ABC with 1 and 2", got.Flag, len(got.Colors), len(got.Layers))
	}
}

func TestClipboardRefusesTextWithoutLayers(t *testing.T) {
	for _, text := range []string{
		"",
		"hello world",
		"https://example.com/flag",
		"ABC = {\n\tpattern = \"pattern_solid.tga\"\n}\n",
		"ABC = { colored_emblem = { texture = \"a.dds\" } }\nDEF = { colored_emblem = { texture = \"b.dds\" } }\n",
		clipboardHeader + "\n# from = \"X\"\n\nnot a layer\n",
	} {
		if got, ok := ReadClipboard(text); ok {
			t.Errorf("%q was read as %d layers, want it refused", text, len(got.Layers))
		}
	}
}
