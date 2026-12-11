package gas

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/celestial/radiation"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/medium/mediummock"
	"github.com/slayer-engine/scrith/scene/thing"
	"go.uber.org/mock/gomock"
)

// a medium of a gas is an Optical: the compiler holds it to it.
var _ Optical = Of{}

var cube = maths.Box{Min: maths.V(-2, -2, -2), Max: maths.V(2, 2, 2)}

// boxedIn is a mocked medium with the box and nothing else asked of it: no
// span of its own, no motion, and a density only where a test expects it.
func boxedIn(t *testing.T, box maths.Box) *mediummock.MockMedium {
	t.Helper()
	shape := mediummock.NewMockMedium(gomock.NewController(t))
	shape.EXPECT().Bounds().Return(box).AnyTimes()
	return shape
}

// TestOfTakesItsBoundsAndDensityFromItsShape
//
//	tests: Of.Bounds, Of.Density
//	behaviour: the box and the density at a point are the shape's, the point handed on
//	added: 2026-11-01
//
// A medium of a gas has the shape's box and the shape's density at the
// place it is asked of, whatever the gas.
func TestOfTakesItsBoundsAndDensityFromItsShape(t *testing.T) {
	shape := boxedIn(t, cube)
	point := maths.V(1, 2, 3)
	shape.EXPECT().Density(point).Return(0.25)
	o := Of{Shape: shape, In: Haze(), Unit: 1000}
	if got := o.Bounds(); got != cube {
		t.Errorf("the bounds are %v, want %v", got, cube)
	}
	if got := o.Density(point); got != 0.25 {
		t.Errorf("the density at %v is %v, want 0.25", point, got)
	}
}

// TestOfBoundsAndDensityFollowADifferentShape
//
//	tests: Of.Bounds, Of.Density
//	behaviour: two shapes of one gas give two boxes and two densities
//	anti-test of: TestOfTakesItsBoundsAndDensityFromItsShape
//	added: 2026-12-10
//
// The gas and the unit are not the box or the density: another shape,
// with the same gas, gives its own.
func TestOfBoundsAndDensityFollowADifferentShape(t *testing.T) {
	small := maths.Box{Min: maths.V(-1, -1, -1), Max: maths.V(1, 1, 1)}
	shape := boxedIn(t, small)
	shape.EXPECT().Density(maths.Vec{}).Return(4.0)
	o := Of{Shape: shape, In: Haze(), Unit: 1000}
	if got := o.Bounds(); got != small || got == cube {
		t.Errorf("the bounds are %v, want %v and not %v", got, small, cube)
	}
	if got := o.Density(maths.Vec{}); got != 4 {
		t.Errorf("the density is %v, want 4", got)
	}
}

// TestOfSpansByTheShapeThenByTheBox
//
//	tests: Of.Span
//	behaviour: the span is the shape's when it spans, else its box's, and the near and far are handed on
//	added: 2026-11-01
//
// With a shape that spans, the span is the shape's own, handed the near
// and the far it was asked; with one that does not, it is the shape's
// box's. A ray from -5 along x meets the cube of two at 3 and 7.
//
// A ball of radius 2 with the same ray at a height of 1.5 is met by the
// sphere at 5 less and 5 more than the root of 1.75, not by its box at 3;
// asked for a near of 4 and a far of 6 it is met at 4 and 6.
func TestOfSpansByTheShapeThenByTheBox(t *testing.T) {
	ray := maths.Ray{At: maths.V(-5, 0, 0), Dir: maths.V(1, 0, 0)}
	b := Of{Shape: boxedIn(t, cube), In: Haze()}
	enter, leave, ok := b.Span(ray, 0, 100)
	if !ok || enter != 3 || leave != 7 {
		t.Errorf("the box's span is %v to %v (%v), want 3 to 7", enter, leave, ok)
	}
	if _, _, ok := b.Span(maths.Ray{At: maths.V(-5, 3, 0), Dir: maths.V(1, 0, 0)}, 0, 100); ok {
		t.Error("a ray 3 above the cube meets it")
	}
	ball := Of{Shape: medium.Puff{Radius: 2, Thick: 1}, In: Haze()}
	high := maths.Ray{At: maths.V(-5, 1.5, 0), Dir: maths.V(1, 0, 0)}
	enter, leave, ok = ball.Span(high, 0, 100)
	root := math.Sqrt(1.75)
	wantClose(t, "the ball's entry", enter, 5-root)
	wantClose(t, "the ball's exit", leave, 5+root)
	if !ok {
		t.Error("a ray through the ball misses it")
	}
	enter, leave, ok = ball.Span(high, 4, 6)
	if !ok || enter != 4 || leave != 6 {
		t.Errorf("the ball's span from 4 to 6 is %v to %v (%v)", enter, leave, ok)
	}
}

// TestOfSpanMissesWhatItsShapeMisses
//
//	tests: Of.Span
//	behaviour: a ray the shape's box meets but the shape itself does not is a miss
//	anti-test of: TestOfSpansByTheShapeThenByTheBox
//	added: 2026-12-10
//
// A ray at the corner of the cube, two metres up and across, is inside
// the cube's box for a stretch and misses the ball inside it, which at
// that height is not met: the shape's span is the answer, never the box's.
func TestOfSpanMissesWhatItsShapeMisses(t *testing.T) {
	corner := maths.Ray{At: maths.V(-5, 1.9, 1.9), Dir: maths.V(1, 0, 0)}
	if _, _, ok := (Of{Shape: boxedIn(t, cube), In: Haze()}).Span(corner, 0, 100); !ok {
		t.Fatal("a ray through the cube's corner misses the cube")
	}
	ball := Of{Shape: medium.Puff{Radius: 2, Thick: 1}, In: Haze()}
	if enter, leave, ok := ball.Span(corner, 0, 100); ok {
		t.Errorf("the ball is met at %v to %v at its box's corner", enter, leave)
	}
}

// TestOfTicksItsShapeAndKeepsItsGas
//
//	tests: Of.Tick
//	behaviour: a timed shape is ticked at the time given and the gas and unit are kept
//	added: 2026-11-01
//
// A ticked medium of a gas is the shape ticked, asked for the time it was
// ticked at, and the gas kept: the shape of the tick, the gas by name and
// its unit.
func TestOfTicksItsShapeAndKeepsItsGas(t *testing.T) {
	later := maths.Box{Max: maths.V(3, 0, 0)}
	shape := mediummock.NewMockTimed(gomock.NewController(t))
	shape.EXPECT().Tick(3 * time.Second).Return(boxedIn(t, later))
	o := Of{Shape: shape, In: Haze(), Unit: 1000}
	got, ok := o.Tick(3 * time.Second).(Of)
	if !ok {
		t.Fatalf("a ticked medium of gas is not one")
	}
	if got.Bounds() != later {
		t.Errorf("the ticked shape has the box %v, want %v", got.Bounds(), later)
	}
	if got.In.Name != "haze" || got.Unit != 1000 {
		t.Errorf("the ticked medium has the gas %q and the unit %v", got.In.Name, got.Unit)
	}
}

// TestOfTickLeavesAStillShapeAlone
//
//	tests: Of.Tick
//	behaviour: a shape that is not timed gives back the same medium
//	anti-test of: TestOfTicksItsShapeAndKeepsItsGas
//	added: 2026-12-10
//
// A shape that is not timed is the same at every time: the medium comes
// back as it was, and nothing was asked to tick.
func TestOfTickLeavesAStillShapeAlone(t *testing.T) {
	shape := boxedIn(t, cube)
	still := Of{Shape: shape, In: Haze(), Unit: 1000}
	same, ok := still.Tick(3 * time.Second).(Of)
	if !ok || same.Shape != medium.Medium(shape) || same.In.Name != "haze" || same.Unit != 1000 {
		t.Errorf("a medium that does not move was ticked into %v", same)
	}
}

// TestOfGasIsPerItsUnit
//
//	tests: Of.Gas
//	behaviour: the gas's absorption and scattering are multiplied by the unit in metres
//	added: 2026-11-01
//
// A medium's gas is per its own unit: a unit of 1000 metres is the gas
// times 1000; one of a half is half the gas.
func TestOfGasIsPerItsUnit(t *testing.T) {
	for _, c := range []struct{ unit, per float64 }{
		{1000, 1000}, {2, 2}, {1, 1}, {0.5, 0.5},
	} {
		wantUnit(t, c.unit, c.per)
	}
}

// TestAUnitOfNoMetresIsOneMetre
//
//	tests: Of.Gas
//	behaviour: a unit of zero or less is one metre, the gas unscaled
//	anti-test of: TestOfGasIsPerItsUnit
//	added: 2026-12-10
//
// A unit of zero or less is not a unit and is taken as one metre, so the
// gas as it is.
func TestAUnitOfNoMetresIsOneMetre(t *testing.T) {
	for _, unit := range []float64{0, -3} {
		wantUnit(t, unit, 1)
	}
}

// wantUnit is the failure when a medium of a gas of absorption a half and
// scattering a quarter, with this unit, is not those times per.
func wantUnit(t *testing.T, unit, per float64) {
	t.Helper()
	g := Gas{Ranges: map[radiation.Range]Optics{
		thing.Visible(): {Absorb: 0.5, Scatter: 0.25}}}
	band := maths.Band{Nanometres: 550}
	got := Of{In: g, Unit: unit}.Gas()
	if a, s := got.optics(band); a != 0.5*per || s != 0.25*per {
		t.Errorf("a unit of %v gives %v and %v, want %v and %v", unit, a, s,
			0.5*per, 0.25*per)
	}
}
