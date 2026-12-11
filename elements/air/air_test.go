package air

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/air/skylight"
)

// The numbers of the column the mapping is checked on: each different,
// so a number put in another's place is seen.
const (
	mappedRadius     = 6.0e6 // picked: a planet's size
	mappedAlbedo     = 0.06  // picked: a dark ground
	mappedBottom     = 100   // picked: metres
	mappedTop        = 200   // picked: metres
	mappedScattering = 3e-5  // picked: a metre
	mappedAbsorption = 4e-6  // picked: a metre
	mappedExtinction = 5e-4  // picked: a metre
	mappedParticle   = 0.6   // picked: an albedo
	mappedAsymmetry  = 0.7   // picked: a lean forward
	mappedNudge      = 0.01  // picked: a change no field holds already
	unknownAir       = "titan"
	venusName        = "venus"
	somewhereVisible = 550 // picked: nanometres, in the middle
)

// mappedColumn is a planetary column with every number different.
func mappedColumn() Column {
	return Column{Radius: mappedRadius, GroundAlbedo: mappedAlbedo,
		Layers: []Layer{{Bottom: mappedBottom, Top: mappedTop,
			GasScattering: mappedScattering, GasAbsorption: mappedAbsorption,
			ParticleExtinction: mappedExtinction,
			ParticleAlbedo:     mappedParticle,
			ParticleAsymmetry:  mappedAsymmetry}}}
}

// TestTheAdapterMapsEveryField
//
//	tests: mapped
//	behaviour: every number of the planet's column reaches the solver's
//	anti-test of: TestEachNumberChangesTheMapping
//	added: 2026-11-18
//
// every number of the planet's column reaches the solver's in its
// own place.
func TestTheAdapterMapsEveryField(t *testing.T) {
	want := skylight.Column{Radius: mappedRadius, GroundAlbedo: mappedAlbedo,
		Shells: []skylight.Shell{{Bottom: mappedBottom, Top: mappedTop,
			GasScattering: mappedScattering, GasAbsorption: mappedAbsorption,
			ParticleExtinction: mappedExtinction,
			ParticleAlbedo:     mappedParticle,
			ParticleAsymmetry:  mappedAsymmetry}}}
	if got := mapped(mappedColumn()); !reflect.DeepEqual(got, want) {
		t.Errorf("mapped %+v, want %+v", got, want)
	}
}

// TestEachNumberChangesTheMapping
//
//	tests: mapped
//	behaviour: each number of a layer, the radius and the albedo, changed alone, changes the column
//	anti-test of: TestTheAdapterMapsEveryField
//	added: 2026-11-18
//
// the anti-test: each number of a layer, and the radius and the albedo,
// changed alone, changes the mapped column, so none is dropped.
func TestEachNumberChangesTheMapping(t *testing.T) {
	plain := mapped(mappedColumn())
	layerType := reflect.TypeFor[Layer]()
	for field := range layerType.NumField() {
		column := mappedColumn()
		number := reflect.ValueOf(&column.Layers[none]).Elem().Field(field)
		number.SetFloat(number.Float() + mappedNudge)
		if reflect.DeepEqual(mapped(column), plain) {
			t.Errorf("a change to %s is lost", layerType.Field(field).Name)
		}
	}
	for name, change := range map[string]func(*Column){
		"radius": func(column *Column) { column.Radius++ },
		"albedo": func(column *Column) {
			column.GroundAlbedo += mappedNudge
		},
	} {
		column := mappedColumn()
		change(&column)
		if reflect.DeepEqual(mapped(column), plain) {
			t.Errorf("a change to the %s is lost", name)
		}
	}
}

// sameNumbers is nil when two struct types hold the same fields by name
// and type, and otherwise says one that only one of them holds.
func sameNumbers(first, second reflect.Type) error {
	held := func(kind reflect.Type) map[string]reflect.Type {
		made := map[string]reflect.Type{}
		for index := range kind.NumField() {
			made[kind.Field(index).Name] = kind.Field(index).Type
		}
		return made
	}
	these, those := held(first), held(second)
	for _, name := range slices.Sorted(maps.Keys(these)) {
		if those[name] != these[name] {
			return fmt.Errorf("%s holds %s and %s does not", first, name,
				second)
		}
	}
	if len(these) != len(those) {
		return fmt.Errorf("%s holds a number %s does not", second, first)
	}
	return nil
}

// TestTheShellsHoldWhatTheLayersHold
//
//	tests: mapped
//	behaviour: the model's layers and the solver's shells hold the same numbers
//	anti-test of: TestANumberOnlyOneSideHoldsIsCaught
//	added: 2026-11-18
//
// the model's layers and the solver's shells hold the same numbers,
// so a layer maps to a shell with nothing left over.
func TestTheShellsHoldWhatTheLayersHold(t *testing.T) {
	if err := sameNumbers(reflect.TypeFor[Layer](),
		reflect.TypeFor[skylight.Shell]()); err != nil {
		t.Error(err)
	}
}

// TestANumberOnlyOneSideHoldsIsCaught
//
//	tests: mapped
//	behaviour: a layer with a number the shell has not, as an ozone column, is caught
//	anti-test of: TestTheShellsHoldWhatTheLayersHold
//	added: 2026-11-18
//
// the anti-test: a layer with a number the shell has not, as an ozone
// absorption would be, is caught.
func TestANumberOnlyOneSideHoldsIsCaught(t *testing.T) {
	type withOzone struct {
		Bottom, Top                       float64
		GasScattering, GasAbsorption      float64
		ParticleExtinction                float64
		ParticleAlbedo, ParticleAsymmetry float64
		Ozone                             float64
	}
	if sameNumbers(reflect.TypeFor[skylight.Shell](),
		reflect.TypeFor[withOzone]()) == nil {
		t.Error("a layer with an ozone absorption maps to a shell")
	}
}

// The flat sun the tests that need no measured spectrum are lit by, in
// the spectrum's own form.
const (
	sunHeading = "wavelength (nm),irradiance (W/m^2/nm)"
	flatFirst  = 300 // picked: below the first wavelength's band
	flatLast   = 900 // picked: above the last's
	flatPower  = 1.5 // picked: watts a square metre a nanometre
	earthName  = "earth"
)

// flatSun is a sun of flatPower at every whole nanometre from flatFirst
// to flatLast, read as the shelf's spectrum is.
func flatSun(t *testing.T) Sun {
	t.Helper()
	var text strings.Builder
	text.WriteString(sunHeading + "\n")
	for nanometres := flatFirst; nanometres <= flatLast; nanometres++ {
		fmt.Fprintf(&text, "%d,%g\n", nanometres, flatPower)
	}
	sunText := text.String()
	sun, err := ReadSun(strings.NewReader(sunText))
	if err != nil {
		t.Fatal(err)
	}
	return sun
}

// TestAnUnknownAirIsRefusedNamingTheKnown
//
//	tests: Named
//	behaviour: an air no set may name is refused, naming the airs known
//	anti-test of: TestTheNamedAirsAreKnown
//	added: 2026-11-18
//
// an air no set may name is refused, and the refusal names the airs
// there are.
func TestAnUnknownAirIsRefusedNamingTheKnown(t *testing.T) {
	_, err := Named(unknownAir, flatSun(t))
	if err == nil || !strings.Contains(err.Error(), venusName) ||
		!strings.Contains(err.Error(), earthName) ||
		!strings.Contains(err.Error(), unknownAir) {
		t.Errorf("an unknown air: %v", err)
	}
}

// TestTheNamedAirsAreKnown
//
//	tests: Named
//	behaviour: each named air is known by name, with its photons, bins, column and the sun at its top
//	anti-test of: TestAnUnknownAirIsRefusedNamingTheKnown
//	added: 2026-11-18
//
// Each air is known, by its name, with its photons, its bins, its column
// from the planetary profile and the sun at its top: at Venus the sun is
// above nought, at Earth the spectrum's own, at one astronomical unit.
func TestTheNamedAirsAreKnown(t *testing.T) {
	for _, each := range []struct {
		name     string
		photons  int
		views    int
		azimuths int
		sunIs    func(sun float64) bool
	}{
		{venusName, venusPhotons, venusViews, venusAzimuths,
			func(sun float64) bool { return sun > none }},
		{earthName, earthPhotons, earthViews, earthAzimuths,
			func(sun float64) bool { return math.Abs(sun-flatPower) <= handShare }},
	} {
		known, err := Named(each.name, flatSun(t))
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(Names(), each.name) ||
			known.Air.Name() != each.name || known.Photons != each.photons ||
			known.Views != each.views || known.Azimuths != each.azimuths {
			t.Errorf("%s is %+v among %v", each.name, known, Names())
		}
		column, err := known.Air.Column(somewhereVisible)
		if err != nil || len(column.Shells) == none || !(column.Radius > none) {
			t.Errorf("%s's column at %d nm: %+v, %v", each.name,
				somewhereVisible, column.Radius, err)
		}
		if sun, err := known.Air.Sun(somewhereVisible); err != nil ||
			!each.sunIs(sun) {
			t.Errorf("the sun at %s: %g, %v", each.name, sun, err)
		}
	}
}

// TestEarthsSunIsFartherThanVenuss
//
//	tests: Named
//	behaviour: the same sun is brighter at Venus than at Earth, so the air's sun follows distance
//	anti-test of: TestTheSameAirNamedTwiceHasTheSameSun
//	added: 2026-11-18
//
// the same sun at Venus is brighter than at Earth, so the two airs do not
// share one distance.
func TestEarthsSunIsFartherThanVenuss(t *testing.T) {
	earth, err := Named(earthName, flatSun(t))
	if err != nil {
		t.Fatal(err)
	}
	venus, err := Named(venusName, flatSun(t))
	if err != nil {
		t.Fatal(err)
	}
	far, farError := earth.Air.Sun(somewhereVisible)
	near, nearError := venus.Air.Sun(somewhereVisible)
	if farError != nil || nearError != nil || !(near > far) {
		t.Errorf("the sun at earth %g, at venus %g: %v, %v", far, near,
			farError, nearError)
	}
}

// TestTheSameAirNamedTwiceHasTheSameSun
//
//	tests: Named
//	behaviour: an air named twice has the same sun at its top both times
//	anti-test of: TestEarthsSunIsFartherThanVenuss
//	added: 2026-12-10
func TestTheSameAirNamedTwiceHasTheSameSun(t *testing.T) {
	first, err := Named(venusName, flatSun(t))
	if err != nil {
		t.Fatal(err)
	}
	second, err := Named(venusName, flatSun(t))
	if err != nil {
		t.Fatal(err)
	}
	one, oneError := first.Air.Sun(somewhereVisible)
	other, otherError := second.Air.Sun(somewhereVisible)
	if oneError != nil || otherError != nil || one != other {
		t.Errorf("the sun at venus %g, then %g: %v, %v", one, other,
			oneError, otherError)
	}
}

// The column the ground is cut from: three shells over a planet.
const (
	cutRadius  = 6.0e6 // picked: a planet's size
	cutFirst   = 1000  // picked: the first shell's top, in metres
	cutSecond  = 3000  // picked: the second's
	cutTop     = 10000 // picked: the air's top
	cutGround  = 1500  // picked: a ground in the second shell
	cutBelow   = -200  // picked: a ground below the column's floor
	cutGas     = 1e-5  // picked: the first shell's scattering a metre
	cutLayered = 2e-5  // picked: the second's
	cutHigh    = 3e-5  // picked: the third's
)

// cutColumn is three shells, each its own scattering.
func cutColumn() skylight.Column {
	return skylight.Column{Radius: cutRadius, Shells: []skylight.Shell{
		{Bottom: none, Top: cutFirst, GasScattering: cutGas},
		{Bottom: cutFirst, Top: cutSecond, GasScattering: cutLayered},
		{Bottom: cutSecond, Top: cutTop, GasScattering: cutHigh}}}
}

// TestTheGroundCutsTheColumn
//
//	tests: grounded
//	behaviour: a ground in the second shell drops the first and cuts the second there
//	anti-test of: TestAGroundWithNoAirAboveIsRefused
//	added: 2026-11-18
//
// a ground in the second shell drops the first, cuts the second there
// and counts every height from it; a ground below the floor stretches
// the first shell down to it.
func TestTheGroundCutsTheColumn(t *testing.T) {
	for _, each := range []struct {
		ground float64
		want   skylight.Column
	}{{cutGround, skylight.Column{Radius: cutRadius + cutGround,
		Shells: []skylight.Shell{
			{Top: cutSecond - cutGround, GasScattering: cutLayered},
			{Bottom: cutSecond - cutGround, Top: cutTop - cutGround,
				GasScattering: cutHigh}}}},
		{cutBelow, skylight.Column{Radius: cutRadius + cutBelow,
			Shells: []skylight.Shell{
				{Top: cutFirst - cutBelow, GasScattering: cutGas},
				{Bottom: cutFirst - cutBelow, Top: cutSecond - cutBelow,
					GasScattering: cutLayered},
				{Bottom: cutSecond - cutBelow, Top: cutTop - cutBelow,
					GasScattering: cutHigh}}}},
	} {
		got, err := grounded(cutColumn(), each.ground)
		if err != nil || !reflect.DeepEqual(got, each.want) {
			t.Errorf("ground %g: %+v, %v", each.ground, got, err)
		}
	}
	if plain := cutColumn(); plain.Shells[none].Top != cutFirst {
		t.Error("cutting changed the column it was given")
	}
}

// TestAGroundWithNoAirAboveIsRefused
//
//	tests: grounded
//	behaviour: a ground at or above the air's top is refused
//	anti-test of: TestTheGroundCutsTheColumn
//	added: 2026-11-18
//
// the anti-test: a ground at or above the air's top, and a column with
// no shells, are refused.
func TestAGroundWithNoAirAboveIsRefused(t *testing.T) {
	if _, err := grounded(cutColumn(), cutTop); err == nil {
		t.Error("a ground at the air's top was cut")
	}
	_, err := grounded(skylight.Column{Radius: cutRadius}, cutGround)
	if !errors.Is(err, skylight.ErrShells) {
		t.Errorf("a column of no shells: %v", err)
	}
}
