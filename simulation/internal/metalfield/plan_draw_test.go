//go:build draw && darwin

package metalfield

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/simulation/internal/metalfft"
)

// fixtureShape is a square grid of sixteen cells.
var fixtureShape = metalfft.Shape{Width: 4, Height: 4, MaxCells: 16}

// fixtureCells is the cells of fixtureShape.
const fixtureCells = 16

// tolerance is how far a float32 result may sit from the exact one.
const tolerance = 1e-5

// impulse is a spectrum that is one at the origin and nought elsewhere.
func impulse() []complex128 {
	spectrum := make([]complex128, fixtureCells)
	spectrum[0] = 1
	return spectrum
}

// uniform is a transfer of the one factor in every cell.
func uniform(factor complex128) []complex128 {
	factors := make([]complex128, fixtureCells)
	for index := range factors {
		factors[index] = factor
	}
	return factors
}

// openFixture opens a plan on the impulse, or skips with no device.
func openFixture(t *testing.T) *Plan {
	t.Helper()
	plan, err := Open(fixtureShape, impulse())
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(plan.Close)
	return plan
}

// TestAPlanAppliesItsTransferAndInverts
//
//	tests: Plan.Evaluate
//	behaviour: the plan multiplies its spectrum by each transfer and gives the inverse transform, over and over
//	added: 2026-12-10
func TestAPlanAppliesItsTransferAndInverts(t *testing.T) {
	plan := openFixture(t)
	for _, each := range []struct {
		factor     complex128
		wantAcross float64
		wantUp     float64
	}{{2, 2.0 / fixtureCells, 0}, {1i, 0, 1.0 / fixtureCells}} {
		got, err := plan.Evaluate(uniform(each.factor))
		if err != nil {
			t.Fatal(err)
		}
		for cell, value := range got {
			if math.Abs(real(value)-each.wantAcross) > tolerance ||
				math.Abs(imag(value)-each.wantUp) > tolerance {
				t.Fatalf("factor %v: cell %d is %v", each.factor, cell, value)
			}
		}
	}
}

// TestOpenRefusesWhatCannotBeRetained
//
//	tests: Open
//	behaviour: a bad shape or a short, non-finite, overflowing or float32-exceeding spectrum is refused
//	anti-test of: TestAPlanAppliesItsTransferAndInverts
//	added: 2026-12-10
//
// Overflowing is a spectrum that overflows when summed. Float32-exceeding is
// one with a value past the float32 range.
func TestOpenRefusesWhatCannotBeRetained(t *testing.T) {
	overflowing := impulse()
	overflowing[0], overflowing[1] = math.MaxFloat64, math.MaxFloat64
	pastRange := impulse()
	pastRange[0] = math.MaxFloat32
	nan := impulse()
	nan[3] = complex(math.NaN(), 0)
	for _, each := range []struct {
		name     string
		shape    metalfft.Shape
		spectrum []complex128
		want     string
	}{
		{"bad shape", metalfft.Shape{Width: 3, Height: 4, MaxCells: 12},
			impulse(), "powers of two"},
		{"short spectrum", fixtureShape, impulse()[:15], "spectrum length"},
		{"not a number", fixtureShape, nan, "non-finite value at 3"},
		{"sum overflows", fixtureShape, overflowing, "sum overflows"},
		{"past the float32 range", fixtureShape, pastRange, "exceeds float32"},
	} {
		if _, err := Open(each.shape, each.spectrum); err == nil ||
			!strings.Contains(err.Error(), each.want) {
			t.Errorf("%s: got %v, want %q", each.name, err, each.want)
		}
	}
}

// TestEvaluateRefusesBadFactorsAndKeepsThePlan
//
//	tests: Plan.Evaluate, Plan.checkFactors
//	behaviour: a short, non-finite or out-of-range transfer is refused and the plan evaluates the next good one
//	anti-test of: TestAPlanAppliesItsTransferAndInverts
//	added: 2026-12-10
//
// The refusals are a transfer of the wrong length, a non-finite factor and
// a factor past the range. The product past the range is
// TestAProductPastTheRangeIsRefused.
func TestEvaluateRefusesBadFactorsAndKeepsThePlan(t *testing.T) {
	plan := openFixture(t)
	nan := uniform(1)
	nan[5] = complex(0, math.NaN())
	big := uniform(1)
	big[2] = math.MaxFloat32
	for _, each := range []struct {
		name    string
		factors []complex128
		want    string
	}{
		{"short transfer", uniform(1)[:3], "transfer length"},
		{"not a number", nan, "non-finite transfer at 5"},
		{"past the range", big, "exceeds float32 range at 2"},
	} {
		if _, err := plan.Evaluate(each.factors); err == nil ||
			!strings.Contains(err.Error(), each.want) {
			t.Errorf("%s: got %v, want %q", each.name, err, each.want)
		}
	}
	if _, err := plan.Evaluate(uniform(1)); err != nil {
		t.Errorf("the plan after refusals gave %v", err)
	}
}

// TestAProductPastTheRangeIsRefused
//
//	tests: Plan.checkFactors
//	behaviour: a factor in range that the spectrum's sum carries past the range is refused
//	anti-test of: TestAPlanAppliesItsTransferAndInverts
//	added: 2026-12-10
func TestAProductPastTheRangeIsRefused(t *testing.T) {
	spectrum := impulse()
	spectrum[0] = 1e10
	plan, err := Open(fixtureShape, spectrum)
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer plan.Close()
	if _, err := plan.Evaluate(uniform(1e30)); err == nil ||
		!strings.Contains(err.Error(), "exceeds float32 range") {
		t.Errorf("a product past the range gave %v", err)
	}
}

// TestAPlanClosedUnderItsBatchFailsAndStaysFailed
//
//	tests: Plan.Usable, Plan.Evaluate, Plan.Close
//	behaviour: a plan whose session closed fails its batch, keeps the cause and refuses later ones
//	anti-test of: TestAPlanAppliesItsTransferAndInverts
//	added: 2026-12-10
//
// A nil plan and a closed plan are refused as well.
func TestAPlanClosedUnderItsBatchFailsAndStaysFailed(t *testing.T) {
	var none *Plan
	none.Close()
	if err := none.Usable(); err == nil || !strings.Contains(err.Error(), "nil plan") {
		t.Errorf("a nil plan was usable: %v", err)
	}
	plan := openFixture(t)
	plan.session.Close()
	if _, err := plan.Evaluate(uniform(1)); err == nil {
		t.Fatal("a batch on a closed session succeeded")
	}
	if _, err := plan.Evaluate(uniform(1)); err == nil ||
		!strings.Contains(err.Error(), "failed earlier") {
		t.Errorf("the plan after its failure gave %v", err)
	}
	plan.Close()
	closed := openFixture(t)
	closed.Close()
	if err := closed.Usable(); err == nil || !strings.Contains(err.Error(), "closed plan") {
		t.Errorf("a closed plan was usable: %v", err)
	}
}
