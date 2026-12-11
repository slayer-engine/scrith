package thing

import (
	"testing"

	"github.com/janearc/celestial/radiation"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
)

// constructionLooksFile is the table of looks these tests make: a colour
// of three shares, a gloss and an index, by name.
const constructionLooksFile = "testdata/construction-looks.csv"

// constructionLook is the colour, gloss and index a row of the looks
// table names.
func constructionLook(t *testing.T, name string) (colour maths.Light, gloss, index float64) {
	t.Helper()
	row := readSheet(t, constructionLooksFile).row(t, constructionLooksFile, name)
	colour = maths.RGB(cell(t, row, "red"), cell(t, row, "green"),
		cell(t, row, "blue"))
	return colour, cell(t, row, "gloss"), cell(t, row, "index")
}

// TestDiffuseAndPolishedAreWhatTheyAreGiven
//
//	tests: Diffuse, Polished
//	behaviour: a diffuse look is name and colour, a polished one adds more
//	added: 2026-11-14
//
// A diffuse look is its name and its colour and nothing else; a polished
// one is those and its gloss and its index. Neither is a metal, wears a
// film or glows.
func TestDiffuseAndPolishedAreWhatTheyAreGiven(t *testing.T) {
	red, gloss, index := constructionLook(t, "brick")
	if got, want := *Diffuse("brick", red), (Material{Name: "brick",
		Colour: red}); got != want {
		t.Errorf("a diffuse look is %+v, want %+v", got, want)
	}
	polished := *Polished("lacquer", red, gloss, index)
	if want := (Material{Name: "lacquer", Colour: red, Gloss: gloss,
		Index: index}); polished != want {
		t.Errorf("a polished look is %+v, want %+v", polished, want)
	}
}

// TestADiffuseLookHasNeitherGlossNorIndex
//
//	tests: Diffuse, Polished
//	behaviour: a polished look is the diffuse one plus gloss and index
//	anti-test of: TestDiffuseAndPolishedAreWhatTheyAreGiven
//	added: 2026-11-14
func TestADiffuseLookHasNeitherGlossNorIndex(t *testing.T) {
	red, gloss, index := constructionLook(t, "brick")
	polished := *Polished("lacquer", red, gloss, index)
	diffuse := *Diffuse("lacquer", red)
	if diffuse.Gloss != nought || diffuse.Index != nought {
		t.Errorf("a diffuse look glosses %v at index %v", diffuse.Gloss,
			diffuse.Index)
	}
	if polished == diffuse {
		t.Error("a polished look is the diffuse one")
	}
	polished.Gloss, polished.Index = nought, nought
	if polished != diffuse {
		t.Errorf("a polished look differs from the diffuse one by more than "+
			"its gloss and index: %+v, %+v", polished, diffuse)
	}
}

// TestANewVolumeIsStillAndCarriesWhatItIsGiven
//
//	tests: NewVolume
//	behaviour: a new volume is its medium in its look, still, no beam
//	added: 2026-11-14
//
// A new volume is its medium in its look. It is still, at the world's zero,
// with no motion and no beam until a caller gives it one.
func TestANewVolumeIsStillAndCarriesWhatItIsGiven(t *testing.T) {
	grey, _, _ := constructionLook(t, "mist")
	look := Diffuse("mist", grey)
	made := NewVolume(medium.Fizz{}, look)
	if _, fizz := made.Medium.(medium.Fizz); !fizz || made.Material != look {
		t.Errorf("the volume carries %T in %v", made.Medium, made.Material)
	}
	if made.Motion != nil || made.Beam != nil {
		t.Errorf("a new volume moves by %v and beams by %v", made.Motion,
			made.Beam)
	}
}

// TestAVolumeOfOneMediumIsNotOfAnother
//
//	tests: NewVolume
//	behaviour: a volume of one medium and look carries no other of either
//	anti-test of: TestANewVolumeIsStillAndCarriesWhatItIsGiven
//	added: 2026-12-10
func TestAVolumeOfOneMediumIsNotOfAnother(t *testing.T) {
	grey, _, _ := constructionLook(t, "mist")
	look, other := Diffuse("mist", grey), Diffuse("other", grey)
	made := NewVolume(medium.Puff{}, look)
	if _, fizz := made.Medium.(medium.Fizz); fizz {
		t.Error("a volume of puff carries fizz")
	}
	if made.Material == other {
		t.Error("a volume carries a look it was not given")
	}
}

// TestASpectrumScattersByRange
//
//	tests: Spectrum.Scatters
//	behaviour: a spectrum sends back what it returns in the range it names
//	added: 2026-11-14
func TestASpectrumScattersByRange(t *testing.T) {
	share := picked(t, "construction-returned-share")
	returns := Spectrum{Returns: map[radiation.Range]float64{
		radiation.XRay(): share}}
	xray := maths.NewBand(picked(t, "construction-xray-nanometres"))
	if got := returns.Scatters(xray); got != share {
		t.Errorf("an x-ray scatters %v, want %v", got, share)
	}
}

// TestASpectrumSendsBackNothingInARangeItDoesNotName
//
//	tests: Spectrum.Scatters
//	behaviour: outside the range it names, or with none, it sends back none
//	anti-test of: TestASpectrumScattersByRange
//	added: 2026-11-14
func TestASpectrumSendsBackNothingInARangeItDoesNotName(t *testing.T) {
	share := picked(t, "construction-returned-share")
	returns := Spectrum{Returns: map[radiation.Range]float64{
		radiation.XRay(): share}}
	gamma := maths.NewBand(picked(t, "construction-gamma-nanometres"))
	if got := returns.Scatters(gamma); got != nought {
		t.Errorf("gamma scatters %v, want nothing", got)
	}
	if got := (Spectrum{}).Scatters(gamma); got != nought {
		t.Errorf("a spectrum naming no range scatters %v", got)
	}
}

// TestSheetAndOceanSourceRequireTheirExplicitOptIn
//
//	tests: Material.Sheeted, OceanSurface.MeanPlaneSource
//	behaviour: a tinted sheet and a Sun or Moon flag turn transport on
//	added: 2026-12-03
//
// These are the flags renderers read when choosing a surface transport path.
func TestSheetAndOceanSourceRequireTheirExplicitOptIn(t *testing.T) {
	sheet := Material{Sheet: maths.RGB(0, .4, 0)}
	if !sheet.Sheeted() {
		t.Error("an authored sheet tint did not turn sheet transport on")
	}
	if !(&OceanSurface{DirectSunMeanPlane: true}).MeanPlaneSource() ||
		!(&OceanSurface{DirectMoonMeanPlane: true}).MeanPlaneSource() {
		t.Error("mean-plane source did not follow the authored Sun and Moon flags")
	}
}

// TestNoSheetOrOceanSourceWithoutTheirOptIn
//
//	tests: Material.Sheeted, OceanSurface.MeanPlaneSource
//	behaviour: no tint, a metal under it, nil or no flag leaves it off
//	anti-test of: TestSheetAndOceanSourceRequireTheirExplicitOptIn
//	added: 2026-12-03
func TestNoSheetOrOceanSourceWithoutTheirOptIn(t *testing.T) {
	tint := maths.RGB(0, .4, 0)
	alloy := Material{Sheet: tint, Metal: Copper()}
	if alloy.Sheeted() || (&Material{}).Sheeted() ||
		(*Material)(nil).Sheeted() {
		t.Error("sheet transport followed something but the authored tint")
	}
	if (*OceanSurface)(nil).MeanPlaneSource() ||
		(&OceanSurface{}).MeanPlaneSource() {
		t.Error("mean-plane source was on with no authored flag")
	}
}

// TestPixelFilterRamp
//
//	tests: Filter.Ramp
//	behaviour: the box, trapezoid and tent filters spread rays by a ramp
//	added: 2026-12-03
func TestPixelFilterRamp(t *testing.T) {
	for _, check := range []struct {
		filter Filter
		ramp   float64
		spread bool
	}{
		{BoxFilter, 0, true},
		{TrapezoidFilter, .5, true},
		{TentFilter, 1, true},
	} {
		if ramp, spread := check.filter.Ramp(); ramp != check.ramp || spread != check.spread {
			t.Errorf("filter %d: ramp %g, spread %t, want %g, %t", check.filter, ramp, spread, check.ramp, check.spread)
		}
	}
}

// TestTheGridFilterDoesNotSpreadRays
//
//	tests: Filter.Ramp
//	behaviour: the grid filter has no ramp and does not spread rays
//	anti-test of: TestPixelFilterRamp
//	added: 2026-12-03
func TestTheGridFilterDoesNotSpreadRays(t *testing.T) {
	if ramp, spread := GridFilter.Ramp(); ramp != nought || spread {
		t.Errorf("the grid filter has ramp %g, spread %t", ramp, spread)
	}
}
