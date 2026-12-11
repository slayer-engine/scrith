package strategies

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// testAcross is the film of the tests' eye, in pixels across, and testDown
// down; with a lens a quarter turn wide a metre spans testFocal pixels at a
// metre.
const (
	testAcross = 1000
	testDown   = 500
	testFocal  = testAcross / 2
)

// testEye stands at a place looking at another, a quarter turn wide.
func testEye(from, to maths.Vec) Eye {
	return Eye{Place: maths.Subspace{Origin: from,
		Orientation: maths.LookAtUp(from, to, maths.Up)},
		Wide: math.Pi / 2, Across: testAcross, Down: testDown}
}

// ahead is an eye at the origin looking down minus z.
func ahead() Eye { return testEye(maths.Vec{}, maths.V(0, 0, -1)) }

// TestASpanIsTheExtentOverTheDistanceToItsNearSide
//
//	tests: Eye.Span
//	behaviour: a thing spans its extent times the focal length over its distance to the near side of its ball
//	added: 2026-11-21
func TestASpanIsTheExtentOverTheDistanceToItsNearSide(t *testing.T) {
	got := ahead().Span(maths.V(0, 0, -100), 2)
	want := 2.0 * testFocal / 99
	if math.Abs(got-want) > 1e-9 {
		t.Errorf("a span of %v pixels, not %v", got, want)
	}
}

// TestAThingTheEyeStandsInSpansNoMoreThanTheNearestAllows
//
//	tests: Eye.Span
//	behaviour: a thing whose near side is at or behind the eye is taken a hundredth of a metre away
//	anti-test of: TestASpanIsTheExtentOverTheDistanceToItsNearSide
//	added: 2026-12-10
//
// So its span is finite.
func TestAThingTheEyeStandsInSpansNoMoreThanTheNearestAllows(t *testing.T) {
	got := ahead().Span(maths.Vec{}, 2)
	if want := 2 * float64(testFocal) / nearest; math.Abs(got-want) > 1e-6 {
		t.Errorf("a span of %v pixels, want %v", got, want)
	}
}

// TestTheEyeSeesWhatIsAheadAndNotWhatIsBehindOrAside
//
//	tests: Eye.Sees
//	behaviour: a box well behind the eye or well to its side is not seen, and one ahead of it is
//	added: 2026-11-21
func TestTheEyeSeesWhatIsAheadAndNotWhatIsBehindOrAside(t *testing.T) {
	eye := ahead()
	behind, aside := maths.V(0, 0, 5), maths.V(50, 0, -5)
	for _, at := range []maths.Vec{behind, aside} {
		unit := maths.V(1, 1, 1)
		if eye.Sees(maths.Box{Min: at, Max: at.Add(unit)}) {
			t.Errorf("the eye sees %v", at)
		}
	}
	if !eye.Sees(maths.Box{Min: maths.V(-1, -1, -11),
		Max: maths.V(1, 1, -9)}) {
		t.Error("the eye does not see what is ahead of it")
	}
}

// TestTheEyeSeesABoxAcrossTheEdgeOfItsView
//
//	tests: Eye.Sees
//	behaviour: a box that straddles the edge of the view, its middle outside and its ball inside, is seen
//	anti-test of: TestTheEyeSeesWhatIsAheadAndNotWhatIsBehindOrAside
//	added: 2026-12-10
func TestTheEyeSeesABoxAcrossTheEdgeOfItsView(t *testing.T) {
	across := maths.Box{Min: maths.V(9, -1, -11), Max: maths.V(13, 1, -9)}
	if !ahead().Sees(across) {
		t.Error("the eye does not see a box across the edge of its view")
	}
}

// TestAnEyeThatSeesNothingIsRefused
//
//	tests: Eye.Check
//	behaviour: an eye with no lens, a half turn of lens or no film is refused, and one that sees is taken
//	added: 2026-11-21
func TestAnEyeThatSeesNothingIsRefused(t *testing.T) {
	for name, eye := range map[string]Eye{"no lens": {Across: 1, Down: 1},
		"a half turn": {Wide: math.Pi, Across: 1, Down: 1},
		"no film":     {Wide: 1}} {
		if eye.Check() == nil {
			t.Errorf("an eye with %s was taken", name)
		}
	}
	if err := ahead().Check(); err != nil {
		t.Errorf("an eye that sees was refused: %v", err)
	}
}

// TestAnEyeOfTheNarrowestLensAndSmallestFilmIsTaken
//
//	tests: Eye.Check
//	behaviour: a lens a hair wider than nothing or a hair short of a half turn, and a film of one pixel, are taken
//	anti-test of: TestAnEyeThatSeesNothingIsRefused
//	added: 2026-12-10
func TestAnEyeOfTheNarrowestLensAndSmallestFilmIsTaken(t *testing.T) {
	for _, wide := range []float64{1e-9, math.Pi - 1e-9} {
		if err := (Eye{Wide: wide, Across: 1, Down: 1}).Check(); err != nil {
			t.Errorf("a lens of %v was refused: %v", wide, err)
		}
	}
}

// TestACoverIsWhetherTheBoxIsInViewAndHowWideItSpans
//
//	tests: Eye.Cover
//	behaviour: a box ahead is in view and spans the pixels its length gives, and one behind the eye is not in view
//	added: 2026-11-21
func TestACoverIsWhetherTheBoxIsInViewAndHowWideItSpans(t *testing.T) {
	eye := ahead()
	box := maths.Box{Min: maths.V(-1, -1, -101), Max: maths.V(1, 1, -99)}
	got := eye.Cover(box)
	reach := box.Max.Sub(box.Min).Len()
	want := eye.Span(maths.V(0, 0, -100), reach)
	if !got.Visible || math.Abs(got.Pixels-want) > 1e-9 {
		t.Errorf("a cover of %+v, not %v pixels in view", got, want)
	}
	behind := maths.Box{Min: maths.V(-1, -1, 9), Max: maths.V(1, 1, 11)}
	if eye.Cover(behind).Visible {
		t.Error("a box behind the eye was in view")
	}
}

// TestABoxWithNoEdgeIsSeenAndFillsTheFilm
//
//	tests: Eye.Cover
//	behaviour: a box with no edge is in view and spans the film across
//	anti-test of: TestACoverIsWhetherTheBoxIsInViewAndHowWideItSpans
//	added: 2026-11-21
func TestABoxWithNoEdgeIsSeenAndFillsTheFilm(t *testing.T) {
	got := ahead().Cover(maths.Everywhere())
	if !got.Visible || got.Pixels != testAcross {
		t.Errorf("a box with no edge covers %+v", got)
	}
}
