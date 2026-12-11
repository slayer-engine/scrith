package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// keptShare is the share of a fine lattice in the unit voxel a kind keeps.
func keptShare(k Kind) float64 {
	const n = 60
	kept := 0
	for z := range n {
		for y := range n {
			for x := range n {
				if k.Keeps(maths.V((float64(x)+.5)/n, (float64(y)+.5)/n, (float64(z)+.5)/n)) {
					kept++
				}
			}
		}
	}
	return float64(kept) / (n * n * n)
}

// TestKindsKeepTheirShare
//
//	tests: Kind.Keeps
//	behaviour: a cube keeps all of a voxel, a wedge half, a pyramid a sixth and a notch five sixths
//	added: 2026-12-08
//
// A cube keeps all of a voxel, a wedge half, a pyramid a sixth and a notch
// five sixths.
func TestKindsKeepTheirShare(t *testing.T) {
	for _, c := range []struct {
		kind Kind
		want float64
	}{{Cube, 1}, {Wedge(0, 2, 1, -1), .5}, {Pyramid(1, -1, 1), 1. / 6}, {Notch(-1, 1, 1), 5. / 6}} {
		if got := keptShare(c.kind); math.Abs(got-c.want) > .01 {
			t.Errorf("kind %d keeps %.3f, want %.3f", c.kind, got, c.want)
		}
	}
}

// TestAKindAndItsOppositeKeepAWholeBetweenThem
//
//	tests: Kind.Keeps
//	behaviour: a pyramid and its corner's notch, and a wedge and its opposite, each keep a whole voxel
//	anti-test of: TestKindsKeepTheirShare
//	added: 2026-12-10
//
// A pyramid and the notch of the same corner, and a wedge and the wedge of
// the opposite signs, keep a whole voxel between them.
func TestAKindAndItsOppositeKeepAWholeBetweenThem(t *testing.T) {
	for _, c := range []struct {
		name        string
		kind, other Kind
	}{
		{"pyramid and notch", Pyramid(1, -1, 1), Notch(1, -1, 1)},
		{"wedge and its opposite", Wedge(0, 2, 1, -1), Wedge(0, 2, -1, 1)},
	} {
		if got := keptShare(c.kind) + keptShare(c.other); math.Abs(got-1) > .01 {
			t.Errorf("%s keep %.3f of a voxel together, want 1", c.name, got)
		}
	}
}

// TestPyramidsKeepTheirCornerAndNotchesCutIt
//
//	tests: Kind.Keeps, Pyramid, Notch
//	behaviour: a pyramid keeps its own corner and not the opposite one, and a notch the reverse
//	added: 2026-12-08
func TestPyramidsKeepTheirCornerAndNotchesCutIt(t *testing.T) {
	near, far := maths.V(.95, .05, .95), maths.V(.05, .95, .05)
	if p := Pyramid(1, -1, 1); !p.Keeps(near) || p.Keeps(far) {
		t.Errorf("pyramid keeps its corner %t, the opposite %t", p.Keeps(near), p.Keeps(far))
	}
	if n := Notch(1, -1, 1); n.Keeps(near) || !n.Keeps(far) {
		t.Errorf("notch keeps its corner %t, the opposite %t", n.Keeps(near), n.Keeps(far))
	}
}

// TestAPyramidOfTheOppositeCornerKeepsTheOtherCorner
//
//	tests: Kind.Keeps, Pyramid, Notch
//	behaviour: a pyramid with its signs turned keeps the corner the first did not, and its notch cuts that corner
//	anti-test of: TestPyramidsKeepTheirCornerAndNotchesCutIt
//	added: 2026-12-10
//
// The pyramid of the opposite corner keeps what the first left, and its notch
// the reverse.
func TestAPyramidOfTheOppositeCornerKeepsTheOtherCorner(t *testing.T) {
	near, far := maths.V(.95, .05, .95), maths.V(.05, .95, .05)
	if p := Pyramid(-1, 1, -1); p.Keeps(near) || !p.Keeps(far) {
		t.Errorf("pyramid keeps the first corner %t, its own %t", p.Keeps(near), p.Keeps(far))
	}
	if n := Notch(-1, 1, -1); !n.Keeps(near) || n.Keeps(far) {
		t.Errorf("notch keeps the first corner %t, its own %t", n.Keeps(near), n.Keeps(far))
	}
}

// TestWedgesKeepAwayFromTheirEdge
//
//	tests: Kind.Keeps, Wedge
//	behaviour: a wedge keeps the side away from the edge its signs name
//	added: 2026-12-08
func TestWedgesKeepAwayFromTheirEdge(t *testing.T) {
	w := Wedge(0, 2, 1, 1)
	if w.Keeps(maths.V(.95, .5, .95)) || !w.Keeps(maths.V(.05, .5, .05)) {
		t.Error("wedge along the +x +z edge does not keep away from it")
	}
}

// TestAWedgeOfTheOppositeEdgeKeepsTheOtherSide
//
//	tests: Kind.Keeps, Wedge
//	behaviour: a wedge on the minus x minus z edge keeps the side near plus x and z, and cuts the edge's
//	anti-test of: TestWedgesKeepAwayFromTheirEdge
//	added: 2026-12-10
//
// A wedge on the opposite edge keeps the side the first cut away.
func TestAWedgeOfTheOppositeEdgeKeepsTheOtherSide(t *testing.T) {
	w := Wedge(0, 2, -1, -1)
	if !w.Keeps(maths.V(.95, .5, .95)) || w.Keeps(maths.V(.05, .5, .05)) {
		t.Error("wedge along the -x -z edge does not keep away from it")
	}
}

// TestEveryKindIsDistinct
//
//	tests: Kinds, Kind.Keeps
//	behaviour: no two of the kinds keep the same part of a voxel
//	added: 2026-12-08
func TestEveryKindIsDistinct(t *testing.T) {
	seen := map[uint64]Kind{}
	for _, k := range Kinds() {
		var mask uint64
		for i := range 64 {
			p := maths.V((float64(i%4)+.5)/4, (float64(i/4%4)+.5)/4, (float64(i/16)+.5)/4)
			if k.Keeps(p) {
				mask |= 1 << i
			}
		}
		if other, ok := seen[mask]; ok {
			t.Errorf("kinds %d and %d keep the same samples", other, k)
		}
		seen[mask] = k
	}
	if len(seen) != kindCount {
		t.Errorf("%d distinct kinds, want %d", len(seen), kindCount)
	}
}

// TestOnlyTheCubeKeepsEverySample
//
//	tests: Kinds, Kind.Keeps
//	behaviour: the cube keeps every sample of a voxel and every other kind misses at least one
//	anti-test of: TestKindsKeepTheirShare
//	added: 2026-12-10
//
// The cube is the one kind that keeps every sample, and every other kind cuts
// something away.
func TestOnlyTheCubeKeepsEverySample(t *testing.T) {
	for _, k := range Kinds() {
		if share := keptShare(k); (share == 1) != (k == Cube) {
			t.Errorf("kind %d keeps %.3f of a voxel", k, share)
		}
	}
}

// TestKindsAreCubesUntilSet
//
//	tests: Grid.SetKind, Grid.KindAt
//	behaviour: voxels are cubes until a kind is set, a set kind reads back, outside the grid ignores a set
//	added: 2026-12-08
func TestKindsAreCubesUntilSet(t *testing.T) {
	g, err := New(maths.V(2, 2, 2), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.SetKind(0, 0, 0, Cube)
	if g.kinds != nil {
		t.Error("setting a cube made a kind list")
	}
	g.SetKind(1, 0, 1, Pyramid(1, 1, 1))
	g.SetKind(5, 5, 5, Notch(1, 1, 1))
	if got := g.KindAt(1, 0, 1); got != Pyramid(1, 1, 1) {
		t.Errorf("kind read back %d, want the pyramid", got)
	}
	if got := g.KindAt(0, 0, 0); got != Cube {
		t.Errorf("unset voxel is kind %d, want a cube", got)
	}
	if got := g.KindAt(5, 5, 5); got != Cube {
		t.Errorf("outside the grid is kind %d, want a cube", got)
	}
}

// TestACubeSetOverAKindMakesTheVoxelACubeAgain
//
//	tests: Grid.SetKind, Grid.KindAt
//	behaviour: setting the cube over a pyramid reads back as a cube
//	anti-test of: TestKindsAreCubesUntilSet
//	added: 2026-12-10
func TestACubeSetOverAKindMakesTheVoxelACubeAgain(t *testing.T) {
	g, err := New(maths.V(2, 2, 2), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.SetKind(1, 0, 1, Pyramid(1, 1, 1))
	g.SetKind(1, 0, 1, Cube)
	if got := g.KindAt(1, 0, 1); got != Cube {
		t.Errorf("kind read back %d, want a cube", got)
	}
}

// TestAWedgeIsMetOnItsSlope
//
//	tests: Grid.Hit, Grid.Normal
//	behaviour: a ray through a wedge's cut part passes, through its kept part meets the slope and its normal
//	added: 2026-12-08
func TestAWedgeIsMetOnItsSlope(t *testing.T) {
	g, err := New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	g.SetKind(0, 0, 0, Wedge(0, 2, 1, 1))
	// the grid runs from -0.5 to 0.5; the wedge keeps x + z at or below 0
	if _, ok := g.Hit(maths.Ray{At: maths.V(.4, -2, .4), Dir: maths.YAxis}, 0, 10); ok {
		t.Error("a ray through the cut corner met the wedge")
	}
	down := maths.Ray{At: maths.V(.2, 0, 3), Dir: maths.ZAxis.Neg()}
	at, ok := g.Hit(down, 0, 10)
	if !ok || math.Abs(at-3.2) > 1e-9 {
		t.Fatalf("a ray down onto the slope met it at %v, %t; want 3.2", at, ok)
	}
	want := maths.V(1, 0, 1).Unit()
	if got := g.Normal(down.Point(at)); got.Sub(want).Len() > 1e-9 {
		t.Errorf("normal on the slope %v, want %v", got, want)
	}
}

// TestACubeIsMetWhereItsWedgeIsCutAway
//
//	tests: Grid.Hit, Grid.Normal
//	behaviour: the same voxel left a cube is met by the ray through the corner the wedge cuts, on a face normal
//	anti-test of: TestAWedgeIsMetOnItsSlope
//	added: 2026-12-10
//
// The same voxel as a cube is met through its corner, where the wedge is cut,
// and its normal there is the face's.
func TestACubeIsMetWhereItsWedgeIsCutAway(t *testing.T) {
	g, err := New(maths.V(1, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	through := maths.Ray{At: maths.V(.4, -2, .4), Dir: maths.YAxis}
	at, ok := g.Hit(through, 0, 10)
	if !ok || math.Abs(at-1.5) > 1e-9 {
		t.Fatalf("a ray through the cube's corner met it at %v, %t; want 1.5", at, ok)
	}
	if got := g.Normal(through.Point(at)); got != maths.V(0, -1, 0) {
		t.Errorf("normal on the cube %v, want its minus y face", got)
	}
}
