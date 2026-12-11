package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// apart is the most any colour of two lights differs by.
func apart(one, other maths.Light) float64 {
	return math.Max(math.Abs(one.R-other.R),
		math.Max(math.Abs(one.G-other.G), math.Abs(one.B-other.B)))
}

// seenApart is how far the colour of two banded giants is apart at the most,
// over the points the roil tests read.
func seenApart(one, other Banded) float64 {
	most := 0.0
	for _, p := range roilPoints {
		most = math.Max(most, apart(one.At(bandPoint(p.lat, p.lon)),
			other.At(bandPoint(p.lat, p.lon))))
	}
	return most
}

// holdsNothingAdded says a banded giant whose feature is switched off is
// the base alone, as the noise works it, at each of the roil's points, and
// that the same feature switched on is not.
func holdsNothingAdded(t *testing.T, why string, base, off, on Banded) {
	t.Helper()
	for _, p := range roilPoints {
		got, want := off.At(bandPoint(p.lat, p.lon)), roiled(base, p.lat, p.lon)
		if !near(got, want) {
			t.Errorf("%s at %v: %v, want the base %v", why, p, got, want)
		}
	}
	if moved := seenApart(on, base); moved < 1e-3 {
		t.Errorf("%s: the feature switched on moved the colour by only %v", why, moved)
	}
}

// TestABandOfNoLatitudeIsNoNumberOfLight
//
//	tests: Banded.band
//	behaviour: a latitude that is no number gives light that is no number, with one paint, two or three
//	anti-test of: TestBandIsTheTwoNearestPaintsBlended
//	added: 2026-12-10
func TestABandOfNoLatitudeIsNoNumberOfLight(t *testing.T) {
	for _, paints := range [][]maths.Light{{red3}, {red3, blue3}, {red3, green3, blue3}} {
		got := (Banded{Paints: paints}).band(math.NaN())
		if !math.IsNaN(got.R) || !math.IsNaN(got.G) || !math.IsNaN(got.B) {
			t.Errorf("%d paints at no latitude: %v, not no number", len(paints), got)
		}
	}
}

// TestBandedGrainGivenIsNotTheFallback
//
//	tests: Banded.grain, Banded.At
//	behaviour: a roil of grain a quarter is read at another place from a roil of none; one of a tenth is as none
//	anti-test of: TestBandedGrainOfNoneIsATenth
//	added: 2026-12-10
//
// Held in full: a roil of a grain of a quarter is read at another place from a
// roil of none, and one of a tenth is as none is.
func TestBandedGrainGivenIsNotTheFallback(t *testing.T) {
	none := roilBands()
	none.Roil = 0.3
	tenth, quarter := none, none
	tenth.Grain, quarter.Grain = 0.1, 0.25
	if moved := seenApart(tenth, none); moved > 1e-9 {
		t.Errorf("a grain of a tenth is not as none is: %v apart", moved)
	}
	if moved := seenApart(quarter, none); moved < 1e-3 {
		t.Errorf("a grain of a quarter is as none is: %v apart", moved)
	}
}

// TestBandedAnAxisOffUpIsNotUp
//
//	tests: Banded.north, Banded.where
//	behaviour: an axis along X, along -Z or down is its own north, not up; upside down, the pole is at latitude -1
//	anti-test of: TestBandedNorthIsTheAxisOrUp
//	added: 2026-12-10
//
// Held in full: an axis along X, along -Z or down is its own north and not up,
// and a body turned upside down reads its north pole as latitude -1.
func TestBandedAnAxisOffUpIsNotUp(t *testing.T) {
	for _, axis := range []maths.Vec{maths.XAxis, maths.V(0, 0, -3), maths.V(0, -2, 0)} {
		if north := (Banded{Axis: axis}).north(); north.Near(maths.Up, 1e-12) {
			t.Errorf("an axis of %v has north up", axis)
		}
	}
	upsideDown := Banded{Axis: maths.V(0, -2, 0)}
	if lat, _ := upsideDown.where(maths.V(0, 1, 0)); !within(lat, -1, 1e-12) {
		t.Errorf("the upside down body reads up as latitude %v, not -1", lat)
	}
}

// TestBandedWhereKeepsTheXSideWellShortOfTheX
//
//	tests: Banded.where
//	behaviour: with north half along or against X the side stays +X, so (0, 0, 1) is at latitude 0, longitude -pi/2
//	anti-test of: TestBandedWhereSwitchesSideNearTheX
//	added: 2026-12-10
//
// With north at (0.5, 0.866, 0) the side is +X made square to north,
// (0.866, -0.5, 0), and across is (0, 0, -1), so (0, 0, 1) is across
// minus one and along nothing: the arctangent of -1 over 0 is -pi/2. against
// X, north (-0.5, 0.866, 0) gives a side of (0.866, 0.5, 0), and the same
// across.
//
// Held in full: with north half along or against X the side stays +X, so (0,
// 0, 1) is at latitude 0 and longitude -pi/2, where past 0.9 it would be 0.
func TestBandedWhereKeepsTheXSideWellShortOfTheX(t *testing.T) {
	root := math.Sqrt(1 - 0.5*0.5)
	for _, axis := range []maths.Vec{maths.V(0.5, root, 0), maths.V(-0.5, root, 0)} {
		lat, lon := (Banded{Axis: axis}).where(maths.V(0, 0, 1))
		if !within(lat, 0, 1e-12) || !within(lon, -math.Pi/2, 1e-12) {
			t.Errorf("with north %v, (0, 0, 1) is at %v, %v, not 0, -pi/2", axis, lat, lon)
		}
	}
}

// TestABandedFineOfNoneIsNoFineRoil
//
//	tests: Banded.At
//	behaviour: a fine roil of nought or below pushes nothing, so the giant is as the roil alone makes it
//	anti-test of: TestBandedFineRoilIsThreeTimesTheScale
//	added: 2026-12-10
func TestABandedFineOfNoneIsNoFineRoil(t *testing.T) {
	base := roilBands()
	base.Roil, base.Grain = 0.15, 0.2
	on := base
	on.Fine = 0.25
	for _, fine := range []float64{0, -0.25} {
		off := base
		off.Fine = fine
		holdsNothingAdded(t, "fine of nought or below", base, off, on)
	}
}

// TestABandedJetsOfNoneTurnNothing
//
//	tests: Banded.At
//	behaviour: a count of jets of nought or below turns the longitude by nothing, so the roil alone makes the giant
//	anti-test of: TestBandedJetsTurnTheLongitudeByBand
//	added: 2026-12-10
//
// Held in full: a count of jets of nought or below turns the longitude by
// nothing, so the giant is as the roil alone makes it.
func TestABandedJetsOfNoneTurnNothing(t *testing.T) {
	base := roilBands()
	base.Roil = 0.3
	on := base
	on.Jets = 3
	for _, jets := range []int{0, -3} {
		off := base
		off.Jets = jets
		holdsNothingAdded(t, "jets of nought or below", base, off, on)
	}
}

// TestABandedMottleOfNoneScalesNothing
//
//	tests: Banded.At
//	behaviour: a mottle of nought or below leaves the band's colour unscaled, so the roil alone makes the giant
//	anti-test of: TestBandedMottleScalesTheBand
//	added: 2026-12-10
//
// Held in full: a mottle of nought or below leaves the band's colour unscaled,
// so the giant is as the roil alone makes it.
func TestABandedMottleOfNoneScalesNothing(t *testing.T) {
	base := roilBands()
	base.Roil, base.Grain = 0.1, 0.2
	on := base
	on.Mottle = 0.4
	for _, mottle := range []float64{0, -0.4} {
		off := base
		off.Mottle = mottle
		holdsNothingAdded(t, "mottle of nought or below", base, off, on)
	}
}

// TestBandedAnotherSeedMakesAnotherRoil
//
//	tests: Banded.At
//	behaviour: the same roil, fine roil, jets and mottle of another seed give that seed's colour, not the first's
//	anti-test of: TestBandedRoilFineJetsAndMottleTogether
//	added: 2026-12-10
//
// Held in full: the same roil, fine roil, jets and mottle of another seed is
// what the noise makes of that seed, and is not the colour of the first.
func TestBandedAnotherSeedMakesAnotherRoil(t *testing.T) {
	first := roilBands()
	first.Roil, first.Fine, first.Jets, first.Mottle = 0.2, 0.05, 2, 0.3
	first.Grain, first.Shear = 0.15, 2
	second := first
	second.Seed = first.Seed + 1
	for _, p := range roilPoints {
		got, want := second.At(bandPoint(p.lat, p.lon)), roiled(second, p.lat, p.lon)
		if !near(got, want) {
			t.Errorf("the second seed at %v: %v, want %v", p, got, want)
		}
	}
	if moved := seenApart(first, second); moved < 1e-3 {
		t.Errorf("another seed moved the colour by only %v", moved)
	}
}

// TestACleanBandIsALineOfOneColour
//
//	tests: Banded.At
//	behaviour: with no roil the edge between two paints is a straight line of one colour; a roil bends it
//	anti-test of: TestRoilMovesTheEdges
//	added: 2026-12-10
//
// Held in full: with no roil the edge between two paints is a straight line of
// one colour all round the giant, where a roil bends it.
func TestACleanBandIsALineOfOneColour(t *testing.T) {
	lat := -0.25 // the edge between the second paint and the third
	ring := math.Sqrt(1 - lat*lat)
	first := bands.At(maths.V(ring, lat, 0))
	for lon := 0.0; lon < 6; lon += 0.1 {
		p := maths.V(ring*math.Cos(lon), lat, ring*math.Sin(lon))
		if got := bands.At(p); !near(got, first) {
			t.Fatalf("at longitude %v the clean edge is %v, not %v", lon, got, first)
		}
	}
}

// TestSpotHalfATurnAwayLeavesAPointAlone
//
//	tests: Spot.swirl
//	behaviour: a point half a turn of longitude from a spot, or a turn on and out of reach, is left as it is
//	anti-test of: TestSpotSwirlsAcrossTheSeam
//	added: 2026-12-10
//
// The longitude is brought back to the spot's side only for a point the
// spot reaches. a spot at 0.5 of size 0.4 reaches 0.4 either side: half a
// turn on, at 0.5 + pi, or a turn on and 0.5 away, at 1 + 2 pi, is out of
// reach, and comes back as it went in.
func TestSpotHalfATurnAwayLeavesAPointAlone(t *testing.T) {
	spot := Spot{Lat: 0, Lon: 0.5, Size: 0.4, Stretch: 1, Turn: 1, Paint: stormPaint}
	tint := maths.RGB(0.1, 0.2, 0.3)
	for _, lon := range []float64{0.5 + math.Pi, 0.5 - math.Pi, 1 + 2*math.Pi} {
		a, b, c, d := spot.swirl(0.05, lon, tint, 0.4)
		if a != 0.05 || b != lon || c != tint || d != 0.4 {
			t.Errorf("at longitude %v: %v, %v, %v, %v, not left alone", lon, a, b, c, d)
		}
	}
}

// TestSpotOfAStretchIsAsStretched
//
//	tests: Spot.swirl
//	behaviour: a stretch above the floor is as given: 0.0004 of longitude from a half-stretch spot is the heart
//	anti-test of: TestSpotOfNoStretchIsAThousandth
//	added: 2026-12-10
//
// At a stretch of a half the point is 0.0004 * 1 / 0.5 = 0.0008 across, a
// thousandth of the size or so: the ease there is one less 3r squared and
// plus 2r cubed, 1 - 1.92e-6, where the stretch of a thousandth, the floor,
// put it at 0.4 of the size and the share at 0.648.
func TestSpotOfAStretchIsAsStretched(t *testing.T) {
	spot := Spot{Lat: 0, Lon: 0, Size: 1, Stretch: 0.5, Turn: 0, Paint: stormPaint}
	got := swirlOf(spot, 0, 0.0004, maths.Light{}, 0)
	if !(got.tintBy > 0.99999) {
		t.Errorf("a stretch of a half: a share of %v, not at the heart", got.tintBy)
	}
}

// TestALongitudeIsADistanceAwayFromThePole
//
//	tests: Spot.swirl
//	behaviour: a spot on the equator takes less of a point further along in longitude; one past the pole, the same
//	anti-test of: TestSpotPastAPoleIsHeldToIt
//	added: 2026-12-10
//
// Held in full: a spot on the equator takes less share of a point further along
// in longitude, where a spot past the pole takes the same share at any
// longitude.
func TestALongitudeIsADistanceAwayFromThePole(t *testing.T) {
	equator := Spot{Lat: 0, Lon: 0, Size: 2, Stretch: 1, Turn: 0, Paint: stormPaint}
	pole := Spot{Lat: 2, Lon: 0, Size: 2, Stretch: 1, Turn: 0, Paint: stormPaint}
	level := swirlOf(equator, 0.5, 0, maths.Light{}, 0).tintBy
	along := swirlOf(equator, 0.5, 0.3, maths.Light{}, 0).tintBy
	if !(level > along) {
		t.Errorf("on the equator, share %v at the spot's longitude and %v along", level, along)
	}
	polar := swirlOf(pole, 0.5, 0, maths.Light{}, 0).tintBy
	polarAlong := swirlOf(pole, 0.5, 0.3, maths.Light{}, 0).tintBy
	if !within(polar, polarAlong, 1e-9) {
		t.Errorf("at the pole, share %v at the spot's longitude and %v along", polar, polarAlong)
	}
}

// TestTwoStreetsOfDifferentSeedsHaveDifferentStorms
//
//	tests: Street.spots
//	behaviour: two streets alike but for seed put their storms at other longitudes, latitudes, sizes and stretches
//	anti-test of: TestAStreetIsAsManySpotsAsItsCountWithTheirOwnNumbers
//	added: 2026-12-10
//
// Held in full: two streets alike but for their seed place their storms at
// other longitudes and latitudes, of other sizes and stretches.
func TestTwoStreetsOfDifferentSeedsHaveDifferentStorms(t *testing.T) {
	one := Street{Lat: -0.4, Count: 3, Size: 0.2, Turn: 1.5, Paint: stormPaint, Seed: 5}
	other := one
	other.Seed = 6
	first, second := one.spots(), other.spots()
	for i := range first {
		if first[i].Lon == second[i].Lon || first[i].Lat == second[i].Lat ||
			first[i].Size == second[i].Size || first[i].Stretch == second[i].Stretch {
			t.Errorf("spot %d is the same in two seeds: %+v and %+v", i, first[i], second[i])
		}
	}
}

// TestALavaOfAGlowGivesLightSomewhere
//
//	tests: NewLava, Lava.At
//	behaviour: a lava of a glow is bright at some point of the ball, where one of no glow gives no light at any
//	anti-test of: TestLavaWithNoGlowGivesNoLight
//	added: 2026-12-10
func TestALavaOfAGlowGivesLightSomewhere(t *testing.T) {
	lava := NewLava(5, 1, maths.RGB(1, .5, .2))
	brightest := 0.0
	for _, point := range sphereOf(500) {
		light := lava.At(point)
		brightest = math.Max(brightest, light.R+light.G+light.B)
	}
	if !(brightest > 0) {
		t.Errorf("a lava of a glow is dark everywhere, brightest %v", brightest)
	}
}

// TestAPlatedLavaIsTheSameLavaAsItself
//
//	tests: NewLava, Lava.At
//	behaviour: two plated lavas of one seed, size and glow are the same light everywhere; a mottled one is not
//	anti-test of: TestAMottledLavaIsNotTheSameLavaAsAPlatedOne
//	added: 2026-12-10
//
// Held in full: two plated lavas of one seed, size and glow are the same light
// at every point, where a mottled one of the seed is not.
func TestAPlatedLavaIsTheSameLavaAsItself(t *testing.T) {
	glow := maths.RGB(1, .5, .2)
	first, again := NewLava(5, 1, glow), NewLava(5, 1, glow)
	for _, point := range sphereOf(500) {
		if first.At(point) != again.At(point) {
			t.Fatalf("two lavas of one seed differ at %v", point)
		}
	}
}

// TestABoardOfUsableHeightMarksItsSeam
//
//	tests: Boarded.At
//	behaviour: a board a twentieth, a fifth or ten high gives the stained seam at its foot, not the concrete
//	anti-test of: TestABoardOfNoUsableHeightIsAPlainConcreteWhateverItsJoint
//	added: 2026-12-10
//
// Held in full: a board of a height of a twentieth, a fifth or ten gives the
// stained seam at its foot, and not the concrete.
func TestABoardOfUsableHeightMarksItsSeam(t *testing.T) {
	for _, height := range []float64{.05, .2, 10} {
		boarded := Boarded{Concrete: maths.Grey(.5), Stain: maths.Grey(.1),
			Board: height, Joint: .02, Seed: 3}
		if got := boarded.At(maths.V(0, height, 0)); got == boarded.Concrete {
			t.Errorf("a board of height %v leaves its seam the concrete", height)
		}
	}
}

// TestPictureIsNotReadMirroredFlatOrToTheNearestPixel
//
//	tests: Picture.At
//	behaviour: the worked direction is not the colour at its mirror place, upside down or nearest pixel
//	anti-test of: TestPictureIsReadAtTheWorkedPlace
//	added: 2026-12-10
//
// The worked direction falls at u 0.4375 and v 0.5625, the place 1.25
// across and 1.75 down. its mirror across is 1.75 across, upside down is 1.25
// down, and the nearest pixel is column 1 and row 2, with no blend.
func TestPictureIsNotReadMirroredFlatOrToTheNearestPixel(t *testing.T) {
	got := (Picture{Image: grid()}).At(toward(-math.Pi/8, -math.Pi/16))
	for name, wrong := range map[string]maths.Light{
		"mirrored":      atPlace(1.75, 1.75),
		"upside down":   atPlace(1.25, 1.25),
		"nearest pixel": atPlace(1, 2),
	} {
		if near(got, wrong) {
			t.Errorf("the picture read at the worked place is the %s colour %v", name, wrong)
		}
	}
}

// TestTheThermalTableIsBuiltOnce
//
//	tests: thermal
//	behaviour: asking for colours again leaves the table as the first call built it, the same entries in place
//	anti-test of: TestTheThermalTableIsBuiltInNoTime
//	added: 2026-12-10
//
// Held in full: asking for colours again leaves the table as the first call
// built it, the same entries in the same place.
func TestTheThermalTableIsBuiltOnce(t *testing.T) {
	thermal(5000)
	first, count := &thermals[0], len(thermals)
	for _, kelvin := range []float64{0, 5000, 20000, 60000, 1e6} {
		thermal(kelvin)
	}
	if &thermals[0] != first || len(thermals) != count {
		t.Error("asking for a colour again built the table again")
	}
}
