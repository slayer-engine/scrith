package flow

import (
	"errors"
	"math"
	"testing"

	"go.uber.org/mock/gomock"
)

// quietMetalFlow is a MetalFlow over a still field whose backend is a
// generated mock, so Step's own rules run with no device.
func quietMetalFlow(test *testing.T) (*MetalFlow, *MockmetalStepper) {
	test.Helper()
	still := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	backend := NewMockmetalStepper(gomock.NewController(test))
	return &MetalFlow{
		accepted: makeFlow(test, testConfig(), still),
		backend:  backend,
	}, backend
}

// TestMetalFlowStepKeepsWhatTheBackendReturns
//
//	tests: MetalFlow.Step, MetalFlow.Velocity, MetalFlow.Diagnostics
//	behaviour: an accepted step asks the backend once; Velocity and Diagnostics then report its answer
//	added: 2026-12-10
func TestMetalFlowStepKeepsWhatTheBackendReturns(test *testing.T) {
	flow, backend := quietMetalFlow(test)
	moved := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	moved.X[3] = 0.25
	want := Diagnostics{TimeSeconds: 0.005, KineticEnergy: 0.5}
	backend.EXPECT().step(0.005, 0.005).Return(moved, want, nil)
	backend.EXPECT().close()
	got, err := flow.Step(0.005)
	if err != nil || got != want {
		test.Fatalf("Step gave (%+v, %v), want (%+v, nil)", got, err, want)
	}
	if flow.Diagnostics() != want || flow.Velocity().X[3] != 0.25 {
		test.Fatal("the accepted state is not what the backend returned")
	}
	flow.Close()
}

// TestMetalFlowStepFailureClosesAndKeepsTheLastState
//
//	tests: MetalFlow.Step
//	behaviour: a backend failure returns the last diagnostics and its cause, closes it, refuses later steps
//	anti-test of: TestMetalFlowStepKeepsWhatTheBackendReturns
//	added: 2026-12-10
func TestMetalFlowStepFailureClosesAndKeepsTheLastState(test *testing.T) {
	flow, backend := quietMetalFlow(test)
	before := flow.Diagnostics()
	cause := errors.New("device lost")
	backend.EXPECT().step(0.005, 0.005).Return(Velocity{}, Diagnostics{}, cause)
	backend.EXPECT().close()
	got, err := flow.Step(0.005)
	if !errors.Is(err, cause) || got != before {
		test.Fatalf("Step gave (%+v, %v), want (%+v, %v)", got, err, before, cause)
	}
	if flow.Diagnostics() != before {
		test.Fatal("a failed step changed the accepted diagnostics")
	}
	if _, err := flow.Step(0.005); err == nil {
		test.Fatal("a step after the failure was accepted")
	}
}

// TestMetalFlowRefusesBadStepsWithoutAskingTheBackend
//
//	tests: MetalFlow.Step
//	behaviour: a step not positive, over the limit, below float32 range or past the guard is refused first
//	anti-test of: TestMetalFlowStepKeepsWhatTheBackendReturns
//	added: 2026-12-10
func TestMetalFlowRefusesBadStepsWithoutAskingTheBackend(test *testing.T) {
	for _, seconds := range []float64{
		0, -0.001, math.NaN(), math.Inf(1), 0.02, 1e-40,
	} {
		flow, _ := quietMetalFlow(test)
		if _, err := flow.Step(seconds); err == nil {
			test.Errorf("step %g was accepted", seconds)
		}
	}
	fast := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range fast.X {
		fast.X[index] = 100
	}
	flow := &MetalFlow{
		accepted: makeFlow(test, testConfig(), fast),
		backend:  NewMockmetalStepper(gomock.NewController(test)),
	}
	if _, err := flow.Step(0.01); err == nil {
		test.Error("a step that breaks the guard was accepted")
	}
}

// TestMetalFlowCloseReleasesTheBackendOnce
//
//	tests: MetalFlow.Close, MetalFlow.Step
//	behaviour: closing twice releases the backend once; steps are then refused and the velocity stays readable
//	added: 2026-12-10
func TestMetalFlowCloseReleasesTheBackendOnce(test *testing.T) {
	flow, backend := quietMetalFlow(test)
	backend.EXPECT().close().Times(1)
	flow.Close()
	flow.Close()
	if _, err := flow.Step(0.005); err == nil {
		test.Fatal("a closed flow took a step")
	}
	if got := flow.Velocity(); len(got.X) != 64 {
		test.Fatalf("closing lost the accepted velocity: %d cells", len(got.X))
	}
}

// TestMetalFlowWithNothingBehindItRefuses
//
//	tests: MetalFlow.Step, MetalFlow.Velocity, MetalFlow.Diagnostics, MetalFlow.Close, OpenMetal
//	behaviour: a nil or empty MetalFlow refuses to step, reports nothing, closes quietly; a bad config opens none
//	anti-test of: TestMetalFlowCloseReleasesTheBackendOnce
//	added: 2026-12-10
func TestMetalFlowWithNothingBehindItRefuses(test *testing.T) {
	still := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	bare := &MetalFlow{accepted: makeFlow(test, testConfig(), still)}
	for _, flow := range []*MetalFlow{nil, {}, bare} {
		flow.Close()
		if _, err := flow.Step(0.005); err == nil {
			test.Error("a flow with nothing behind it took a step")
		}
	}
	for _, flow := range []*MetalFlow{nil, {}} {
		if flow.Velocity().X != nil {
			test.Error("a flow with nothing behind it reported a velocity")
		}
		if flow.Diagnostics() != (Diagnostics{}) {
			test.Error("a flow with nothing behind it reported diagnostics")
		}
	}
	opened, err := OpenMetal(Config{}, Velocity{})
	if err == nil || opened != nil {
		test.Fatalf("OpenMetal(Config{}) gave (%v, %v)", opened, err)
	}
}
