package pdx

import (
	"github.com/kaiser-chris/pdx-parser-go/coatofarms"
	"github.com/kaiser-chris/pdx-parser-go/crusaderkings3"
	"github.com/kaiser-chris/pdx-parser-go/database"
	"github.com/kaiser-chris/pdx-parser-go/folders"
	"github.com/kaiser-chris/pdx-parser-go/report"
	"github.com/kaiser-chris/pdx-parser-go/script"
)

// FromCoatOfArms turns a coat of arms read by the parser library into the
// model the editor works on.
//
// The two models differ where editing needs them to: the editor holds its
// layers as pointers, so that changing one changes it where it sits, keeps
// its geometry in the float32 the renderer draws with, and remembers where
// the definition came from, so that it can be written back to its own file.
//
// It reads the coat of arms of any game, I being the game's placement of a
// layer; what a game adds to a placement that the editor knows of, the depth
// of Crusader Kings 3, is kept as well.
func FromCoatOfArms[I coatofarms.Placement[I]](arms *coatofarms.CoatOfArms[I], origin Origin) Flag {
	flag := Flag{
		Name:    arms.Key,
		Pattern: arms.Pattern.File,
		Colors:  append(Colors(nil), arms.Colors...),
		Origin:  origin,
	}

	for _, layer := range arms.Layers {
		if converted, ok := fromLayer(layer); ok {
			flag.Layers = append(flag.Layers, converted)
		}
	}

	return flag
}

// fromLayer converts one layer the parser library read.
func fromLayer[I coatofarms.Placement[I]](layer coatofarms.Layer[I]) (Layer, bool) {
	switch typed := layer.(type) {
	case *coatofarms.ColoredEmblem[I]:
		return &ColoredEmblem{
			Texture:   typed.Texture.File,
			Colors:    append(Colors(nil), typed.Colors...),
			Mask:      mask(typed.Masks),
			Instances: instances(typed.Instances),
		}, true

	case *coatofarms.TexturedEmblem[I]:
		return &TexturedEmblem{
			Texture:   typed.Texture.File,
			Mask:      mask(typed.Masks),
			Instances: instances(typed.Instances),
		}, true

	case *coatofarms.SubCoatOfArms[I]:
		return &SubFlag{
			Parent:    typed.Parent,
			Colors:    append(Colors(nil), typed.Colors...),
			Instances: subInstances(typed.Instances),
		}, true
	}

	return nil, false
}

// instances converts the placements of an emblem. A layer the file gives no
// instance keeps none here as well, so that writing the flag back out does
// not invent one the author never wrote.
func instances[I coatofarms.Placement[I]](placements []I) []Instance {
	if len(placements) == 0 {
		return nil
	}

	converted := make([]Instance, 0, len(placements))

	for _, placement := range placements {
		generic := placement.Generic()

		converted = append(converted, Instance{
			Position: point(generic.Position),
			Scale:    point(generic.Scale),
			Rotation: float32(generic.Rotation),
			Depth:    depth(placement),
		})
	}

	return converted
}

// subInstances converts the placements of a sub flag, which is placed by an
// offset rather than by a centre point.
func subInstances[I coatofarms.Placement[I]](placements []I) []SubInstance {
	if len(placements) == 0 {
		return nil
	}

	converted := make([]SubInstance, 0, len(placements))

	for _, placement := range placements {
		generic := placement.Generic()

		converted = append(converted, SubInstance{
			Scale:  point(generic.Scale),
			Offset: point(generic.Offset),
		})
	}

	return converted
}

// point converts a position, an offset or a scale into the float32 the
// renderer draws with.
func point(value coatofarms.Vec2) Vec2 {
	return Vec2{X: float32(value.X), Y: float32(value.Y)}
}

// depth is how deep a placement is drawn, which only Crusader Kings 3 reads.
func depth(placement any) float32 {
	if placement, ok := placement.(crusaderkings3.Instance); ok {
		return float32(placement.Depth)
	}

	return 0
}

// mask takes the pattern colour an emblem is restricted to. The files name
// one; the editor offers one.
func mask(masks []int) int {
	if len(masks) == 0 {
		return 0
	}

	return masks[0]
}

// readText reads coats of arms from text the editor has itself, rather than
// from a game's folders: what was copied, and the layers it hid in comments.
// It reads them as Crusader Kings 3 does, which reads everything the other
// games do and the depth of a placement besides, so nothing the editor wrote
// is lost whichever game it was written for.
func readText(document *script.Document, collector *report.Collector) (arms, templates database.Table[crusaderkings3.CoatOfArms]) {
	return crusaderkings3.ReadCoatOfArms(document, folders.File{}, collector)
}
