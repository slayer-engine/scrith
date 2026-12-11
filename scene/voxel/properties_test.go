package voxel_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
	"pgregory.net/rapid"
)

// offCell is added to every drawn point and way. Rapid draws round numbers
// first, and a ray that runs exactly along a face between two cells is met
// by the march and passed by the walk: a tie, not a fault. The offsets are
// irrational, so no drawn ray lies in a face.
var offCell = maths.V(math.Sqrt2*1e-3, math.Sqrt(3)*1e-3, math.Sqrt(5)*1e-3)

// touch is how near the march must come to a filled voxel, in lengths of
// a voxel, to have met it.
const touch = 1e-10

// mostMarches is how many steps the march may take before the test says
// it did not settle.
const mostMarches = 1 << 21

// drawnGrid is a small grid of a drawn size and shape, some of its voxels
// filled with one of three paints.
func drawnGrid(draw *rapid.T) *voxel.Grid {
	nx := rapid.IntRange(1, 5).Draw(draw, "across")
	ny := rapid.IntRange(1, 5).Draw(draw, "up")
	nz := rapid.IntRange(1, 5).Draw(draw, "deep")
	size := rapid.Float64Range(0.25, 2).Draw(draw, "size")
	g, err := voxel.New(maths.V(float64(nx), float64(ny), float64(nz)), size)
	if err != nil {
		draw.Fatal(err)
	}
	cells := nx * ny * nz
	filled := rapid.SliceOfN(rapid.IntRange(0, cells-1), 0, cells).
		Draw(draw, "filled")
	for _, at := range filled {
		g.Set(at%nx, at/nx%ny, at/(nx*ny), voxel.Voxel(1+at%3))
	}
	return g
}

// reach is a length past which a ray from near the grid has left it.
func reach(g *voxel.Grid) float64 { return 2 * g.Bounds().Max.Len() }

// drawnRay is a ray from somewhere about the grid, inside its box or
// out, in any way at all.
func drawnRay(draw *rapid.T, g *voxel.Grid) maths.Ray {
	far := reach(g)
	place := func(name string) float64 {
		return rapid.Float64Range(-far, far).Draw(draw, name)
	}
	way := func(name string) float64 {
		return rapid.Float64Range(-1, 1).Draw(draw, name)
	}
	at := maths.V(place("x"), place("y"), place("z")).Add(offCell)
	dir := maths.V(way("east"), way("up"), way("south")).Add(offCell)
	return maths.Ray{At: at, Dir: dir.Unit()}
}

// marched is where a ray first comes within touch of a filled voxel,
// stepping by Distance, which is never more than the way to one, so the
// march cannot step over a voxel. A start inside one meets it at once.
func marched(draw *rapid.T, g *voxel.Grid, r maths.Ray,
	far float64) (float64, bool) {
	t := 0.0
	for range mostMarches {
		d := g.Distance(r.At.Add(r.Dir.Scale(t)))
		if d < touch*g.Size() {
			return t, true
		}
		t += d
		if t > far {
			return 0, false
		}
	}
	draw.Fatalf("the march along %v did not settle", r)
	return 0, false
}

// TestHitAgreesWithTheMarchOnRandomGrids
//
//	tests: Grid.Hit, Grid.Distance
//	behaviour: on random grids and rays the walk and the march both meet a voxel or neither, at one place
//	added: 2026-12-02
//
// Where both meet a voxel, it is at the same place, a place on a surface.
func TestHitAgreesWithTheMarchOnRandomGrids(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		r := drawnRay(draw, g)
		far := 2 * reach(g)
		walked, hit := g.Hit(r, 0, far)
		stepped, met := marched(draw, g, r, far)
		if hit != met {
			draw.Fatalf("%v: the walk met %v at %v, the march %v at %v",
				r, hit, walked, met, stepped)
		}
		if !hit {
			return
		}
		// the march stops short by at most touch over how squarely the ray
		// meets the face, and the offsets keep that above a thousandth
		if math.Abs(walked-stepped) > 1e-5*g.Size() {
			draw.Fatalf("%v: the walk met at %v, the march at %v", r,
				walked, stepped)
		}
		if d := g.Distance(r.At.Add(r.Dir.Scale(walked))); d > 1e-9 {
			draw.Fatalf("%v: met at %v, %v from any voxel", r, walked, d)
		}
	})
}

// TestAnEmptyGridIsNeverHit
//
//	tests: Grid.Hit, Grid.Distance
//	behaviour: across random empty grids and rays neither the walk nor the march meets a voxel
//	anti-test of: TestHitAgreesWithTheMarchOnRandomGrids
//	added: 2026-12-10
func TestAnEmptyGridIsNeverHit(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		for z := range int(g.Dims().Z) {
			for y := range int(g.Dims().Y) {
				for x := range int(g.Dims().X) {
					g.Set(x, y, z, voxel.Empty)
				}
			}
		}
		r := drawnRay(draw, g)
		far := 2 * reach(g)
		if met, hit := g.Hit(r, 0, far); hit {
			draw.Fatalf("%v met an empty grid at %v", r, met)
		}
		if _, met := marched(draw, g, r, far); met {
			draw.Fatalf("%v: the march met an empty grid", r)
		}
	})
}

// TestHitIsNeverBeforeNearNorAfterFar
//
//	tests: Grid.Hit
//	behaviour: whatever near and far are, a hit is between them or there is none
//	added: 2026-12-02
//
// Whatever near and far are, a ray is met between them or not at all: a voxel
// before near is passed by, and one after far is not reached.
func TestHitIsNeverBeforeNearNorAfterFar(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		r := drawnRay(draw, g)
		near := rapid.Float64Range(0, reach(g)).Draw(draw, "near")
		far := near + rapid.Float64Range(0, reach(g)).Draw(draw, "length")
		if met, hit := g.Hit(r, near, far); hit && (met < near || met > far) {
			draw.Fatalf("%v between %v and %v met at %v", r, near, far, met)
		}
	})
}

// TestAWindowAroundAHitStillFindsIt
//
//	tests: Grid.Hit
//	behaviour: a window of near and far round the first hit meets it at the same place; one ending before, nothing
//	anti-test of: TestHitIsNeverBeforeNearNorAfterFar
//	regression of: testdata/rapid/TestAWindowAroundAHitStillFindsIt/TestAWindowAroundAHitStillFindsIt-20261210124041-56234.fail
//	added: 2026-12-10
//
// The near and far bound the hit and do not move it.
func TestAWindowAroundAHitStillFindsIt(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		r := drawnRay(draw, g)
		met, hit := g.Hit(r, 0, 2*reach(g))
		if !hit {
			return
		}
		margin := 1e-3 * g.Size()
		if again, ok := g.Hit(r, max(0, met-margin), met+margin); !ok || math.Abs(again-met) > 1e-9 {
			draw.Fatalf("%v: the first hit at %v, in a window round it %v, %v",
				r, met, again, ok)
		}
		if met > margin {
			if early, ok := g.Hit(r, 0, met-margin); ok {
				draw.Fatalf("%v: first hit at %v, a window to %v met at %v",
					r, met, met-margin, early)
			}
		}
	})
}

// TestNormalsAreUnitOrZero
//
//	tests: Grid.Normal
//	behaviour: a normal is one long or zero, and where a ray met a sharp grid it faces against the ray
//	added: 2026-12-02
//
// The normal is nothing at all where nothing is filled nearby; at a place a
// ray from outside met a sharp grid it faces back against the ray, the face
// the ray came in by.
func TestNormalsAreUnitOrZero(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		sharp := rapid.Bool().Draw(draw, "sharp")
		for paint := range 4 {
			g.Smooth[paint] = !sharp
		}
		r := drawnRay(draw, g)
		for _, p := range []maths.Vec{r.At, r.At.Add(r.Dir)} {
			if n := g.Normal(p); n != (maths.Vec{}) &&
				math.Abs(n.Len()-1) > 1e-12 {
				draw.Fatalf("at %v the normal %v is %v long", p, n, n.Len())
			}
		}
		met, hit := g.Hit(r, 0, 2*reach(g))
		if !hit || g.Distance(r.At) <= 0 {
			return
		}
		n := g.Normal(r.At.Add(r.Dir.Scale(met)))
		if math.Abs(n.Len()-1) > 1e-12 {
			draw.Fatalf("%v met a surface whose normal is %v", r, n)
		}
		if sharp && n.Dot(r.Dir) >= 0 {
			draw.Fatalf("%v met a face turned away, %v", r, n)
		}
	})
}

// TestNormalsOfAnEmptyGridAreNone
//
//	tests: Grid.Normal
//	behaviour: at any drawn point of a grid with nothing filled the normal is the zero vector
//	anti-test of: TestNormalsAreUnitOrZero
//	added: 2026-12-10
//
// Every point, drawn about the grid or far from it, has the zero normal.
func TestNormalsOfAnEmptyGridAreNone(t *testing.T) {
	rapid.Check(t, func(draw *rapid.T) {
		g := drawnGrid(draw)
		for z := range int(g.Dims().Z) {
			for y := range int(g.Dims().Y) {
				for x := range int(g.Dims().X) {
					g.Set(x, y, z, voxel.Empty)
				}
			}
		}
		if p := drawnRay(draw, g).At; g.Normal(p) != (maths.Vec{}) {
			draw.Fatalf("at %v an empty grid has the normal %v", p, g.Normal(p))
		}
	})
}

// TestUsesSaysWhichPaintsAreWorn
//
//	tests: Grid.Uses
//	behaviour: a paint that was set is worn, one never set is not, and the empty paint never is
//	added: 2026-12-02
func TestUsesSaysWhichPaintsAreWorn(t *testing.T) {
	g := grid(2, 2, 2, 1)
	g.Set(1, 0, 1, 9)
	if !g.Uses(9) || g.Uses(8) || g.Uses(voxel.Empty) {
		t.Errorf("uses 9 %v, 8 %v, empty %v", g.Uses(9), g.Uses(8),
			g.Uses(voxel.Empty))
	}
}

// TestAnEmptyGridWearsNoPaint
//
//	tests: Grid.Uses
//	behaviour: a grid with nothing set wears no paint, of any number
//	anti-test of: TestUsesSaysWhichPaintsAreWorn
//	added: 2026-12-10
func TestAnEmptyGridWearsNoPaint(t *testing.T) {
	g := grid(2, 2, 2, 1)
	for paint := range 256 {
		if g.Uses(voxel.Voxel(paint)) {
			t.Errorf("an empty grid wears paint %d", paint)
		}
	}
}
