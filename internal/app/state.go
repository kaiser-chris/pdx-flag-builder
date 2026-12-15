package app

import (
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/config"
	"github.com/kaiser-chris/pdx-flag-builder-go/internal/pdx"
)

// Panel and window titles.
//
// Dear ImGui identifies a window by its title and the saved docking layout
// refers to the same strings, so renaming one of these drops the user's stored
// position for that panel.
const (
	panelPreview  = "Flag Preview"
	panelLayers   = "Layers"
	panelSelected = "Selected Layer"

	windowSettings        = "Settings"
	windowFlagDatabase    = "Flag Database"
	windowTextureDatabase = "Texture Database"

	popupAbout   = "About"
	popupDiscard = "Unsaved Changes"
	popupRename  = "Save Under a New Name"
	popupPicker  = "Choose###picker"

	popupPasteColors = "Paste Into Another Flag"
)

// noLayer is what a picker is given for a layer that does not exist yet.
var noLayer pdx.Path

// databaseEntry is one row of the settings window's folder table. The settings
// window edits these copies and only writes them back when the user saves, so
// abandoning an edit cannot corrupt the stored configuration.
type databaseEntry struct {
	Name string
	Path string
}

// state is everything the interface remembers between frames that is not worth
// persisting to disk.
type state struct {
	// Panels that live in the docking layout.
	showLayers   bool
	showSelected bool

	// Windows that float above it.
	showSettings        bool
	showFlagDatabase    bool
	showTextureDatabase bool

	// focusedWindow is the closable window the user touched most recently.
	// Escape closes that one, matching how the Odin version unstacked windows.
	focusedWindow string

	// layoutBuilt tracks whether the default docking layout has been applied.
	// It starts true when a saved layout exists so that a user's arrangement is
	// not overwritten on startup.
	layoutBuilt bool

	// Settings window buffers.
	interfaceScale float32
	databases      []databaseEntry

	// Everything read from the configured folders.
	library library

	// The two database windows, and the rows their search boxes match.
	flagSearch    string
	flagRows      filteredRows
	textureSearch string
	textureRows   filteredRows

	// textureCategory narrows the textures down to the emblems of one
	// category, or empty for all of them.
	textureCategory string

	// flag is the coat of arms open in the editor, a copy of the one in the
	// database so that editing it leaves the database alone.
	flag *pdx.Flag

	// layers is what the layer list has selected, renamed, dragged and
	// copied.
	layers layerState

	// selectedPlacement is the placement of the selected layer that the arrow
	// keys move while the flag preview has focus. nudging is set while one of
	// them is held, which keeps a held key to a single undo step.
	selectedPlacement int
	nudging           bool

	// lockPosition and lockScale tie the two halves of those fields together,
	// so that changing one changes the other by the same amount. They are a
	// way of working rather than anything about the flag, so they are kept
	// here and hold for whatever is being edited.
	lockPosition bool
	lockScale    bool

	// history is the undo stack of the open flag, and modified says whether
	// it has changes that have not been saved.
	history  history
	modified bool

	// pending is an action waiting until the user has decided what happens to
	// the unsaved changes it would throw away.
	pending *pendingAction

	// popup is a modal to open at the top of the next frame. Dear ImGui ties a
	// popup to the id stack it was opened from, so opening one from inside a
	// menu would leave it unreachable from the top level where it is drawn.
	popup string

	// picker chooses a texture or a coat of arms for the editor.
	picker picker

	// colorSearch is the search field of the named colour picker.
	colorSearch string

	// dialog is the file dialog that is open, if one is.
	dialog *pendingDialog

	// export is an image export waiting for the textures it needs.
	export *imageExport

	// statusAfterLoad replaces the summary the next read of the folders would
	// put in the status bar, for a read that follows something more worth
	// reporting, such as a save.
	statusAfterLoad string

	// popupWasOpen records whether a popup or a modal was open as the frame
	// began, which decides who a press of Escape was meant for.
	popupWasOpen bool

	// status is the message shown in the status bar.
	status string
}

func newState(settings *config.Settings) state {
	current := state{
		showLayers:   true,
		showSelected: true,
		status:       "Ready",
	}

	current.loadFrom(settings)

	return current
}

// loadFrom resets the settings window buffers to the stored configuration.
func (s *state) loadFrom(settings *config.Settings) {
	s.interfaceScale = settings.InterfaceScale

	s.databases = make([]databaseEntry, 0, len(settings.Databases))
	for _, database := range settings.Databases {
		s.databases = append(s.databases, databaseEntry{Name: database.Name, Path: database.Path})
	}
}

// selectedLayerValue returns the layer the Selected Layer panel edits: the
// first one selected.
func (s *state) selectedLayerValue() (pdx.Layer, bool) {
	at, ok := s.layers.first()
	if s.flag == nil || !ok {
		return nil, false
	}

	return pdx.At(s.flag.Layers, at)
}
