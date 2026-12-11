package fibre

import (
	"math"
	"testing"
)

// goodOptics is a plain, mid-range fibre every test starts from.
func goodOptics() Optics {
	return Optics{Index: 1.55, Longitudinal: .3, Azimuthal: .3}
}

// mustModel prepares a model or fails the test.
func mustModel(t *testing.T, spec Optics) *Model {
	t.Helper()
	model, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	return model
}

// mustEvent prepares an event or fails the test.
func mustEvent(t *testing.T, model *Model, view View) Event {
	t.Helper()
	event, err := model.At(view)
	if err != nil {
		t.Fatal(err)
	}
	return event
}

// TestNewPreparesADefinedModel
//
//	tests: New, Model.Defined
//	behaviour: a fibre inside the domain is defined, and a zero primary width reads as one
//	added: 2026-12-10
func TestNewPreparesADefinedModel(t *testing.T) {
	plain := mustModel(t, goodOptics())
	if !plain.Defined() {
		t.Fatal("a prepared model is not defined")
	}
	one := goodOptics()
	one.PrimaryWidth = 1
	if mustModel(t, one).kappa != plain.kappa {
		t.Error("a zero primary width is not read as one")
	}
	wide := goodOptics()
	wide.PrimaryWidth = 2
	if mustModel(t, wide).kappa[0] >= plain.kappa[0] {
		t.Error("a wider primary lobe is not a looser one")
	}
	var none *Model
	if none.Defined() || (&Model{}).Defined() {
		t.Error("an unprepared model reports itself defined")
	}
}

// TestNewRefusesOpticsOutsideTheDomain
//
//	tests: New
//	behaviour: each optical parameter outside its supported range is refused
//	anti-test of: TestNewPreparesADefinedModel
//	added: 2026-12-10
func TestNewRefusesOpticsOutsideTheDomain(t *testing.T) {
	mends := map[string]func(*Optics){
		"index low":         func(o *Optics) { o.Index = 1 },
		"index high":        func(o *Optics) { o.Index = 3.5 },
		"longitudinal low":  func(o *Optics) { o.Longitudinal = .01 },
		"azimuthal high":    func(o *Optics) { o.Azimuthal = 1.5 },
		"cuticle too steep": func(o *Optics) { o.Cuticle = math.Pi / 6 },
		"primary narrow":    func(o *Optics) { o.PrimaryWidth = .25 },
		"absorption":        func(o *Optics) { o.Absorption.G = -1 },
		"absorption NaN":    func(o *Optics) { o.Absorption.B = math.NaN() },
	}
	for name, spoil := range mends {
		spec := goodOptics()
		spoil(&spec)
		if _, err := New(spec); err == nil {
			t.Errorf("%s: a fibre outside the domain was prepared", name)
		}
	}
}

// TestAtConservesLightForANonAbsorbingFibre
//
//	tests: Model.At, Event.Energy
//	behaviour: with no absorption the four paths share the incident energy, and a grazing hit reflects it all
//	added: 2026-12-10
//
// The paths share exactly the incident energy.
func TestAtConservesLightForANonAbsorbingFibre(t *testing.T) {
	model := mustModel(t, goodOptics())
	for _, view := range []View{{0, 0}, {.4, .3}, {-.6, -.8}} {
		paths := mustEvent(t, model, view).Energy()
		total := paths.R.R + paths.TT.R + paths.TRT.R + paths.Higher.R
		if math.Abs(total-1) > 1e-9 {
			t.Errorf("view %+v: paths sum to %v, want 1", view, total)
		}
	}
	grazing := mustEvent(t, model, View{0, 1}).Energy()
	if grazing.R.R != 1 || grazing.Higher.R != 0 || grazing.TT.R != 0 {
		t.Errorf("a grazing hit gives %+v, want all reflection", grazing)
	}
}

// TestAbsorptionTakesEnergyOutOfTheTransmittedPaths
//
//	tests: Model.At, Event.Energy
//	behaviour: an absorbing fibre transmits less than a clear one and leaves reflection alone
//	anti-test of: TestAtConservesLightForANonAbsorbingFibre
//	added: 2026-12-10
func TestAbsorptionTakesEnergyOutOfTheTransmittedPaths(t *testing.T) {
	open := mustEvent(t, mustModel(t, goodOptics()), View{.2, .1}).Energy()
	dark := goodOptics()
	dark.Absorption.R = 1
	got := mustEvent(t, mustModel(t, dark), View{.2, .1}).Energy()
	if got.R != open.R || got.TT.R >= open.TT.R || got.TT.G != open.TT.G {
		t.Errorf("absorbing red gives %+v against clear %+v", got, open)
	}
}

// TestAtRefusesAViewOutsideFibreCoordinatesAndAnUnmadeModel
//
//	tests: Model.At
//	behaviour: an unprepared model, an elevation past a quarter turn and an offset past the edge are refused
//	anti-test of: TestAtConservesLightForANonAbsorbingFibre
//	added: 2026-12-10
func TestAtRefusesAViewOutsideFibreCoordinatesAndAnUnmadeModel(t *testing.T) {
	var none *Model
	if _, err := none.At(View{}); err == nil {
		t.Error("an unprepared model prepared an event")
	}
	model := mustModel(t, goodOptics())
	for _, view := range []View{{2, 0}, {0, 1.5}, {math.NaN(), 0}} {
		if _, err := model.At(view); err == nil {
			t.Errorf("view %+v was prepared", view)
		}
	}
}

// TestEvaluateGivesADensityThatPeaksAtTheLobe
//
//	tests: Event.Evaluate
//	behaviour: the reflection density is greatest toward its own lobe, at narrow and wide roughness
//	added: 2026-12-10
func TestEvaluateGivesADensityThatPeaksAtTheLobe(t *testing.T) {
	for _, roughness := range []float64{.05, .5} {
		spec := goodOptics()
		spec.Longitudinal = roughness
		event := mustEvent(t, mustModel(t, spec), View{})
		on, err := event.Evaluate(Light{})
		if err != nil {
			t.Fatal(err)
		}
		off, _ := event.Evaluate(Light{Elevation: .5, Azimuth: .4})
		if !(on.R.R > off.R.R) || !(on.R.R > 0) || !(on.TRT.R > 0) {
			t.Errorf("roughness %v: density on the lobe %v, off %v", roughness, on.R.R, off.R.R)
		}
	}
}

// TestEvaluateRefusesAnUnmadeEventAndALightOutsideFibreCoordinates
//
//	tests: Event.Evaluate
//	behaviour: an event not made with At, a steep elevation and a NaN azimuth are refused
//	anti-test of: TestEvaluateGivesADensityThatPeaksAtTheLobe
//	added: 2026-12-10
func TestEvaluateRefusesAnUnmadeEventAndALightOutsideFibreCoordinates(t *testing.T) {
	if _, err := (Event{}).Evaluate(Light{}); err == nil {
		t.Error("an unmade event evaluated")
	}
	event := mustEvent(t, mustModel(t, goodOptics()), View{})
	for _, light := range []Light{{2, 0}, {0, math.NaN()}} {
		if _, err := event.Evaluate(light); err == nil {
			t.Errorf("light %+v evaluated", light)
		}
	}
}

// TestAFibreThatAbsorbsAllTransmissionScattersNone
//
//	tests: Event.Evaluate, Event.Sample
//	behaviour: where a path carries no energy it has no density and no sampled direction
//	anti-test of: TestSampleDrawsEachPathAtItsLobe
//	added: 2026-12-10
func TestAFibreThatAbsorbsAllTransmissionScattersNone(t *testing.T) {
	black := goodOptics()
	black.Absorption.R, black.Absorption.G, black.Absorption.B = 1e4, 1e4, 1e4
	event := mustEvent(t, mustModel(t, black), View{})
	density, err := event.Evaluate(Light{Azimuth: math.Pi})
	if err != nil {
		t.Fatal(err)
	}
	if density.TT.R != 0 || density.TRT.R != 0 || density.Higher.R != 0 {
		t.Errorf("a black fibre transmits density %+v", density)
	}
	drawn, err := event.Sample([3]float64{.5, .25, .5})
	if err != nil {
		t.Fatal(err)
	}
	if drawn[1] != (Direction{}) || drawn[0].Weight.R == 0 {
		t.Errorf("a black fibre drew %+v", drawn)
	}
}

// TestSampleDrawsEachPathAtItsLobe
//
//	tests: Event.Sample
//	behaviour: a central draw at a head-on hit puts reflection at azimuth nought and transmission opposite
//	added: 2026-12-10
//
// Each path carries its path energy.
func TestSampleDrawsEachPathAtItsLobe(t *testing.T) {
	for _, roughness := range []float64{.05, 1} {
		spec := goodOptics()
		spec.Longitudinal = roughness
		event := mustEvent(t, mustModel(t, spec), View{})
		drawn, err := event.Sample([3]float64{.5, .25, .5})
		if err != nil {
			t.Fatal(err)
		}
		energy := event.Energy()
		if math.Abs(drawn[0].Light.Azimuth) > 1e-9 || math.Abs(drawn[1].Light.Azimuth-math.Pi) > 1e-9 ||
			math.Abs(drawn[3].Light.Azimuth) > 1e-9 {
			t.Errorf("roughness %v: azimuths %+v", roughness, drawn)
		}
		if drawn[0].Weight != energy.R || drawn[2].Weight != energy.TRT {
			t.Errorf("roughness %v: weights do not follow energy", roughness)
		}
		for _, one := range drawn {
			if math.Abs(one.Light.Elevation) > math.Pi/2 || math.IsNaN(one.Light.Azimuth) {
				t.Errorf("roughness %v: direction %+v is not a direction", roughness, one)
			}
		}
	}
}

// TestSampleRefusesSharesOutsideTheOpenUnitInterval
//
//	tests: Event.Sample
//	behaviour: an unmade event and shares of nought, one or NaN are refused
//	anti-test of: TestSampleDrawsEachPathAtItsLobe
//	added: 2026-12-10
func TestSampleRefusesSharesOutsideTheOpenUnitInterval(t *testing.T) {
	if _, err := (Event{}).Sample([3]float64{.5, .5, .5}); err == nil {
		t.Error("an unmade event sampled")
	}
	event := mustEvent(t, mustModel(t, goodOptics()), View{})
	for _, shares := range [][3]float64{{0, .5, .5}, {.5, 1, .5}, {.5, .5, math.NaN()}} {
		if _, err := event.Sample(shares); err == nil {
			t.Errorf("shares %v sampled", shares)
		}
	}
}
