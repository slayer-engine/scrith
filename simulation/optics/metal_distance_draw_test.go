//go:build draw && darwin

package optics

import "testing"

// TestMetalFieldRefusesADistanceWhoseAttenuationOverflows
//
//	tests: MetalField.At
//	behaviour: a distance whose decay exponent passes a float64 is refused by the plan as the CPU refuses it
//	anti-test of: TestMetalFieldsMatchScalarReference
//	added: 2026-12-10
//
// The field and the distance are those of the CPU test of the same
// refusal; the plan takes its factors from the same function.
func TestMetalFieldRefusesADistanceWhoseAttenuationOverflows(test *testing.T) {
	cfg := config(2, 2, 1e-3, 1e-3, 1e3)
	field, err := New(cfg, mode(cfg.Shape, 1, 0, 1))
	if err != nil {
		test.Fatal(err)
	}
	plan := openedFieldMetal(test, field)
	if got, err := plan.At(1e307); err == nil || got != nil {
		test.Fatalf("got (%v, %v), want error and nil result", got, err)
	}
	if got, err := plan.At(0.5); err != nil || len(got) != 4 {
		test.Fatalf("a later distance gave (%v, %v)", got, err)
	}
}
