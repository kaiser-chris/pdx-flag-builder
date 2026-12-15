package pdx

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

// The keys and tags the writer spells a coat of arms with. The reader knows
// them too, in the parser library; they are repeated here because what this
// writes is a layout of its own, not a copy of what was read.
const (
	keyPattern        = "pattern"
	keyColoredEmblem  = "colored_emblem"
	keyTexturedEmblem = "textured_emblem"
	keySub            = "sub"
	keyTexture        = "texture"
	keyParent         = "parent"
	keyInstance       = "instance"
	keyMask           = "mask"
	keyPosition       = "position"
	keyScale          = "scale"
	keyRotation       = "rotation"
	keyOffset         = "offset"
	keyDepth          = "depth"

	tagRGB    = "rgb"
	tagHSV360 = "hsv360"
	tagList   = "list"
)

// Script writes a coat of arms as script, laid out the way the games' own
// files lay one out: the pattern and the colours first, then one block per
// layer, and in it one block per placement. lineBreak is "\n" or "\r\n", to
// match the file the script goes into.
//
// What the file spelled with variables or expressions is written as the
// numbers they came to, since that is all that is left of them once read.
func Script(flag Flag, lineBreak string) string {
	w := &writer{lineBreak: lineBreak}

	w.line(0, flag.Name+" = {")

	if flag.Pattern != "" {
		w.line(1, keyPattern+" = "+quote(flag.Pattern))
	}

	w.colors(1, flag.Colors)
	w.layers(flag.Layers, false, false)

	w.text.WriteString("}")

	return w.text.String()
}

// The words of the comments the editor keeps its own information in. The
// game skips comments; ReadLayout reads these back.
const (
	markLayer  = "layer"
	markGroup  = "group"
	markHidden = "hidden"

	markInstance = "instance"
)

type writer struct {
	text      strings.Builder
	lineBreak string

	// commented is set while a hidden layer is written: its lines are
	// commented out, which is what keeps the game from drawing it.
	commented bool
}

func (w *writer) line(depth int, text string) {
	if w.commented && depth > 0 {
		// The comment mark goes where the line would start, and the line
		// keeps its own indentation after it, so that the block still reads
		// as one.
		w.text.WriteString("\t# ")
		w.text.WriteString(strings.Repeat("\t", depth-1))
	} else {
		w.text.WriteString(strings.Repeat("\t", depth))
	}

	w.text.WriteString(text)
	w.text.WriteString(w.lineBreak)
}

func (w *writer) blank() {
	w.text.WriteString(w.lineBreak)
}

// layers writes a list of layers in the order they are drawn in. A group is
// written as its layers between two comments that mark where it begins and
// ends, and inside a hidden group every layer is commented out. The first
// layer of a group follows its opening comment without a blank line, which
// keeps the two together.
func (w *writer) layers(layers []Layer, inGroup, groupHidden bool) {
	for index, layer := range layers {
		if index > 0 || !inGroup {
			w.blank()
		}

		if group, ok := layer.(*Group); ok {
			w.line(1, groupOpening(group))
			w.layers(group.Layers, true, groupHidden || group.Hidden)
			w.line(1, groupClosing(group))

			continue
		}

		if unreadable, ok := layer.(*Unreadable); ok {
			// Written back exactly as it was read, since nothing in it
			// could be understood well enough to write it any other way.
			for _, text := range unreadable.Text {
				w.text.WriteString(text)
				w.text.WriteString(w.lineBreak)
			}

			continue
		}

		info := layer.Info()

		// A layer hidden by its group is commented out with it, and needs to
		// say that it is hidden of its own accord too, or showing the group
		// again would bring it back with the rest.
		comment := layerComment(info.Name, groupHidden && info.Hidden)
		w.commented = groupHidden || info.Hidden

		switch typed := layer.(type) {
		case *ColoredEmblem:
			w.coloredEmblem(typed, comment)
		case *TexturedEmblem:
			w.texturedEmblem(typed, comment)
		case *SubFlag:
			w.subFlag(typed, comment)
		}

		w.commented = false
	}
}

// layerComment is the comment after a layer's opening brace: its name, and
// whether it is hidden when the group around it hides it anyway. A layer with
// neither gets none.
func layerComment(name string, hidden bool) string {
	if name == "" && !hidden {
		return ""
	}

	comment := " # " + markLayer

	if name != "" {
		comment += " " + quote(name)
	}

	if hidden {
		comment += " " + markHidden
	}

	return comment
}

// instanceComment is the comment after a placement's opening brace: its name,
// or nothing for a placement without one.
func instanceComment(name string) string {
	if name == "" {
		return ""
	}

	return " # " + markInstance + " " + quote(name)
}

func groupOpening(group *Group) string {
	text := "# " + markGroup

	if group.Name != "" {
		text += " " + quote(group.Name)
	}

	if group.Hidden {
		text += " " + markHidden
	}

	return text + " {"
}

func groupClosing(group *Group) string {
	text := "# } " + markGroup

	if group.Name != "" {
		text += " " + quote(group.Name)
	}

	return text
}

func (w *writer) coloredEmblem(emblem *ColoredEmblem, comment string) {
	w.line(1, keyColoredEmblem+" = {"+comment)
	w.line(2, keyTexture+" = "+quote(emblem.Texture))
	w.colors(2, emblem.Colors)
	w.mask(emblem.Mask)
	w.instances(emblem.Instances)
	w.line(1, "}")
}

func (w *writer) texturedEmblem(emblem *TexturedEmblem, comment string) {
	w.line(1, keyTexturedEmblem+" = {"+comment)
	w.line(2, keyTexture+" = "+quote(emblem.Texture))
	w.mask(emblem.Mask)
	w.instances(emblem.Instances)
	w.line(1, "}")
}

// mask writes which of the pattern's colours an emblem is restricted to. The
// files leave it out for an emblem that is not masked.
func (w *writer) mask(mask int) {
	if mask > 0 {
		w.line(2, fmt.Sprintf("%s = { %d }", keyMask, mask))
	}
}

func (w *writer) subFlag(sub *SubFlag, comment string) {
	w.line(1, keySub+" = {"+comment)
	w.line(2, keyParent+" = "+quote(sub.Parent))
	w.colors(2, sub.Colors)

	for _, instance := range sub.Instances {
		w.line(2, keyInstance+" = {"+instanceComment(instance.Name))
		w.line(3, keyOffset+" = "+vector(instance.Offset))
		w.line(3, keyScale+" = "+vector(instance.Scale))
		w.line(2, "}")
	}

	w.line(1, "}")
}

// instances writes an emblem's placements, one block each with an attribute
// per line. A rotation or a depth of zero is left out, as the games' files do;
// position and scale are always written, so that a reader of the file does
// not have to know the defaults.
func (w *writer) instances(instances []Instance) {
	for _, instance := range instances {
		w.line(2, keyInstance+" = {"+instanceComment(instance.Name))
		w.line(3, keyPosition+" = "+vector(instance.Position))
		w.line(3, keyScale+" = "+vector(instance.Scale))

		if instance.Rotation != 0 {
			w.line(3, keyRotation+" = "+number(instance.Rotation))
		}

		if instance.Depth != 0 {
			w.line(3, keyDepth+" = "+number(instance.Depth))
		}

		w.line(2, "}")
	}
}

// colors writes colour slots in the order of their numbers, whatever order
// they were added in.
func (w *writer) colors(depth int, colors Colors) {
	sorted := slices.Clone(colors)
	slices.SortStableFunc(sorted, func(first, second Color) int {
		return cmp.Compare(SlotIndex(first.Slot), SlotIndex(second.Slot))
	})

	for _, color := range sorted {
		if text, ok := colorScript(color.Value); ok {
			w.line(depth, color.Slot+" = "+text)
		}
	}
}

// colorScript spells a colour value the way the files do.
func colorScript(value ColorValue) (string, bool) {
	switch typed := value.(type) {
	case NamedColor:
		return quote(typed.Name), true

	case SlotColor:
		// Unquoted, which is what makes it a reference to the slot rather
		// than a colour of that name.
		return typed.Slot, true

	case RGBColor:
		return fmt.Sprintf("%s { %d %d %d }", tagRGB, typed.R, typed.G, typed.B), true

	case HSVColor:
		// hsv360 is the spelling a person can read: degrees and percentages.
		return fmt.Sprintf("%s { %s %s %s }", tagHSV360,
			number(typed.H), number(typed.S*100), number(typed.V*100)), true

	case ListColor:
		return tagList + " " + quote(typed.List), true
	}

	return "", false
}

func vector(value Vec2) string {
	return "{ " + number(value.X) + " " + number(value.Y) + " }"
}

// numberDecimals is how many decimals a number is written with at most: a
// ten thousandth of the canvas is well under a pixel.
const numberDecimals = 4

// number writes a number as short as it can be: 0.5 rather than 0.500000.
func number[T float32 | float64](value T) string {
	scale := math.Pow(10, numberDecimals)
	rounded := math.Round(float64(value)*scale) / scale

	if rounded == 0 {
		// Rounding a small negative number leaves minus zero behind.
		rounded = 0
	}

	return strconv.FormatFloat(rounded, 'f', -1, 64)
}

// quote writes a string in the quotes the files put around names.
func quote(text string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(text)

	return `"` + escaped + `"`
}
