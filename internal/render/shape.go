package render

import rl "github.com/gen2brain/raylib-go/raylib"

// Shape is the size a game composes its coats of arms at, which is also the
// shape it draws them in: Victoria 3 and Europa Universalis 5 draw a flag half
// as wide again as it is high, Crusader Kings 3 a square coat of arms that its
// interface then cuts to the shape of a shield.
//
// Positions and scales in a coat of arms are fractions of the canvas, so the
// same file draws in either shape; what changes is only what the fractions
// are of.
type Shape struct {
	Width, Height int32
}

var (
	// BannerShape is the flag of Victoria 3 and Europa Universalis 5, at the
	// size the Odin version rendered it, which is the size their patterns are
	// made for.
	BannerShape = Shape{Width: FlagWidth, Height: FlagHeight}

	// ShieldShape is the coat of arms of Crusader Kings 3. Its own artwork is
	// a quarter of this across, and its interface draws one at most at 230
	// pixels; the extra room keeps the preview sharp at a large interface
	// scale.
	ShieldShape = Shape{Width: FlagHeight, Height: FlagHeight}
)

// Aspect is the width of the shape to its height.
func (s Shape) Aspect() float32 {
	if s.Height <= 0 {
		return 1
	}

	return float32(s.Width) / float32(s.Height)
}

// rect is the whole of the shape, from the top left corner.
func (s Shape) rect() rl.Rectangle {
	return rl.Rectangle{Width: float32(s.Width), Height: float32(s.Height)}
}

// Fit is the largest size of the shape that fits in a box, which is how a
// picture of a coat of arms is placed in room made for another shape.
func (s Shape) Fit(width, height float32) (float32, float32) {
	aspect := s.Aspect()

	if width/height > aspect {
		return height * aspect, height
	}

	return width, width / aspect
}
