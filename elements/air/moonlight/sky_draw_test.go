//go:build draw

package moonlight

import (
	"math"
	"sync"
	"testing"

	"github.com/janearc/celestial/atmosphere"
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

// skyOf is a sky worked out for a light, a height and a way, once.
func skyOf(light Spectrum, height measure.Length, way maths.Vec,
	exposure float64) func() (*Sky, error) {
	return sync.OnceValues(func() (*Sky, error) {
		return NewSky(height, way, light, exposure)
	})
}

// lowMoon is the way to a moon low in the east-south-east.
var lowMoon = maths.V(math.Sin(1.8), math.Sin(0.1), -math.Cos(1.8)).Unit()

// moonlitLow and sunlitLow are the skies of the full moon's light and of the
// sun's from kilauea's 1222 m, lit from lowMoon.
var (
	moonlitLow = skyOf(Full(), measure.Metres(1222), lowMoon, 1e5)
	sunlitLow  = skyOf(Sunlight(), measure.Metres(1222), lowMoon, 1e5)
)

// aWay is the way to a light a little above the horizon, a way round.
var aWay = maths.V(math.Sin(1.9), math.Sin(0.02), -math.Cos(1.9)).Unit()

// moonlitHigh and sunlitHigh are the skies of the full moon's light and of
// the sun's from 1100 m, lit from aWay.
var (
	moonlitHigh = skyOf(Full(), measure.Metres(1100), aWay, 2500)
	sunlitHigh  = skyOf(Sunlight(), measure.Metres(1100), aWay, 2500)
)

// TestTheMoonlitSkyIsTheAirsLight
//
//	tests: NewSky
//	behaviour: the moonlit sky is brighter toward the moon, bluer overhead than its light, alike either side
//	anti-test of: TestTheMoonlitSkyIsNotTheSunlitSky
//	added: 2026-11-01
func TestTheMoonlitSkyIsTheAirsLight(t *testing.T) {
	moon := lowMoon
	sky, err := moonlitLow()
	if err != nil {
		t.Fatal(err)
	}
	near := sky.Light(maths.V(moon.X, 0.15, moon.Z))
	away := sky.Light(maths.V(-moon.X, 0.15, -moon.Z))
	if !(near.Luminance() > away.Luminance()) {
		t.Errorf("toward the moon %v, away %v", near, away)
	}
	overhead := sky.Light(maths.V(0, 1, 0))
	lit := Full().Picture(1e5)
	if !(overhead.B/overhead.R > lit.B/lit.R) {
		t.Errorf("overhead %v is no bluer than moonlight %v", overhead, lit)
	}
	left := sky.Light(maths.V(moon.Z, 0.3, -moon.X))
	right := sky.Light(maths.V(-moon.Z, 0.3, moon.X))
	if !(math.Abs(left.Luminance()-right.Luminance()) <= 1e-9*left.Luminance()) {
		t.Errorf("either side of the moon: %v and %v", left, right)
	}
}

// TestTheMoonlitSkyIsNotTheSunlitSky
//
//	tests: NewSky
//	behaviour: the moonlit sky overhead is far dimmer than the sunlit one from the same place and way
//	anti-test of: TestTheMoonlitSkyIsTheAirsLight
//	added: 2026-12-10
func TestTheMoonlitSkyIsNotTheSunlitSky(t *testing.T) {
	moonlit, err := moonlitLow()
	if err != nil {
		t.Fatal(err)
	}
	sunlit, err := sunlitLow()
	if err != nil {
		t.Fatal(err)
	}
	up := maths.V(0, 1, 0)
	if moon, sun := moonlit.Light(up).Luminance(),
		sunlit.Light(up).Luminance(); !(moon > 0 && moon < sun/1e3) {
		t.Errorf("overhead the moonlit sky is %g, the sunlit %g", moon, sun)
	}
}

// TestASkyIsItsLightsOwn
//
//	tests: NewSky, Skies
//	behaviour: the moon's sky is the sun's times the moon's share, and two skies seen at once are the two added
//	anti-test of: TestAMoonlitSkyAddedToItselfIsNotItsOwnLight
//	added: 2026-11-01
func TestASkyIsItsLightsOwn(t *testing.T) {
	way := aWay
	byMoon, err := moonlitHigh()
	if err != nil {
		t.Fatal(err)
	}
	bySun, err := sunlitHigh()
	if err != nil {
		t.Fatal(err)
	}
	moon := Moon()
	size := moon.Radius().Over(moon.Distance())
	share := moon.geometricAlbedo() * size * size
	both := Skies{byMoon, bySun}
	for _, look := range []maths.Vec{maths.V(0, 1, 0),
		maths.V(way.X, 0.1, way.Z), maths.V(-way.X, 0.1, -way.Z)} {
		moonlit, sunlit := byMoon.Light(look), bySun.Light(look)
		want := sunlit.Scale(share)
		for _, pair := range [][2]float64{{moonlit.R, want.R},
			{moonlit.G, want.G}, {moonlit.B, want.B}} {
			if !(math.Abs(pair[0]-pair[1]) <= 1e-9*pair[1]) {
				t.Errorf("toward %v: moonlit %v, the sun's times %g %v",
					look, moonlit, share, want)
			}
		}
		if added := moonlit.Add(sunlit); both.Light(look) != added {
			t.Errorf("toward %v: both %v, added %v", look,
				both.Light(look), added)
		}
	}
}

// TestAMoonlitSkyAddedToItselfIsNotItsOwnLight
//
//	tests: Skies
//	behaviour: two moonlit skies added are twice one, and are not the moon's sky and the sun's added
//	anti-test of: TestASkyIsItsLightsOwn
//	added: 2026-12-10
func TestAMoonlitSkyAddedToItselfIsNotItsOwnLight(t *testing.T) {
	byMoon, err := moonlitHigh()
	if err != nil {
		t.Fatal(err)
	}
	bySun, err := sunlitHigh()
	if err != nil {
		t.Fatal(err)
	}
	up := maths.V(0, 1, 0)
	one := byMoon.Light(up)
	if twice := (Skies{byMoon, byMoon}).Light(up); twice != one.Add(one) {
		t.Errorf("two moonlit skies %v, twice one %v", twice, one.Add(one))
	}
	if mixed := (Skies{byMoon, bySun}).Light(up); mixed == one.Add(one) {
		t.Errorf("the moon's sky and the sun's added are twice the moon's: %v",
			mixed)
	}
}

// sunAt is the way to the sun at an azimuth and an altitude, in degrees.
func sunAt(azimuth, altitude float64) maths.Vec {
	round, up := azimuth*math.Pi/180, altitude*math.Pi/180
	return maths.V(math.Sin(round)*math.Cos(up), math.Sin(up),
		-math.Cos(round)*math.Cos(up))
}

// duskHeight is the height the dusk and the day are seen from, in metres.
const duskHeight = 1100

// duskSky and daySky are the sky lit by the sun four degrees below the
// horizon, and four degrees above it, from the same way round.
var (
	duskSky = skyOf(Sunlight(), measure.Metres(duskHeight),
		sunAt(289.65, -4), 1)
	daySky = skyOf(Sunlight(), measure.Metres(duskHeight),
		sunAt(289.65, 4), 1)
)

// TestTwilightIsTheAirAboveTheEarthsShadow
//
//	tests: NewSky
//	behaviour: dusk overhead is at most the share of the air above the earth's shadow of the day's
//	anti-test of: TestADuskIsDimmerThanTheDayAtEveryWayUp
//	added: 2026-11-01
//
// With the sun four degrees below the horizon, the earth's shadow
// stands overhead at the earth's radius over the cosine of four
// degrees, less the radius: about 15.6 km. The air below it is dark.
// With the sun four degrees up all the column is lit, so dusk overhead
// is at most the share of the column above the shadow, by its pressure,
// of the day's. The eye's own way up takes up to a quarter more of the
// low air's light than the high's, and the bound allows that.
func TestTwilightIsTheAirAboveTheEarthsShadow(t *testing.T) {
	dusk, err := duskSky()
	if err != nil {
		t.Fatal(err)
	}
	day, err := daySky()
	if err != nil {
		t.Fatal(err)
	}
	const earth = 6371000.0
	shadow := earth/math.Cos(4*math.Pi/180) - earth
	above, err := atmosphere.Standard(measure.Metres(shadow))
	if err != nil {
		t.Fatal(err)
	}
	here, err := atmosphere.Standard(measure.Metres(duskHeight))
	if err != nil {
		t.Fatal(err)
	}
	share := above.Pressure().InPascals() / here.Pressure().InPascals()
	up := maths.V(0, 1, 0)
	ratio := dusk.Light(up).Luminance() / day.Light(up).Luminance()
	t.Logf("shadow %.0f m, share above it %.3f, dusk over day %.3f",
		shadow, share, ratio)
	if !(ratio > 0 && ratio <= 1.25*share) {
		t.Errorf("dusk over day overhead %g, the air above the shadow %g",
			ratio, share)
	}
}

// TestADuskIsDimmerThanTheDayAtEveryWayUp
//
//	tests: NewSky
//	behaviour: with the sun below the horizon the sky is dimmer than with it above, overhead and halfway up
//	anti-test of: TestTwilightIsTheAirAboveTheEarthsShadow
//	added: 2026-12-10
//
// the dusk is never the day's.
func TestADuskIsDimmerThanTheDayAtEveryWayUp(t *testing.T) {
	dusk, err := duskSky()
	if err != nil {
		t.Fatal(err)
	}
	day, err := daySky()
	if err != nil {
		t.Fatal(err)
	}
	for _, look := range []maths.Vec{maths.V(0, 1, 0),
		maths.V(0, 1, 1), maths.V(1, 1, 0)} {
		if !(dusk.Light(look).Luminance() < day.Light(look).Luminance()) {
			t.Errorf("toward %v dusk %v is no dimmer than day %v", look,
				dusk.Light(look), day.Light(look))
		}
	}
}
