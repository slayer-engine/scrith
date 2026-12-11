package voxel

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
)

// a voxset is a timed shape, so staging ticks it once a picture
var _ shape.Timed = Set{}

// pair is a grid of two voxels side by side along x, one metre each, so
// their middles are at x -0.5 and 0.5.
func pair(t *testing.T) *Grid {
	t.Helper()
	g, err := New(maths.V(2, 1, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	g.Set(1, 0, 0, 1)
	return g
}

// outward moves every voxel away from the voxset's middle by its own
// middle times an amount that is one at a second and nought at nought
// and at two: out, and back.
func outward(home Home, at time.Duration) Pose {
	amount := math.Sin(math.Pi * at.Seconds() / 2)
	if at <= 0 || at >= 2*time.Second {
		amount = 0
	}
	return Pose{Offset: home.Middle.Scale(amount)}
}

// TestAVoxsetAtHomeIsItsGrid
//
//	tests: Set.Tick
//	behaviour: a voxset with no motion, every voxel home, or at rest within rounding, ticks to its own grid
//	added: 2026-12-08
//
// A voxset at rest in the identity turn with an offset of the size of
// rounding ticks to its own grid: that is how a skeleton's carrying leaves a
// body at rest.
func TestAVoxsetAtHomeIsItsGrid(t *testing.T) {
	g := pair(t)
	if got := (Set{Grid: g}).Tick(time.Second); got != shape.Shape(g) {
		t.Error("a voxset with no motion is not its grid")
	}
	set := Set{Grid: g, Motion: outward}
	for _, at := range []time.Duration{0, 2 * time.Second} {
		if got := set.Tick(at); got != shape.Shape(g) {
			t.Errorf("at %v, every voxel home, the voxset is not its grid", at)
		}
	}
	rounded := func(home Home, at time.Duration) Pose {
		return Pose{Offset: maths.V(1e-15, -1e-15, 0), Turn: maths.Identity}
	}
	if got := (Set{Grid: g, Motion: rounded}).Tick(time.Second); got != shape.Shape(g) {
		t.Error("a voxset at rest, turned by the identity, is not its grid")
	}
}

// TestAVoxsetMovedAVisibleAmountIsNotItsGrid
//
//	tests: Set.Tick
//	behaviour: an offset of a hundredth of a voxel, a hundredth of a radian or a voxel sent out is apart
//	anti-test of: TestAVoxsetAtHomeIsItsGrid
//	added: 2026-12-08
//
// A voxel sent out and not yet back is seen, so the voxset is apart.
func TestAVoxsetMovedAVisibleAmountIsNotItsGrid(t *testing.T) {
	if _, apart := (Set{Grid: pair(t), Motion: outward}).Tick(time.Second).(*Apart); !apart {
		t.Error("a voxset with its voxels sent out is its grid")
	}
	moves := map[string]Pose{
		"offset": {Offset: maths.V(.01, 0, 0), Turn: maths.Identity},
		"turn":   {Turn: maths.Rotation(maths.ZAxis, .01)},
	}
	for name, pose := range moves {
		motion := func(home Home, at time.Duration) Pose { return pose }
		if _, apart := (Set{Grid: pair(t), Motion: motion}).Tick(time.Second).(*Apart); !apart {
			t.Errorf("a voxset moved by a visible %s is its grid", name)
		}
	}
}

// countedOutward is outward that counts the voxels it was asked about.
func countedOutward(asked *int) Motion {
	return func(home Home, at time.Duration) Pose {
		*asked++
		return outward(home, at)
	}
}

// TestTheShapeAndThePaintShareOneMoment
//
//	tests: NewSet, Set.Tick
//	behaviour: a voxset made by NewSet moves its voxels once a moment; its shape and paint share them
//	added: 2026-12-08
//
// A voxset made by NewSet moves its voxels once for a moment, and its shape
// and its paint are of the same voxels apart.
func TestTheShapeAndThePaintShareOneMoment(t *testing.T) {
	asked := 0
	set := NewSet(pair(t), countedOutward(&asked))
	apart, ok := set.Tick(time.Second).(*Apart)
	if !ok {
		t.Fatal("the voxset is not apart")
	}
	painted := set.Paint().(texture.Timed).Tick(time.Second).(apartPaint)
	if painted.a != apart {
		t.Error("the paint was made from other voxels than the shape's")
	}
	if asked != 2 {
		t.Errorf("the motion was asked %d times for two voxels at one moment, want 2", asked)
	}
}

// TestAnotherMomentOrALiteralMakesItsOwn
//
//	tests: NewSet, Set.Tick
//	behaviour: a new moment moves the voxels again, and a voxset written as a literal remembers nothing
//	anti-test of: TestTheShapeAndThePaintShareOneMoment
//	added: 2026-12-08
//
// A new moment moves the voxels again, and a voxset written as a literal
// remembers nothing, so its shape and paint are each made afresh.
func TestAnotherMomentOrALiteralMakesItsOwn(t *testing.T) {
	asked := 0
	set := NewSet(pair(t), countedOutward(&asked))
	first, second := set.Tick(time.Second), set.Tick(time.Second/2)
	if first == second || asked != 4 {
		t.Errorf("two moments were asked %d times, want 4, and made apart", asked)
	}
	asked = 0
	literal := Set{Grid: pair(t), Motion: countedOutward(&asked)}
	literal.Tick(time.Second)
	literal.Paint().(texture.Timed).Tick(time.Second)
	if asked != 4 {
		t.Errorf("a literal voxset asked %d times, want 4", asked)
	}
}

// TestAnExplodedVoxsetOpensAGap
//
//	tests: Apart.Hit, Apart.Normal, Apart.Bounds
//	behaviour: voxels moved apart keep their size: a ray down the middle passes between, one onto a voxel meets it
//	added: 2026-12-08
//
// A ray onto a moved voxel meets its face where the motion put it.
func TestAnExplodedVoxsetOpensAGap(t *testing.T) {
	apart, ok := (Set{Grid: pair(t), Motion: outward}).Tick(time.Second).(*Apart)
	if !ok {
		t.Fatal("the exploded voxset is not apart")
	}
	if _, met := apart.Hit(maths.Ray{At: maths.V(0, -5, 0), Dir: maths.YAxis}, 0, 20); met {
		t.Error("a ray down the gap met a voxel")
	}
	// the right voxel's middle went from 0.5 to 1, so it spans 0.5 to 1.5
	from := maths.Ray{At: maths.V(5, 0, 0), Dir: maths.XAxis.Neg()}
	at, met := apart.Hit(from, 0, 20)
	if !met || math.Abs(at-3.5) > 1e-9 {
		t.Fatalf("a ray onto the right voxel met it at %v, %t; want 3.5", at, met)
	}
	if n := apart.Normal(from.Point(at)); n != maths.XAxis {
		t.Errorf("normal on its face %v, want +x", n)
	}
	if b := apart.Bounds(); math.Abs(b.Max.X-1.5) > 1e-9 || math.Abs(b.Min.X+1.5) > 1e-9 {
		t.Errorf("bounds %v, want x from -1.5 to 1.5", b)
	}
}

// TestAGridAtHomeHasNoGapDownItsMiddle
//
//	tests: Grid.Hit
//	behaviour: the pair of voxels at home are met by a ray down the line between them, where moved apart it passes
//	anti-test of: TestAnExplodedVoxsetOpensAGap
//	added: 2026-12-10
//
// A voxset whose voxels are at home has no gap: the same ray down the middle
// of the pair meets the voxels' top.
func TestAGridAtHomeHasNoGapDownItsMiddle(t *testing.T) {
	at, met := pair(t).Hit(maths.Ray{At: maths.V(0, -5, 0), Dir: maths.YAxis}, 0, 20)
	if !met || math.Abs(at-4.5) > 1e-9 {
		t.Errorf("a ray down the seam met at %v, %t; want 4.5", at, met)
	}
}

// TestCutsTravelWithTheirVoxels
//
//	tests: Apart.Hit
//	behaviour: a voxel moved away from home keeps its kind, so the cut part of a moved wedge lets a ray through
//	added: 2026-12-08
//
// A voxel away from home keeps its kind: the cut part of a moved wedge still
// lets a ray through.
func TestCutsTravelWithTheirVoxels(t *testing.T) {
	g := pair(t)
	g.SetKind(1, 0, 0, Wedge(0, 2, 1, 1))
	apart := (Set{Grid: g, Motion: outward}).Tick(time.Second).(*Apart)
	// the right voxel spans x 0.5 to 1.5 and z -0.5 to 0.5; its wedge
	// cuts away the +x +z edge
	if _, met := apart.Hit(maths.Ray{At: maths.V(1.4, -5, .4), Dir: maths.YAxis}, 0, 20); met {
		t.Error("a ray through the moved wedge's cut corner met it")
	}
	if _, met := apart.Hit(maths.Ray{At: maths.V(.6, -5, -.4), Dir: maths.YAxis}, 0, 20); !met {
		t.Error("a ray through the moved wedge's kept part missed it")
	}
}

// TestACubeMovedApartIsMetAtItsCorner
//
//	tests: Apart.Hit
//	behaviour: the same moved voxel left a cube is met by the ray through the corner a wedge cuts away
//	anti-test of: TestCutsTravelWithTheirVoxels
//	added: 2026-12-10
//
// A cube moved the same way is met through the corner a wedge would cut.
func TestACubeMovedApartIsMetAtItsCorner(t *testing.T) {
	apart := (Set{Grid: pair(t), Motion: outward}).Tick(time.Second).(*Apart)
	if _, met := apart.Hit(maths.Ray{At: maths.V(1.4, -5, .4), Dir: maths.YAxis}, 0, 20); !met {
		t.Error("a ray through the moved cube's corner missed it")
	}
}

// TestPaintGoesWithItsVoxel
//
//	tests: Set.Paint
//	behaviour: a voxel's paint travels with it: where it went when apart, the grid's again at home
//	added: 2026-12-08
func TestPaintGoesWithItsVoxel(t *testing.T) {
	g := pair(t)
	red, blue := maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	g.Palette[1], g.Palette[2] = red, blue
	g.Set(1, 0, 0, 2)
	paint := (Set{Grid: g, Motion: outward}).Paint().(texture.Timed)
	if got := paint.Tick(time.Second).At(maths.V(1.4, 0, 0)); got != blue {
		t.Errorf("paint where the right voxel went %v, want blue", got)
	}
	if got := paint.Tick(2 * time.Second).At(maths.V(.4, 0, 0)); got != blue {
		t.Errorf("paint at the right voxel's home, back again, %v, want blue", got)
	}
	if got := paint.Tick(time.Second).At(maths.V(-1.4, 0, 0)); got != red {
		t.Errorf("paint where the left voxel went %v, want red", got)
	}
}

// TestAVoxelThatStaysKeepsItsPaintAtHome
//
//	tests: Set.Paint
//	behaviour: where only the right voxel is moved, the left voxel's paint is still at the left voxel's home
//	anti-test of: TestPaintGoesWithItsVoxel
//	added: 2026-12-10
//
// A voxel the motion leaves where it is keeps its paint there: only the voxel
// sent out takes its paint with it.
func TestAVoxelThatStaysKeepsItsPaintAtHome(t *testing.T) {
	g := pair(t)
	red, blue := maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	g.Palette[1], g.Palette[2] = red, blue
	g.Set(1, 0, 0, 2)
	rightOnly := func(home Home, at time.Duration) Pose {
		if home.X > 0 {
			return outward(home, at)
		}
		return Pose{}
	}
	paint := (Set{Grid: g, Motion: rightOnly}).Paint().(texture.Timed).Tick(time.Second)
	if got := paint.At(maths.V(-.4, 0, 0)); got != red {
		t.Errorf("paint at the left voxel, which stayed, %v, want red", got)
	}
	if got := paint.At(maths.V(1.4, 0, 0)); got != blue {
		t.Errorf("paint where the right voxel went %v, want blue", got)
	}
}

// TestCastPaintsEachVoxelItsPartsColour
//
//	tests: Cast
//	behaviour: a cast of two parts fills each voxel with its part's colour or texture, centred on their box
//	added: 2026-12-08
func TestCastPaintsEachVoxelItsPartsColour(t *testing.T) {
	left := Part{Shape: shape.Sphere{Radius: 1}, At: maths.NewSubspace(maths.V(-1, 0, 0), maths.Local().Orientation, 1), Colour: maths.RGB(1, 0, 0)}
	right := Part{Shape: shape.Sphere{Radius: 1}, At: maths.NewSubspace(maths.V(1, 0, 0), maths.Local().Orientation, 1),
		Texture: texture.Checker(100, maths.RGB(0, 1, 0), maths.RGB(0, 1, 0))}
	g, middle, err := Cast([]Part{left, right}, 8)
	if err != nil {
		t.Fatal(err)
	}
	if middle.Len() > 1e-9 || g.Dims() != maths.V(8, 4, 4) {
		t.Fatalf("middle %v dims %v, want the origin and 8 by 4 by 4", middle, g.Dims())
	}
	if got := g.Palette[g.At(1, 2, 2)]; got != maths.RGB(1, 0, 0) {
		t.Errorf("a voxel in the left ball is %v, want red", got)
	}
	if got := g.Palette[g.At(6, 2, 2)]; got != maths.RGB(0, 1, 0) {
		t.Errorf("a voxel in the right ball is %v, want its texture's green", got)
	}
	if _, _, err := Cast(nil, 8); err == nil {
		t.Error("a cast of no parts was taken")
	}
}

// TestACastLeavesTheGapBetweenPartsEmpty
//
//	tests: Cast
//	behaviour: two balls apart fill their own voxels and leave the voxel between them empty
//	anti-test of: TestCastPaintsEachVoxelItsPartsColour
//	added: 2026-12-10
//
// A voxel in the gap between two balls is no part of the cast: the voxels the
// two parts leave open stay empty.
func TestACastLeavesTheGapBetweenPartsEmpty(t *testing.T) {
	apart := func(x float64) Part {
		return Part{Shape: shape.Sphere{Radius: 1}, At: maths.NewSubspace(maths.V(x, 0, 0), maths.Local().Orientation, 1), Colour: maths.Grey(1)}
	}
	g, _, err := Cast([]Part{apart(-3), apart(3)}, 14)
	if err != nil {
		t.Fatal(err)
	}
	if g.At(7, 2, 2) != Empty || g.At(2, 2, 2) == Empty {
		t.Errorf("the gap's voxel is %d and a ball's %d, want empty and filled", g.At(7, 2, 2), g.At(2, 2, 2))
	}
}

// TestATurnedVoxelIsTracedTurned
//
//	tests: Apart.Hit, Apart.Normal
//	behaviour: a voxel turned an eighth about z at home is met where its turned corner reaches, on its turned face
//	added: 2026-12-08
//
// A voxel turned an eighth about z at home is met where its turned corner
// reaches, which its cube unturned does not, on its turned face.
func TestATurnedVoxelIsTracedTurned(t *testing.T) {
	eighth := maths.Rotation(maths.ZAxis, math.Pi/4)
	turned := func(home Home, at time.Duration) Pose {
		if home.X == 1 && at > 0 {
			return Pose{Turn: eighth}
		}
		return Pose{}
	}
	g := pair(t)
	from := maths.Ray{At: maths.V(5, .6, 0), Dir: maths.XAxis.Neg()}
	apart, ok := (Set{Grid: g, Motion: turned}).Tick(time.Second).(*Apart)
	if !ok {
		t.Fatal("the voxset with a turned voxel is not apart")
	}
	// the turned cube is a diamond about x .5 reaching .707 each way; at
	// y .6 its edge is at x .5 + .107
	at, met := apart.Hit(from, 0, 20)
	want := 5 - (.5 + math.Sqrt2/2 - .6)
	if !met || math.Abs(at-want) > 1e-9 {
		t.Fatalf("the ray met the turned voxel at %v, %t; want %v", at, met, want)
	}
	if n := apart.Normal(from.Point(at)); n.Sub(eighth.Out(maths.XAxis)).Len() > 1e-9 {
		t.Errorf("normal %v, want the turned face's %v", n, eighth.Out(maths.XAxis))
	}
}

// TestAnUnturnedVoxelIsMissedByTheTurnedRay
//
//	tests: Grid.Hit
//	behaviour: the ray that meets the turned voxel's corner misses the same pair of voxels unturned
//	anti-test of: TestATurnedVoxelIsTracedTurned
//	added: 2026-12-10
//
// The same ray misses the voxels unturned.
func TestAnUnturnedVoxelIsMissedByTheTurnedRay(t *testing.T) {
	from := maths.Ray{At: maths.V(5, .6, 0), Dir: maths.XAxis.Neg()}
	if _, met := pair(t).Hit(from, 0, 20); met {
		t.Error("the same ray met the unturned voxels")
	}
}
