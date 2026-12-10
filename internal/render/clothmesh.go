package render

import (
	"fmt"
	"math"

	"github.com/kaiser-chris/pdx-asset-go/mesh"
)

// clothGeometry is the cloth's mesh laid out the way raylib draws it: one flat
// array per attribute, and triangles of sixteen bit vertex numbers, which is
// all raylib's meshes hold.
type clothGeometry struct {
	positions []float32
	normals   []float32
	tangents  []float32
	uv0       []float32
	uv1       []float32
	indices   []uint16
}

// readCloth reads the cloth from a mesh file: the first mesh of its most
// detailed shape, which is the one the game waves in its interface.
//
// The cloth's shader reads every attribute, the second set of texture
// coordinates being where the coat of arms goes, so a mesh that leaves one out
// is refused rather than drawn as nonsense.
func readCloth(data []byte) (*clothGeometry, error) {
	file, err := mesh.Read(data)
	if err != nil {
		return nil, err
	}

	var found *mesh.Mesh

	for index := range file.Shapes {
		shape := &file.Shapes[index]
		if len(shape.Meshes) > 0 && (found == nil || shape.LOD == 0) {
			found = &shape.Meshes[0]
		}

		if found != nil && shape.LOD == 0 {
			break
		}
	}

	if found == nil {
		return nil, fmt.Errorf("the file holds no mesh")
	}

	vertices := found.Vertices()
	if vertices == 0 || len(found.Positions)%3 != 0 {
		return nil, fmt.Errorf("%d position values, want three per vertex", len(found.Positions))
	}

	if vertices > math.MaxUint16+1 {
		return nil, fmt.Errorf("%d vertices, more than the %d one mesh can number", vertices, math.MaxUint16+1)
	}

	uv := func(set int) []float32 {
		if set < len(found.UVs) {
			return found.UVs[set]
		}

		return nil
	}

	cloth := &clothGeometry{
		positions: found.Positions,
		normals:   found.Normals,
		tangents:  found.Tangents,
		uv0:       uv(0),
		uv1:       uv(1),
	}

	for _, attribute := range []struct {
		name   string
		values []float32
		each   int
	}{
		{"normals", cloth.normals, 3},
		{"tangents", cloth.tangents, 4},
		{"texture coordinates u0", cloth.uv0, 2},
		{"texture coordinates u1", cloth.uv1, 2},
	} {
		if len(attribute.values) != vertices*attribute.each {
			return nil, fmt.Errorf("%d values of %s for %d vertices, want %d each",
				len(attribute.values), attribute.name, vertices, attribute.each)
		}
	}

	if len(found.Indices) == 0 || len(found.Indices)%3 != 0 {
		return nil, fmt.Errorf("%d vertex numbers, want three per triangle", len(found.Indices))
	}

	cloth.indices = make([]uint16, len(found.Indices))

	for index, vertex := range found.Indices {
		if int(vertex) >= vertices {
			return nil, fmt.Errorf("a triangle uses vertex %d of %d", vertex, vertices)
		}

		cloth.indices[index] = uint16(vertex)
	}

	return cloth, nil
}
