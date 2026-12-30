package materials

import (
	"slices"
	"strings"
	"testing"
)

// whole is a page with every kind of row a page can hold, each sound:
// the pages below are this one with one thing wrong.
func whole() page {
	return page{
		parts: map[string]float64{"Fe": 1},
		sight: []row{{Red, 600, 1.5, 2.5, "odd", "a file", noble, "a row"}},
		dense: &densityRow{"a table", 7.87, "a row"},
		stops: []coefficientRow{{"a page", FilmEnergy, 1.2, "a row"}},
	}
}

// TestASoundPageIsMadeWithEveryRowItHolds
//
//	tests: page.made
//	behaviour: a sound page is made with its optics, density and coefficient rows; a formula alone is bare
//	added: 2026-11-14
//
// A sound page is made under the name it is asked for, with its formula, its
// optics, its density and its coefficient, each where its row says. With no
// rows of optics or of density it is the bare substance.
func TestASoundPageIsMadeWithEveryRowItHolds(t *testing.T) {
	made, err := whole().made("odd")
	if err != nil {
		t.Fatal(err)
	}
	if made.Name() != "odd" || weight(made) != 7.87 ||
		!made.Optics().Has(Red) || made.Optics().At(Red).N() != 1.5 {
		t.Errorf("the page made %q at density %v with red n %v",
			made.Name(), weight(made), made.Optics().At(Red).N())
	}
	if stop, there := made.Attenuations().At(FilmEnergy); !there ||
		stop.MuOverRho() != 1.2 {
		t.Errorf("the page's coefficient is %v, there %v", stop.MuOverRho(), there)
	}
	bare, err := page{parts: map[string]float64{"Fe": 1}}.made("plain")
	if err != nil {
		t.Fatal(err)
	}
	if bare.Name() != "plain" || weight(bare) != 0 || bare.Optics().Has(Red) ||
		len(bare.Attenuations().All()) != 0 {
		t.Errorf("a page of a formula alone made %+v", bare)
	}
}

// TestAPageWithOneThingWrongIsRefusedByIt
//
//	tests: page.made
//	behaviour: a page with one thing wrong, among eleven, is refused and the error says what is wrong
//	anti-test of: TestASoundPageIsMadeWithEveryRowItHolds
//	added: 2026-11-14
func TestAPageWithOneThingWrongIsRefusedByIt(t *testing.T) {
	wrong := map[string]struct {
		name  string
		spoil func(leaf *page)
		says  string
	}{
		"nothing it is made of": {"odd", func(leaf *page) {
			leaf.parts = nil
		}, "a formula of no elements"},
		"no name": {"", func(*page) {}, "no name"},
		"no name and no optics": {"", func(leaf *page) {
			leaf.sight = nil
		}, "no name"},
		"an optical row read from no row": {"odd", func(leaf *page) {
			leaf.sight[0].text = ""
		}, "a source with no row"},
		"an optical row at no wavelength": {"odd", func(leaf *page) {
			leaf.sight[0].wavelength = 0
		}, "a reading at wavelength"},
		"a density read from no row": {"odd", func(leaf *page) {
			leaf.dense.text = ""
		}, "a source with no row"},
		"a density of nought": {"odd", func(leaf *page) {
			leaf.dense.density = 0
		}, "odd at density 0"},
		"a coefficient read from no row": {"odd", func(leaf *page) {
			leaf.stops[0].text = ""
		}, "a source with no row"},
		"a coefficient at no energy": {"odd", func(leaf *page) {
			leaf.stops[0].energy = 0
		}, "an attenuation at energy"},
		"a density with no coefficients": {"odd", func(leaf *page) {
			leaf.stops = nil
		}, "attenuations of no readings"},
		"two coefficients at one energy": {"odd", func(leaf *page) {
			leaf.stops = append(leaf.stops, leaf.stops[0])
		}, "two attenuations"},
	}
	for what, each := range wrong {
		leaf := whole()
		each.spoil(&leaf)
		made, err := leaf.made(each.name)
		if err == nil || !strings.Contains(err.Error(), each.says) ||
			made.Name() != "" {
			t.Errorf("%s: made %q, %v; want it to say %q", what,
				made.Name(), err, each.says)
		}
	}
}

// TestEveryPageIsMadeUnderItsOwnName
//
//	tests: ByName
//	behaviour: every page of the five books is made under its own name, no name is in two books, 23 in all
//	added: 2026-11-14
//
// Six metals, eight alloys (nickel-aluminium bronze and the engine's seven),
// one semiconductor, the yard's six and the x-ray smoke's two.
func TestEveryPageIsMadeUnderItsOwnName(t *testing.T) {
	seen := map[string]bool{}
	for _, book := range []map[string]page{metals, alloys, semiconductors, yard, xrays} {
		for name := range book {
			if seen[name] {
				t.Errorf("%s is in two books", name)
			}
			seen[name] = true
			made, err := ByName(name)
			if err != nil || made.Name() != name {
				t.Errorf("%s: made %q, %v", name, made.Name(), err)
			}
		}
	}
	if len(seen) != 23 {
		t.Errorf("%d materials by name, want 23 including the engine's seven alloys", len(seen))
	}
}

// TestAPageInNoBookIsRefusedByName
//
//	tests: ByName
//	behaviour: a name in none of the books makes no material and the refusal names it
//	anti-test of: TestEveryPageIsMadeUnderItsOwnName
//	added: 2026-12-10
func TestAPageInNoBookIsRefusedByName(t *testing.T) {
	if made, err := ByName("osmium"); err == nil || made.Name() != "" ||
		!strings.Contains(err.Error(), `no material "osmium"`) {
		t.Errorf("osmium, in no book: made %q, %v", made.Name(), err)
	}
}

// TestAnUnknownNameIsToldTheOnesThereAre
//
//	tests: ByName
//	behaviour: the refusal of an unknown name lists every name there is, in order, and all are made
//	anti-test of: TestEveryPageIsMadeUnderItsOwnName
//	added: 2026-12-28
//
//	ft:id=materials.by_name.lists_the_names
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnUnknownNameIsToldTheOnesThereAre(t *testing.T) {
	t.Parallel()
	_, err := ByName("osmium")
	if err == nil {
		t.Fatal("osmium, in no book, is made")
	}
	before, list, _ := strings.Cut(err.Error(), "; known are ")
	names := strings.Split(list, ", ")
	if before != `materials: no material "osmium"` || len(names) != 23 || !slices.IsSorted(names) {
		t.Errorf("osmium is refused with %d names: %v", len(names), err)
	}
	for _, name := range names {
		if _, err := ByName(name); err != nil {
			t.Errorf("%q is listed: %v", name, err)
		}
	}
}

// TestASubstanceKeepsItsNameAndFormula
//
//	tests: NewSubstance
//	behaviour: a substance of a name and a formula answers its name
//	added: 2026-12-10
func TestASubstanceKeepsItsNameAndFormula(t *testing.T) {
	if made, err := NewSubstance("mist", water(t)); err != nil ||
		made.Name() != "mist" || made.made.Mass() != water(t).Mass() {
		t.Errorf("a substance of water: %q, %v", made.Name(), err)
	}
}

// TestASubstanceRefusesNoNameAndNoFormula
//
//	tests: NewSubstance
//	behaviour: a substance with no name or no formula is refused
//	anti-test of: TestASubstanceKeepsItsNameAndFormula
//	added: 2026-11-14
func TestASubstanceRefusesNoNameAndNoFormula(t *testing.T) {
	if _, err := NewSubstance("", water(t)); err == nil ||
		!strings.Contains(err.Error(), "no name") {
		t.Errorf("a substance with no name: %v", err)
	}
	if _, err := NewSubstance("mist", formula{}); err == nil ||
		!strings.Contains(err.Error(), "mist has no formula") {
		t.Errorf("a substance of no formula: %v", err)
	}
}

// TestAMixRefusesAMaterialNeverMade
//
//	tests: NewFractions
//	behaviour: a mix with a material never made among its kinds is refused as never made
//	anti-test of: TestFractionsAnswerByMaterial
//	added: 2026-11-14
func TestAMixRefusesAMaterialNeverMade(t *testing.T) {
	if _, err := NewFractions([]Material{ice(t), {}},
		[]float64{0.5, 0.5}); err == nil ||
		!strings.Contains(err.Error(), "never made") {
		t.Errorf("a mix with a material never made: %v", err)
	}
}

// TestABandSaysItsName
//
//	tests: Band.String
//	behaviour: red, green and blue say their names
//	added: 2026-11-14
func TestABandSaysItsName(t *testing.T) {
	names := map[Band]string{Red: "red", Green: "green", Blue: "blue"}
	for band, want := range names {
		if got := band.String(); got != want {
			t.Errorf("band %d says %q, want %q", int(band), got, want)
		}
	}
}

// TestABandPastBlueSaysItsNumber
//
//	tests: Band.String
//	behaviour: band 7 says its number and none of the names of red, green or blue
//	anti-test of: TestABandSaysItsName
//	added: 2026-12-10
func TestABandPastBlueSaysItsNumber(t *testing.T) {
	if got := Band(7).String(); got != "band 7" {
		t.Errorf("band 7 says %q", got)
	}
}
