//go:build draw && darwin

package flow

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"github.com/slayer-engine/scrith/simulation/spectral"
	"go.uber.org/mock/gomock"
)

// errRefused is what a mocked device answers when a test makes it refuse.
var errRefused = errors.New("the device refused")

// refusals are the calls a test makes the device refuse, counting from
// one. The zero value refuses none, and the device does the rest for real.
type refusals struct {
	session   error
	buffer    int
	dispatch  int
	commit    error
	nonFinite bool
}

// seen is what the mocked device was asked.
type seen struct {
	allocations int
	dispatches  int
	closed      int
	buffers     []metal.Buffer
}

// mockedFlowDevice is an opener whose session is a generated mock that
// passes each call to the real device, except those refusals name.
func mockedFlowDevice(test *testing.T, refuse refusals) (*MockmetalOpener, *seen) {
	test.Helper()
	ctrl := gomock.NewController(test)
	asked := &seen{}
	opener := NewMockmetalOpener(ctrl)
	opener.EXPECT().Session(gomock.Any(), gomock.Any()).DoAndReturn(
		func(source string, kernels ...string) (metalSession, error) {
			if refuse.session != nil {
				return nil, refuse.session
			}
			device, err := metal.OpenSession(source, kernels...)
			if err != nil {
				test.Fatalf("the real device did not open a session: %v", err)
			}
			test.Cleanup(device.Close)
			return flowPassThrough(ctrl, device, refuse, asked), nil
		}).AnyTimes()
	return opener, asked
}

// flowPassThrough is a mocked session over a real one.
func flowPassThrough(ctrl *gomock.Controller, device *metal.Session,
	refuse refusals, asked *seen) *MockmetalSession {
	session := NewMockmetalSession(ctrl)
	session.EXPECT().Buffer(gomock.Any()).DoAndReturn(
		func(count int) (metal.Buffer, error) {
			asked.allocations++
			if asked.allocations == refuse.buffer {
				return metal.Buffer{}, errRefused
			}
			buffer, err := device.Buffer(count)
			asked.buffers = append(asked.buffers, buffer)
			return buffer, err
		}).AnyTimes()
	session.EXPECT().Dispatch(gomock.Any(), gomock.Any(), gomock.Any(),
		gomock.Any(), gomock.Any()).DoAndReturn(
		func(kernel string, width, height int, params []byte,
			buffers ...metal.Buffer) error {
			asked.dispatches++
			if asked.dispatches == refuse.dispatch {
				return errRefused
			}
			return device.Dispatch(kernel, width, height, params, buffers...)
		}).AnyTimes()
	session.EXPECT().Commit().DoAndReturn(func() error {
		if refuse.commit != nil {
			return refuse.commit
		}
		err := device.Commit()
		if refuse.nonFinite {
			for _, buffer := range asked.buffers {
				buffer.Numbers()[0] = float32(math.NaN())
			}
		}
		return err
	}).AnyTimes()
	session.EXPECT().Close().Do(func() {
		asked.closed++
		device.Close()
	}).AnyTimes()
	return session
}

// openStepper opens a stepper on a mocked device that refuses what it names.
func openStepper(test *testing.T, refuse refusals) (metalStepper, *seen, error) {
	test.Helper()
	config := metalFlowConfig(8)
	plan, err := spectral.NewPlan(config.Shape)
	if err != nil {
		test.Fatal(err)
	}
	opener, asked := mockedFlowDevice(test, refuse)
	projected := makeFlow(test, config, metalFlowInitial(config)).Velocity()
	stepper, err := newMetalStepperOn(opener, plan, config, projected)
	if stepper != nil {
		test.Cleanup(stepper.close)
	}
	return stepper, asked, err
}

// passedThrough is what a device that refuses nothing is asked in one
// opening and one step, so the refusals can be counted against it.
func passedThrough(test *testing.T) seen {
	test.Helper()
	stepper, asked, err := openStepper(test, refusals{})
	if err != nil {
		test.Fatal(err)
	}
	if _, _, err := stepper.step(0.001, 0.001); err != nil {
		test.Fatal(err)
	}
	return *asked
}

// TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//
//	tests: newMetalStepperOn, metalEvolution.step
//	behaviour: a device whose calls all pass through gives the step the float64 flow gives
//	added: 2026-12-10
func TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU(test *testing.T) {
	config := metalFlowConfig(8)
	cpu := makeFlow(test, config, metalFlowInitial(config))
	want, err := cpu.Step(0.001)
	if err != nil {
		test.Fatal(err)
	}
	stepper, _, err := openStepper(test, refusals{})
	if err != nil {
		test.Fatal(err)
	}
	velocity, got, err := stepper.step(0.001, 0.001)
	if err != nil {
		test.Fatal(err)
	}
	requireMetalVelocity(test, velocity, cpu.Velocity())
	if math.Abs(got.KineticEnergy-want.KineticEnergy) > 1e-4*want.KineticEnergy {
		test.Fatalf("energy %g, want %g", got.KineticEnergy, want.KineticEnergy)
	}
}

// TestMetalStepperRefusesASessionTheDeviceRefuses
//
//	tests: newMetalStepperOn
//	behaviour: a device that will not open a session gives no stepper and the refusal wraps the cause
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalStepperRefusesASessionTheDeviceRefuses(test *testing.T) {
	stepper, _, err := openStepper(test, refusals{session: errRefused})
	if stepper != nil || !errors.Is(err, errRefused) {
		test.Fatalf("newMetalStepperOn gave (%v, %v)", stepper, err)
	}
}

// TestMetalStepperRefusesEachAllocationTheDeviceRefuses
//
//	tests: newMetalStepperOn, metalEvolution.prepare, metalEvolution.close
//	behaviour: each refused buffer gives no stepper, wraps the cause and closes the session
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalStepperRefusesEachAllocationTheDeviceRefuses(test *testing.T) {
	opening := passedThrough(test).allocations
	for refused := 1; refused <= opening; refused++ {
		stepper, asked, err := openStepper(test, refusals{buffer: refused})
		if stepper != nil || !errors.Is(err, errRefused) {
			test.Fatalf("allocation %d: newMetalStepperOn gave (%v, %v)",
				refused, stepper, err)
		}
		if asked.closed != 1 {
			test.Fatalf("allocation %d: the session was closed %d times",
				refused, asked.closed)
		}
	}
}

// TestMetalStepRefusesEachDispatchTheDeviceRefuses
//
//	tests: metalEvolution.step, metalEvolution.appendRHS, metalEvolution.transform
//	behaviour: each refused dispatch of a step, in order, fails the step with the cause and no state
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalStepRefusesEachDispatchTheDeviceRefuses(test *testing.T) {
	stepping := passedThrough(test).dispatches
	for refused := 1; refused <= stepping; refused++ {
		stepper, _, err := openStepper(test, refusals{dispatch: refused})
		if err != nil {
			test.Fatal(err)
		}
		velocity, diagnostics, err := stepper.step(0.001, 0.001)
		if !errors.Is(err, errRefused) || velocity.X != nil ||
			diagnostics != (Diagnostics{}) {
			test.Fatalf("dispatch %d: step gave (%v, %v, %v)", refused,
				velocity, diagnostics, err)
		}
	}
}

// TestMetalStepRefusesACommitTheDeviceRefuses
//
//	tests: metalEvolution.step
//	behaviour: a refused commit fails the step with the cause and no state
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalStepRefusesACommitTheDeviceRefuses(test *testing.T) {
	stepper, _, err := openStepper(test, refusals{commit: errRefused})
	if err != nil {
		test.Fatal(err)
	}
	velocity, _, err := stepper.step(0.001, 0.001)
	if !errors.Is(err, errRefused) || velocity.X != nil {
		test.Fatalf("step gave (%v, %v)", velocity, err)
	}
}

// TestMetalStepRefusesACandidateTheDeviceLeavesNotFinite
//
//	tests: metalEvolution.step, metalEvolution.readCandidate
//	behaviour: a device that commits a NaN into the candidate gives no state from the step
//	anti-test of: TestMetalStepperOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalStepRefusesACandidateTheDeviceLeavesNotFinite(test *testing.T) {
	stepper, _, err := openStepper(test, refusals{nonFinite: true})
	if err != nil {
		test.Fatal(err)
	}
	velocity, _, err := stepper.step(0.001, 0.001)
	if err == nil || velocity.X != nil {
		test.Fatalf("step gave (%v, %v)", velocity, err)
	}
}
