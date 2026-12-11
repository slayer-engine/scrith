package planet

import (
	"math"
	"slices"
	"strings"
	"testing"

	theme "github.com/janearc/libtheme-css/primitives/bands"
	"github.com/slayer-engine/scrith/maths"
)

// stops is the message a function panics with, or nothing if it does not.
func stops(call func()) (message string) {
	defer func() {
		if found := recover(); found != nil {
			message, _ = found.(string)
		}
	}()
	call()
	return ""
}

// TestTheBookOfPicksStopsTheProgramWhenBroken
//
//	tests: readPicks, pick, pickCount
//	behaviour: a broken book, a name it lacks and a count that is not whole each stop the program
//	added: 2026-12-10
func TestTheBookOfPicksStopsTheProgramWhenBroken(t *testing.T) {
	for _, row := range []struct {
		name string
		call func()
		says string
	}{
		{"a broken book", func() { readPicks([]byte("numbers: [")) },
			"broken"},
		{"a name it lacks", func() { pick("no-such-pick") }, "planet"},
		{"a count that is not whole", func() { pickCount("sodium-d2") },
			"counts nothing"},
	} {
		if got := stops(row.call); !strings.Contains(got, row.says) {
			t.Errorf("%s stopped with %q, want %q", row.name, got, row.says)
		}
	}
}

// TestTheBookOfPicksGivesWhatItHolds
//
//	tests: readPicks, pick, pickCount
//	behaviour: the embedded book reads, and gives a number and a whole count by name
//	anti-test of: TestTheBookOfPicksStopsTheProgramWhenBroken
//	added: 2026-12-10
func TestTheBookOfPicksGivesWhatItHolds(t *testing.T) {
	if message := stops(func() { readPicks(picksRaw) }); message != "" {
		t.Fatalf("the embedded book stopped the program: %s", message)
	}
	if got := pick("d-line-share"); got != 0.5 {
		t.Errorf("d-line-share is %g", got)
	}
	if got := pickCount("grain-most-layers"); got != mostLayers {
		t.Errorf("grain-most-layers is %d, want %d", got, mostLayers)
	}
}

// TestABandWithNoWholeNanometreWeighsNothing
//
//	tests: weighed
//	behaviour: a band the observer lists no whole nanometre in weighs nothing
//	added: 2026-12-10
func TestABandWithNoWholeNanometreWeighsNothing(t *testing.T) {
	const narrow = theme.Band(1) // defined: band 1 spans 1.03 to 1.06 nm
	x, y, z := weighed(narrow)
	if x != 0 || y != 0 || z != 0 {
		t.Errorf("a band with no whole nanometre weighs %g %g %g", x, y, z)
	}
}

// TestABandOfVisibleLightWeighsSomething
//
//	tests: weighed
//	behaviour: a band of visible light weighs what the observer gives it
//	anti-test of: TestABandWithNoWholeNanometreWeighsNothing
//	added: 2026-12-10
func TestABandOfVisibleLightWeighsSomething(t *testing.T) {
	const visible = theme.Band(210) // defined: bands 205 to 230 are visible
	x, y, z := weighed(visible)
	if !(x > 0) || !(y > 0) || !(z >= 0) {
		t.Errorf("a visible band weighs %g %g %g", x, y, z)
	}
}

// TestLaidNamesAreCopies
//
//	tests: LaidNumbers, LaidLists
//	behaviour: changing the names read leaves the face's own names whole
//	added: 2026-12-10
func TestLaidNamesAreCopies(t *testing.T) {
	numbers, lists := LaidNumbers(), LaidLists()
	numbers[0], lists[0] = "spoiled", "spoiled"
	if LaidNumbers()[0] == "spoiled" || LaidLists()[0] == "spoiled" {
		t.Error("a name read back changed the laid face's names")
	}
}

// TestLaidNamesCarryEveryNumberAndList
//
//	tests: LaidNumbers, LaidLists
//	behaviour: the names read are the laid face's own, every one of them
//	anti-test of: TestLaidNamesAreCopies
//	added: 2026-12-10
func TestLaidNamesCarryEveryNumberAndList(t *testing.T) {
	if !slices.Equal(LaidNumbers(), laidNumbers) ||
		!slices.Equal(LaidLists(), laidLists) {
		t.Error("the names read are not the laid face's own")
	}
	if !slices.Contains(LaidLists(), "flow") {
		t.Error("the lists lack the flow")
	}
}

// TestAFaceKeepsTheRingsThatShadowIt
//
//	tests: Face.Rings
//	behaviour: a face gives the rings of the body it was made from
//	added: 2026-12-10
func TestAFaceKeepsTheRingsThatShadowIt(t *testing.T) {
	body, err := bareBody(t, 1, nil).Ringed([]Ring{degenerateRing(t)})
	if err != nil {
		t.Fatal(err)
	}
	up := maths.V(0, 0, 1)
	face := NewFace(body, maths.V(0, 1, 0), up, up.Scale(1e9), even(), 1)
	if len(face.Rings()) != 1 {
		t.Errorf("a face of a ringed body has %d rings", len(face.Rings()))
	}
}

// TestAFaceOfABodyWithoutRingsHasNone
//
//	tests: Face.Rings
//	behaviour: a face of a bare body has no rings
//	anti-test of: TestAFaceKeepsTheRingsThatShadowIt
//	added: 2026-12-10
func TestAFaceOfABodyWithoutRingsHasNone(t *testing.T) {
	up := maths.V(0, 0, 1)
	face := NewFace(bareBody(t, 1, nil), maths.V(0, 1, 0), up, up.Scale(1e9),
		even(), 1)
	if len(face.Rings()) != 0 {
		t.Errorf("a bare face has %d rings", len(face.Rings()))
	}
}

// TestAFixedFaceKeepsItsPrimeWhereverTheEyeIs
//
//	tests: NewFaceFixed
//	behaviour: the prime meridian of a fixed face is the prime given, not the eye's
//	added: 2026-12-10
func TestAFixedFaceKeepsItsPrimeWhereverTheEyeIs(t *testing.T) {
	pole, prime := maths.V(0, 1, 0), maths.V(0, 0, 1)
	eye, star := maths.V(1, 0, 1).Scale(1e8), maths.V(1, 0, 0).Scale(1e9)
	face := NewFaceFixed(bareBody(t, 1, nil), pole, prime, star, eye,
		even(), 1)
	if face.ways.front != prime || face.eye != eye {
		t.Errorf("front %v, eye %v, want %v and %v", face.ways.front,
			face.eye, prime, eye)
	}
}

// TestAFaceFromTheEyeTakesItsMeridianFromTheEye
//
//	tests: NewFace
//	behaviour: an ordinary face puts its prime meridian toward the eye, so off the prime a fixed face keeps
//	anti-test of: TestAFixedFaceKeepsItsPrimeWhereverTheEyeIs
//	added: 2026-12-10
func TestAFaceFromTheEyeTakesItsMeridianFromTheEye(t *testing.T) {
	pole, prime := maths.V(0, 1, 0), maths.V(0, 0, 1)
	eye, star := maths.V(1, 0, 1).Scale(1e8), maths.V(1, 0, 0).Scale(1e9)
	face := NewFace(bareBody(t, 1, nil), pole, star, eye, even(), 1)
	if face.ways.front == prime || face.ways.front != eye.Unit() {
		t.Errorf("front %v, want the eye's way %v", face.ways.front,
			eye.Unit())
	}
}

// TestAChartAtIsWithinAtNoWidth
//
//	tests: Chart.At
//	behaviour: the light a chart gives at a point is what it gives for a pixel of no width
//	added: 2026-12-10
func TestAChartAtIsWithinAtNoWidth(t *testing.T) {
	face, radius := chartFace(t)
	chart, _ := NewChart(face, radius, picked(t, "chart-paint-cell")*maths.Degree)
	point := face.ways.toward(picked(t, "chart-paint-down"),
		picked(t, "chart-paint-along")).Scale(radius)
	if got, want := chart.At(point), chart.Within(point, 0); got != want {
		t.Errorf("At reads %v, Within at no width %v", got, want)
	}
}

// TestAChartAtAPointNotSeenIsTheFacesOwn
//
//	tests: Chart.At
//	behaviour: at a point on the far side the chart gives the face's own light
//	anti-test of: TestAChartAtIsWithinAtNoWidth
//	added: 2026-12-10
func TestAChartAtAPointNotSeenIsTheFacesOwn(t *testing.T) {
	face, radius := chartFace(t)
	chart, _ := NewChart(face, radius, picked(t, "chart-paint-cell")*maths.Degree)
	far := face.eye.Unit().Scale(-radius)
	if got, want := chart.At(far), face.At(far); got != want {
		t.Errorf("a far point reads %v, the face %v", got, want)
	}
}

// slabsOver is a ring's slab and the slab of its glow, over the degenerate
// tests' ring made to glow, with the glow's shine and a point in the ring.
func slabsOver(t *testing.T) (RingSlab, RingGlow, *GlowShine, maths.Vec) {
	t.Helper()
	ring, err := degenerateRing(t).Glowing(map[string]float64{"zns-ag": 0.5})
	if err != nil {
		t.Fatal(err)
	}
	slab, err := NewRingSlab(ring, 2)
	if err != nil {
		t.Fatal(err)
	}
	xrays, err := NewXrays(1e10, 30)
	if err != nil {
		t.Fatal(err)
	}
	glow, shine, err := NewRingGlow(ring, 2, 50, xrays, 1)
	if err != nil {
		t.Fatal(err)
	}
	middle := (picked(t, "degenerate-ring-inner") +
		picked(t, "degenerate-ring-outer")) / 2
	return slab, glow, shine, maths.V(middle, 0, 0)
}

// TestARingsSlabsAreMarchedAtTheMiddle
//
//	tests: RingSlab.MarchesAtTheMiddle, RingGlow.MarchesAtTheMiddle
//	behaviour: a ring's slab and its glow's slab are both marched at the middle of each step
//	added: 2026-12-10
func TestARingsSlabsAreMarchedAtTheMiddle(t *testing.T) {
	slab, glow, _, _ := slabsOver(t)
	if !slab.MarchesAtTheMiddle() || !glow.MarchesAtTheMiddle() {
		t.Error("a ring's slab is not marched at the middle")
	}
}

// TestAGlowSlabIsFainterThanItsRingsSlab
//
//	tests: RingSlab.Density, RingGlow.Density
//	behaviour: the glow's slab holds a small share of the density the ring's own holds
//	anti-test of: TestARingsSlabsAreMarchedAtTheMiddle
//	added: 2026-12-10
func TestAGlowSlabIsFainterThanItsRingsSlab(t *testing.T) {
	slab, glow, _, point := slabsOver(t)
	if !(slab.Density(point) > 0) ||
		!(glow.Density(point) < slab.Density(point)) {
		t.Errorf("ring %g, glow %g", slab.Density(point),
			glow.Density(point))
	}
}

// TestASlabAndItsShineReadBackWhatTheyWereMadeWith
//
//	tests: RingSlab.Ring, RingSlab.Half, RingGlow.Ring, RingGlow.Half, RingGlow.Faint, RingGlow.Shine, GlowShine.Yield, GlowShine.Colour, GlowShine.Radius, GlowShine.Lift, GlowShine.Source
//	behaviour: each reader gives the ring, thickness, planet, x-ray band and phosphors it was made with
//	added: 2026-12-10
func TestASlabAndItsShineReadBackWhatTheyWereMadeWith(t *testing.T) {
	slab, glow, shine, _ := slabsOver(t)
	const half, radius = 1.0, 50.0 // defined: thickness 2 and radius 50 above
	if slab.Half() != half || glow.Half() != half ||
		slab.Ring().depth != glow.Ring().depth || glow.Faint() != faintness ||
		glow.Shine() != shine || shine.Radius() != radius {
		t.Errorf("half %g and %g, faint %g, radius %g", slab.Half(),
			glow.Half(), glow.Faint(), shine.Radius())
	}
	want := 0.5 * phosphors["zns-ag"].yield
	lift := radius * math.Sin(30*maths.Degree)
	if shine.Yield() != want || !near(shine.Lift(), lift, 1e-12) ||
		shine.Colour() != shine.colour {
		t.Errorf("yield %g, lift %g", shine.Yield(), shine.Lift())
	}
	source := 1e10 * shine.Lift() * want / (spreading * 2)
	if !near(shine.Source(), source, 1e-12) {
		t.Errorf("source %g, want %g", shine.Source(), source)
	}
}

// TestAShineOfARingWithNoPhosphorsGivesNothing
//
//	tests: GlowShine.Yield, GlowShine.Source
//	behaviour: a glow of a ring with no phosphors has no yield and no source
//	anti-test of: TestASlabAndItsShineReadBackWhatTheyWereMadeWith
//	added: 2026-12-10
func TestAShineOfARingWithNoPhosphorsGivesNothing(t *testing.T) {
	xrays, err := NewXrays(1e10, 30)
	if err != nil {
		t.Fatal(err)
	}
	_, shine, err := NewRingGlow(degenerateRing(t), 2, 50, xrays, 1)
	if err != nil {
		t.Fatal(err)
	}
	if shine.Yield() != 0 || shine.Source() != 0 {
		t.Errorf("yield %g, source %g", shine.Yield(), shine.Source())
	}
}
