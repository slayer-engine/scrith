//go:build draw && darwin

package metalwave

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/simulation/internal/metalfft"
)

// the two fixture grids: an even number of transform stages (four) and an
// odd number (three), which leave the first inverse in different buffers
var (
	evenStages = metalfft.Shape{Width: 4, Height: 4, MaxCells: 16}
	oddStages  = metalfft.Shape{Width: 4, Height: 2, MaxCells: 8}
)

// tolerance is how far a float32 result may sit from the exact one.
const tolerance = 1e-5

// the impulses of the fixture: the value spectrum is one at the origin,
// the rate spectrum is three there
const (
	valueImpulse = 1
	rateImpulse  = 3
)

// fieldsFor is the two impulse spectra over a grid of cells.
func fieldsFor(cells int) Fields {
	fields := Fields{Value: make([]complex128, cells),
		Rate: make([]complex128, cells)}
	fields.Value[0], fields.Rate[0] = valueImpulse, rateImpulse
	return fields
}

// uniformModes is one mode in every one of cells cells.
func uniformModes(cells int, mode Mode) []Mode {
	modes := make([]Mode, cells)
	for index := range modes {
		modes[index] = mode
	}
	return modes
}

// openFixture opens a plan on the impulses, or skips with no device.
func openFixture(t *testing.T, shape metalfft.Shape) *Plan {
	t.Helper()
	plan, err := Open(shape, fieldsFor(shape.MaxCells))
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(plan.Close)
	return plan
}

// TestAPlanEvolvesBothSpectraWhateverItsStageCount
//
//	tests: Plan.Evaluate
//	behaviour: value and rate return as the mode matrix applied to the impulses, inverted, on any stage count
//	added: 2026-12-10
//
// The grids have an even and an odd number of transform stages.
func TestAPlanEvolvesBothSpectraWhateverItsStageCount(t *testing.T) {
	for _, shape := range []metalfft.Shape{evenStages, oddStages} {
		plan := openFixture(t, shape)
		cells := float64(shape.MaxCells)
		for _, each := range []struct {
			mode        Mode
			value, rate float64
		}{
			{Mode{Cosine: 1, Acceleration: 2},
				valueImpulse / cells, (2*valueImpulse + rateImpulse) / cells},
			{Mode{Drift: 1}, rateImpulse / cells, 0},
		} {
			got, err := plan.Evaluate(uniformModes(shape.MaxCells, each.mode))
			if err != nil {
				t.Fatal(err)
			}
			for cell := range shape.MaxCells {
				if math.Abs(real(got.Value[cell])-each.value) > tolerance ||
					math.Abs(real(got.Rate[cell])-each.rate) > tolerance {
					t.Fatalf("%dx%d %+v: cell %d is %v and %v, want %v and %v",
						shape.Width, shape.Height, each.mode, cell,
						got.Value[cell], got.Rate[cell], each.value, each.rate)
				}
			}
		}
	}
}

// TestOpenRefusesFieldsBeforeTouchingTheDevice
//
//	tests: Open
//	behaviour: fields that do not fit the grid are refused with no plan
//	anti-test of: TestAPlanEvolvesBothSpectraWhateverItsStageCount
//	added: 2026-12-10
func TestOpenRefusesFieldsBeforeTouchingTheDevice(t *testing.T) {
	fields := fieldsFor(evenStages.MaxCells)
	fields.Rate = fields.Rate[:3]
	plan, err := Open(evenStages, fields)
	if err == nil || plan != nil {
		t.Errorf("short fields opened %v, %v", plan, err)
	}
}

// TestEvaluateRefusesBadModesAndKeepsThePlan
//
//	tests: Plan.Evaluate
//	behaviour: a short or non-finite mode list is refused and the plan evaluates the next good one
//	anti-test of: TestAPlanEvolvesBothSpectraWhateverItsStageCount
//	added: 2026-12-10
func TestEvaluateRefusesBadModesAndKeepsThePlan(t *testing.T) {
	plan := openFixture(t, evenStages)
	cells := evenStages.MaxCells
	past := uniformModes(cells, Mode{Cosine: 1})
	past[4].Drift = math.NaN()
	for name, modes := range map[string][]Mode{
		"short list":   uniformModes(cells-1, Mode{Cosine: 1}),
		"not a number": past,
	} {
		if _, err := plan.Evaluate(modes); err == nil {
			t.Errorf("%s: the modes were accepted", name)
		}
	}
	if _, err := plan.Evaluate(uniformModes(cells, Mode{Cosine: 1})); err != nil {
		t.Errorf("the plan after refusals gave %v", err)
	}
}

// TestAPlanClosedUnderItsBatchFailsAndStaysFailed
//
//	tests: Plan.Usable, Plan.Evaluate, Plan.Close
//	behaviour: a plan whose session closed fails its batch, keeps the cause and refuses later ones
//	anti-test of: TestAPlanEvolvesBothSpectraWhateverItsStageCount
//	added: 2026-12-10
//
// A nil plan and a closed plan are refused as well.
func TestAPlanClosedUnderItsBatchFailsAndStaysFailed(t *testing.T) {
	var none *Plan
	none.Close()
	if err := none.Usable(); err == nil || !strings.Contains(err.Error(), "nil plan") {
		t.Errorf("a nil plan was usable: %v", err)
	}
	modes := uniformModes(evenStages.MaxCells, Mode{Cosine: 1})
	plan := openFixture(t, evenStages)
	plan.session.Close()
	if _, err := plan.Evaluate(modes); err == nil {
		t.Fatal("a batch on a closed session succeeded")
	}
	if _, err := plan.Evaluate(modes); err == nil ||
		!strings.Contains(err.Error(), "failed earlier") {
		t.Errorf("the plan after its failure gave %v", err)
	}
	closed := openFixture(t, evenStages)
	closed.Close()
	if err := closed.Usable(); err == nil || !strings.Contains(err.Error(), "no live plan") {
		t.Errorf("a closed plan was usable: %v", err)
	}
}
