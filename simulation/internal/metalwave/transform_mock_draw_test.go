//go:build draw && darwin

package metalwave

import (
	"errors"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/simulation/internal/metalfft/mocks"
	dispatchermocks "github.com/slayer-engine/scrith/simulation/internal/metalwave/mocks"
	"go.uber.org/mock/gomock"
)

// appended is how the mocked encoder answers one append: the plan's buffer
// it says the result is in, or the error it fails with.
type appended struct {
	into func(*Plan) metal.Buffer
	err  error
}

// inValue says the result is where the plan keeps the value field, so no
// copy back is needed.
func inValue(plan *Plan) metal.Buffer { return plan.value }

// inRate says the result is where the plan keeps the rate field.
func inRate(plan *Plan) metal.Buffer { return plan.rate }

// inScratch says the result is in the scratch buffer, so the plan copies
// it back to where it keeps the value.
func inScratch(plan *Plan) metal.Buffer { return plan.scratch }

// mockedPlan is a fixture plan whose encoder is a generated mock that
// answers its appends, in order, as given.
func mockedPlan(t *testing.T, answers ...appended) *Plan {
	t.Helper()
	plan := openFixture(t, evenStages)
	encoder := mocks.NewMockTransformer(gomock.NewController(t))
	calls := 0
	encoder.EXPECT().Append(gomock.Any(), gomock.Any(), gomock.Any(), true).
		DoAndReturn(func(_, _, _ metal.Buffer, _ bool) (metal.Buffer, error) {
			answer := answers[calls]
			calls++
			if answer.err != nil {
				return metal.Buffer{}, answer.err
			}
			return answer.into(plan), nil
		}).Times(len(answers))
	plan.encoder = encoder
	return plan
}

// TestAnAppendThatFailsFailsTheEvaluationWhereItFell
//
//	tests: Plan.Evaluate
//	behaviour: a first or second inverse that cannot be queued fails the evaluation and the plan
//	added: 2026-12-10
//
// The plan's own dispatches went through before the append failed. The
// evaluation fails with the encoder's own error, and the plan stays failed.
func TestAnAppendThatFailsFailsTheEvaluationWhereItFell(t *testing.T) {
	cause := errors.New("the encoder is out of stages")
	for _, each := range []struct {
		name    string
		answers []appended
	}{
		{"the first inverse", []appended{{err: cause}}},
		{"the second inverse", []appended{{into: inValue}, {err: cause}}},
	} {
		t.Run(each.name, func(t *testing.T) {
			plan := mockedPlan(t, each.answers...)
			modes := uniformModes(evenStages.MaxCells, Mode{Cosine: 1})
			if _, err := plan.Evaluate(modes); !errors.Is(err, cause) {
				t.Fatalf("the evaluation gave %v, want the encoder's error", err)
			}
			if _, err := plan.Evaluate(modes); err == nil ||
				!strings.Contains(err.Error(), "failed earlier") {
				t.Errorf("the plan after its failure gave %v", err)
			}
		})
	}
}

// TestAnAppendThatSucceedsEvaluatesWhereverItLeavesTheResult
//
//	tests: Plan.Evaluate
//	behaviour: successful appends give both fields of the grid's size, wherever the first result lands
//	anti-test of: TestAnAppendThatFailsFailsTheEvaluationWhereItFell
//	added: 2026-12-10
//
// The first result is left in the value buffer, or in the scratch and copied
// back. There is no error either way.
func TestAnAppendThatSucceedsEvaluatesWhereverItLeavesTheResult(t *testing.T) {
	for _, each := range []struct {
		name  string
		first func(*Plan) metal.Buffer
	}{
		{"in the value buffer", inValue},
		{"in the scratch", inScratch},
	} {
		t.Run(each.name, func(t *testing.T) {
			plan := mockedPlan(t, appended{into: each.first}, appended{into: inRate})
			modes := uniformModes(evenStages.MaxCells, Mode{Cosine: 1})
			got, err := plan.Evaluate(modes)
			if err != nil || len(got.Value) != evenStages.MaxCells ||
				len(got.Rate) != evenStages.MaxCells {
				t.Fatalf("the evaluation gave %d and %d cells, %v; want %d",
					len(got.Value), len(got.Rate), err, evenStages.MaxCells)
			}
		})
	}
}

// dispatchedPlan is a mockedPlan whose dispatcher is a generated mock: it
// passes every kernel to the plan's real session, except that a kernel named
// in refused fails with cause. The first append leaves its result in the
// scratch, so the plan has a copy to dispatch, and the appends are as many
// as the batch reaches: one when the copy fails, two when it does not.
func dispatchedPlan(t *testing.T, refused string, cause error,
	appends int) *Plan {
	t.Helper()
	answers := []appended{{into: inScratch}, {into: inRate}}[:appends]
	plan := mockedPlan(t, answers...)
	session := plan.session
	batch := dispatchermocks.NewMockDispatcher(gomock.NewController(t))
	batch.EXPECT().Dispatch(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).
		DoAndReturn(func(kernel string, width, height int, params []byte, buffers ...metal.Buffer) error {
			if kernel == refused {
				return cause
			}
			return session.Dispatch(kernel, width, height, params, buffers...)
		}).AnyTimes()
	batch.EXPECT().Commit().DoAndReturn(session.Commit).AnyTimes()
	plan.batch = batch
	return plan
}

// TestACopyBackThatFailsFailsTheEvaluationAfterTheFirstInverse
//
//	tests: Plan.Evaluate
//	behaviour: a failed dispatch of the first inverse's copy-back fails the evaluation and the plan
//	added: 2026-12-10
//
// The copy is back into the value buffer, after the combine and the inverse
// went through. The evaluation fails with the dispatcher's own error, and
// the plan stays failed.
func TestACopyBackThatFailsFailsTheEvaluationAfterTheFirstInverse(t *testing.T) {
	cause := errors.New("the copy kernel is gone")
	plan := dispatchedPlan(t, "wave_copy", cause, 1)
	modes := uniformModes(evenStages.MaxCells, Mode{Cosine: 1})
	if _, err := plan.Evaluate(modes); !errors.Is(err, cause) {
		t.Fatalf("the evaluation gave %v, want the dispatcher's error", err)
	}
	if _, err := plan.Evaluate(modes); err == nil ||
		!strings.Contains(err.Error(), "failed earlier") {
		t.Errorf("the plan after its failure gave %v", err)
	}
}

// TestACopyBackThatSucceedsEvaluatesThroughTheDispatcher
//
//	tests: Plan.Evaluate
//	behaviour: a dispatcher that refuses only an unused kernel gives both fields of the grid's size
//	anti-test of: TestACopyBackThatFailsFailsTheEvaluationAfterTheFirstInverse
//	added: 2026-12-10
//
// The refused kernel is one the batch never uses, so there is no error.
func TestACopyBackThatSucceedsEvaluatesThroughTheDispatcher(t *testing.T) {
	plan := dispatchedPlan(t, "no_such_kernel", errors.New("never reached"), 2)
	got, err := plan.Evaluate(uniformModes(evenStages.MaxCells, Mode{Cosine: 1}))
	if err != nil || len(got.Value) != evenStages.MaxCells ||
		len(got.Rate) != evenStages.MaxCells {
		t.Fatalf("the evaluation gave %d and %d cells, %v; want %d",
			len(got.Value), len(got.Rate), err, evenStages.MaxCells)
	}
}
