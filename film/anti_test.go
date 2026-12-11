package film

import (
	"math"
	"testing"

	"github.com/janearc/celestial/radiation"

	"github.com/slayer-engine/scrith/maths"
)

// TestACornerOfThePictureDoesNotLookForward
//
//	tests: Look
//	behaviour: the top left pixel of a picture looks off the eye's forward, where the middle looks along it
//	anti-test of: TestTheMiddleOfThePictureLooksForward
//	added: 2026-12-10
func TestACornerOfThePictureDoesNotLookForward(t *testing.T) {
	from, to := maths.V(0, 2, 6), maths.V(0, 1, 0)
	eye := maths.Subspace{Origin: from, Orientation: maths.LookAt(from, to)}
	r := Look(eye, nil, 0, 0, 101, 101, maths.Band{})
	if r.Dir.Near(eye.Forward(), 1e-9) {
		t.Errorf("the corner ray %v is the forward %v", r.Dir, eye.Forward())
	}
}

// TestTheBottomRowLooksDown
//
//	tests: Pinhole.Ray
//	behaviour: the bottom row of a picture looks down, where the top row looks up
//	anti-test of: TestTheTopRowLooksUp
//	added: 2026-12-10
func TestTheBottomRowLooksDown(t *testing.T) {
	r := Pinhole{}.Ray(5, 10, 11, 11, maths.Band{})
	if r.Dir.Y >= 0 {
		t.Errorf("row 10 looks along %v, which is not down", r.Dir)
	}
}

// TestASquarePixelHasEqualStepsAcrossAndDown
//
//	tests: Pinhole.Ray
//	behaviour: a pixel of shape one steps as far across as down, where a narrow pixel steps less
//	anti-test of: TestPixelShapeKeepsCirclesRound
//	added: 2026-12-10
func TestASquarePixelHasEqualStepsAcrossAndDown(t *testing.T) {
	p := Pinhole{Wide: 40 * maths.Degree, Pixel: 1}
	w, h := 358, 150
	slope := func(r maths.Ray) (float64, float64) {
		return r.Dir.X / -r.Dir.Z, r.Dir.Y / -r.Dir.Z
	}
	x0, y0 := slope(p.Ray(100, 70, w, h, maths.Band{}))
	x1, _ := slope(p.Ray(101, 70, w, h, maths.Band{}))
	_, y1 := slope(p.Ray(100, 71, w, h, maths.Band{}))
	if got := (x1 - x0) / (y0 - y1); !(math.Abs(got-1) <= 1e-9) {
		t.Errorf("across over down is %v, want 1", got)
	}
}

// TestALongerLensSeesLess
//
//	tests: Lens.Wide
//	behaviour: a 200 sees less than a 24 on one gauge, and a 50 sees more on full frame than on Super 35
//	anti-test of: TestLensAngles
//	added: 2026-12-10
func TestALongerLensSeesLess(t *testing.T) {
	if !(Lens{Focal: 200}.Wide() < Lens{Focal: 24}.Wide()) {
		t.Error("a 200 sees as much as a 24")
	}
	if !(Lens{Focal: 50, Gauge: FullFrame}.Wide() > Lens{Focal: 50}.Wide()) {
		t.Error("a 50 on full frame sees no more than on Super 35")
	}
}

// TestHubbleIsWiderThanWFC3sOwnField
//
//	tests: Hubble
//	behaviour: the bare telescope's field of 220 arcseconds is wider than WFC3's real 162
//	anti-test of: TestHubbleIsALensOf220Arcseconds
//	added: 2026-12-10
func TestHubbleIsWiderThanWFC3sOwnField(t *testing.T) {
	const wfc3Arcseconds = 162 // defined: WFC3's published field, as Hubble's doc says
	arcsec := Hubble().Wide() / maths.Degree * 3600
	if !(arcsec > wfc3Arcseconds) {
		t.Errorf("hubble sees %.1f arcseconds, no more than WFC3's %d", arcsec,
			wfc3Arcseconds)
	}
}

// TestFocalDoesNotUndoWideOnAnotherGauge
//
//	tests: Focal
//	behaviour: the angle of a 35 on the Academy gauge, undone on full frame, is another focal length
//	anti-test of: TestFocalUndoesWide
//	added: 2026-12-10
func TestFocalDoesNotUndoWideOnAnotherGauge(t *testing.T) {
	l := Lens{Focal: 35, Gauge: Academy}
	if got := Focal(l.Wide(), FullFrame); math.Abs(got-35) <= 1e-9 {
		t.Errorf("another gauge gave back the same %v", got)
	}
}

// TestTheGaugesAreNotOneAnother
//
//	tests: Lens.Wide
//	behaviour: no two named gauges give a 50 the same field of view
//	anti-test of: TestTheGauges
//	added: 2026-12-10
func TestTheGaugesAreNotOneAnother(t *testing.T) {
	gauges := []Gauge{Super8, Sixteen, Academy, Super35, FullFrame, Film65, IMAX, WFC3}
	for i, one := range gauges {
		for _, other := range gauges[i+1:] {
			if (Lens{Focal: 50, Gauge: one}).Wide() == (Lens{Focal: 50, Gauge: other}).Wide() {
				t.Errorf("%s and %s see alike", one.Name, other.Name)
			}
		}
	}
}

// TestHubbleIsNotTheDefaultLens
//
//	tests: Hubble
//	behaviour: Hubble's lens is not the zero lens, in focal length, gauge or field of view
//	anti-test of: TestHubblesFocalLength
//	added: 2026-12-10
func TestHubbleIsNotTheDefaultLens(t *testing.T) {
	if Hubble() == (Lens{}) || Hubble().Wide() == (Lens{}).Wide() {
		t.Errorf("hubble is the default lens: %+v", Hubble())
	}
}

// TestARadarOfNoStrengthBeamsNothing
//
//	tests: Radar.Beams
//	behaviour: a radar given a range but no strength beams nothing inside it
//	anti-test of: TestARadarBeamsInItsRangeAlone
//	added: 2026-12-10
func TestARadarOfNoStrengthBeamsNothing(t *testing.T) {
	r := Radar{Range: radiation.XRay()}
	if got := r.Beams(maths.Band{Nanometres: 5}); got != 0 {
		t.Errorf("a radar of no strength beams %v", got)
	}
}

// TestASunOfNoStrengthLightsNothing
//
//	tests: Sun.Light
//	behaviour: a sun of no strength still has its direction and gives no light
//	anti-test of: TestTheSunAndTheFlood
//	added: 2026-12-10
func TestASunOfNoStrengthLightsNothing(t *testing.T) {
	toward, _, light := Sun{Toward: maths.V(0, 3, 4)}.Light(maths.Vec{}, maths.Vec{})
	if !toward.Near(maths.V(0, 0.6, 0.8), 1e-15) || light != (maths.Light{}) {
		t.Errorf("the sun of no strength: %v, %v", toward, light)
	}
}

// TestASpotLightsNothingBesideItsCone
//
//	tests: Spot.Light
//	behaviour: a point a quarter turn from the aim of a spot of half a radian is dark
//	anti-test of: TestASpotAtAndFromItsPlace
//	added: 2026-12-10
func TestASpotLightsNothingBesideItsCone(t *testing.T) {
	s := Spot{Aim: maths.V(0, -1, 0), Strength: maths.Grey(3), Cone: 0.5}
	if _, _, light := s.Light(maths.V(1, 0, 0), maths.Vec{}); light != (maths.Light{}) {
		t.Errorf("beside the cone: %v", light)
	}
}

// TestAPointBesideTheAimIsDarkAndNotANumber
//
//	tests: Spot.Light
//	behaviour: a point a quarter turn from a spot's aim is dark, with no NaN
//	anti-test of: TestASpotAimedWhereTheDotRoundsPastOne
//	added: 2026-12-10
func TestAPointBesideTheAimIsDarkAndNotANumber(t *testing.T) {
	s := Spot{Aim: maths.V(1, 0, 5), Strength: maths.Grey(26), Cone: 0.5}
	_, _, light := s.Light(maths.V(5, 0, -1), maths.Vec{})
	if math.IsNaN(light.R) || light != (maths.Light{}) {
		t.Errorf("beside the aim: %v", light)
	}
}

// TestASpotWithNoStrengthMakesNoPool
//
//	tests: Spot.Light
//	behaviour: a spot of no strength lights the point under it with nothing
//	anti-test of: TestASpotMakesAPool
//	added: 2026-12-10
func TestASpotWithNoStrengthMakesNoPool(t *testing.T) {
	s := Spot{At: maths.V(0, 4, 0), Aim: maths.V(0, -1, 0),
		Cone: 30 * maths.Degree, Soft: 10 * maths.Degree}
	if _, _, light := s.Light(maths.V(0, 0, 0), up); light != (maths.Light{}) {
		t.Errorf("a spot of no strength lights with %v", light)
	}
}

// TestALaserWithAnAimDoesNotLightMinusZ
//
//	tests: Laser.Light
//	behaviour: a laser aimed along x does not light a point five units down minus z
//	anti-test of: TestALasersAimAndReach
//	added: 2026-12-10
func TestALaserWithAnAimDoesNotLightMinusZ(t *testing.T) {
	l := Laser{Aim: maths.V(1, 0, 0), Width: 1, Strength: maths.Grey(1)}
	if _, _, light := l.Light(maths.V(0, 0, -5), maths.Vec{}); light.R != 0 {
		t.Errorf("down minus z beside the beam: %v", light)
	}
}

// TestALaserBehindItsSourceIsDark
//
//	tests: Laser.Light
//	behaviour: a point behind a laser's source is dark
//	anti-test of: TestALasersBeamAlongAndAcross
//	added: 2026-12-10
func TestALaserBehindItsSourceIsDark(t *testing.T) {
	l := Laser{Aim: maths.V(1, 0, 0), Width: 1, Length: 10, Strength: maths.Grey(1)}
	if _, _, light := l.Light(maths.V(-1, 0, 0), maths.Vec{}); light.R != 0 {
		t.Errorf("behind the source: %v", light)
	}
}

// TestABroaderBeamHasABroaderBox
//
//	tests: Laser.Bounds
//	behaviour: the same beam twice as wide has a box wider across than the narrow one's
//	anti-test of: TestALasersBox
//	added: 2026-12-10
func TestABroaderBeamHasABroaderBox(t *testing.T) {
	narrow := Laser{At: maths.V(1, 2, 3), Aim: maths.V(2, -2, 1), Width: 0.5, Length: 9}.Bounds()
	broad := Laser{At: maths.V(1, 2, 3), Aim: maths.V(2, -2, 1), Width: 1, Length: 9}.Bounds()
	if !(broad.Max.X-broad.Min.X > narrow.Max.X-narrow.Min.X) {
		t.Errorf("the broad box %v is no wider than the narrow %v", broad, narrow)
	}
}

// TestALaserOfNoStrengthLightsNothing
//
//	tests: Laser.Light
//	behaviour: a laser of no strength gives no light even on its axis
//	anti-test of: TestALaserIsANarrowBeam
//	added: 2026-12-10
func TestALaserOfNoStrengthLightsNothing(t *testing.T) {
	l := Laser{At: maths.V(0, 1, 0), Aim: maths.V(0, 0, -1), Width: 0.1, Length: 50}
	if _, _, light := l.Light(maths.V(0, 1, -5), maths.Up); light != (maths.Light{}) {
		t.Errorf("on the axis of a beam of no strength: %v", light)
	}
}

// TestASpotIsNotTheSameEverywhere
//
//	tests: Spot.Light
//	behaviour: a spot gives a different way toward itself from two different points, where a sun does not
//	anti-test of: TestTheSunIsTheSameEverywhere
//	added: 2026-12-10
func TestASpotIsNotTheSameEverywhere(t *testing.T) {
	s := Spot{At: maths.V(0, 4, 0), Aim: maths.V(0, -1, 0),
		Strength: maths.Grey(16), Cone: 1}
	first, _, _ := s.Light(maths.V(0, 0, 0), up)
	second, _, _ := s.Light(maths.V(1, 0, 0), up)
	if first == second {
		t.Errorf("two points had the same way %v toward the spot", first)
	}
}

// TestASpotOfNoStrengthIsAtMostNothing
//
//	tests: Spot.AtMost
//	behaviour: a spot of no strength sends at most no light a unit away
//	anti-test of: TestSpotStandsAndAtMostFollowTheInverseSquare
//	added: 2026-12-10
func TestASpotOfNoStrengthIsAtMostNothing(t *testing.T) {
	if got := (Spot{Cone: 1}).AtMost(1); got != 0 {
		t.Errorf("a spot of no strength sends at most %v", got)
	}
}

// TestAPointSunShowsNoDisc
//
//	tests: Sun.Shown
//	behaviour: a sun not drawn as a disc shows nothing in the sky toward its middle
//	anti-test of: TestASunsDiscLightsAsItsStrengthSays
//	added: 2026-12-10
func TestAPointSunShowsNoDisc(t *testing.T) {
	point := aDisc()
	point.Disc = false
	if got := point.Shown(point.Toward.Unit()); got != (maths.Light{}) {
		t.Errorf("a point sun shows %v in the sky", got)
	}
}

// TestAPointSunHasTheOneWay
//
//	tests: Sun.Spread
//	behaviour: a sun not drawn as a disc has the one way toward its middle
//	anti-test of: TestTheWaysAcrossADiscLieWithinIt
//	added: 2026-12-10
func TestAPointSunHasTheOneWay(t *testing.T) {
	point := aDisc()
	point.Disc = false
	middle := point.Toward.Unit()
	if got := point.Spread(); len(got) != 1 || got[0] != middle {
		t.Errorf("a point sun's ways are %v", got)
	}
}

// TestNoDiscShowsNothing
//
//	tests: Discs
//	behaviour: with no suns drawn as discs the sky shows nothing toward the sun
//	anti-test of: TestDiscsSeeOnlySunsDrawnAsDiscs
//	added: 2026-12-10
func TestNoDiscShowsNothing(t *testing.T) {
	if got := Discs(nil, maths.V(0, 1, 0)); got != (maths.Light{}) {
		t.Errorf("no discs show %v", got)
	}
}

// TestACameraLookingAcrossHasUpAtTheTop
//
//	tests: Look
//	behaviour: an eye looking level has the world's up at the top of its picture, one looking down has north
//	anti-test of: TestACameraLookingStraightDownHasNorthAtTheTop
//	added: 2026-12-10
//
// The level eye looks at the origin; the one looking down looks straight down.
func TestACameraLookingAcrossHasUpAtTheTop(t *testing.T) {
	from := maths.V(0, 0, 10)
	eye := maths.Subspace{Origin: from,
		Orientation: maths.LookAt(from, maths.V(0, 0, 0))}
	const side = 101
	middle := Look(eye, Pinhole{}, side/2, side/2, side, side, maths.Band{}).Dir
	top := Look(eye, Pinhole{}, side/2, 0, side, side, maths.Band{}).Dir
	if up := top.Sub(middle); up.Y <= 0 {
		t.Errorf("the top of the picture leans %v from its middle; want plus y", up)
	}
}

// TestAnImportOutsideTheOpticalSetIsRefused
//
//	tests: package
//	behaviour: a module package outside maths and extant, a foreign module, and film itself are not allowed
//	anti-test of: TestFilmImportsOnlyOpticalDependenciesAndExtantKinds
//	added: 2026-12-10
//
// The film package is refused when imported from a non-test file.
func TestAnImportOutsideTheOpticalSetIsRefused(t *testing.T) {
	for _, each := range []struct{ file, path string }{
		{"film.go", "github.com/slayer-engine/scrith/music"},
		{"film.go", "github.com/someone/else"},
		{"film.go", "github.com/slayer-engine/scrith/film"},
	} {
		if allowedImport(each.file, each.path) {
			t.Errorf("%s may import %s", each.file, each.path)
		}
	}
}
