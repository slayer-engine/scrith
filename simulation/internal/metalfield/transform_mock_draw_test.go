//go:build draw && darwin

package metalfield

import (
	"errors"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/simulation/internal/metalfft/mocks"
	"go.uber.org/mock/gomock"
)

// mockedPlan is a fixture plan whose encoder is a generated mock that
// answers its one append with the plan's work buffer and the error given.
func mockedPlan(t *testing.T, answer error) *Plan {
	t.Helper()
	plan := openFixture(t)
	encoder := mocks.NewMockTransformer(gomock.NewController(t))
	encoder.EXPECT().Append(gomock.Any(), gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(_, _, _ metal.Buffer, _ bool) (metal.Buffer, error) {
			if answer != nil {
				return metal.Buffer{}, answer
			}
			return plan.work, nil
		})
	plan.encoder = encoder
	return plan
}

// TestAnAppendThatFailsAfterTheTransferFailsThePlan
//
//	tests: Plan.Evaluate
//	behaviour: an inverse that cannot be queued after the transfer fails the evaluation and the plan
//	added: 2026-12-10
//
// The evaluation fails with the encoder's own error, and the plan stays
// failed.
func TestAnAppendThatFailsAfterTheTransferFailsThePlan(t *testing.T) {
	cause := errors.New("the encoder is out of stages")
	plan := mockedPlan(t, cause)
	if _, err := plan.Evaluate(uniform(1)); !errors.Is(err, cause) {
		t.Fatalf("the evaluation gave %v, want the encoder's error", err)
	}
	if _, err := plan.Evaluate(uniform(1)); err == nil ||
		!strings.Contains(err.Error(), "failed earlier") {
		t.Errorf("the plan after its failure gave %v", err)
	}
}

// TestAnAppendThatSucceedsAfterTheTransferEvaluates
//
//	tests: Plan.Evaluate
//	behaviour: an encoder whose append succeeds gives a field of the grid's size and no error
//	anti-test of: TestAnAppendThatFailsAfterTheTransferFailsThePlan
//	added: 2026-12-10
func TestAnAppendThatSucceedsAfterTheTransferEvaluates(t *testing.T) {
	plan := mockedPlan(t, nil)
	got, err := plan.Evaluate(uniform(1))
	if err != nil || len(got) != fixtureCells {
		t.Fatalf("the evaluation gave %d cells, %v; want %d", len(got), err, fixtureCells)
	}
}
