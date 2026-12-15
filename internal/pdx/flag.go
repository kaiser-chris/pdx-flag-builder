// Package pdx holds the coat of arms model the editor works on.
//
// A coat of arms is a pattern with a stack of layers drawn over it. Layers
// and the flag itself carry numbered colour slots, and a layer can refer back
// to a slot of the flag it belongs to, so colours are only resolved once
// everything has been read.
//
// The files themselves are read by the pdx-parser-go library, which knows the
// script language and how the games combine a game with its mods.
// FromCoatOfArms turns what it read into the model here; Script and Merge
// write a flag back out.
package pdx

import (
	"fmt"

	"github.com/kaiser-chris/pdx-parser-go/victoria3"
)

// The canvas a flag is composed on. Positions and scales in the script are
// fractions of it.
const (
	CanvasWidth  = victoria3.CanvasWidth
	CanvasHeight = victoria3.CanvasHeight
)

// Defaults for the parts of an instance a file leaves out.
var (
	DefaultPosition = Vec2{X: 0.5, Y: 0.5}
	DefaultScale    = Vec2{X: 1, Y: 1}
	DefaultOffset   = Vec2{}
)

// Vec2 is a position or a scale, in fractions of the canvas.
type Vec2 struct {
	X, Y float32
}

// Origin records where a flag was read from, so that the interface can show it
// and the exporter can write it back to the right file.
type Origin struct {
	// Database is the name of the configured folder the flag came from.
	Database string

	// File is the file name on its own, Path the whole path.
	File string
	Path string

	// Key is the name the definition was read under. The editor can rename
	// the flag, so this is what still finds the definition in its file.
	Key string

	// Line is where the definition started.
	Line int
}

// Flag is one coat of arms: a pattern with layers drawn over it.
type Flag struct {
	// Name is the key the coat of arms was defined under, which is also how
	// sub flags refer to it.
	Name string

	// Pattern is the file name of the background texture. It may be empty.
	Pattern string

	// Colors are the slots the pattern is recoloured with, and the slots a
	// layer can refer back to.
	Colors Colors

	Layers []Layer

	Origin Origin
}

// Layer is one entry in a flag's stack of layers: a *ColoredEmblem, a
// *TexturedEmblem, a *SubFlag, a *Group of further layers, or an *Unreadable
// layer that was commented out and could not be read back.
//
// The stack is a tree in the order it is drawn in: the first layer is drawn
// first, at the back, and a group's layers are drawn where the group stands.
//
// Layers are pointers so that the editor can change one where it sits. Clone
// copies them, so a cloned flag never shares a layer with the original.
type Layer interface {
	// InstanceCount is how many placements the file gives the layer.
	InstanceCount() int

	// Info is what the editor knows about the layer that the game does not:
	// its name and whether it is hidden.
	Info() *LayerInfo

	layer()
}

// LayerInfo is what a layer carries for the editor's sake. The game has no
// place for it, so it is written as comments, which the game skips: the name
// after the layer's opening brace, and a hidden layer commented out whole.
type LayerInfo struct {
	// Name is what the layer list calls the layer. Empty means unnamed, and
	// the list falls back to what the layer draws; see DisplayName.
	Name string

	// Hidden layers are not drawn, here or in the game.
	Hidden bool

	// PlacementsFolded is whether the layer list folds away the placements
	// listed under the layer. Like a group's Collapsed it is the editor's
	// view of the layer, and is not written.
	PlacementsFolded bool
}

// Info returns the layer's editor information, for the types that embed it.
func (i *LayerInfo) Info() *LayerInfo { return i }

// Group gathers layers under one name, so that they can be hidden, moved and
// copied together. The game knows nothing of groups: a group's layers are
// written where it stands, between two comments that mark where it begins and
// ends.
type Group struct {
	LayerInfo

	Layers []Layer

	// Collapsed is whether the layer list folds the group away. It is the
	// editor's view of the group rather than part of the flag, so it is
	// neither written nor undone.
	Collapsed bool
}

// Unreadable is a commented out layer that could not be read back, as when a
// hand edit broke it. It keeps the text exactly as it was written, so that
// saving the flag does not lose it, and it stays hidden, since there is
// nothing to draw.
type Unreadable struct {
	LayerInfo

	// Text is the commented out lines as they were written, without their
	// line breaks' ends.
	Text []string

	// Reason says what was wrong with it.
	Reason string
}

// ColoredEmblem is an emblem whose texture is recoloured through the flag's
// colour slots.
type ColoredEmblem struct {
	LayerInfo

	Texture string

	// Colors are the emblem's own slots. A slot may refer back to a slot of
	// the flag the emblem belongs to.
	Colors Colors

	// Mask restricts the emblem to the part of the pattern matching one of the
	// pattern's colours. Zero means the emblem is not masked.
	Mask int

	Instances []Instance
}

// TexturedEmblem is an emblem drawn as it is, without recolouring.
type TexturedEmblem struct {
	LayerInfo

	Texture string

	// Mask restricts the emblem to the part of the pattern matching one of the
	// pattern's colours, as it does for a coloured emblem. Zero means the
	// emblem is not masked.
	Mask int

	Instances []Instance
}

// SubFlag draws another coat of arms as a layer of this one.
type SubFlag struct {
	LayerInfo

	// Parent is the name of the coat of arms to draw.
	Parent string

	// Colors are handed to that coat of arms in place of its own, so that the
	// same one can be drawn in the colours of whichever flag it is part of. A
	// slot may refer back to a colour of this flag.
	Colors Colors

	Instances []SubInstance
}

func (*ColoredEmblem) layer()  {}
func (*TexturedEmblem) layer() {}
func (*SubFlag) layer()        {}
func (*Group) layer()          {}
func (*Unreadable) layer()     {}

func (l *ColoredEmblem) InstanceCount() int  { return len(l.Instances) }
func (l *TexturedEmblem) InstanceCount() int { return len(l.Instances) }
func (l *SubFlag) InstanceCount() int        { return len(l.Instances) }
func (*Group) InstanceCount() int            { return 0 }
func (*Unreadable) InstanceCount() int       { return 0 }

// Instance is one placement of an emblem on the flag.
type Instance struct {
	// Name is what the layer list calls the placement, written as a comment
	// the way a layer's name is. Empty means unnamed; see PlacementName.
	Name string

	Position Vec2
	Scale    Vec2

	// Rotation is in degrees, clockwise.
	Rotation float32

	// Depth moves the placement behind others: the games draw every
	// placement of a coat of arms from the deepest to the shallowest, and
	// those of the same depth in the order they are written. Zero, which is
	// what a file that gives none means, is the front. Crusader Kings 3's
	// files rely on it; those of the other games leave it out.
	Depth float32
}

// SubInstance is one placement of a sub flag. Sub flags are positioned by an
// offset rather than by a centre point.
type SubInstance struct {
	// Name is what the layer list calls the placement, as for an Instance.
	Name string

	Scale  Vec2
	Offset Vec2
}

// NewInstance returns an instance with the defaults a file leaves out.
func NewInstance() Instance {
	return Instance{Position: DefaultPosition, Scale: DefaultScale}
}

// NewSubInstance returns a sub flag instance with the defaults a file leaves out.
func NewSubInstance() SubInstance {
	return SubInstance{Scale: DefaultScale, Offset: DefaultOffset}
}

// Placements returns where an emblem is drawn.
//
// An emblem without any instance is drawn once at the default position and
// scale, which is how the games read it. Keeping the stored list empty rather
// than filling in that default means writing the flag back out does not invent
// an instance the author never wrote.
func Placements(instances []Instance) []Instance {
	if len(instances) == 0 {
		return []Instance{NewInstance()}
	}

	return instances
}

// SubPlacements is Placements for sub flags.
func SubPlacements(instances []SubInstance) []SubInstance {
	if len(instances) == 0 {
		return []SubInstance{NewSubInstance()}
	}

	return instances
}

// Texture returns the texture a layer draws, and whether it has one. A sub flag
// draws another coat of arms instead, so it has none.
func Texture(layer Layer) (string, bool) {
	switch typed := layer.(type) {
	case *ColoredEmblem:
		return typed.Texture, true
	case *TexturedEmblem:
		return typed.Texture, true
	}

	return "", false
}

// Clone returns a deep copy.
//
// The flag open in the editor is a copy of the one that was read from disk, so
// that editing it does not change what the database still shows. Colour values
// are immutable, so only the slices need copying.
func (f Flag) Clone() Flag {
	clone := f
	clone.Colors = append(Colors(nil), f.Colors...)

	clone.Layers = make([]Layer, 0, len(f.Layers))
	clone.Layers = append(clone.Layers, CloneLayers(f.Layers)...)

	return clone
}

// CloneLayer copies a layer, including the slices it holds, so that the copy
// can be edited without touching the one it came from.
func CloneLayer(layer Layer) Layer {
	switch typed := layer.(type) {
	case *ColoredEmblem:
		clone := *typed
		clone.Colors = append(Colors(nil), typed.Colors...)
		clone.Instances = append([]Instance(nil), typed.Instances...)

		return &clone

	case *TexturedEmblem:
		clone := *typed
		clone.Instances = append([]Instance(nil), typed.Instances...)

		return &clone

	case *SubFlag:
		clone := *typed
		clone.Colors = append(Colors(nil), typed.Colors...)
		clone.Instances = append([]SubInstance(nil), typed.Instances...)

		return &clone

	case *Group:
		clone := *typed
		clone.Layers = CloneLayers(typed.Layers)

		return &clone

	case *Unreadable:
		clone := *typed
		clone.Text = append([]string(nil), typed.Text...)

		return &clone
	}

	return layer
}

// CloneLayers copies a list of layers with everything in it.
func CloneLayers(layers []Layer) []Layer {
	if layers == nil {
		return nil
	}

	clones := make([]Layer, 0, len(layers))
	for _, layer := range layers {
		clones = append(clones, CloneLayer(layer))
	}

	return clones
}

// PlacementName is what the layer list calls a placement: its name, or for
// one without a name, its number, counted from one.
func PlacementName(name string, index int) string {
	if name != "" {
		return name
	}

	return fmt.Sprintf("Placement %d", index+1)
}

// PlacementNames are the names of a layer's placements, in order, and nil for
// a layer that has no placements of its own.
func PlacementNames(layer Layer) []string {
	var names []string

	switch typed := layer.(type) {
	case *ColoredEmblem:
		for _, instance := range typed.Instances {
			names = append(names, instance.Name)
		}

	case *TexturedEmblem:
		for _, instance := range typed.Instances {
			names = append(names, instance.Name)
		}

	case *SubFlag:
		for _, instance := range typed.Instances {
			names = append(names, instance.Name)
		}
	}

	return names
}

// SetPlacementName names one placement of a layer, and reports whether the
// layer has that placement.
func SetPlacementName(layer Layer, index int, name string) bool {
	switch typed := layer.(type) {
	case *ColoredEmblem:
		if index >= 0 && index < len(typed.Instances) {
			typed.Instances[index].Name = name

			return true
		}

	case *TexturedEmblem:
		if index >= 0 && index < len(typed.Instances) {
			typed.Instances[index].Name = name

			return true
		}

	case *SubFlag:
		if index >= 0 && index < len(typed.Instances) {
			typed.Instances[index].Name = name

			return true
		}
	}

	return false
}
