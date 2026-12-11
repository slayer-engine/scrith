package voxel_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// marchHit is the slow way to find a ray's first filled voxel: step along
// it in small steps and ask Distance whether it is on or in a voxel. It
// checks the fast Hit against something that does not walk cells.
func marchHit(g *voxel.Grid, r maths.Ray, near, far float64) (float64, bool) {
	const step = 0.0005
	for t := near; t <= far; t += step {
		if g.Distance(r.At.Add(r.Dir.Scale(t))) <= 0 {
			return t, true
		}
	}
	return 0, false
}

// sameVec is whether a and b agree in every component to within eps.
func sameVec(a, b maths.Vec, eps float64) bool {
	return math.Abs(a.X-b.X) <= eps && math.Abs(a.Y-b.Y) <= eps &&
		math.Abs(a.Z-b.Z) <= eps
}

// TestHitAlongAnAxisWithAZeroComponentInsideTheBox
//
//	tests: Grid.Hit
//	behaviour: a ray along x, y or z whose other components are inside the box meets the voxel in its slab
//	added: 2026-12-01
//
// A ray along an axis whose other two components are inside the box meets the
// voxel in its slab; the same ray moved outside the box on the axis it does
// not travel along misses, as the march agrees.
func TestHitAlongAnAxisWithAZeroComponentInsideTheBox(t *testing.T) {
	// x axis: the voxel centred on (0, 1, 0) in a 3-cube, y from 0.5 to 1.5
	gx := grid(3, 3, 3, 1)
	gx.Set(1, 2, 1, 1)
	rx := maths.Ray{At: maths.V(-5, 1.0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := gx.Hit(rx, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("x axis: hit at %v, %v; wanted 4.5", d, ok)
	}
	// y axis: the voxel centred on (1, 0, 0), x from 0.5 to 1.5
	gy := grid(3, 3, 3, 1)
	gy.Set(2, 1, 1, 1)
	ry := maths.Ray{At: maths.V(1.0, -5, 0), Dir: maths.V(0, 1, 0)}
	if d, ok := gy.Hit(ry, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("y axis: hit at %v, %v; wanted 4.5", d, ok)
	}
	// z axis: the same voxel, z from -0.5 to 0.5, the ray along z at x 1
	rz := maths.Ray{At: maths.V(1.0, 0, -5), Dir: maths.V(0, 0, 1)}
	if d, ok := gy.Hit(rz, 0, math.Inf(1)); !ok || math.Abs(d-4.5) > 1e-9 {
		t.Errorf("z axis: hit at %v, %v; wanted 4.5", d, ok)
	}
}

// TestHitAlongAnAxisOutsideTheBoxMisses
//
//	tests: Grid.Hit
//	behaviour: the same rays moved just outside the box on the axis they do not travel along miss
//	anti-test of: TestHitAlongAnAxisWithAZeroComponentInsideTheBox
//	added: 2026-12-01
func TestHitAlongAnAxisOutsideTheBoxMisses(t *testing.T) {
	// the voxels as in the positive test, the rays just outside the box
	// (which ends at 1.5) on the axis they do not travel along; the cell
	// clamp would find the edge voxel if the slab check were missing
	gx := grid(3, 3, 3, 1)
	gx.Set(1, 2, 1, 1)
	gy := grid(3, 3, 3, 1)
	gy.Set(2, 1, 1, 1)
	for _, c := range []struct {
		name string
		g    *voxel.Grid
		r    maths.Ray
	}{
		{"x axis at y 1.6", gx, maths.Ray{At: maths.V(-5, 1.6, 0), Dir: maths.V(1, 0, 0)}},
		{"x axis at y 2.0", gx, maths.Ray{At: maths.V(-5, 2.0, 0), Dir: maths.V(1, 0, 0)}},
		{"y axis at x 1.6", gy, maths.Ray{At: maths.V(1.6, -5, 0), Dir: maths.V(0, 1, 0)}},
		{"y axis at x 2.0", gy, maths.Ray{At: maths.V(2.0, -5, 0), Dir: maths.V(0, 1, 0)}},
		{"z axis at x 1.6", gy, maths.Ray{At: maths.V(1.6, 0, -5), Dir: maths.V(0, 0, 1)}},
		{"z axis at x 2.0", gy, maths.Ray{At: maths.V(2.0, 0, -5), Dir: maths.V(0, 0, 1)}},
	} {
		if d, ok := c.g.Hit(c.r, 0, math.Inf(1)); ok {
			t.Errorf("%s hit at %v", c.name, d)
		}
		if d, ok := marchHit(c.g, c.r, 0, 30); ok {
			t.Errorf("%s: the march finds a voxel at %v", c.name, d)
		}
	}
}

// TestHitBackAlongAnAxisWithAnyLengthOfDir
//
//	tests: Grid.Hit
//	behaviour: a ray along an axis of any direction length meets the nearest face at t, t times dir on it
//	added: 2026-12-01
//
// A ray going backwards along any axis meets the face nearest its start; a
// direction of length two or a half gives the distance in lengths of that
// direction, so t times dir lands on the face.
func TestHitBackAlongAnAxisWithAnyLengthOfDir(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1) // a cube spanning minus half to half on each axis
	for _, c := range []struct {
		name     string
		at, dir  maths.Vec
		wantT    float64
		onFace   maths.Vec // the point t times dir gets to
		wantFace float64   // the coordinate of that point on its axis
		axis     int
	}{
		// from x 5 towards minus x; the face is at x 0.5
		{"minus x, unit", maths.V(5, 0.1, 0.2), maths.V(-1, 0, 0), 4.5, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		{"minus x, length 2", maths.V(5, 0.1, 0.2), maths.V(-2, 0, 0), 2.25, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		{"minus x, length 0.5", maths.V(5, 0.1, 0.2), maths.V(-0.5, 0, 0), 9, maths.V(0.5, 0.1, 0.2), 0.5, 0},
		// from y 5 towards minus y; the face is at y 0.5
		{"minus y, unit", maths.V(0.1, 5, 0.2), maths.V(0, -1, 0), 4.5, maths.V(0.1, 0.5, 0.2), 0.5, 1},
		{"minus y, length 2", maths.V(0.1, 5, 0.2), maths.V(0, -2, 0), 2.25, maths.V(0.1, 0.5, 0.2), 0.5, 1},
		// from z 5 towards minus z; the face is at z 0.5
		{"minus z, unit", maths.V(0.1, 0.2, 5), maths.V(0, 0, -1), 4.5, maths.V(0.1, 0.2, 0.5), 0.5, 2},
		{"minus z, length 0.5", maths.V(0.1, 0.2, 5), maths.V(0, 0, -0.5), 9, maths.V(0.1, 0.2, 0.5), 0.5, 2},
		// forwards along x, from minus 5; the face is at x minus 0.5
		{"plus x, length 2", maths.V(-5, 0.1, 0.2), maths.V(2, 0, 0), 2.25, maths.V(-0.5, 0.1, 0.2), -0.5, 0},
	} {
		d, ok := g.Hit(maths.Ray{At: c.at, Dir: c.dir}, 0, math.Inf(1))
		if !ok {
			t.Errorf("%s: missed", c.name)
			continue
		}
		if math.Abs(d-c.wantT) > 1e-9 {
			t.Errorf("%s: hit at t %v, wanted %v", c.name, d, c.wantT)
		}
		p := c.at.Add(c.dir.Scale(d))
		if math.Abs(coord(p, c.axis)-c.wantFace) > 1e-9 {
			t.Errorf("%s: t times dir lands at %v, wanted the face at %v on axis %d",
				c.name, p, c.wantFace, c.axis)
		}
		if !sameVec(p, c.onFace, 1e-9) {
			t.Errorf("%s: t times dir lands at %v, wanted %v", c.name, p, c.onFace)
		}
	}
}

// coord is the component of v on axis 0, 1 or 2 for x, y or z.
func coord(v maths.Vec, axis int) float64 {
	return [3]float64{v.X, v.Y, v.Z}[axis]
}

// TestHitAwayFromTheCubeMisses
//
//	tests: Grid.Hit
//	behaviour: a ray pointing away from the one cube along x, y or z, of any length of direction, meets nothing
//	anti-test of: TestHitBackAlongAnAxisWithAnyLengthOfDir
//	added: 2026-12-10
//
// A ray that points away from the cube, along any axis and of any length of
// direction, never meets it, though the cube is on the line it travels.
func TestHitAwayFromTheCubeMisses(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	for name, r := range map[string]maths.Ray{
		"plus x from the plus side":   {At: maths.V(5, 0.1, 0.2), Dir: maths.V(2, 0, 0)},
		"minus x from the minus side": {At: maths.V(-5, 0.1, 0.2), Dir: maths.V(-1, 0, 0)},
		"plus y from the plus side":   {At: maths.V(0.1, 5, 0.2), Dir: maths.V(0, 0.5, 0)},
		"minus z from the minus side": {At: maths.V(0.1, 0.2, -5), Dir: maths.V(0, 0, -2)},
	} {
		if d, ok := g.Hit(r, 0, math.Inf(1)); ok {
			t.Errorf("%s: hit at %v", name, d)
		}
	}
}

// TestHitDiagonalWithLongDir
//
//	tests: Grid.Hit
//	behaviour: a diagonal ray of direction length two meets the cube's minus x face at the time its own path says
//	added: 2026-12-01
//
// A ray at forty-five degrees with a direction of length two crosses the
// walk's cell edges one way then the other, and meets the one filled cube on
// its minus x face at the time its own path says.
func TestHitDiagonalWithLongDir(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	// y is minus 2.8 plus 2t and x is minus 3 plus 2t, so the ray reaches
	// x minus 0.5 at t 1.25 with y at minus 0.3, inside the cube's face
	r := maths.Ray{At: maths.V(-3, -2.8, 0.1), Dir: maths.V(2, 2, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-1.25) > 1e-9 {
		t.Fatalf("hit at %v, %v; wanted 1.25", d, ok)
	}
	if p := r.At.Add(r.Dir.Scale(d)); !sameVec(p, maths.V(-0.5, -0.3, 0.1), 1e-9) {
		t.Errorf("t times dir lands at %v, wanted the face at (-0.5, -0.3, 0.1)", p)
	}
}

// TestHitDiagonalWithLongDirBesideTheCubeMisses
//
//	tests: Grid.Hit
//	behaviour: a diagonal ray of direction length two that passes the cube's plus y side meets nothing
//	anti-test of: TestHitDiagonalWithLongDir
//	added: 2026-12-10
//
// The same diagonal ray, a little higher, passes the cube on its plus y side
// the whole way and meets nothing.
func TestHitDiagonalWithLongDirBesideTheCubeMisses(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	r := maths.Ray{At: maths.V(-3, -1, 0.1), Dir: maths.V(2, 2, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Errorf("a ray beside the cube hit at %v", d)
	}
}

// TestHitEntersThroughTheFarFace
//
//	tests: Grid.Hit
//	behaviour: a ray coming back in through the plus x face meets the filled cube in the last column at once
//	added: 2026-12-01
//
// A ray that comes in through the far face of the box, the face at plus x
// when it travels back towards minus x, meets the filled cube in the last
// column straight away.
func TestHitEntersThroughTheFarFace(t *testing.T) {
	g := grid(3, 1, 1, 1)
	g.Set(2, 0, 0, 1) // spans x 0.5 to 1.5
	r := maths.Ray{At: maths.V(5, 0, 0), Dir: maths.V(-1, 0, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-3.5) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 3.5", d, ok)
	}
}

// TestHitPastTheFarFaceOfTheBoxMisses
//
//	tests: Grid.Hit
//	behaviour: a ray at plus x going back along x but outside the box in y misses the cube in the last column
//	anti-test of: TestHitEntersThroughTheFarFace
//	added: 2026-12-10
//
// The same ray a metre above the box comes in through no face at all.
func TestHitPastTheFarFaceOfTheBoxMisses(t *testing.T) {
	g := grid(3, 1, 1, 1)
	g.Set(2, 0, 0, 1)
	r := maths.Ray{At: maths.V(5, 1, 0), Dir: maths.V(-1, 0, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Errorf("a ray above the box hit at %v", d)
	}
}

// TestHitRunsTheFullLengthToTheLastCell
//
//	tests: Grid.Hit
//	behaviour: a ray along a row of empty cells to a filled cell in the last one meets it, as the march does
//	added: 2026-12-01
//
// A ray that runs the full length of a grid through empty cells, and hits a
// filled cell only in the last one, is met there: the stepping loop has to go
// all the way along and find it before the bounds check ends it.
func TestHitRunsTheFullLengthToTheLastCell(t *testing.T) {
	g := grid(10, 2, 1, 1) // x from minus 5 to 5, y from minus 1 to 1
	g.Set(9, 1, 0, 1)      // spans x 4 to 5, y 0 to 1
	r := maths.Ray{At: maths.V(-10, 0.5, 0), Dir: maths.V(1, 0, 0)}
	d, ok := g.Hit(r, 0, math.Inf(1))
	if !ok || math.Abs(d-14) > 1e-9 {
		t.Errorf("hit at %v, %v; wanted 14", d, ok)
	}
	if d, ok := marchHit(g, r, 0, 30); !ok || math.Abs(d-14) > 1e-2 {
		t.Errorf("the march finds %v, %v", d, ok)
	}
}

// TestHitMissesThroughASideWithNoVoxel
//
//	tests: Grid.Hit
//	behaviour: a ray that clears the cube and leaves by a side, or runs an empty row, meets nothing
//	anti-test of: TestHitRunsTheFullLengthToTheLastCell
//	added: 2026-12-01
func TestHitMissesThroughASideWithNoVoxel(t *testing.T) {
	// a ray that clears the one cube on its left, and leaves the box
	// through its plus y side with nothing filled on the way
	g := grid(3, 3, 3, 1)
	g.Set(1, 1, 1, 1)
	r := maths.Ray{At: maths.V(-1.2, -5, 0), Dir: maths.V(0.1, 1, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); ok {
		t.Errorf("hit at %v through an empty side", d)
	}
	if d, ok := marchHit(g, r, 0, 30); ok {
		t.Errorf("the march finds a voxel at %v", d)
	}
	// and the full-length run of cells with no voxel in its row exits the
	// far side of the grid
	g2 := grid(10, 2, 1, 1)
	g2.Set(9, 1, 0, 1)
	low := maths.Ray{At: maths.V(-10, -0.5, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g2.Hit(low, 0, math.Inf(1)); ok {
		t.Errorf("hit at %v in the empty row", d)
	}
}

// TestHitFindsTheVoxelAfterNear
//
//	tests: Grid.Hit
//	behaviour: only the voxels after near are reported, so with near past the first voxel the ray meets the second
//	added: 2026-12-01
//
// Only the voxels after near are reported: from x minus 2 a ray meets the
// first voxel at 0.5 and the second at 2.5, and with near at 2 it is the
// second that counts.
func TestHitFindsTheVoxelAfterNear(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(1, 0, 0, 1) // spans x minus 1.5 to minus 0.5
	g.Set(3, 0, 0, 1) // spans x 0.5 to 1.5
	r := maths.Ray{At: maths.V(-2, 0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g.Hit(r, 0, math.Inf(1)); !ok || math.Abs(d-0.5) > 1e-9 {
		t.Errorf("from near 0: hit at %v, %v; wanted 0.5", d, ok)
	}
	if d, ok := g.Hit(r, 2, math.Inf(1)); !ok || math.Abs(d-2.5) > 1e-9 {
		t.Errorf("from near 2: hit at %v, %v; wanted 2.5", d, ok)
	}
}

// TestHitIgnoresAVoxelBeforeNear
//
//	tests: Grid.Hit
//	behaviour: with near past the only filled voxel the ray meets nothing, as the march agrees
//	anti-test of: TestHitFindsTheVoxelAfterNear
//	added: 2026-12-01
func TestHitIgnoresAVoxelBeforeNear(t *testing.T) {
	// only the first voxel, at 0.5 to 1.5 along the ray, is filled; with
	// near at 2 the ray has passed it, and nothing else is there
	g := grid(5, 1, 1, 1)
	g.Set(1, 0, 0, 1)
	r := maths.Ray{At: maths.V(-2, 0, 0), Dir: maths.V(1, 0, 0)}
	if d, ok := g.Hit(r, 2, math.Inf(1)); ok {
		t.Errorf("reported a voxel behind near at %v", d)
	}
	if d, ok := marchHit(g, r, 2, 30); ok {
		t.Errorf("the march finds a voxel at %v after near", d)
	}
}

// TestHitFromInsideAVoxelReportsNear
//
//	tests: Grid.Hit
//	behaviour: a ray starting in a filled voxel reports a hit at near, not at the voxel's far face
//	added: 2026-12-01
//
// A ray that starts in a filled voxel reports a hit at near, since it is
// already in the thing; the voxel's far face is not what it meets.
func TestHitFromInsideAVoxelReportsNear(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(2, 0, 0, 1) // spans x minus 0.5 to 0.5
	r := maths.Ray{At: maths.V(0, 0, 0), Dir: maths.V(1, 0, 0)}
	for _, near := range []float64{0, 0.3} {
		d, ok := g.Hit(r, near, math.Inf(1))
		if !ok || math.Abs(d-near) > 1e-9 {
			t.Errorf("from near %v: hit at %v, %v; wanted %v", near, d, ok, near)
		}
	}
}

// TestHitFromAnEmptyCellLookingAwayMeetsNothing
//
//	tests: Grid.Hit
//	behaviour: a ray starting in an empty cell and going away from the only filled voxel reports no hit at near
//	anti-test of: TestHitFromInsideAVoxelReportsNear
//	added: 2026-12-10
//
// A ray that starts in an empty cell with the voxel behind it, going away, is
// in nothing and meets nothing.
func TestHitFromAnEmptyCellLookingAwayMeetsNothing(t *testing.T) {
	g := grid(5, 1, 1, 1)
	g.Set(2, 0, 0, 1)
	r := maths.Ray{At: maths.V(1, 0, 0), Dir: maths.V(1, 0, 0)}
	for _, near := range []float64{0, 0.3} {
		if d, ok := g.Hit(r, near, math.Inf(1)); ok {
			t.Errorf("from near %v: hit at %v in an empty cell", near, d)
		}
	}
}

// TestNormalsOnEveryFaceOfACornerVoxel
//
//	tests: Grid.Normal
//	behaviour: each of the six faces of a lone voxel in the corner of a grid has its own face as the normal
//	added: 2026-12-01
//
// A lone voxel in the corner of a larger grid: each of its six faces,
// including the faces that open onto nothing at the grid's edge.
func TestNormalsOnEveryFaceOfACornerVoxel(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(0, 0, 0, 1) // centre minus 1 on each axis, spans minus 1.5 to minus 0.5
	c := maths.V(-1, -1, -1)
	for _, k := range []struct {
		offset maths.Vec
		want   maths.Vec
	}{
		{maths.V(0.5, 0.2, -0.1), maths.V(1, 0, 0)},
		{maths.V(-0.5, 0.1, 0.2), maths.V(-1, 0, 0)},
		{maths.V(0.1, 0.5, -0.2), maths.V(0, 1, 0)},
		{maths.V(-0.2, -0.5, 0.1), maths.V(0, -1, 0)},
		{maths.V(0.2, -0.1, 0.5), maths.V(0, 0, 1)},
		{maths.V(0.1, 0.2, -0.5), maths.V(0, 0, -1)},
	} {
		p := c.Add(k.offset)
		if n := g.Normal(p); n != k.want {
			t.Errorf("at %v the normal is %v, wanted %v", p, n, k.want)
		}
	}
}

// TestNormalsAwayFromACornerVoxelAreNone
//
//	tests: Grid.Normal
//	behaviour: points in the cells of a grid with no voxel beside them have the zero normal
//	anti-test of: TestNormalsOnEveryFaceOfACornerVoxel
//	added: 2026-12-10
//
// Cells of a grid that have no filled voxel beside them have no normal, the
// corner ones included, though the grid's edge is as near as it is to the
// voxel's own faces.
func TestNormalsAwayFromACornerVoxelAreNone(t *testing.T) {
	g := grid(3, 3, 3, 1)
	g.Set(0, 0, 0, 1)
	for _, p := range []maths.Vec{maths.V(1, 1, 1), maths.V(1, 1, -1),
		maths.V(1, -1, 1), maths.V(0.9, 0.8, 1.2)} {
		if n := g.Normal(p); n != (maths.Vec{}) {
			t.Errorf("at %v, with no voxel beside it, the normal is %v", p, n)
		}
	}
}

// TestNormalsOnTheOuterFacesOfABlock
//
//	tests: Grid.Normal
//	behaviour: the outer faces of a block of touching voxels, mid grid or in its corner, face outwards
//	added: 2026-12-01
//
// A 2 by 2 by 2 block of touching voxels: one in the middle of a grid, and
// one in its corner, so the scan of the neighbours runs out at the grid's
// edge on one side.
func TestNormalsOnTheOuterFacesOfABlock(t *testing.T) {
	middle := grid(4, 4, 4, 1)
	corner := grid(4, 4, 4, 1)
	for x := 1; x <= 2; x++ {
		for y := 1; y <= 2; y++ {
			for z := 1; z <= 2; z++ {
				middle.Set(x, y, z, 1)
			}
		}
	}
	for x := 0; x <= 1; x++ {
		for y := 0; y <= 1; y++ {
			for z := 0; z <= 1; z++ {
				corner.Set(x, y, z, 1)
			}
		}
	}
	for _, k := range []struct {
		name string
		g    *voxel.Grid
		p    maths.Vec
		want maths.Vec
	}{
		{"middle, plus x", middle, maths.V(1, 0.3, -0.4), maths.V(1, 0, 0)},
		{"middle, minus x", middle, maths.V(-1, 0.3, -0.4), maths.V(-1, 0, 0)},
		{"middle, plus y", middle, maths.V(0.3, 1, -0.4), maths.V(0, 1, 0)},
		{"middle, minus y", middle, maths.V(0.3, -1, -0.4), maths.V(0, -1, 0)},
		{"middle, plus z", middle, maths.V(0.3, -0.4, 1), maths.V(0, 0, 1)},
		{"middle, minus z", middle, maths.V(0.3, -0.4, -1), maths.V(0, 0, -1)},
		{"corner, minus x at the grid edge", corner, maths.V(-2, -1.3, -0.4), maths.V(-1, 0, 0)},
		{"corner, plus x", corner, maths.V(0, -1.3, -0.4), maths.V(1, 0, 0)},
		{"corner, plus z", corner, maths.V(-1.3, -0.4, 0), maths.V(0, 0, 1)},
	} {
		if n := k.g.Normal(k.p); n != k.want {
			t.Errorf("%s at %v: normal %v, wanted %v", k.name, k.p, n, k.want)
		}
	}
}

// TestNormalsInsideARingOfVoxelsFaceInward
//
//	tests: Grid.Normal
//	behaviour: a point in an empty cell walled in by voxels has the normal of the wall's inner face
//	anti-test of: TestNormalsOnTheOuterFacesOfABlock
//	added: 2026-12-10
//
// Inside a ring of voxels round an empty cell the faces look in: a point in
// the cell beside the plus x wall faces minus x, where the same wall seen
// from outside faces plus x.
func TestNormalsInsideARingOfVoxelsFaceInward(t *testing.T) {
	g := grid(3, 3, 3, 1)
	for x := range 3 {
		for y := range 3 {
			for z := range 3 {
				if x != 1 || y != 1 || z != 1 {
					g.Set(x, y, z, 1)
				}
			}
		}
	}
	for _, k := range []struct{ p, want maths.Vec }{
		{maths.V(0.4, 0.05, 0.02), maths.V(-1, 0, 0)},
		{maths.V(-0.4, 0.05, 0.02), maths.V(1, 0, 0)},
		{maths.V(0.02, 0.4, 0.05), maths.V(0, -1, 0)},
		{maths.V(0.02, 0.05, -0.4), maths.V(0, 0, 1)},
	} {
		if n := g.Normal(k.p); n != k.want {
			t.Errorf("at %v the normal is %v, wanted %v", k.p, n, k.want)
		}
	}
}

// TestSmoothPaintFacesAlongItsSurface
//
//	tests: Grid.Normal
//	behaviour: a smooth paint faces out of a wall and along a stair's slope; a sharp paint faces its cube
//	added: 2026-12-01
//
// A smooth paint faces along the surface it stands in for and not along its
// cubes: a flat wall faces straight out; a stair at forty-five degrees in x
// and y, and one in y and z, face their slopes; a flat top still faces up.
func TestSmoothPaintFacesAlongItsSurface(t *testing.T) {
	wall := grid(5, 5, 5, 1)
	wall.Smooth[1] = true
	for x := 0; x <= 1; x++ { // a wall two thick, from minus 2.5 to minus 0.5
		for y := range 5 {
			for z := range 5 {
				wall.Set(x, y, z, 1)
			}
		}
	}
	if p, n := maths.V(-0.5, 0.3, -0.2), wall.Normal(maths.V(-0.5, 0.3, -0.2)); !sameVec(n, maths.V(1, 0, 0), 1e-9) {
		t.Errorf("smooth wall faces %v at %v, wanted plus x", n, p)
	}
	// stair is a grid of 9 cubes a side, the cube at index i centred on i
	// minus 4, filled where the centres satisfy under.
	stair := func(smooth bool, under func(x, y, z int) bool) *voxel.Grid {
		g := grid(9, 9, 9, 1)
		g.Smooth[1] = smooth
		for z := range 9 {
			for y := range 9 {
				for x := range 9 {
					if under(x, y, z) {
						g.Set(x, y, z, 1)
					}
				}
			}
		}
		return g
	}
	inX := func(x, y, z int) bool { return x+y < 8 }
	inZ := func(x, y, z int) bool { return y < z }
	// the cube centred on minus 1, 0, 0 is the surface cube; this point is
	// in the air just past its plus x face, and nearest to it
	p, s := maths.V(-0.4, 0.4, 0), 1/math.Sqrt2
	if n := stair(true, inX).Normal(p); !sameVec(n, maths.V(s, s, 0), 1e-9) {
		t.Errorf("smooth stair in x faces %v, wanted %v", n, maths.V(s, s, 0))
	}
	if n := stair(false, inX).Normal(p); n != maths.V(1, 0, 0) {
		t.Errorf("sharp stair in x faces %v, wanted its cube's plus x", n)
	}
	// a point on the top face of the step at y 3, z 4, mid grid
	top := maths.V(0, -0.5+0.001, 0)
	if n := stair(true, inZ).Normal(top); !n.Near(maths.V(0, 1, -1).Unit(), 0.15) {
		t.Errorf("smooth stair in z faces %v, wanted about up and minus z", n)
	}
	if n := stair(false, inZ).Normal(top); n != maths.V(0, 1, 0) {
		t.Errorf("sharp stair in z faces %v, wanted straight up", n)
	}
	flat := stair(true, func(x, y, z int) bool { return y < 4 })
	if n := flat.Normal(top); !n.Near(maths.V(0, 1, 0), 1e-9) {
		t.Errorf("smooth flat top faces %v, wanted straight up", n)
	}
}

// TestSmoothBuriedVoxelFallsBackToTheFace
//
//	tests: Grid.Normal
//	behaviour: a smooth voxel buried on every side has no slope; its normal is the cube face most toward the point
//	anti-test of: TestSmoothPaintFacesAlongItsSurface
//	added: 2026-12-01
//
// A smooth voxel buried on every side has no slope of its own; its normal
// falls back to the cube face the point is furthest towards, and it is never
// zero.
func TestSmoothBuriedVoxelFallsBackToTheFace(t *testing.T) {
	g := grid(7, 7, 7, 1)
	g.Smooth[1] = true
	for x := range 7 {
		for y := range 7 {
			for z := range 7 {
				g.Set(x, y, z, 1)
			}
		}
	}
	// the centre cube, with its six neighbours and everything round it
	// filled; a point a little to plus x is nearest to it
	if n := g.Normal(maths.V(0.1, 0, 0)); n != maths.V(1, 0, 0) {
		t.Errorf("buried voxel faces %v, wanted plus x", n)
	}
	// a point further towards minus y is nearest to the same cube, and its
	// furthest face is minus y
	if n := g.Normal(maths.V(0.1, -0.3, 0.2)); n != maths.V(0, -1, 0) {
		t.Errorf("buried voxel faces %v, wanted minus y", n)
	}
}
