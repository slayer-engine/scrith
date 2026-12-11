package observer_test

import (
	"testing"

	"github.com/janearc/celestial/bands"
	"github.com/janearc/celestial/radiation"
	theme "github.com/janearc/libtheme-css/primitives/bands"
	"github.com/janearc/libtheme-css/primitives/swatch"
	theirs "github.com/janearc/libtheme-css/spaces/radiation"
	"github.com/slayer-engine/scrith/observer"
	"pgregory.net/rapid"
)

const (
	nought = 0 // defined: no power
	unity  = 1 // defined: a power of one, and one band along
)

// lines is some lines of the eye's range in nanometres, each with a power from
// zero to one, no two in one band, so neither package sums two powers in an
// order of its own.
func lines(draw *rapid.T) map[float64]float64 {
	lo, hi := swatch.Observed()
	inRange := rapid.Float64Range(float64(lo), float64(hi))
	drawn := rapid.MapOf(inRange,
		rapid.Float64Range(nought, unity)).Draw(draw, "lines")
	held, one := map[float64]float64{}, map[bands.Band]bool{}
	for nm, power := range drawn {
		if !one[bands.Of(nm)] {
			one[bands.Of(nm)], held[nm] = true, power
		}
	}
	return held
}

// TestALightIsTheColourLibthemeGivesIt
//
//	tests: Swatch
//	behaviour: any lines of the eye's range, one to a band, are the colour libtheme gives them, bit for bit
//	added: 2026-11-01
func TestALightIsTheColourLibthemeGivesIt(t *testing.T) {
	rapid.Check(t, sameColour)
}

func sameColour(draw *rapid.T) {
	spectrum := lines(draw)
	got := observer.Swatch(bands.Lines(spectrum))
	want := theme.Lines(spectrum).Swatch()
	if got != want {
		draw.Fatalf("%v is %v, not %v", spectrum, got, want)
	}
}

// TestTheVisibleIsTheObserversTable
//
//	tests: Visible
//	behaviour: the eye's range runs from the observer's first row to its last
//	added: 2026-11-01
func TestTheVisibleIsTheObserversTable(t *testing.T) {
	lo, hi := swatch.Observed()
	short, long := observer.Visible().Edges()
	if short != float64(lo) || long != float64(hi) {
		t.Errorf("the visible is %v to %v, not %d to %d", short, long, lo,
			hi)
	}
}

// TestTheVisibleHoldsNothingPastItsEnds
//
//	tests: Visible
//	behaviour: the visible holds its first row and not its long end, nor anything past either
//	anti-test of: TestTheVisibleIsTheObserversTable
//	added: 2026-11-01
func TestTheVisibleHoldsNothingPastItsEnds(t *testing.T) {
	lo, hi := swatch.Observed()
	visible := observer.Visible()
	if !visible.Holds(float64(lo)) {
		t.Errorf("the visible does not hold %d", lo)
	}
	for _, nm := range []float64{float64(lo - unity), float64(hi)} {
		if visible.Holds(nm) {
			t.Errorf("the visible holds %v", nm)
		}
	}
}

// shown is celestial's named ranges, the ones slayer lays across the
// visible
var shown = []radiation.Range{radiation.Gamma(), radiation.XRay(),
	radiation.ExtremeUltraviolet(), radiation.Ultraviolet(),
	radiation.Infrared(), radiation.Radio(), radiation.Microwave()}

// theirsOf is libtheme's own profile of a range, on the same ends,
// across libtheme's visible.
func theirsOf(span radiation.Range) theirs.Profile {
	short, long := span.Edges()
	return theirs.Profile{Name: span.String(),
		Source: theirs.Range{Lo: short, Hi: long}, Render: theirs.Visible}
}

// TestAFalseColourIsLibthemesOwn
//
//	tests: FalseColour
//	behaviour: a wavelength of a range stands for libtheme's colour for that range, bit for bit
//	added: 2026-11-01
//
// The colour is libtheme's own profile of that range.
func TestAFalseColourIsLibthemesOwn(t *testing.T) {
	rapid.Check(t, falseAsTheirs)
}

func falseAsTheirs(draw *rapid.T) {
	span := rapid.SampledFrom(shown).Draw(draw, "range")
	short, long := span.Edges()
	nm := rapid.Float64Range(short, long).Filter(span.Holds).Draw(draw, "nm")
	if got, want := observer.FalseColour(span, nm),
		theirsOf(span).Swatch(nm); got != want {
		draw.Fatalf("%v at %v nm is %v, not %v", span, nm, got, want)
	}
}

// TestAFalseColourOutsideItsRangeIsBlack
//
//	tests: FalseColour
//	behaviour: a wavelength short of a range or at its long end, or of no range, stands for black
//	anti-test of: TestAFalseColourIsLibthemesOwn
//	added: 2026-11-01
func TestAFalseColourOutsideItsRangeIsBlack(t *testing.T) {
	for _, span := range shown {
		short, long := span.Edges()
		for _, nm := range []float64{short / (unity + unity), long} {
			if got := observer.FalseColour(span, nm); got != swatch.Black {
				t.Errorf("%v at %v nm is %v", span, nm, got)
			}
		}
		if got := observer.FalseColour(radiation.Range{}, short); got != swatch.Black {
			t.Errorf("no range at %v nm is %v", short, got)
		}
	}
}

// line is a light of one, at the middle of a band.
func line(band bands.Band) bands.Light {
	short, long := band.Edges()
	return bands.Lines(map[float64]float64{(short + long) / (unity + unity): unity})
}

// TestOneBandIsNotTheNext
//
//	tests: Swatch
//	behaviour: no band's light is the colour of the band beside it, wherever both have a colour
//	anti-test of: TestALightIsTheColourLibthemeGivesIt
//	added: 2026-11-01
func TestOneBandIsNotTheNext(t *testing.T) {
	lo, hi := swatch.Observed()
	black, pairs := swatch.Swatch{}, nought
	for band := bands.Of(float64(lo)); band < bands.Of(float64(hi)); band++ {
		one, next := observer.Swatch(line(band)), observer.Swatch(line(band+unity))
		if one == black || next == black {
			continue
		}
		pairs++
		if one == next {
			t.Errorf("bands %d and %d are both %v", band, band+unity, one)
		}
	}
	if pairs == nought {
		t.Error("no two neighbouring bands have a colour")
	}
}
