package pdx

import (
	"image/color"

	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
)

// The colours of a coat of arms are the parser library's, so that the editor
// works on the same values the files were read into.
//
// A colour slot holds a named colour, a reference to another slot, a literal
// colour in either spelling, or a random pick from a list, and resolving one
// needs the named colours of the folders and the slots it may refer back to.
// None of that is particular to this editor.
type (
	// ColorValue is one of the ways a colour slot can be filled in.
	ColorValue = coatofarms.ColorValue

	// NamedColor refers to a colour from the game's named colour files.
	NamedColor = coatofarms.NamedColor

	// SlotColor refers to another colour slot.
	SlotColor = coatofarms.SlotColor

	// RGBColor is a literal colour.
	RGBColor = coatofarms.RGBColor

	// HSVColor is a literal colour in hue, saturation and value.
	HSVColor = coatofarms.HSVColor

	// ListColor picks a colour at random from a named list.
	ListColor = coatofarms.ListColor

	// Color is a colour slot and what fills it.
	Color = coatofarms.Color

	// Colors is the ordered set of colour slots of a flag or a layer.
	Colors = coatofarms.Colors

	// Palette maps the names from the game's named colour files to colours.
	Palette = coatofarms.Palette
)

// Fallback is what a colour resolves to when it cannot be worked out.
var Fallback = coatofarms.FallbackColor

// SlotIndex returns the position of a colour slot, so that color1 is 0. It
// returns minus one for anything that is not a slot name.
func SlotIndex(slot string) int {
	return coatofarms.ColorSlotIndex(slot)
}

// HSVToRGB converts a hue in degrees and a saturation and value between zero
// and one into a colour.
func HSVToRGB(hue, saturation, value float64) color.RGBA {
	return coatofarms.HSVToRGB(hue, saturation, value)
}

// RGBToHSV is the inverse of HSVToRGB: hue in degrees, saturation and value
// between zero and one.
func RGBToHSV(value color.RGBA) (hue, saturation, brightness float64) {
	return coatofarms.RGBToHSV(value)
}
