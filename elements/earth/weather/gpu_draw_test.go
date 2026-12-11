//go:build draw && darwin

package weather

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// stirred is weather on a small grid, stirred for a while on the cpu so
// it holds eddies, jets and torn bands, for the gpu to be held to.
func stirred(t *testing.T) *Weather {
	t.Helper()
	grid, err := NewGrid(64, 32, 70*math.Pi/180, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	stirring, err := NewStirring(4e-17, 4e6, 3e-5)
	if err != nil {
		t.Fatal(err)
	}
	made, err := New(grid, 18000, 3e6, 2e6, stirring, 3)
	if err != nil {
		t.Fatal(err)
	}
	made.Run(2e5)
	return made
}

// spread is the root mean square of a field.
func spread(field []float64) float64 {
	sum := 0.0
	for _, value := range field {
		sum += value * value
	}
	return math.Sqrt(sum / float64(len(field)))
}

// TestAGPUStepChangesTheWeather
//
//	tests: device.stepOn
//	behaviour: a step on the gpu changes the vorticity given, so agreeing with the cpu is not two still fields
//	anti-test of: TestTheGPUStepsAsTheCPUDoes
//	added: 2026-12-10
func TestAGPUStepChangesTheWeather(t *testing.T) {
	made := stirred(t)
	before := slices.Clone(made.vorticity)
	on, err := made.onDevice()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer on.session.Close()
	on.load(made)
	if err := on.stepOn(made, 1200); err != nil {
		t.Fatal(err)
	}
	on.store(made)
	if slices.Equal(before, made.vorticity) {
		t.Error("a step on the gpu left the vorticity as it was")
	}
}

// TestTheGPUStepsAsTheCPUDoes
//
//	tests: device.stepOn, device.load, device.store
//	behaviour: a gpu step in float32 is the cpu's in float64 to a part in ten thousand of the spread
//	added: 2026-11-01
//
// the agreement is held on the vorticity, the bands and the age.
func TestTheGPUStepsAsTheCPUDoes(t *testing.T) {
	cpu := stirred(t)
	gpu := &Weather{}
	*gpu = *cpu
	gpu.vorticity = append([]float64(nil), cpu.vorticity...)
	gpu.origin = append([]float64(nil), cpu.origin...)
	gpu.age = append([]float64(nil), cpu.age...)
	on, err := gpu.onDevice()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer on.session.Close()
	on.load(gpu)
	const step = 1200.0
	if err := on.stepOn(gpu, step); err != nil {
		t.Fatal(err)
	}
	on.store(gpu)
	cpu.step(step)
	for _, field := range []struct {
		name      string
		want, got []float64
	}{{"vorticity", cpu.vorticity, gpu.vorticity},
		{"bands", cpu.origin, gpu.origin}, {"age", cpu.age, gpu.age}} {
		worst, scale := 0.0, spread(field.want)
		for k := range field.want {
			worst = math.Max(worst, math.Abs(field.got[k]-field.want[k]))
		}
		if worst > 1e-4*scale {
			t.Errorf("%s: off by %g of a spread of %g", field.name, worst,
				scale)
		}
	}
}

// TestARunTheGPUBreaksInIsAnError
//
//	tests: Weather.runOn
//	behaviour: a run whose first step the gpu session fails to batch gives that error, with no step taken
//	anti-test of: TestPublicGPURunnerReturnsTheWeatherItAdvanced
//	added: 2026-12-10
func TestARunTheGPUBreaksInIsAnError(t *testing.T) {
	made := stirred(t)
	on, err := made.onDevice()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	real := on.session
	defer real.Close()
	on.session, _ = breaksAt(t, 1, nil)
	taken, err := made.runOn(on, made.Clock()+1e5)
	if !errors.Is(err, errBroken) || taken != 0 {
		t.Errorf("a broken run took %d steps and gave %v", taken, err)
	}
}

// TestAMachineWithADeviceOpensItsKernels
//
//	tests: HasGPU, opens
//	behaviour: on a machine with a metal device the weather's kernels open, and HasGPU says so
//	anti-test of: TestHasGPUIsWhatRunningFinds
//	added: 2026-12-10
func TestAMachineWithADeviceOpensItsKernels(t *testing.T) {
	session, err := opened(metalOpener{})
	if errors.Is(err, ErrNoGPU) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	session.Close()
	if !HasGPU() || !opens(metalOpener{}) {
		t.Error("the kernels opened and HasGPU said they did not")
	}
}

// TestPublicGPURunnerReturnsTheWeatherItAdvanced
//
//	tests: Weather.RunOnGPU
//	behaviour: the gpu runner advances and returns its fields, takes no steps to its own clock, refuses a wide row
//	added: 2026-11-09
//
// a request for the weather's own clock takes no steps, and a row too
// wide for the gpu is refused.
func TestPublicGPURunnerReturnsTheWeatherItAdvanced(t *testing.T) {
	cpu, gpu := small(t, 11), small(t, 11)
	cpu.Run(3600)
	steps, err := gpu.RunOnGPU(3600)
	if err != nil {
		t.Fatal(err)
	}
	if steps != 1 || gpu.Clock() != cpu.Clock() {
		t.Fatalf("%d steps to %g, cpu %g", steps, gpu.Clock(), cpu.Clock())
	}
	for i, pair := range [][2][]float64{{cpu.vorticity, gpu.vorticity}, {cpu.origin, gpu.origin}, {cpu.age, gpu.age}} {
		most := 0.0
		for k, want := range pair[0] {
			most = math.Max(most, math.Abs(pair[1][k]-want))
		}
		if most > 1e-5*math.Max(1, spread(pair[0])) {
			t.Fatalf("field%d error %g", i, most)
		}
	}
	if steps, err := gpu.RunOnGPU(gpu.Clock()); err != nil || steps != 0 {
		t.Fatalf("already reached: %d %v", steps, err)
	}
	grid, err := NewGrid(4096, 4, 1, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	wide, err := New(grid, 18000, 3e6, 2e6, cpu.stirring, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wide.RunOnGPU(1); err == nil {
		t.Fatal("GPU accepted a row wider than its kernels hold")
	}
}
