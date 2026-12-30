// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package materials

import (
	"strings"
	"testing"
)

// TestEveryMetalHasItsDensityFromSomewhere
//
//	tests: ByName, Material.Density, Material.DensityFrom
//	behaviour: the metals, steel and gallium arsenide weigh what their cited rows say
//	added: 2026-12-28
//
//	ft:id=materials.density.metals_weigh
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryMetalHasItsDensityFromSomewhere(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]float64{"gold": 19.32, "silver": 10.50,
		"copper": 8.96, "titanium": 4.54, "beryllium": 1.848, "aluminium": 2.699,
		"steel": 7.87, "gallium-arsenide": 5.3176, "lead": 11.35, "water": 1} {
		kind, err := ByName(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := kind.Density()
		if err != nil || got != want {
			t.Errorf("%s weighs %g, want %g (%v)", name, got, want, err)
		}
		if from := kind.DensityFrom(); from.Row() == "" || from.Paper() == "" ||
			from.Release() == "" {
			t.Errorf("%s's density is from %+v", name, from)
		}
	}
}

// TestADensityThatIsNotKnownIsAnError
//
//	tests: ByName, Material.Density
//	behaviour: a material with no density says so by name, and lists the ones that have one
//	anti-test of: TestEveryMetalHasItsDensityFromSomewhere
//	added: 2026-12-28
//
//	ft:id=materials.density.unknown_is_refused
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestADensityThatIsNotKnownIsAnError(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"timber", "tyre", "window", "white", "ochre"} {
		kind, err := ByName(name)
		if err != nil {
			t.Fatal(err)
		}
		got, err := kind.Density()
		if err == nil || got != 0 {
			t.Fatalf("%s weighs %g with no error", name, got)
		}
		for _, says := range []string{"no density is known for " + name, "aluminium", "gold",
			"steel", "water"} {
			if !strings.Contains(err.Error(), says) {
				t.Errorf("%q does not say %q", err, says)
			}
		}
	}
}

// TestAMaterialSaysWhatItIsMadeOf
//
//	tests: Material.Formula
//	behaviour: a material gives its formula as its own copy
//	added: 2026-12-28
//
//	ft:id=materials.formula.asked
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAMaterialSaysWhatItIsMadeOf(t *testing.T) {
	t.Parallel()
	kind, err := ByName("water")
	if err != nil {
		t.Fatal(err)
	}
	parts := kind.Formula()
	if len(parts) != 2 || parts["H"] != 2 || parts["O"] != 1 {
		t.Fatalf("water is %v", parts)
	}
	parts["H"] = 9
	if kind.Formula()["H"] != 2 {
		t.Error("changing what was given changed the material")
	}
}

// weight is a material's density, nought where none is known.
func weight(kind Material) float64 {
	density, _ := kind.Density()
	return density
}
