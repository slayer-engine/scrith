package voxel_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// A grid is a shape, and its paint is a texture, so slayer takes them as
// it takes a sphere and a checker.
var (
	_ shape.Shape     = (*voxel.Grid)(nil)
	_ texture.Texture = (*voxel.Grid)(nil).Paint()
)

// TestSetAndAt
//
//	tests: Grid.Set, Grid.At
//	behaviour: a new grid is empty, a set voxel is there, and outside the grid nothing is and a set does nothing
//	added: 2026-12-01
func TestSetAndAt(t *testing.T) {
	g := grid(3, 4, 5, 1)
	if g.At(1, 2, 3) != voxel.Empty {
		t.Error("a new grid is not empty")
	}
	g.Set(1, 2, 3, 7)
	g.Set(9, 9, 9, 7)
	if g.At(1, 2, 3) != 7 || g.At(9, 9, 9) != voxel.Empty ||
		g.At(-1, 0, 0) != voxel.Empty {
		t.Error("set and at disagree")
	}
}

// TestSettingEmptyEmptiesAVoxel
//
//	tests: Grid.Set, Grid.At, Grid.Uses
//	behaviour: a voxel set and then set to empty is empty, and its paint is no longer worn
//	anti-test of: TestSetAndAt
//	added: 2026-12-10
func TestSettingEmptyEmptiesAVoxel(t *testing.T) {
	g := grid(3, 4, 5, 1)
	g.Set(1, 2, 3, 7)
	g.Set(1, 2, 3, voxel.Empty)
	if g.At(1, 2, 3) != voxel.Empty || g.Uses(7) {
		t.Error("a voxel set to empty is still there")
	}
}

// TestBoundsAreCentred
//
//	tests: Grid.Bounds
//	behaviour: the grid's box is centred on its own zero, its size the dimensions times the voxel size
//	added: 2026-12-01
//
// The grid's box is centred on its own zero, whatever is in it.
func TestBoundsAreCentred(t *testing.T) {
	b := grid(2, 4, 6, 0.5).Bounds()
	if b.Min != maths.V(-0.5, -1, -1.5) || b.Max != maths.V(0.5, 1, 1.5) {
		t.Errorf("bounds %v", b)
	}
}

// TestBoundsDoNotShrinkToTheFilledVoxels
//
//	tests: Grid.Bounds
//	behaviour: a grid with a single voxel in its corner has the box of the empty grid
//	anti-test of: TestBoundsAreCentred
//	added: 2026-12-10
//
// The box is the grid's and does not shrink to what is filled.
func TestBoundsDoNotShrinkToTheFilledVoxels(t *testing.T) {
	g := grid(2, 4, 6, 0.5)
	g.Set(0, 0, 0, 1)
	b := g.Bounds()
	if b.Min != maths.V(-0.5, -1, -1.5) || b.Max != maths.V(0.5, 1, 1.5) {
		t.Errorf("bounds %v", b)
	}
}

// TestDistance
//
//	tests: Grid.Distance
//	behaviour: the distance is half a side deep inside the voxel and the ordinary one to its face, edge, corner
//	added: 2026-12-01
//
// One filled voxel in the middle of a three-cube: half a side inside it, out
// to its faces, edges and corners by the ordinary distances.
func TestDistance(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	for _, c := range []struct {
		p    maths.Vec
		want float64
	}{
		{maths.V(0, 0, 0), -0.5},
		{maths.V(2, 0, 0), 1.5},
		{maths.V(1.5, 1.5, 0), math.Sqrt2},
		{maths.V(1.5, 1.5, 1.5), math.Sqrt(3)},
	} {
		if d := g.Distance(c.p); math.Abs(d-c.want) > 1e-12 {
			t.Errorf("at %v: %v, wanted %v", c.p, d, c.want)
		}
	}
}

// TestAnEmptyGridIsNowhereNear
//
//	tests: Grid.Distance
//	behaviour: the distance from a point to a grid with no filled voxel is infinite
//	anti-test of: TestDistance
//	added: 2026-12-10
func TestAnEmptyGridIsNowhereNear(t *testing.T) {
	if d := grid(2, 2, 2, 1).Distance(maths.Vec{}); !math.IsInf(d, 1) {
		t.Errorf("an empty grid is %v away", d)
	}
}

// TestPaintOnAFace
//
//	tests: Grid.Paint
//	behaviour: a point on the face of a filled voxel has its paint, whichever side the arithmetic puts it
//	added: 2026-12-01
func TestPaintOnAFace(t *testing.T) {
	g := grid(2, 1, 1, 1)
	g.Set(0, 0, 0, 3)
	g.Palette[3] = maths.RGB(0.7, 0.3, 0.2)
	for _, x := range []float64{-1e-12, 0, 1e-12} {
		if c := g.Paint().At(maths.V(x, 0.2, 0.1)); c != g.Palette[3] {
			t.Errorf("at the face, x %v: %v", x, c)
		}
	}
}

// TestPaintOnAFaceOfAnEmptyGridIsNone
//
//	tests: Grid.Paint
//	behaviour: a point where the face of a voxel would be, in a grid with none filled, has the zero light
//	anti-test of: TestPaintOnAFace
//	added: 2026-12-10
//
// There is no voxel for the face to belong to.
func TestPaintOnAFaceOfAnEmptyGridIsNone(t *testing.T) {
	g := grid(2, 1, 1, 1)
	g.Palette[3] = maths.RGB(0.7, 0.3, 0.2)
	for _, x := range []float64{-1e-12, 0, 1e-12} {
		if c := g.Paint().At(maths.V(x, 0.2, 0.1)); c != (maths.Light{}) {
			t.Errorf("at x %v: %v, wanted no light", x, c)
		}
	}
}

// grid is a grid of x by y by z voxels, each size on a side, for a test
// that has no use for the refusals.
func grid(x, y, z int, size float64) *voxel.Grid {
	g, err := voxel.New(maths.V(float64(x), float64(y), float64(z)), size)
	if err != nil {
		panic(err)
	}
	return g
}
