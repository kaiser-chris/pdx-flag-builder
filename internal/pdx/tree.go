package pdx

import (
	"path"
	"slices"
	"strconv"
	"strings"
)

// The layers of a flag form a tree, since a group holds layers of its own.
// These functions find, add, remove and move layers in it. They are plain
// functions over the model so that they can be tested without an interface.

// Path addresses a layer in the tree: the index in the flag's own list, then
// the index in that group's list, and so on down. Indices count in the order
// the layers are drawn in, so the first is at the back.
type Path []int

// Parent is the path of the group holding the layer, or the empty path for a
// layer of the flag itself.
func (p Path) Parent() Path {
	if len(p) == 0 {
		return nil
	}

	return slices.Clone(p[:len(p)-1])
}

// Last is the layer's index in the list holding it.
func (p Path) Last() int {
	if len(p) == 0 {
		return -1
	}

	return p[len(p)-1]
}

// Equal reports whether two paths address the same place.
func (p Path) Equal(other Path) bool {
	return slices.Equal(p, other)
}

// Contains reports whether other is p itself or a layer somewhere inside it.
func (p Path) Contains(other Path) bool {
	return len(other) >= len(p) && slices.Equal(p, other[:len(p)])
}

// Child is the path of the layer at index in the group p addresses.
func (p Path) Child(index int) Path {
	return append(slices.Clone(p), index)
}

// String writes the path for messages and test failures.
func (p Path) String() string {
	parts := make([]string, len(p))
	for index, step := range p {
		parts[index] = strconv.Itoa(step)
	}

	return "/" + strings.Join(parts, "/")
}

// ComparePaths orders paths the way the layers they address are drawn: back
// to front, with a group before the layers inside it.
func ComparePaths(first, second Path) int {
	return slices.Compare(first, second)
}

// At returns the layer a path addresses.
func At(layers []Layer, at Path) (Layer, bool) {
	if len(at) == 0 {
		return nil, false
	}

	list := layers

	for depth, index := range at {
		if index < 0 || index >= len(list) {
			return nil, false
		}

		if depth == len(at)-1 {
			return list[index], true
		}

		group, ok := list[index].(*Group)
		if !ok {
			return nil, false
		}

		list = group.Layers
	}

	return nil, false
}

// ListAt returns the list holding the layers of the group parent addresses,
// or root itself for the empty path. It is a pointer so that the caller can
// change the list where it is.
func ListAt(root *[]Layer, parent Path) (*[]Layer, bool) {
	list := root

	for _, index := range parent {
		if index < 0 || index >= len(*list) {
			return nil, false
		}

		group, ok := (*list)[index].(*Group)
		if !ok {
			return nil, false
		}

		list = &group.Layers
	}

	return list, true
}

// PathOf finds where a layer is, by the layer itself rather than by what it
// holds.
func PathOf(layers []Layer, layer Layer) (Path, bool) {
	for index, candidate := range layers {
		if candidate == layer {
			return Path{index}, true
		}

		if group, ok := candidate.(*Group); ok {
			if inner, found := PathOf(group.Layers, layer); found {
				return append(Path{index}, inner...), true
			}
		}
	}

	return nil, false
}

// Walk visits every layer in the order it is drawn in, a group before the
// layers in it. shown is whether the layer is drawn: neither it nor any group
// around it is hidden.
func Walk(layers []Layer, visit func(at Path, layer Layer, shown bool)) {
	walk(layers, nil, true, visit)
}

func walk(layers []Layer, parent Path, parentShown bool, visit func(Path, Layer, bool)) {
	for index, layer := range layers {
		at := parent.Child(index)
		shown := parentShown && !layer.Info().Hidden

		visit(at, layer, shown)

		if group, ok := layer.(*Group); ok {
			walk(group.Layers, at, shown, visit)
		}
	}
}

// Drawn returns the layers that are drawn, in the order they are drawn in:
// every emblem and sub flag that is not hidden, nor in a hidden group.
func Drawn(layers []Layer) []Layer {
	var drawn []Layer

	Walk(layers, func(_ Path, layer Layer, shown bool) {
		if shown && drawable(layer) {
			drawn = append(drawn, layer)
		}
	})

	return drawn
}

// Count is how many layers the flag draws or could draw: every emblem and sub
// flag, hidden or not, wherever it is grouped. Groups themselves draw
// nothing, so they are not counted.
func Count(layers []Layer) int {
	count := 0

	Walk(layers, func(_ Path, layer Layer, _ bool) {
		if drawable(layer) {
			count++
		}
	})

	return count
}

func drawable(layer Layer) bool {
	switch layer.(type) {
	case *ColoredEmblem, *TexturedEmblem, *SubFlag:
		return true
	}

	return false
}

// Roots tidies a selection for acting on it as a whole: every path once,
// none that lies inside another selected group, since acting on the group
// already takes it along, and in the order the layers are drawn in.
func Roots(paths []Path) []Path {
	sorted := slices.Clone(paths)
	slices.SortFunc(sorted, ComparePaths)

	var roots []Path

	for _, candidate := range sorted {
		if len(roots) > 0 && roots[len(roots)-1].Contains(candidate) {
			continue
		}

		roots = append(roots, slices.Clone(candidate))
	}

	return roots
}

// Insert puts layers into the tree so that the first of them ends up at at,
// and what was there and after it moves along. It returns where each landed.
func Insert(root *[]Layer, at Path, layers ...Layer) ([]Path, bool) {
	if len(at) == 0 {
		return nil, false
	}

	list, ok := ListAt(root, at.Parent())
	if !ok {
		return nil, false
	}

	index := min(max(at.Last(), 0), len(*list))
	*list = slices.Insert(*list, index, layers...)

	paths := make([]Path, len(layers))
	for offset := range layers {
		paths[offset] = at.Parent().Child(index + offset)
	}

	return paths, true
}

// Remove takes the selected layers out of the tree, with whatever a selected
// group holds, and returns them in the order they were drawn in.
func Remove(root *[]Layer, paths []Path) []Layer {
	roots := Roots(paths)

	var removed []Layer

	for _, at := range roots {
		if layer, ok := At(*root, at); ok {
			removed = append(removed, layer)
		}
	}

	for _, layer := range removed {
		removeLayer(root, layer)
	}

	return removed
}

// removeLayer takes one layer out of the tree, found by the layer itself, so
// that removing one does not change which layer the next path means.
func removeLayer(root *[]Layer, layer Layer) bool {
	at, ok := PathOf(*root, layer)
	if !ok {
		return false
	}

	list, _ := ListAt(root, at.Parent())
	*list = slices.Delete(*list, at.Last(), at.Last()+1)

	return true
}

// placeholder holds a place in the tree while the layers that are to fill it
// are taken out of wherever they are. Paths change as layers are removed; the
// placeholder is found again by what it is.
type placeholder struct{ LayerInfo }

func (*placeholder) layer()             {}
func (*placeholder) InstanceCount() int { return 0 }

// Move takes the selected layers, in the order they are drawn in, to where
// to addresses as the tree stands before the move, and returns where they
// landed. A group cannot be moved into itself, and is refused.
func Move(root *[]Layer, from []Path, to Path) ([]Path, bool) {
	roots := Roots(from)
	if len(roots) == 0 || len(to) == 0 {
		return nil, false
	}

	for _, moving := range roots {
		if moving.Contains(to.Parent()) && len(to) > len(moving) {
			return nil, false
		}
	}

	return replaceWith(root, roots, to, func(layers []Layer) []Layer { return layers })
}

// GroupLayers puts the selected layers into a new group, which takes the
// place of the one drawn in front, so that the group stays where the eye
// already sees the layers. It returns where the group is.
func GroupLayers(root *[]Layer, paths []Path, name string) (Path, bool) {
	roots := Roots(paths)
	if len(roots) == 0 {
		return nil, false
	}

	front := roots[len(roots)-1]

	landed, ok := replaceWith(root, roots, front, func(layers []Layer) []Layer {
		return []Layer{&Group{LayerInfo: LayerInfo{Name: name}, Layers: layers}}
	})
	if !ok || len(landed) != 1 {
		return nil, false
	}

	return landed[0], true
}

// replaceWith marks to, takes the layers at roots out, and puts what build
// makes of them where the mark is.
func replaceWith(root *[]Layer, roots []Path, to Path, build func([]Layer) []Layer) ([]Path, bool) {
	mark := &placeholder{}
	if _, ok := Insert(root, to, mark); !ok {
		return nil, false
	}

	// The mark moved whatever was at to and after it along by one, which the
	// roots have to follow.
	shifted := make([]Path, len(roots))
	for index, at := range roots {
		shifted[index] = shiftPast(at, to)
	}

	moving := Remove(root, shifted)

	at, _ := PathOf(*root, mark)
	list, _ := ListAt(root, at.Parent())

	built := build(moving)
	*list = slices.Replace(*list, at.Last(), at.Last()+1, built...)

	landed := make([]Path, len(built))
	for index, layer := range built {
		landed[index], _ = PathOf(*root, layer)
	}

	return landed, true
}

// shiftPast is where at points once a layer has been inserted at inserted.
func shiftPast(at, inserted Path) Path {
	depth := len(inserted) - 1
	if len(at) <= depth || !slices.Equal(at[:depth], inserted[:depth]) || at[depth] < inserted[depth] {
		return at
	}

	shifted := slices.Clone(at)
	shifted[depth]++

	return shifted
}

// Ungroup puts a group's layers where the group was and drops the group. It
// returns where the layers landed.
func Ungroup(root *[]Layer, at Path) ([]Path, bool) {
	layer, ok := At(*root, at)
	if !ok {
		return nil, false
	}

	group, ok := layer.(*Group)
	if !ok {
		return nil, false
	}

	list, _ := ListAt(root, at.Parent())
	*list = slices.Replace(*list, at.Last(), at.Last()+1, group.Layers...)

	landed := make([]Path, len(group.Layers))
	for index := range group.Layers {
		landed[index] = at.Parent().Child(at.Last() + index)
	}

	return landed, true
}

// UniqueName returns name, or name with "copy" after it, then "copy 2" and so
// on, whichever no other layer in list is called yet. Layers in other groups
// do not count, as with files in other folders. An empty name stays empty:
// an unnamed layer is called after what it draws.
func UniqueName(list []Layer, name string) string {
	if name == "" {
		return ""
	}

	taken := make(map[string]bool, len(list))
	for _, layer := range list {
		taken[layer.Info().Name] = true
	}

	if !taken[name] {
		return name
	}

	candidate := name + " copy"
	for number := 2; taken[candidate]; number++ {
		candidate = name + " copy " + strconv.Itoa(number)
	}

	return candidate
}

// DisplayName is what the layer list calls a layer: its name, or for one
// without a name, what it draws.
func DisplayName(layer Layer) string {
	if name := layer.Info().Name; name != "" {
		return name
	}

	switch typed := layer.(type) {
	case *ColoredEmblem:
		return textureName(typed.Texture)
	case *TexturedEmblem:
		return textureName(typed.Texture)
	case *SubFlag:
		if typed.Parent != "" {
			return typed.Parent
		}

		return "Sub flag"
	case *Group:
		return "Group"
	case *Unreadable:
		return "Unreadable layer"
	}

	return "Layer"
}

// textureName is a texture's file name without its extension, which is how
// a person reads it.
func textureName(texture string) string {
	if texture == "" {
		return "No texture"
	}

	base := path.Base(strings.ReplaceAll(texture, `\`, "/"))

	return strings.TrimSuffix(base, path.Ext(base))
}

// DrawsFlag reports whether any of the layers, hidden or not, draws the flag
// called name as a sub flag. Pasting such a layer into that flag would make
// it draw itself.
func DrawsFlag(layers []Layer, name string) bool {
	found := false

	Walk(layers, func(_ Path, layer Layer, _ bool) {
		if sub, ok := layer.(*SubFlag); ok && sub.Parent == name {
			found = true
		}
	})

	return found
}
