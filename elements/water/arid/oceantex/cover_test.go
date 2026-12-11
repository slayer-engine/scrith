package oceantex

import (
	"errors"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/slayer-engine/scrith/elements/earth/titan"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex/mocks"
	"go.uber.org/mock/gomock"
)

// coverSky is a sky of one grey, whatever the direction.
func coverSky(Vec) swatch.Swatch { return swatch.FromXYZ(0.3, 0.3, 0.3) }

// coverScene is a scene of a breezy sea under a high sun.
func coverScene() Scene {
	return Scene{Sea: Sea{Wind: 8, Fetch: 100e3}, Salinity: 35, Celsius: 15,
		Chlorophyll: 0.3, Sun: Vec{0.5, 0.2, 0.6}}
}

// coverLighting is the lighting of the scene, with a sky or without.
func coverLighting(t *testing.T, sky func(Vec) swatch.Swatch) *lighting {
	t.Helper()
	scene := coverScene()
	scene.Sky = sky
	l, err := scene.lighting()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// TestGaugeSpeaksItsFrame
//
//	tests: Gauge.Name, Gauge.Width, Gauge.Height, Gauge.Aspect
//	behaviour: a made gauge gives back its name and frame and their ratio
//	added: 2026-12-10
func TestGaugeSpeaksItsFrame(t *testing.T) {
	gauge, err := NewGauge("full", 36, 24)
	if err != nil {
		t.Fatal(err)
	}
	if gauge.Name() != "full" || gauge.Width() != 36 || gauge.Height() != 24 {
		t.Errorf("gauge is %q %g by %g", gauge.Name(), gauge.Width(),
			gauge.Height())
	}
	near(t, "the aspect", gauge.Aspect(), 1.5, 1e-12)
}

// TestEmptyGaugeIsSquare
//
//	tests: Gauge.Aspect
//	behaviour: a gauge with no height is taken as square
//	anti-test of: TestGaugeSpeaksItsFrame
//	added: 2026-12-10
func TestEmptyGaugeIsSquare(t *testing.T) {
	if got := (Gauge{}).Aspect(); got != 1 {
		t.Errorf("the empty gauge's aspect is %g, want 1", got)
	}
}

// TestPinholeMendsAPixelShape
//
//	tests: newPinhole
//	behaviour: a pixel shape below nought, or not a number, is square
//	added: 2026-12-10
func TestPinholeMendsAPixelShape(t *testing.T) {
	for _, pixel := range []float64{-1, math.NaN()} {
		if got := newPinhole(1, pixel); got.pixel != 0 {
			t.Errorf("pixel shape %g is kept as %g", pixel, got.pixel)
		}
	}
}

// TestPinholeKeepsAGoodPixelShape
//
//	tests: newPinhole
//	behaviour: a pixel shape above nought is kept as it is
//	anti-test of: TestPinholeMendsAPixelShape
//	added: 2026-12-10
func TestPinholeKeepsAGoodPixelShape(t *testing.T) {
	if got := newPinhole(1, 2); got.pixel != 2 {
		t.Errorf("a pixel shape of 2 is made %g", got.pixel)
	}
}

// TestFocalLeansOnTheStandardGauge
//
//	tests: focal
//	behaviour: a gauge with no width is measured on the standard gauge
//	added: 2026-12-10
func TestFocalLeansOnTheStandardGauge(t *testing.T) {
	const wide = 1.0
	near(t, "the focal length", focal(wide, Gauge{}), focal(wide, standard), 0)
}

// TestFocalOfAGaugeWithAWidthIsItsOwn
//
//	tests: focal
//	behaviour: a gauge with a width of its own is measured on itself and not on the standard gauge
//	anti-test of: TestFocalLeansOnTheStandardGauge
//	added: 2026-12-10
func TestFocalOfAGaugeWithAWidthIsItsOwn(t *testing.T) {
	const wide = 1.0
	other, err := NewGauge("tiny", 6, 4)
	if err != nil {
		t.Fatal(err)
	}
	if focal(wide, other) == focal(wide, standard) {
		t.Errorf("a gauge of its own is measured on the standard one")
	}
}

// TestLookAtUpTakesTheWorldsUpFromNothing
//
//	tests: lookAtUp
//	behaviour: an up of nothing looks as LookAt does, and a view along up and along north takes east for up
//	added: 2026-12-10
func TestLookAtUpTakesTheWorldsUpFromNothing(t *testing.T) {
	from, to := Vec{X: 3, Z: 2}, Vec{Y: 9}
	if lookAtUp(from, to, Vec{}) != LookAt(from, to) {
		t.Errorf("no up is not the world's up")
	}
	along := lookAtUp(Vec{Y: 5}, Vec{}, Vec{Y: 1})
	if along.X != (Vec{Z: 1}) {
		t.Errorf("a view along north and up has its right at %v", along.X)
	}
}

// TestLookAtUpOffAxisKeepsItsUp
//
//	tests: lookAtUp
//	behaviour: a view not along up keeps that up, so its right is west for a view north
//	anti-test of: TestLookAtUpTakesTheWorldsUpFromNothing
//	added: 2026-12-10
func TestLookAtUpOffAxisKeepsItsUp(t *testing.T) {
	got := lookAtUp(Vec{Y: 5}, Vec{}, Vec{Z: 1})
	if got.X == (Vec{Z: 1}) || got.X != (Vec{X: -1}) {
		t.Errorf("a level view along north has its right at %v", got.X)
	}
}

// TestReadGridRefusesWhatIsNotAGrid
//
//	tests: ReadGrid
//	behaviour: a step of nought and a row of the wrong width are refused
//	added: 2026-12-10
func TestReadGridRefusesWhatIsNotAGrid(t *testing.T) {
	if _, err := ReadGrid(strings.NewReader("0.5,0.5,1,0.3\n"), 0); err == nil {
		t.Errorf("a grid of no step was read")
	}
	if _, err := ReadGrid(strings.NewReader("0.5,0.5,1\n"), 1); err == nil {
		t.Errorf("a row of three columns was read")
	}
}

// TestReadGridTakesAGoodGrid
//
//	tests: ReadGrid
//	behaviour: a row of four numbers on a positive step is a grid
//	anti-test of: TestReadGridRefusesWhatIsNotAGrid
//	added: 2026-12-10
func TestReadGridTakesAGoodGrid(t *testing.T) {
	if _, err := ReadGrid(strings.NewReader("0.5,0.5,1,0.3\n"), 1); err != nil {
		t.Errorf("a good grid was refused: %v", err)
	}
}

// TestLitOfNoWhiteIsNoLight
//
//	tests: lit
//	behaviour: a surface measured against a white of no light is no light
//	added: 2026-12-10
func TestLitOfNoWhiteIsNoLight(t *testing.T) {
	all := func(int) float64 { return 1 }
	x, y, z := lit(swatch.D65(), map[int]float64{}, all).XYZ()
	wantX, wantY, wantZ := swatch.NoLight().XYZ()
	if x != wantX || y != wantY || z != wantZ {
		t.Errorf("no white gave %g %g %g, want %g %g %g", x, y, z, wantX,
			wantY, wantZ)
	}
}

// TestLitAgainstItsOwnLampIsOne
//
//	tests: lit
//	behaviour: a surface that sends all back under its own lamp is one
//	anti-test of: TestLitOfNoWhiteIsNoLight
//	added: 2026-12-10
func TestLitAgainstItsOwnLampIsOne(t *testing.T) {
	all := func(int) float64 { return 1 }
	lamp := swatch.D65()
	_, y, _ := lit(lamp, lamp, all).XYZ()
	near(t, "the luminance", y, 1, 1e-9)
}

// TestOpticalAndShapeAccessorsSpeakTheTable
//
//	tests: CascadeCut, WhitecapReflectance, Whitecaps, whitecaps
//	behaviour: the cut, the foam reflectance and the cover are the table's
//	added: 2026-12-10
func TestOpticalAndShapeAccessorsSpeakTheTable(t *testing.T) {
	if CascadeCut() != cascadeCut || WhitecapReflectance() != foamReflectance {
		t.Errorf("an accessor does not hold the table's number")
	}
	if got := Whitecaps(10); got != whitecaps(10) || !(got > 0 && got <= 1) {
		t.Errorf("whitecaps at ten metres a second are %g", got)
	}
}

// TestACalmSeaHasNoWhitecaps
//
//	tests: Whitecaps
//	behaviour: a sea with no wind, or a wind below nought, has no whitecaps
//	anti-test of: TestOpticalAndShapeAccessorsSpeakTheTable
//	added: 2026-12-10
func TestACalmSeaHasNoWhitecaps(t *testing.T) {
	if Whitecaps(0) != 0 || Whitecaps(-3) != 0 {
		t.Errorf("a calm sea has whitecaps")
	}
}

// TestHiddenEdges
//
//	tests: Hidden
//	behaviour: a direction at or below the horizon hides all; straight up or over a smooth sea, none
//	added: 2026-12-10
func TestHiddenEdges(t *testing.T) {
	if !math.IsInf(Hidden(0, 0.1), 1) || !math.IsInf(Hidden(-0.2, 0.1), 1) {
		t.Errorf("a direction along the horizon is not wholly hidden")
	}
	if Hidden(1, 0.1) != 0 || Hidden(0.5, 0) != 0 {
		t.Errorf("a vertical direction or a smooth sea hides something")
	}
}

// TestHiddenInBetween
//
//	tests: Hidden
//	behaviour: a slanted direction over a rough sea hides a finite share
//	anti-test of: TestHiddenEdges
//	added: 2026-12-10
func TestHiddenInBetween(t *testing.T) {
	got := Hidden(0.5, 0.1)
	if !(got > 0) || math.IsInf(got, 0) || math.IsNaN(got) {
		t.Errorf("a slanted direction hides %g", got)
	}
}

// TestFoamTraceOfNothingSamplesNothing
//
//	tests: FoamTrace.Sample
//	behaviour: a trace with no surface, or a point not a number, is not sampled
//	added: 2026-12-10
func TestFoamTraceOfNothingSamplesNothing(t *testing.T) {
	var none *FoamTrace
	if _, _, ok := none.Sample(0, 0); ok {
		t.Errorf("a nil trace was sampled")
	}
	if _, _, ok := (&FoamTrace{}).Sample(0, 0); ok {
		t.Errorf("a trace with no current was sampled")
	}
	current := pulseField{crest: 1, strength: .4, dryBefore: -20}
	trace, _ := NewFoamTrace(current, nil, 1, 0, 0)
	if _, _, ok := trace.Sample(math.NaN(), 0); ok {
		t.Errorf("a point that is not a number was sampled")
	}
}

// TestFoamTraceSkipsHistoryItCannotRead
//
//	tests: FoamTrace.Sample
//	behaviour: an earlier surface that cannot be sampled is passed over; one giving foam out of range fails
//	anti-test of: TestFoamTraceOfNothingSamplesNothing
//	added: 2026-12-10
//
// Out of range means foam outside zero to one, which fails the sample.
func TestFoamTraceSkipsHistoryItCannotRead(t *testing.T) {
	current := pulseField{crest: 1, strength: .4, dryBefore: -20}
	wide := pulseField{crest: 0, strength: 1, dryBefore: -100}
	trace, err := NewFoamTrace(current, []FoamFrame{{Age: 10, Field: wide}},
		2, 3, 0)
	if err != nil {
		t.Fatal(err)
	}
	// drifted back thirty metres it is wet but outside the field
	if _, foam, ok := trace.Sample(1, 0); !ok || foam != .4 {
		t.Errorf("an unreadable earlier point gave foam %g, ok %v", foam, ok)
	}
	over := pulseField{crest: 1, strength: 2, dryBefore: -20}
	trace, _ = NewFoamTrace(current, []FoamFrame{{Age: 1, Field: over}}, 2,
		0, 0)
	if _, _, ok := trace.Sample(1, 0); ok {
		t.Errorf("foam of two was taken")
	}
}

// TestRenderRefusesWhatItCannotLight
//
//	tests: Render
//	behaviour: a tile with no altitude, and a scene whose sun is down, are each refused for their own reason
//	added: 2026-12-10
func TestRenderRefusesWhatItCannotLight(t *testing.T) {
	for _, test := range []struct {
		scene Scene
		tile  Tile
		want  string
	}{
		{coverScene(), Tile{}, "altitude"},
		{coverScene(), Tile{Altitude: math.Inf(1)}, "altitude"},
		{Scene{}, Tile{Altitude: 100, Size: 8, Extent: 10}, "sun"},
	} {
		_, _, err := Render(test.scene, test.tile)
		if err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("tile %+v gave %v, want mention of %q", test.tile, err,
				test.want)
		}
	}
}

// TestNewBandRefusesAnInvalidSea
//
//	tests: newBand
//	behaviour: a wind that is not a number is refused as an invalid sea
//	added: 2026-12-10
func TestNewBandRefusesAnInvalidSea(t *testing.T) {
	_, err := newBand(Sea{Wind: math.NaN(), Fetch: 1e5}, 64, 100, 1, 0.1, 10)
	if err == nil || !strings.Contains(err.Error(), "invalid sea") {
		t.Errorf("a wind that is not a number gave %v", err)
	}
}

// TestNewBandTakesAGoodSea
//
//	tests: newBand
//	behaviour: a sea with a wind and a fetch makes a band
//	anti-test of: TestNewBandRefusesAnInvalidSea
//	added: 2026-12-10
func TestNewBandTakesAGoodSea(t *testing.T) {
	if _, err := newBand(Sea{Wind: 8, Fetch: 1e5}, 64, 100, 1, 0.1, 10); err != nil {
		t.Errorf("a good sea was refused: %v", err)
	}
}

// TestSeaStateEdges
//
//	tests: seaState.String, seaState.heights, seaState.Raise
//	behaviour: code 0 spans no height and raises no wind, code 9 has no top, a code off the table no name
//	added: 2026-12-10
func TestSeaStateEdges(t *testing.T) {
	if seaState(-1).String() != "not a sea state" ||
		seaState(len(stateNames)).String() != "not a sea state" {
		t.Errorf("a code off the table has a name")
	}
	from, to, err := seaState(0).heights()
	if from != 0 || to != 0 || err != nil {
		t.Errorf("code 0 spans %g to %g (%v)", from, to, err)
	}
	from, to, err = seaState(9).heights()
	if err != nil || from != stateBounds[len(stateBounds)-1] ||
		!math.IsInf(to, 1) {
		t.Errorf("code 9 spans %g to %g (%v)", from, to, err)
	}
	sea, err := seaState(0).Raise(5e3, 20, 1)
	if err != nil || sea.Wind != 0 || sea.Fetch != 5e3 || sea.Depth != 20 ||
		sea.Toward != 1 {
		t.Errorf("code 0 raised %+v (%v)", sea, err)
	}
}

// TestSeaStateWithinTheTable
//
//	tests: seaState.String, seaState.heights, seaState.Raise
//	behaviour: a code inside the table has a name and a span, and raises a wind
//	anti-test of: TestSeaStateEdges
//	added: 2026-12-10
func TestSeaStateWithinTheTable(t *testing.T) {
	if seaState(4).String() != "moderate" {
		t.Errorf("code 4 is %q", seaState(4).String())
	}
	if _, _, err := seaState(10).heights(); err == nil {
		t.Errorf("code 10 has a span")
	}
	if sea, err := seaState(4).Raise(300e3, 0, 0); err != nil || !(sea.Wind > 0) {
		t.Errorf("code 4 raised %+v (%v)", sea, err)
	}
}

// TestSeaFrequencyIsNoneAtNoFrequency
//
//	tests: Sea.frequency, Swell.frequency, Sea.swellWavenumber
//	behaviour: no spectrum at a frequency or wave number of nought
//	added: 2026-12-10
func TestSeaFrequencyIsNoneAtNoFrequency(t *testing.T) {
	sea := Sea{Wind: 10, Fetch: 100e3}
	if sea.frequency(0) != 0 || (Sea{Fetch: 1e3}).frequency(1) != 0 {
		t.Errorf("a wind sea has energy at no frequency or no wind")
	}
	swell := madeSwell(t, 0)
	if swell.frequency(0) != 0 || swell.frequency(-1) != 0 {
		t.Errorf("a swell has energy at no frequency")
	}
	sea.Swell = swell
	if sea.swellWavenumber(0, 0) != 0 {
		t.Errorf("a swell has energy at no wave number")
	}
}

// TestSeaFrequencyAtItsPeak
//
//	tests: Sea.frequency, Swell.frequency, Sea.swellWavenumber
//	behaviour: at the peak the wind sea and the swell have energy
//	anti-test of: TestSeaFrequencyIsNoneAtNoFrequency
//	added: 2026-12-10
func TestSeaFrequencyAtItsPeak(t *testing.T) {
	swell := madeSwell(t, 0)
	sea := Sea{Wind: 10, Fetch: 100e3, Swell: swell}
	if !(sea.frequency(sea.Peak()) > 0) || !(swell.frequency(swell.peak()) > 0) {
		t.Errorf("no energy at the peak")
	}
	if !(sea.swellWavenumber(0.05, 0) > 0) {
		t.Errorf("a swell has no energy at a wave number of 0.05")
	}
}

// TestSwellSpeaksItsOwn
//
//	tests: Swell.Height, Swell.Period, Swell.Toward
//	behaviour: a swell gives back the height, period and direction it was made with
//	added: 2026-12-10
func TestSwellSpeaksItsOwn(t *testing.T) {
	swell, err := NewSwell(2.5, 11, 0.7)
	if err != nil {
		t.Fatal(err)
	}
	if swell.Height() != 2.5 || swell.Period() != 11 || swell.Toward() != 0.7 {
		t.Errorf("swell is %g m, %g s, toward %g", swell.Height(),
			swell.Period(), swell.Toward())
	}
}

// TestFloodRefusesAnUnknownConstituent
//
//	tests: Sea.Flood
//	behaviour: a tide of a constituent not in the table is refused
//	added: 2026-12-10
func TestFloodRefusesAnUnknownConstituent(t *testing.T) {
	sea := Sea{Wind: 8, Fetch: 1e5}
	if _, err := sea.Flood(10, Tide{{Name: "ZZ", Amplitude: 1}}, 3); err == nil {
		t.Errorf("a tide of ZZ flooded a sea")
	}
}

// TestFloodTakesAKnownConstituent
//
//	tests: Sea.Flood
//	behaviour: a tide of a constituent in the table floods a sea
//	anti-test of: TestFloodRefusesAnUnknownConstituent
//	added: 2026-12-10
func TestFloodTakesAKnownConstituent(t *testing.T) {
	sea := Sea{Wind: 8, Fetch: 1e5}
	if _, err := sea.Flood(10, Tide{{Name: "M2", Amplitude: 1}}, 3); err != nil {
		t.Errorf("a tide of M2 was refused: %v", err)
	}
}

// TestSunAtSetsTheSceneForAPlace
//
//	tests: Scene.SunAt
//	behaviour: at noon on the equator the scene's sun is up and its lamp set
//	added: 2026-12-10
func TestSunAtSetsTheSceneForAPlace(t *testing.T) {
	var scene Scene
	noon := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	if !scene.SunAt(0, 0, noon) || !(scene.Sun.Z > 0) || scene.Lamp == nil ||
		scene.White == nil {
		t.Errorf("noon on the equator: sun %v", scene.Sun)
	}
}

// TestSunAtMidnightIsDown
//
//	tests: Scene.SunAt
//	behaviour: at midnight on the equator the scene's sun is down
//	anti-test of: TestSunAtSetsTheSceneForAPlace
//	added: 2026-12-10
func TestSunAtMidnightIsDown(t *testing.T) {
	var scene Scene
	midnight := time.Date(2026, 6, 21, 0, 0, 0, 0, time.UTC)
	if scene.SunAt(0, 0, midnight) || scene.Sun.Z > 0 {
		t.Errorf("midnight on the equator: sun %v", scene.Sun)
	}
}

// TestTextureIsAnImage
//
//	tests: Texture.ColorModel, Texture.Bounds, Texture.At
//	behaviour: a texture is an image whose row zero is the top of the picture, the last row of its light
//	added: 2026-12-10
func TestTextureIsAnImage(t *testing.T) {
	texture := &Texture{Width: 1, Height: 2, Exposure: 1,
		Light: [][3]float64{{0.01, 0.01, 0.01}, {0.5, 0.5, 0.5}}}
	if texture.ColorModel() != color.RGBAModel ||
		texture.Bounds() != image.Rect(0, 0, 1, 2) {
		t.Errorf("model or bounds are not an image's")
	}
	top, _, _, _ := texture.At(0, 0).RGBA()
	bottom, _, _, _ := texture.At(0, 1).RGBA()
	if top <= bottom {
		t.Errorf("row zero (%d) is not the brighter, top row (%d)", top, bottom)
	}
}

// TestTextureOfNoExposureIsBlack
//
//	tests: Texture.At
//	behaviour: a texture with no exposure shows every pixel black, whatever light it holds
//	anti-test of: TestTextureIsAnImage
//	added: 2026-12-10
func TestTextureOfNoExposureIsBlack(t *testing.T) {
	texture := &Texture{Width: 1, Height: 2, Exposure: 0,
		Light: [][3]float64{{0.01, 0.01, 0.01}, {0.5, 0.5, 0.5}}}
	for row := range texture.Height {
		red, green, blue, _ := texture.At(0, row).RGBA()
		if red != 0 || green != 0 || blue != 0 {
			t.Errorf("row %d is %d, %d, %d with no exposure", row, red, green,
				blue)
		}
	}
}

// TestSpreadOfNoDirectionIsAlong
//
//	tests: lighting.spread
//	behaviour: with no direction the slope variance is the one along the wind
//	added: 2026-12-10
func TestSpreadOfNoDirectionIsAlong(t *testing.T) {
	l := coverLighting(t, nil)
	if l.spread(0, 0) != l.along {
		t.Errorf("no direction has spread %g, want %g", l.spread(0, 0), l.along)
	}
}

// TestSpreadAcrossTheWindIsNotAlongIt
//
//	tests: lighting.spread
//	behaviour: for a direction across the wind the slope variance is not the one along it
//	anti-test of: TestSpreadOfNoDirectionIsAlong
//	added: 2026-12-10
func TestSpreadAcrossTheWindIsNotAlongIt(t *testing.T) {
	l := coverLighting(t, nil)
	if l.spread(0, 1) == l.along {
		t.Errorf("across the wind has the spread along it")
	}
}

// TestSkyLightsRockFoamAndMirror
//
//	tests: lighting.rock, lighting.whitewater, lighting.seen
//	behaviour: a scene with a sky lights rock, surf and the mirrored sea more than one without
//	added: 2026-12-10
//
// A mirror below the horizon looks at the sky as well.
func TestSkyLightsRockFoamAndMirror(t *testing.T) {
	bare, skied := coverLighting(t, nil), coverLighting(t, coverSky)
	if skied.rock(0, 0)[1] <= bare.rock(0, 0)[1] {
		t.Errorf("a sky adds no light to rock")
	}
	if skied.whitewater()[1] <= bare.whitewater()[1] {
		t.Errorf("a sky adds no light to surf")
	}
	var lowest = math.Inf(1)
	watching := coverLighting(t, func(from Vec) swatch.Swatch {
		lowest = math.Min(lowest, from.Z)
		return coverSky(from)
	})
	grazing := Vec{X: 1, Z: 0.1}.unit()
	watching.seen(grazing, 1, 0, 0, 0)
	if lowest != 0 {
		t.Errorf("a mirror facing away looked at z of %g, want the horizon",
			lowest)
	}
	if skied.seen(Vec{Z: 1}, 0, 0, 0, 0)[1] <= bare.seen(Vec{Z: 1}, 0, 0, 0, 0)[1] {
		t.Errorf("a sky adds no light to the mirrored sea")
	}
}

// TestADarkSkyAddsNoLight
//
//	tests: lighting.rock, lighting.whitewater, lighting.seen
//	behaviour: a sky that gives no light adds none to rock, surf or the mirrored sea
//	anti-test of: TestSkyLightsRockFoamAndMirror
//	added: 2026-12-10
func TestADarkSkyAddsNoLight(t *testing.T) {
	bare := coverLighting(t, nil)
	dark := coverLighting(t, func(Vec) swatch.Swatch { return swatch.NoLight() })
	if dark.rock(0, 0) != bare.rock(0, 0) {
		t.Errorf("a dark sky lit rock: %v, not %v", dark.rock(0, 0),
			bare.rock(0, 0))
	}
	if dark.whitewater() != bare.whitewater() {
		t.Errorf("a dark sky lit surf: %v, not %v", dark.whitewater(),
			bare.whitewater())
	}
	if dark.seen(Vec{Z: 1}, 0, 0, 0, 0) != bare.seen(Vec{Z: 1}, 0, 0, 0, 0) {
		t.Errorf("a dark sky lit the mirrored sea")
	}
}

// TestViewSeesTheSkyWhenGiven
//
//	tests: View, lighting.along1
//	behaviour: a camera above the waves looking up sees the sky given, and nothing where there is none
//	added: 2026-12-10
func TestViewSeesTheSkyWhenGiven(t *testing.T) {
	eye := Vec{Z: 20}
	camera := Camera{Eye: Subspace{eye, LookAt(eye, Vec{Y: 100, Z: 60})},
		Lens: NewLens(35, Gauge{}, 0), Width: 4, Height: 4, Seed: 2}
	bare := coverScene()
	skied := coverScene()
	skied.Sky = coverSky
	a, err := View(bare, camera)
	if err != nil {
		t.Fatal(err)
	}
	b, err := View(skied, camera)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a.Light {
		if a.Light[i] != ([3]float64{}) || !(b.Light[i][1] > 0) {
			t.Fatalf("pixel %d: no sky %v, sky %v", i, a.Light[i], b.Light[i])
		}
	}
}

// TestViewFromAmongTheWavesSeesTheSky
//
//	tests: View, lighting.along1
//	behaviour: a ray steeply up from below the crests, and one near the horizon over a far sea, see the sky
//	anti-test of: TestViewSeesTheSkyWhenGiven
//	added: 2026-12-10
//
// A far sea is one too far to show waves.
func TestViewFromAmongTheWavesSeesTheSky(t *testing.T) {
	scene := coverScene()
	scene.Sea = Sea{Wind: 18, Fetch: 500e3}
	scene.Sky = coverSky
	eye := Vec{Z: 0.2}
	for _, target := range []Vec{{Z: 100}, {Y: 1e6, Z: 0.3}} {
		camera := Camera{Eye: Subspace{eye, LookAt(eye, target)},
			Lens: NewLens(35, Gauge{}, 0), Width: 3, Height: 3, Seed: 2}
		picture, err := View(scene, camera)
		if err != nil {
			t.Fatal(err)
		}
		if mid := picture.Light[4]; !(mid[1] > 0) {
			t.Errorf("looking at %v sees %v", target, mid)
		}
	}
}

// TestViewOfOneColumn
//
//	tests: View
//	behaviour: a picture one pixel wide has a pixel of its own size and gives a finite picture
//	added: 2026-12-10
func TestViewOfOneColumn(t *testing.T) {
	eye := Vec{Z: 2}
	camera := Camera{Eye: Subspace{eye, LookAt(eye, Vec{Y: 100, Z: 1})},
		Lens: NewLens(35, Gauge{}, 0), Width: 1, Height: 3, Seed: 2}
	picture, err := View(coverScene(), camera)
	if err != nil {
		t.Fatal(err)
	}
	for _, pixel := range picture.Light {
		for _, value := range pixel {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("a pixel is %v", pixel)
			}
		}
	}
}

// TestViewRefusesWhatCannotBeSeen
//
//	tests: View, WaveCascades
//	behaviour: a view of a sun below the horizon, and of a wind that is not a number, is refused
//	anti-test of: TestViewOfOneColumn
//	added: 2026-12-10
//
// Waves of a wind that is not a number are refused as well.
func TestViewRefusesWhatCannotBeSeen(t *testing.T) {
	camera := Camera{Eye: Subspace{Origin: Vec{Z: 2}}, Width: 2, Height: 2}
	if _, err := View(Scene{Sea: Sea{Wind: 8, Fetch: 1e5}}, camera); err == nil {
		t.Errorf("a view under no sun was made")
	}
	broken := coverScene()
	broken.Sea.Wind = math.NaN()
	if _, err := View(broken, camera); err == nil {
		t.Errorf("a view of a wind that is not a number was made")
	}
	if _, err := WaveCascades(broken.Sea, 0, 1); err == nil {
		t.Errorf("waves of a wind that is not a number were made")
	}
}

// TestWaveCascadesTakeAGoodSea
//
//	tests: WaveCascades
//	behaviour: the waves of a good sea are made
//	anti-test of: TestViewRefusesWhatCannotBeSeen
//	added: 2026-12-10
func TestWaveCascadesTakeAGoodSea(t *testing.T) {
	if _, err := WaveCascades(coverScene().Sea, 0, 1); err != nil {
		t.Errorf("waves of a good sea were refused: %v", err)
	}
}

// TestShoreSurfaceRefusesBadTime
//
//	tests: NewShoreSurface
//	behaviour: a time below nought is refused for a good shore and sea
//	added: 2026-12-10
func TestShoreSurfaceRefusesBadTime(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -2, 2, -10, -2, 2, -10, -2, 2}}
	sea := Sea{Wind: 6, Fetch: 5000, Depth: 10}
	if _, err := NewShoreSurface(shore, sea, -1, 42); err == nil {
		t.Errorf("a time below nought was taken")
	}
}

// TestShoreSurfaceTakesAGoodTime
//
//	tests: NewShoreSurface
//	behaviour: a time of nought or more is taken for a good shore and sea
//	anti-test of: TestShoreSurfaceRefusesBadTime
//	added: 2026-12-10
func TestShoreSurfaceTakesAGoodTime(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -2, 2, -10, -2, 2, -10, -2, 2}}
	sea := Sea{Wind: 6, Fetch: 5000, Depth: 10}
	if _, err := NewShoreSurface(shore, sea, 1, 42); err != nil {
		t.Errorf("a good time was refused: %v", err)
	}
}

// TestShoreRefusesWhatItCannotSample
//
//	tests: NewShore
//	behaviour: a square too large for the cell budget, and a place off the globe, are refused
//	added: 2026-12-10
func TestShoreRefusesWhatItCannotSample(t *testing.T) {
	ground := &titan.Ground{}
	if _, err := NewShore(ground, EarthRadius, 0, 0, 0, 2000, 1); err == nil ||
		!strings.Contains(err.Error(), "cell budget") {
		t.Errorf("a square of 2001 cells a side gave %v", err)
	}
	if _, err := NewShore(ground, EarthRadius, 0, 95, 0, 4, 1); err == nil {
		t.Errorf("a shore at latitude 95 was made")
	}
}

// coverMap is a mock map that answers its heights with a fixed answer.
func coverMap(t *testing.T, metres float64, fails error) *mocks.MockProvider {
	t.Helper()
	provider := mocks.NewMockProvider(gomock.NewController(t))
	provider.EXPECT().Finest(gomock.Any()).Return(2.0).AnyTimes()
	provider.EXPECT().Source().Return("a mock map").AnyTimes()
	provider.EXPECT().Height(gomock.Any()).Return(metres, fails == nil,
		fails).AnyTimes()
	return provider
}

// TestShoreRefusesAMapThatFails
//
//	tests: NewShore
//	behaviour: a map that cannot give a height stops the shore, and the error is the map's
//	added: 2026-12-10
func TestShoreRefusesAMapThatFails(t *testing.T) {
	broken := errors.New("the map is torn")
	ground, err := titan.New(coverMap(t, 0, broken), EarthRadius, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewShore(ground, EarthRadius, 0, 0, 0, 4, 1); err == nil {
		t.Errorf("a shore was made from a torn map")
	}
}

// TestShoreTakesAMapThatAnswers
//
//	tests: NewShore
//	behaviour: a map that gives the sea floor everywhere makes a shore of sea floor
//	anti-test of: TestShoreRefusesAMapThatFails, TestShoreRefusesWhatItCannotSample
//	added: 2026-12-10
func TestShoreTakesAMapThatAnswers(t *testing.T) {
	ground, err := titan.New(coverMap(t, -5, nil), EarthRadius, 1)
	if err != nil {
		t.Fatal(err)
	}
	shore, err := NewShore(ground, EarthRadius, 0, 0, 0, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	if shore.across != 5 {
		t.Errorf("the shore is %d cells across, want 5", shore.across)
	}
}

// TestShoreMeetsACalmSeaWithNoGain
//
//	tests: Shore.meet
//	behaviour: a sea with no wind gives the shore no gain and no waves
//	added: 2026-12-10
func TestShoreMeetsACalmSeaWithNoGain(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -10, -10, -10, -10, -10, -10, -10, -10}}
	shore.meet(Sea{})
	if shore.rms != 0 || len(shore.gain) != 9 || shore.gain[0] != 0 {
		t.Errorf("a calm sea left rms %g, gain %v", shore.rms, shore.gain)
	}
}

// TestShoreMeetsAWindySeaWithGain
//
//	tests: Shore.meet
//	behaviour: a sea with wind gives the shore a gain and waves arriving
//	anti-test of: TestShoreMeetsACalmSeaWithNoGain
//	added: 2026-12-10
func TestShoreMeetsAWindySeaWithGain(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -10, -10, -10, -10, -10, -10, -10, -10}}
	shore.meet(Sea{Wind: 8, Fetch: 1e5, Depth: 10})
	if !(shore.rms > 0) || !(shore.gain[0] > 0) {
		t.Errorf("a windy sea left rms %g, gain %v", shore.rms, shore.gain)
	}
}

// TestSourcesPanicOnWhatTheyLack
//
//	tests: num, nums
//	behaviour: a name that is not in the table, or a table asked for as a number, stops the program
//	added: 2026-12-10
func TestSourcesPanicOnWhatTheyLack(t *testing.T) {
	panics := func(call func()) (stopped bool) {
		defer func() { stopped = recover() != nil }()
		call()
		return false
	}
	if !panics(func() { num("no.such.source") }) {
		t.Errorf("num of a missing name did not stop")
	}
	if !panics(func() { nums("no.such.source") }) {
		t.Errorf("nums of a missing name did not stop")
	}
	if !panics(func() { num("seastate.bounds") }) {
		t.Errorf("num of a table did not stop")
	}
}

// TestNumsReadsATable
//
//	tests: nums
//	behaviour: a table asked for as a table is read and does not stop the program
//	anti-test of: TestSourcesPanicOnWhatTheyLack
//	added: 2026-12-10
func TestNumsReadsATable(t *testing.T) {
	defer func() {
		if stopped := recover(); stopped != nil {
			t.Errorf("nums of a table stopped: %v", stopped)
		}
	}()
	nums("seastate.bounds")
}
