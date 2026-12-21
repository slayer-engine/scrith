package gas

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestGasEmitProducesLineEmissionAtExcitation
//
//	tests: Gas.Emit, Gas.EmitRange, Gas.EmissionSpectrum
//	behaviour: gas with emission lines emits proportional to excitation and populates Gives
//	added: 2026-12-20
func TestGasEmitProducesLineEmissionAtExcitation(t *testing.T) {
	neon := Gas{
		Name: "nixie-neon",
		Lines: map[float64]float64{
			640.2: 2.5,
			585.2: 1.0,
		},
	}
	if got := neon.Emit(maths.Band{Nanometres: 640.2}, 2.0); math.Abs(got-5.0) > 1e-12 {
		t.Fatalf("Emit(640.2, 2.0) = %v, want 5.0", got)
	}
	if got := neon.EmitRange(thing.Visible(), 2.0); math.Abs(got-7.0) > 1e-12 {
		t.Fatalf("EmitRange(Visible, 2.0) = %v, want 7.0", got)
	}
	spec := neon.EmissionSpectrum(0.5, 1.0)
	if got := spec.Gives[thing.Visible()]; math.Abs(got-1.75) > 1e-12 {
		t.Fatalf("EmissionSpectrum(0.5, 1.0).Gives[Visible] = %v, want 1.75", got)
	}
}

// TestGasEmitZeroWhenUnexcitedOrMissingLine
//
//	tests: Gas.Emit, Gas.EmitRange, Gas.EmissionSpectrum
//	behaviour: zero or negative excitation and absent lines produce zero emission
//	anti-test of: TestGasEmitProducesLineEmissionAtExcitation
//	added: 2026-12-20
func TestGasEmitZeroWhenUnexcitedOrMissingLine(t *testing.T) {
	neon := Gas{
		Name:  "nixie-neon",
		Lines: map[float64]float64{640.2: 2.5},
	}
	if got := neon.Emit(maths.Band{Nanometres: 640.2}, 0); got != 0 {
		t.Fatalf("expected 0 at zero excitation, got %v", got)
	}
	if got := neon.Emit(maths.Band{Nanometres: 640.2}, -1); got != 0 {
		t.Fatalf("expected 0 at negative excitation, got %v", got)
	}
	if got := neon.Emit(maths.Band{Nanometres: 500.0}, 1); got != 0 {
		t.Fatalf("expected 0 for absent line, got %v", got)
	}
	if got := neon.EmissionSpectrum(1.0, 0).Gives; len(got) != 0 {
		t.Fatalf("expected empty Gives at zero excitation, got %v", got)
	}
	if got := (Gas{Name: "inert"}).EmissionSpectrum(1.0, 1.0).Gives; len(got) != 0 {
		t.Fatalf("expected empty Gives for inert gas, got %v", got)
	}
}
