package voxel_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// A grid answers a ray exactly and knows its normals. Slayer's shape
// package keeps the normal interface to itself, so it is named here.
var (
	_ shape.Hitter = (*voxel.Grid)(nil)
	_ interface {
		Normal(point maths.Vec) maths.Vec
	} = (*voxel.Grid)(nil)
)

// TestHitMeetsTheFaceTheMarchDoes
//
//	tests: Grid.Hit
//	behaviour: a ray straight at a tower meets its front face where the march does; one past or short misses
//	added: 2026-12-01
//
// The march is the slow, plain way of finding the same face.
func TestHitMeetsTheFaceTheMarchDoes(t *testing.T) {
	g := grid(1, 3, 1, 1)
	for y := range 3 {
		g.Set(0, y, 0, 1)
	}
	r := maths.Ray{At: maths.V(0, 0.2, 5), Dir: maths.V(0, 0, -1)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 4.5", d, ok)
	}
	if _, ok := g.Hit(maths.Ray{At: maths.V(2, 0.2, 5),
		Dir: maths.V(0, 0, -1)}, 0, math.Inf(1)); ok {
		t.Error("a ray past the tower hit it")
	}
	if _, ok := g.Hit(r, 0, 4); ok {
		t.Error("a ray too short to reach the tower hit it")
	}
}

// TestHitFromInsideTheBox
//
//	tests: Grid.Hit
//	behaviour: a ray starting inside the box of a grid with one filled cube ahead meets that cube
//	added: 2026-12-01
func TestHitFromInsideTheBox(t *testing.T) {
	g := grid(4, 4, 4, 1)
	r := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(1, 0, 0)}
	g.Set(3, 2, 2, 1)
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-1) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 1", d, ok)
	}
}

// TestAnEmptyGridIsNotHitFromInsideItsBox
//
//	tests: Grid.Hit
//	behaviour: a ray starting inside the box of an empty grid meets nothing
//	anti-test of: TestHitFromInsideTheBox
//	added: 2026-12-10
func TestAnEmptyGridIsNotHitFromInsideItsBox(t *testing.T) {
	g := grid(4, 4, 4, 1)
	r := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(1, 0, 0)}
	if _, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Error("an empty grid was hit")
	}
}

// TestNormalsAreFaces
//
//	tests: Grid.Normal
//	behaviour: on each of the six faces of a lone voxel in the middle of a grid the normal is that face
//	added: 2026-12-01
//
// On each face of a lone voxel the normal is that face. Of the six the first
// four are across the voxel's middle and the last two are off it, which the
// corner voxel's and the block's do not reach.
func TestNormalsAreFaces(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	for _, c := range []struct{ p, want maths.Vec }{
		{maths.V(0.5, 0.1, -0.2), maths.V(1, 0, 0)},
		{maths.V(-0.5, 0.1, 0.2), maths.V(-1, 0, 0)},
		{maths.V(0.1, 0.5, 0.3), maths.V(0, 1, 0)},
		{maths.V(0.2, -0.3, -0.5), maths.V(0, 0, -1)},
		{maths.V(0.2, -0.1, 0.5), maths.V(0, 0, 1)},
		{maths.V(-0.2, -0.5, 0.1), maths.V(0, -1, 0)},
	} {
		if n := g.Normal(c.p); n != c.want {
			t.Errorf("at %v the normal is %v, wanted %v", c.p, n, c.want)
		}
	}
}

// TestHitWithNoDirection
//
//	tests: Grid.Hit
//	behaviour: a ray with no direction meets nothing, though it starts beside a filled voxel
//	anti-test of: TestHitMeetsTheFaceTheMarchDoes
//	added: 2026-12-01
//
// A ray that goes nowhere meets nothing, and returns.
func TestHitWithNoDirection(t *testing.T) {
	g := grid(2, 2, 2, 1)
	g.Set(1, 1, 1, 1)
	if _, ok := g.Hit(maths.Ray{At: maths.V(0, 0, 0)}, 0, math.Inf(1)); ok {
		t.Error("a ray with no direction hit something")
	}
}

// TestNormalOnASeamFacesOutOfTheWall
//
//	tests: Grid.Normal
//	behaviour: a point on the seam between two voxels of a flat wall faces out of the wall, not along the seam
//	anti-test of: TestNormalsAreFaces
//	added: 2026-12-01
//
// On a flat wall of two voxels the seam between them is not a surface: a
// point on the seam faces out of the wall, as the points either side do.
func TestNormalOnASeamFacesOutOfTheWall(t *testing.T) {
	g := grid(2, 1, 1, 1)
	g.Set(0, 0, 0, 1)
	g.Set(1, 0, 0, 1)
	for _, x := range []float64{-0.3, -1e-13, 0, 1e-13, 0.3} {
		if n := g.Normal(maths.V(x, 0.1, 0.5)); n != maths.V(0, 0, 1) {
			t.Errorf("at x %v the normal is %v, wanted out of the wall", x, n)
		}
	}
}
