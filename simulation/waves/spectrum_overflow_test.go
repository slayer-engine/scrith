package waves

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// TestWaveAtRefusesAPhaseThatOverflowsBeforeAnyModeDoes
//
//	tests: Field.At
//	behaviour: a frequency and time whose phase passes a float64, with every mode still finite, is refused
//	anti-test of: TestWaveTravelingModeHasCorrectPhaseAndDerivative
//	added: 2026-12-10
//
// At 1e300 seconds the zero-frequency drift is finite, so the phase of the
// first fast mode is what fails, and the refusal names that mode.
func TestWaveAtRefusesAPhaseThatOverflowsBeforeAnyModeDoes(t *testing.T) {
	frequency := waveFrequencies()
	for i := range frequency {
		frequency[i] = 1e10
	}
	field := openWave(t, frequency, waveState())
	got, err := field.At(1e300)
	if err == nil || got.Value != nil || got.Rate != nil {
		t.Fatalf("At(1e300) gave (%v, %v), want a refusal", got, err)
	}
}

// TestWaveNewRefusesAFiniteStateWhoseSpectrumOverflows
//
//	tests: New
//	behaviour: a finite value or rate whose transform passes the largest float64 gives no field
//	anti-test of: TestWaveZeroTimeCopiesBothFields
//	added: 2026-12-10
//
// Two values of three quarters of the largest float64 add past it.
func TestWaveNewRefusesAFiniteStateWhoseSpectrumOverflows(test *testing.T) {
	shape := spectral.Shape{Width: 2, Height: 2, MaxCells: 4}
	large := 0.75 * math.MaxFloat64
	fine := make([]complex128, 4)
	overflowing := []complex128{complex(large, 0), complex(large, 0), 0, 0}
	for name, initial := range map[string]State{
		"value": {Value: overflowing, Rate: fine},
		"rate":  {Value: fine, Rate: overflowing},
	} {
		field, err := New(shape, make([]float64, 4), initial)
		if err == nil || field != nil {
			test.Fatalf("%s: New returned (%v, %v)", name, field, err)
		}
	}
}
