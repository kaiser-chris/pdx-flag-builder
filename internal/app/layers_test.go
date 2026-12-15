//go:build uitest

package app

import (
	"strings"
	"testing"

	"github.com/AllenDang/cimgui-go/imgui"

	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/uitest"
)

// addSquare adds a second ce_square.png layer to the open flag from the
// texture database, in front of the selected layer.
func addSquare(t *testing.T, application *App, driver *uitest.Driver) {
	t.Helper()

	driver.Menu("Databases", windowTextureDatabase)
	driver.ClickItem(rowButton(t, driver, "ce_square.png", labelAddAsLayer))
	application.state.showTextureDatabase = false
	driver.Frames(2)
}

// treeShape writes the open flag's layers as names, as the model's tests do.
func treeShape(layers []pdx.Layer) string {
	parts := make([]string, 0, len(layers))

	for _, layer := range layers {
		part := pdx.DisplayName(layer)
		if layer.Info().Hidden {
			part = "-" + part
		}

		if group, ok := layer.(*pdx.Group); ok {
			part += "[" + treeShape(group.Layers) + "]"
		}

		parts = append(parts, part)
	}

	return strings.Join(parts, " ")
}

func TestTheEyeHidesALayerInThePreview(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	waitForArtwork(t, application, driver, 2)

	if got := pixel(application, 384, 256); !near(got, fixtureGreen) {
		t.Fatalf("centre = %v, want the emblem %v", got, fixtureGreen)
	}

	driver.Click(panelLayers, labelEye)
	driver.Frames(2)

	if !application.state.flag.Layers[0].Info().Hidden {
		t.Fatal("the eye did not hide the layer")
	}

	if got := pixel(application, 384, 256); !near(got, fixtureBlue) {
		t.Errorf("centre = %v with the layer hidden, want the pattern %v", got, fixtureBlue)
	}

	// Hiding is an edit like any other: it is undone, and the flag counts as
	// changed.
	if !application.state.modified {
		t.Error("hiding a layer does not count as a change")
	}

	driver.Shortcut(imgui.ModCtrl, imgui.KeyZ)
	driver.Frames(2)

	if got := pixel(application, 384, 256); !near(got, fixtureGreen) {
		t.Errorf("centre = %v after undo, want the emblem back %v", got, fixtureGreen)
	}
}

func TestGroupRenameAndUngroup(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	flag := application.state.flag

	selectLayer(t, application, driver, 0)
	driver.Click(panelLayers, labelNewGroup)
	driver.Frames(2)

	// A new group has its name typed straight away.
	if !driver.Exists(panelLayers, labelRenameField) {
		t.Fatal("the new group's name is not being typed")
	}

	driver.Type("Crest")
	driver.Press(imgui.KeyEnter)

	if got, want := treeShape(flag.Layers), "Crest[ce_square]"; got != want {
		t.Fatalf("layers = %q, want %q", got, want)
	}

	// Renaming a layer: F2, type, Enter. Escape throws a name away.
	selectLayer(t, application, driver, 0)
	driver.Press(imgui.KeyF2)
	driver.Frames(2)
	driver.Type("Shield crest")
	// The Enter key of the number pad does as the other does.
	driver.Press(imgui.KeyKeypadEnter)

	driver.Press(imgui.KeyF2)
	driver.Frames(2)
	driver.Type("Thrown away")
	driver.Press(imgui.KeyEscape)

	if got, want := treeShape(flag.Layers), "Shield crest[ce_square]"; got != want {
		t.Fatalf("layers = %q after renaming, want %q", got, want)
	}

	driver.Menu(menuLayer, menuUngroup)

	if got, want := treeShape(flag.Layers), "ce_square"; got != want {
		t.Fatalf("layers = %q after ungrouping, want %q", got, want)
	}

	// Each step is undone on its own.
	driver.Menu("Edit", "Undo")

	if got, want := treeShape(application.state.flag.Layers), "Shield crest[ce_square]"; got != want {
		t.Errorf("layers = %q after undoing the ungroup, want %q", got, want)
	}
}

func TestDragALayerIntoAGroup(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")
	addSquare(t, application, driver)

	// The new square is selected, in front; put it into a group of its own.
	driver.Click(panelLayers, labelNewGroup)
	driver.Frames(2)
	driver.Press(imgui.KeyEnter)

	flag := application.state.flag

	if got, want := treeShape(flag.Layers), "ce_square Group[ce_square]"; got != want {
		t.Fatalf("layers = %q, want %q", got, want)
	}

	// The rows read front first: the group, its square, then the square at
	// the back, which is dragged onto the middle of the group's row.
	group := driver.Find(panelLayers, "Group")
	squares := driver.FindAll(panelLayers, "ce_square")
	back := squares[len(squares)-1]

	// The group's name starts further right than the row at the back, past
	// its fold button, so the drag goes across as well as up.
	from, to := back.ClickPoint(), group.ClickPoint()

	driver.Drag(back, to.X-from.X, to.Y-from.Y)

	if got, want := treeShape(flag.Layers), "Group[ce_square ce_square]"; got != want {
		t.Fatalf("layers = %q after the drag, want %q", got, want)
	}

	driver.Shortcut(imgui.ModCtrl, imgui.KeyZ)

	if got, want := treeShape(application.state.flag.Layers), "ce_square Group[ce_square]"; got != want {
		t.Errorf("layers = %q after undoing the drag, want %q", got, want)
	}
}

func TestPastedNamesNeverClash(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	flag := application.state.flag
	flag.Layers[0].Info().Name = "Crown"
	driver.Frames(2)

	selectLayer(t, application, driver, 0)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyC)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)

	if got, want := treeShape(flag.Layers), "Crown Crown copy Crown copy 2"; got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}

	// What was pasted is selected, ready to be moved.
	if got := selectedIndex(application); got != 2 {
		t.Errorf("selected %d, want the last paste at 2", got)
	}
}

func TestPasteIntoAnotherFlagAsksAboutColours(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	// The emblem takes its colour from its flag's second colour, blue in
	// TST_emblem and white in TST_split.
	emblem := application.state.flag.Layers[0].(*pdx.ColoredEmblem)
	emblem.Colors = pdx.Colors{{Slot: "color1", Value: pdx.SlotColor{Slot: "color2"}}}
	application.state.modified = false

	selectLayer(t, application, driver, 0)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyC)

	openFixture(t, application, driver, "TST_split")
	driver.Click(panelLayers, labelBackground)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)
	driver.Frames(2)

	if !driver.Exists("", labelKeepColors) {
		t.Fatal("pasting a layer that takes its flag's colours into another flag did not ask about them")
	}

	driver.Click("", labelKeepColors)

	layers := application.state.flag.Layers
	if len(layers) != 1 {
		t.Fatalf("got %d layers after pasting, want 1", len(layers))
	}

	kept := layers[0].(*pdx.ColoredEmblem)
	if value, ok := kept.Colors[0].Value.(pdx.NamedColor); !ok || value.Name != "blue" {
		t.Errorf("colour = %#v, want the blue it had in TST_emblem", kept.Colors[0].Value)
	}

	// Using this flag's colours keeps the reference to the slot.
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)
	driver.Frames(2)
	driver.Click("", labelUseFlagColors)

	layers = application.state.flag.Layers
	if len(layers) != 2 {
		t.Fatalf("got %d layers after pasting again, want 2", len(layers))
	}

	if _, ok := layers[1].(*pdx.ColoredEmblem).Colors[0].Value.(pdx.SlotColor); !ok {
		t.Errorf("colour = %#v, want it to keep referring to the slot", layers[1].(*pdx.ColoredEmblem).Colors[0].Value)
	}

	// The emblem of the flag it came from is untouched.
	if _, ok := emblem.Colors[0].Value.(pdx.SlotColor); !ok {
		t.Error("pasting changed the layer that was copied")
	}
}

func TestGroupsNamesAndHiddenLayersAreSavedAndReadBack(t *testing.T) {
	application, driver := startApp(t)
	openFixture(t, application, driver, "TST_emblem")

	selectLayer(t, application, driver, 0)
	driver.Click(panelLayers, labelNewGroup)
	driver.Frames(2)
	driver.Type("Crest")
	driver.Press(imgui.KeyEnter)

	// Hide the square inside the group.
	driver.ClickItem(driver.FindAll(panelLayers, labelEye)[1])

	if got, want := treeShape(application.state.flag.Layers), "Crest[-ce_square]"; got != want {
		t.Fatalf("layers = %q, want %q", got, want)
	}

	driver.Shortcut(imgui.ModCtrl, imgui.KeyS)

	saved := readText(t, fixtureFile(application))

	for _, want := range []string{"\t# group \"Crest\" {\n", "\t# colored_emblem = {\n", "\t# } group \"Crest\"\n"} {
		if !strings.Contains(saved, want) {
			t.Errorf("the file does not hold %q:\n%s", want, saved)
		}
	}

	driver.WaitFor("the folders to be read again", func() bool { return !application.state.library.loading })
	driver.Frame()

	openFixture(t, application, driver, "TST_emblem")

	if got, want := treeShape(application.state.flag.Layers), "Crest[-ce_square]"; got != want {
		t.Errorf("layers read back = %q, want %q", got, want)
	}
}

// keepClipboard puts the system clipboard back as it was once the test is
// done, since the tests use the real one. It needs the interface started.
func keepClipboard(t *testing.T) {
	t.Helper()

	previous := imgui.ClipboardText()
	t.Cleanup(func() { imgui.SetClipboardText(previous) })
}

func TestPasteLayersCopiedInAnotherInstance(t *testing.T) {
	application, driver := startApp(t)
	keepClipboard(t)
	openFixture(t, application, driver, "TST_split")

	// What another instance puts on the clipboard when a group is copied from
	// a flag this one has never seen.
	star := &pdx.ColoredEmblem{
		LayerInfo: pdx.LayerInfo{Name: "Star"},
		Texture:   "ce_square.png",
		Colors:    pdx.Colors{{Slot: "color1", Value: pdx.SlotColor{Slot: "color2"}}},
	}

	imgui.SetClipboardText(pdx.ClipboardText(pdx.Clipping{
		Layers: []pdx.Layer{&pdx.Group{LayerInfo: pdx.LayerInfo{Name: "Crest"}, Layers: []pdx.Layer{star}}},
		Flag:   "OTHER",
		File:   "C:/elsewhere/other.txt",
		Colors: pdx.Colors{{Slot: "color2", Value: pdx.NamedColor{Name: "green"}}},
	}))

	driver.Click(panelLayers, labelBackground)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)
	driver.Frames(2)

	if !driver.Exists("", labelKeepColors) {
		t.Fatal("pasting layers from another flag that take its colours did not ask about them")
	}

	driver.Click("", labelKeepColors)

	if got, want := treeShape(application.state.flag.Layers), "Crest[Star]"; got != want {
		t.Fatalf("layers = %q, want %q", got, want)
	}

	pasted := application.state.flag.Layers[0].(*pdx.Group).Layers[0].(*pdx.ColoredEmblem)
	if value, ok := pasted.Colors[0].Value.(pdx.NamedColor); !ok || value.Name != "green" {
		t.Errorf("colour = %#v, want the green it had in the other flag", pasted.Colors[0].Value)
	}

	// Copying here and pasting again pastes what was copied here.
	driver.Shortcut(imgui.ModCtrl, imgui.KeyC)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)

	if got, want := treeShape(application.state.flag.Layers), "Crest[Star] Crest copy[Star]"; got != want {
		t.Errorf("layers = %q after copying and pasting here, want %q", got, want)
	}
}

func TestPasteLayersCopiedOutOfAFile(t *testing.T) {
	application, driver := startApp(t)
	keepClipboard(t)
	openFixture(t, application, driver, "TST_split")

	imgui.SetClipboardText("\tcolored_emblem = {\r\n\t\ttexture = \"ce_square.png\"\r\n\t\tcolor1 = color2\r\n\t}\r\n")

	driver.Click(panelLayers, labelBackground)
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)
	driver.Frames(2)

	// Script from a file says nothing about the colours it meant, so there is
	// nothing to ask: it takes this flag's.
	if driver.Exists("", labelKeepColors) {
		t.Error("pasting script from a file asked about colours it cannot know")
	}

	if got, want := treeShape(application.state.flag.Layers), "ce_square"; got != want {
		t.Errorf("layers = %q, want %q", got, want)
	}

	// Text that is not layers pastes nothing.
	imgui.SetClipboardText("just some words")
	driver.Shortcut(imgui.ModCtrl, imgui.KeyV)

	if got := len(application.state.flag.Layers); got != 2 {
		t.Errorf("got %d layers, want the layers pasted last pasted again", got)
	}
}
