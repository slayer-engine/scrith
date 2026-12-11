//go:build draw && darwin

package spectral

import (
	"errors"
	"math"
	"math/cmplx"
	"testing"

	"github.com/slayer-engine/scrith/metal"
	"go.uber.org/mock/gomock"
)

// errRefused is what a mocked device answers when a test makes it refuse.
var errRefused = errors.New("the device refused")

// openAllocations is how many buffers a plan allocates when it opens: the
// encoder's twiddles, then the input and the scratch.
const openAllocations = 3

// mockedTolerance is the float32 acceptance threshold against the CPU
// transform on the small grids these tests use.
const mockedTolerance = 0.00003

// refusals are the calls a test makes the device refuse. The zero value
// refuses none, and the device does everything else for real.
type refusals struct {
	probe     error
	nameless  bool
	session   error
	buffer    int
	dispatch  bool
	commit    error
	nonFinite bool
}

// seen is what the mocked device was asked.
type seen struct {
	allocations int
	closed      int
	buffers     []metal.Buffer
}

// mockedDevice is an opener whose probe and session are generated mocks
// that pass each call to the real device, except those refusals name.
func mockedDevice(test *testing.T, refuse refusals) (*MockmetalOpener, *seen) {
	test.Helper()
	ctrl := gomock.NewController(test)
	asked := &seen{}
	opener := NewMockmetalOpener(ctrl)
	opener.EXPECT().Probe(gomock.Any(), gomock.Any()).DoAndReturn(
		func(source, kernel string) (metalProbe, error) {
			if refuse.probe != nil {
				return nil, refuse.probe
			}
			real, err := metal.Open(source, kernel)
			if err != nil {
				test.Fatalf("the real device did not open a probe: %v", err)
			}
			name := real.Device()
			if refuse.nameless {
				name = ""
			}
			probe := NewMockmetalProbe(ctrl)
			probe.EXPECT().Device().Return(name)
			probe.EXPECT().Close().Do(real.Close)
			return probe, nil
		}).AnyTimes()
	opener.EXPECT().Session(gomock.Any(), gomock.Any()).DoAndReturn(
		func(source string, kernels ...string) (metalSession, error) {
			if refuse.session != nil {
				return nil, refuse.session
			}
			real, err := metal.OpenSession(source, kernels...)
			if err != nil {
				test.Fatalf("the real device did not open a session: %v", err)
			}
			test.Cleanup(real.Close)
			return passThrough(ctrl, real, refuse, asked), nil
		}).AnyTimes()
	return opener, asked
}

// passThrough is a mocked session over a real one.
func passThrough(ctrl *gomock.Controller, real *metal.Session,
	refuse refusals, asked *seen) *MockmetalSession {
	session := NewMockmetalSession(ctrl)
	session.EXPECT().Buffer(gomock.Any()).DoAndReturn(
		func(count int) (metal.Buffer, error) {
			asked.allocations++
			if asked.allocations == refuse.buffer {
				return metal.Buffer{}, errRefused
			}
			buffer, err := real.Buffer(count)
			asked.buffers = append(asked.buffers, buffer)
			return buffer, err
		}).AnyTimes()
	session.EXPECT().Dispatch(gomock.Any(), gomock.Any(), gomock.Any(),
		gomock.Any(), gomock.Any()).DoAndReturn(
		func(kernel string, width, height int, params []byte,
			buffers ...metal.Buffer) error {
			if refuse.dispatch {
				return errRefused
			}
			return real.Dispatch(kernel, width, height, params, buffers...)
		}).AnyTimes()
	session.EXPECT().Commit().DoAndReturn(func() error {
		if refuse.commit != nil {
			return refuse.commit
		}
		err := real.Commit()
		if refuse.nonFinite {
			for _, buffer := range asked.buffers {
				buffer.Numbers()[0] = float32(math.NaN())
			}
		}
		return err
	}).AnyTimes()
	session.EXPECT().Close().Do(func() {
		asked.closed++
		real.Close()
	}).AnyTimes()
	return session
}

// mockedInput is a small input the float32 device holds without strain.
func mockedInput() []complex128 {
	values := make([]complex128, 16)
	for index := range values {
		values[index] = complex(float64(index%5)-1.5, float64(index%3)/2)
	}
	return values
}

// openMocked opens a plan on a mocked device that refuses what it names.
func openMocked(test *testing.T, refuse refusals) (*MetalPlan, *seen, error) {
	test.Helper()
	opener, asked := mockedDevice(test, refuse)
	plan, err := openMetal(shape(4, 4), opener)
	if plan != nil {
		test.Cleanup(plan.Close)
	}
	return plan, asked, err
}

// TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//
//	tests: openMetal, MetalPlan.Forward, MetalPlan.Device
//	behaviour: a device whose calls all pass through opens a plan that names it and transforms like the CPU
//	added: 2026-12-10
func TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU(test *testing.T) {
	plan, asked, err := openMocked(test, refusals{})
	if err != nil || plan == nil || plan.Device() == "" {
		test.Fatalf("openMetal gave (%v, %v)", plan, err)
	}
	if asked.allocations != openAllocations {
		test.Fatalf("opening allocated %d buffers, want %d",
			asked.allocations, openAllocations)
	}
	values := mockedInput()
	got, err := plan.Forward(values)
	if err != nil {
		test.Fatal(err)
	}
	want, err := Forward(shape(4, 4), values)
	if err != nil {
		test.Fatal(err)
	}
	for index := range want {
		if cmplx.Abs(got[index]-want[index]) > mockedTolerance*
			math.Max(1, cmplx.Abs(want[index])) {
			test.Fatalf("value %d is %v, want %v", index, got[index],
				want[index])
		}
	}
}

// TestOpenMetalRefusesAProbeTheDeviceRefuses
//
//	tests: openMetal, metalDevice
//	behaviour: a device that will not open its probe gives no plan and the refusal wraps the cause
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestOpenMetalRefusesAProbeTheDeviceRefuses(test *testing.T) {
	plan, _, err := openMocked(test, refusals{probe: errRefused})
	if plan != nil || !errors.Is(err, errRefused) {
		test.Fatalf("openMetal gave (%v, %v)", plan, err)
	}
}

// TestOpenMetalRefusesADeviceWithNoName
//
//	tests: openMetal, metalDevice
//	behaviour: a device whose probe names nothing gives no plan
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestOpenMetalRefusesADeviceWithNoName(test *testing.T) {
	plan, _, err := openMocked(test, refusals{nameless: true})
	if plan != nil || err == nil {
		test.Fatalf("openMetal gave (%v, %v)", plan, err)
	}
}

// TestOpenMetalRefusesASessionTheDeviceRefuses
//
//	tests: openMetal
//	behaviour: a device that will not open a session gives no plan and the refusal wraps the cause
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestOpenMetalRefusesASessionTheDeviceRefuses(test *testing.T) {
	plan, _, err := openMocked(test, refusals{session: errRefused})
	if plan != nil || !errors.Is(err, errRefused) {
		test.Fatalf("openMetal gave (%v, %v)", plan, err)
	}
}

// TestOpenMetalRefusesEachAllocationTheDeviceRefuses
//
//	tests: openMetal, MetalPlan.Close
//	behaviour: a refused twiddle, input or scratch buffer gives no plan, wraps the cause and closes the session
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestOpenMetalRefusesEachAllocationTheDeviceRefuses(test *testing.T) {
	for refused := 1; refused <= openAllocations; refused++ {
		plan, asked, err := openMocked(test, refusals{buffer: refused})
		if plan != nil || !errors.Is(err, errRefused) {
			test.Fatalf("allocation %d: openMetal gave (%v, %v)",
				refused, plan, err)
		}
		if asked.closed != 1 {
			test.Fatalf("allocation %d: the session was closed %d times",
				refused, asked.closed)
		}
	}
}

// TestMetalPlanEndsOnADispatchTheDeviceRefuses
//
//	tests: MetalPlan.Forward, MetalPlan.Inverse
//	behaviour: a refused dispatch fails the transform with the cause, closes the session and fails the plan
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalPlanEndsOnADispatchTheDeviceRefuses(test *testing.T) {
	plan, asked, err := openMocked(test, refusals{dispatch: true})
	if err != nil {
		test.Fatal(err)
	}
	if got, err := plan.Inverse(mockedInput()); got != nil ||
		!errors.Is(err, errRefused) {
		test.Fatalf("Inverse gave (%v, %v)", got, err)
	}
	if got, err := plan.Forward(mockedInput()); got != nil ||
		!errors.Is(err, errRefused) {
		test.Fatalf("a failed plan gave (%v, %v), want the first cause", got, err)
	}
	if asked.closed != 1 {
		test.Fatalf("the session was closed %d times", asked.closed)
	}
}

// TestMetalPlanEndsOnACommitTheDeviceRefuses
//
//	tests: MetalPlan.Forward
//	behaviour: a refused commit fails the transform with the cause and closes the session
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalPlanEndsOnACommitTheDeviceRefuses(test *testing.T) {
	plan, asked, err := openMocked(test, refusals{commit: errRefused})
	if err != nil {
		test.Fatal(err)
	}
	if got, err := plan.Forward(mockedInput()); got != nil ||
		!errors.Is(err, errRefused) {
		test.Fatalf("Forward gave (%v, %v)", got, err)
	}
	if asked.closed != 1 {
		test.Fatalf("the session was closed %d times", asked.closed)
	}
}

// TestMetalPlanRefusesAResultTheDeviceLeavesNotFinite
//
//	tests: MetalPlan.Forward, unpackMetal
//	behaviour: a device that commits a NaN into the result gives no result and closes the session
//	anti-test of: TestOpenMetalOnAMockedDeviceThatRefusesNothingMatchesTheCPU
//	added: 2026-12-10
func TestMetalPlanRefusesAResultTheDeviceLeavesNotFinite(test *testing.T) {
	plan, asked, err := openMocked(test, refusals{nonFinite: true})
	if err != nil {
		test.Fatal(err)
	}
	if got, err := plan.Forward(mockedInput()); got != nil || err == nil {
		test.Fatalf("Forward gave (%v, %v)", got, err)
	}
	if asked.closed != 1 {
		test.Fatalf("the session was closed %d times", asked.closed)
	}
}
