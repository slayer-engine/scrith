package medium

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// What the cloud anti-tests choose, each by its reason.
const (
	// antiCloudsSphere is how many directions the sphere sweeps take.
	antiCloudsSphere = 300
	// antiCloudsRound is how many longitudes a circle of latitude is
	// swept at.
	antiCloudsRound = 90
	// antiCloudsLatitude is a latitude in radians that is on no belt.
	antiCloudsLatitude = 0.7
	// antiCloudsTolerance is how far two covers computed by different
	// routes may differ: rounding only.
	antiCloudsTolerance = 1e-12
	// antiCloudsFullCover is a cover that clouds the whole sky.
	antiCloudsFullCover = 1
)

// TestNoBeltsAddNoCover
//
//	tests: CloudWeather.Belts
//	behaviour: a weather with no equator, dry or track belt adds no cover at any latitude
//	anti-test of: TestBeltsSignAndSymmetry
//	added: 2026-12-10
func TestNoBeltsAddNoCover(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	weather.Equator, weather.Dry, weather.Track = nought, nought, nought
	for _, latitude := range []float64{nought, weather.DryAt,
		weather.TrackAt, antiCloudsLatitude} {
		if got := weather.Belts(latitude); got != nought {
			t.Errorf("belts of no strength add %v at %v", got, latitude)
		}
	}
}

// TestALockedSkysStormsAreNotInTheTracks
//
//	tests: Clouds.Weather
//	behaviour: the storms of a locked sky are placed round its terminator, not all in the storm tracks
//	anti-test of: TestStormsStayInTheirTracks
//	added: 2026-12-10
func TestALockedSkysStormsAreNotInTheTracks(t *testing.T) {
	weather := lockedLayer(t, maths.V(0.6, 0.5, 0.62)).Weather()
	off := false
	for _, storm := range weather.Storms {
		latitude := math.Asin(storm.Centre.Y)
		if math.Abs(math.Abs(latitude)-weather.TrackAt) >
			stormLatitudeSpread {
			off = true
		}
	}
	if !off {
		t.Errorf("every storm of a locked sky is in a track")
	}
}

// TestAStretchOfOneDoesNotStreakTheSky
//
//	tests: CloudWeather.Wind
//	behaviour: a sky with no stretch and no jet is read where it is, one with a stretch is drawn out
//	anti-test of: TestWispsRunAlongLatitude
//	added: 2026-12-10
//
// A sky with a stretch is read drawn out along the latitude.
func TestAStretchOfOneDoesNotStreakTheSky(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	weather.Jet = nought
	at := onSphere(antiCloudsLatitude, unity)
	weather.Stretch = unity
	if read := weather.Wind(at, antiCloudsLatitude); read != at {
		t.Errorf("a sky of no stretch is read at %v, not %v", read, at)
	}
	weather.Stretch = 2 * unity
	if read := weather.Wind(at, antiCloudsLatitude); !(math.Abs(read.X) <
		math.Abs(at.X)) {
		t.Errorf("a stretched sky is read at %v, no shorter than %v", read, at)
	}
}

// TestAnUnlockedTableSaysItIsNotLocked
//
//	tests: CloudWeather.Table
//	behaviour: the table of a sky that turns has its lock flag at nought, a locked sky's at one
//	anti-test of: TestWeatherTable
//	added: 2026-12-10
func TestAnUnlockedTableSaysItIsNotLocked(t *testing.T) {
	flag := weatherNumbers + stormCount*stormNumbers
	if got := cloudsLayer(t).Weather().Table()[flag]; got != nought {
		t.Errorf("a sky that turns has a lock flag of %v", got)
	}
	locked := lockedLayer(t, maths.V(0, 0, 2)).Weather().Table()
	if locked[flag] != unity {
		t.Errorf("a locked sky has a lock flag of %v", locked[flag])
	}
}

// TestAnUnlockedTableIsAsLongAsALockedOne
//
//	tests: CloudWeather.Table
//	behaviour: the table of a sky that turns is as long as a locked sky's, with no lock flag or way to the sun
//	anti-test of: TestTheTableCarriesTheLocking
//	added: 2026-12-10
//
// The kernel reads one length, so the locking is there in a sky that turns,
// its flag and way to the sun nought, where a locked sky's hold some. The
// leading numbers are the same in both.
func TestAnUnlockedTableIsAsLongAsALockedOne(t *testing.T) {
	plain := cloudsLayer(t).Weather().Table()
	locked := lockedLayer(t, maths.V(0, 0, 2)).Weather().Table()
	if len(plain) != len(locked) {
		t.Fatalf("tables of %d and %d numbers", len(plain), len(locked))
	}
	if plain[nought] != locked[nought] {
		t.Errorf("the two tables lead with %v and %v", plain[nought],
			locked[nought])
	}
	first := weatherNumbers + stormCount*stormNumbers
	const unset = 4 // the flag and the three numbers of the way to the sun
	for place, number := range plain[first : first+unset] {
		if number != nought {
			t.Errorf("a sky that turns holds %v at %d of its locking", number,
				place)
		}
	}
	if slices.Max(locked[first:first+unset]) == nought {
		t.Error("a locked sky holds nothing in the start of its locking")
	}
}

// TestTwoSkiesShareTheirLeadingNumbersAndNotTheirStorms
//
//	tests: CloudWeather.Table
//	behaviour: two skies of different seeds have the same leading numbers in their tables, other storms
//	anti-test of: TestWeatherTableOrder
//	added: 2026-12-10
func TestTwoSkiesShareTheirLeadingNumbersAndNotTheirStorms(t *testing.T) {
	layer := cloudsLayer(t)
	one := layer.Weather().Table()
	layer.Seed++
	other := layer.Weather().Table()
	for index := range weatherNumbers {
		if one[index] != other[index] {
			t.Errorf("table[%d] is %v and %v of two seeds", index, one[index],
				other[index])
		}
	}
	same := true
	for index := weatherNumbers; index < weatherNumbers+stormCount*
		stormNumbers; index++ {
		same = same && one[index] == other[index]
	}
	if same {
		t.Errorf("two seeds placed the same storms")
	}
}

// TestAStormWithNoEyeOrArmsIsRound
//
//	tests: CloudWeather.Cover
//	behaviour: a storm with no clear eye and no arms adds its heart's core cover at every azimuth
//	anti-test of: TestWhorlsHaveEyesAndArms
//	added: 2026-12-10
//
// The cover is the same at every azimuth, with no banding.
func TestAStormWithNoEyeOrArmsIsRound(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	weather.EyeClear, weather.ArmCover = nought, nought
	storm := weather.Storms[0]
	first := maths.YAxis.Cross(storm.Centre).Unit()
	second := storm.Centre.Cross(first)
	const away, pull = 0.8, 0.5
	angle := away * weather.Size
	for step := range antiCloudsRound {
		azimuth := 2 * math.Pi * float64(step) / antiCloudsRound
		at := storm.Centre.Scale(math.Cos(angle)).Add(first.Scale(
			math.Sin(angle) * math.Cos(azimuth))).Add(second.Scale(
			math.Sin(angle) * math.Sin(azimuth)))
		got := weather.heart(storm, at, away, pull)
		if math.Abs(got-weather.Core*pull) > antiCloudsTolerance {
			t.Fatalf("a round storm adds %v at azimuth %v, want %v", got,
				azimuth, weather.Core*pull)
		}
	}
}

// TestASouthernWhorlIsNotTheNorthernOneUnmirrored
//
//	tests: CloudWeather.Cover
//	behaviour: a southern whorl, asked at the same place as the northern one, does not add the same cover
//	anti-test of: TestSouthernWhorlMirrorsNorthern
//	added: 2026-12-10
//
// The southern whorl is asked at the same place as the northern one, and
// not at its mirror image.
func TestASouthernWhorlIsNotTheNorthernOneUnmirrored(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	north := weather.Storms[0]
	south := Storm{Centre: maths.V(north.Centre.X, -north.Centre.Y,
		north.Centre.Z), Sign: -north.Sign}
	differs := false
	for _, away := range []float64{0.5, 1, 1.5} {
		beside := north.Centre.Add(maths.YAxis.Cross(north.Centre).Unit().Scale(
			away * weather.Size)).Unit()
		pull := math.Exp(-away * away)
		a := weather.heart(north, beside, away, pull)
		b := weather.heart(south, beside, away, pull)
		differs = differs || math.Abs(a-b) > antiCloudsTolerance
	}
	if !differs {
		t.Errorf("the southern whorl adds what the northern does, unmirrored")
	}
}

// TestAnEquatorOfNoClusterIsUnbroken
//
//	tests: CloudWeather.Beaded
//	behaviour: with no clustering the equator's belt is the plain belt all round it, with no gaps
//	anti-test of: TestEquatorIsBeaded
//	added: 2026-12-10
func TestAnEquatorOfNoClusterIsUnbroken(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	weather.Cluster = nought
	for step := range antiCloudsRound {
		at := onSphere(nought, 2*math.Pi*float64(step)/antiCloudsRound)
		if got := weather.Beaded(nought, at); got != weather.Belts(nought) {
			t.Fatalf("the unbroken belt adds %v, want %v", got,
				weather.Belts(nought))
		}
	}
}

// TestAWorldNotLockedIsOneTallEverywhere
//
//	tests: CloudWeather.Top
//	behaviour: a sky that is not locked has a cloud as tall as its patch says in every direction
//	anti-test of: TestALockedWorldsTowersAreTallestAtItsSun
//	added: 2026-12-10
func TestAWorldNotLockedIsOneTallEverywhere(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	for _, direction := range sphereDirections(antiCloudsSphere) {
		if top := weather.Top(direction); top != unity {
			t.Fatalf("a world not locked has a tower of %v at %v", top,
				direction)
		}
	}
}

// TestAWorldNotLockedHasNoSubstellarDeck
//
//	tests: CloudWeather.Cover
//	behaviour: a sky that turns takes its cover from its belts and is nowhere in a terminator's belt
//	anti-test of: TestALockedWorldsDeckStaysAtItsSun
//	added: 2026-12-10
//
// A locked sky's deck is where a terminator's belt is not; a sky that turns
// says it is nowhere in one.
func TestAWorldNotLockedHasNoSubstellarDeck(t *testing.T) {
	weather := cloudsLayer(t).Weather()
	for _, direction := range sphereDirections(antiCloudsSphere) {
		latitude := math.Asin(direction.Y)
		cover, belt := weather.Cover(direction, latitude)
		if belt != nought || cover != weather.Beaded(latitude, direction) {
			t.Fatalf("a sky that turns has cover %v, belt %v at %v", cover,
				belt, direction)
		}
	}
}

// TestAWhorlOfNoThinningLeavesTheHeightWhole
//
//	tests: CloudWeather.Relief
//	behaviour: a locked sky whose whorls do not thin its clouds has no ridges and no lanes
//	anti-test of: TestAWhorlIsRidgesAndLanesInALockedSky
//	added: 2026-12-10
func TestAWhorlOfNoThinningLeavesTheHeightWhole(t *testing.T) {
	weather := lockedLayer(t, maths.V(0.6, 0.5, 0.62)).Weather()
	weather.WhorlThin = nought
	for _, direction := range sphereDirections(antiCloudsSphere) {
		if kept := weather.Relief(direction); kept != unity {
			t.Fatalf("a whorl of no thinning leaves %v at %v", kept, direction)
		}
	}
}

// TestAFullCoverCloudsMoreThanAHalf
//
//	tests: Clouds.Density
//	behaviour: a full cover clouds more of the sky than a half does, and a cover of nought none of it
//	anti-test of: TestCloudsCoverTheirShare
//	added: 2026-12-10
func TestAFullCoverCloudsMoreThanAHalf(t *testing.T) {
	height := picked(t, "clouds-body-height")
	share := func(cover float64) int {
		layer := cloudsLayer(t)
		layer.Cover = cover
		count := nought
		for place := range pickedCount(t, "clouds-samples") {
			if layer.Density(scatter(t, place).Scale(height)) >
				cloudVisible*layer.Thick {
				count++
			}
		}
		return count
	}
	if none := share(nought); none != nought {
		t.Errorf("a cover of nought clouds %d places", none)
	}
	if full, half := share(antiCloudsFullCover), share(halfway); !(full > half) {
		t.Errorf("a full cover clouds %d places, a half %d", full, half)
	}
}
