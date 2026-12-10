package pdx

import "slices"

// Edits the editor makes to a coat of arms. They are plain functions over the
// model so that they can be tested without an interface, and the interface
// only decides when to call them.

// Limits the editor keeps values within. They match the ranges the Odin
// version offered, which are wide enough for everything the games ship.
const (
	MinPosition = -2
	MaxPosition = 3
	MinScale    = -3
	MaxScale    = 3
	MaxRotation = 360
	MaxMask     = 3

	// MaxDepth is as deep as a placement can be put. Crusader Kings 3's own
	// files go to about a dozen, one step for each placement.
	MaxDepth = 100
)

// MoveItem moves the element at index by delta places, clamped to the ends of
// the slice. It returns the element's new index, and whether it moved at all.
func MoveItem[T any](items []T, index, delta int) (int, bool) {
	if index < 0 || index >= len(items) {
		return index, false
	}

	target := min(max(index+delta, 0), len(items)-1)
	if target == index {
		return index, false
	}

	moved := items[index]

	if target < index {
		copy(items[target+1:index+1], items[target:index])
	} else {
		copy(items[index:target], items[index+1:target+1])
	}

	items[target] = moved

	return target, true
}

// RemoveItem removes the element at index, keeping the order of the rest.
func RemoveItem[T any](items []T, index int) []T {
	if index < 0 || index >= len(items) {
		return items
	}

	return append(items[:index], items[index+1:]...)
}

// RemoveColor empties a colour slot. It reports whether the slot was filled.
//
// Colours are the parser library's type, which is why this is a function
// rather than a method on them.
func RemoveColor(colors *Colors, slot string) bool {
	for index, color := range *colors {
		if color.Slot == slot {
			*colors = RemoveItem(*colors, index)

			return true
		}
	}

	return false
}

// NewColoredEmblem is a coloured emblem as the editor adds one.
//
// It has no colours: a layer that was just added has said nothing about its
// colours yet, so it shows the marker colours its texture is painted in until
// a slot is filled in, and nothing is written to the file that the author did
// not ask for.
func NewColoredEmblem(texture string) *ColoredEmblem {
	return &ColoredEmblem{Texture: texture}
}

// NewTexturedEmblem is a textured emblem as the editor adds one.
func NewTexturedEmblem(texture string) *TexturedEmblem {
	return &TexturedEmblem{Texture: texture}
}

// NewSubFlag is a sub flag layer as the editor adds one.
func NewSubFlag(parent string) *SubFlag {
	return &SubFlag{Parent: parent}
}

// UsesFlagColors reports whether any of the layers depends on the flag it is
// part of: a colour slot that refers back to one of the flag's colours, or a
// mask, which picks out one of the colours of the flag's pattern. Such layers
// look different in another flag.
func UsesFlagColors(layers []Layer) bool {
	uses := false

	Walk(layers, func(_ Path, layer Layer, _ bool) {
		switch typed := layer.(type) {
		case *ColoredEmblem:
			uses = uses || refersToSlots(typed.Colors) || typed.Mask > 0
		case *TexturedEmblem:
			uses = uses || typed.Mask > 0
		case *SubFlag:
			uses = uses || refersToSlots(typed.Colors)
		}
	})

	return uses
}

func refersToSlots(colors Colors) bool {
	for _, color := range colors {
		if _, ok := color.Value.(SlotColor); ok {
			return true
		}
	}

	return false
}

// KeepFlagColors writes the colours the layers took from the flag they came
// from into the layers themselves, so that they keep their colours in
// another flag. A slot the flag did not fill is left referring to the slot.
// Masks are left alone: they pick out a part of whichever pattern the layer
// is drawn over, and there is no colour to keep.
func KeepFlagColors(layers []Layer, from Colors) {
	Walk(layers, func(_ Path, layer Layer, _ bool) {
		switch typed := layer.(type) {
		case *ColoredEmblem:
			typed.Colors = resolveSlots(typed.Colors, from)
		case *SubFlag:
			typed.Colors = resolveSlots(typed.Colors, from)
		}
	})
}

func resolveSlots(colors, from Colors) Colors {
	resolved := slices.Clone(colors)

	for index, color := range resolved {
		value := color.Value

		// A flag's slot may itself refer to another of its slots; a handful of
		// steps is more than any file takes, and stops a loop.
		for range len(from) + 1 {
			slot, ok := value.(SlotColor)
			if !ok {
				break
			}

			target, found := from.Get(slot.Slot)
			if !found {
				break
			}

			value = target.Value
		}

		resolved[index].Value = value
	}

	return resolved
}
