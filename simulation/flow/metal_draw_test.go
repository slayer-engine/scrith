//go:build draw && darwin

package flow

import (
	"fmt"
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// metalFlowConfig fixes physical units and a modest accepted interval.
func metalFlowConfig(size int) Config {
	return Config{Shape: spectral.Shape{Width: size, Height: size, MaxCells: size * size},
		WidthMetres: 2 * math.Pi, HeightMetres: 2 * math.Pi, Viscosity: 0.1, MaxStepSeconds: 0.001}
}

// metalFlowInitial combines two solenoidal Fourier patterns and uniform
// translation. Different wave magnitudes generate a nontrivial interaction.
func metalFlowInitial(conf Config) Velocity {
	n := conf.Shape.Width
	values := Velocity{X: make([]float64, n*n), Y: make([]float64, n*n)}
	for y := range n {
		for x := range n {
			px, py := 2*math.Pi*float64(x)/float64(n), 2*math.Pi*float64(y)/float64(n)
			values.X[y*n+x] = 0.4 + math.Sin(px)*math.Cos(py) + 0.75*math.Cos(2*px+3*py)
			values.Y[y*n+x] = -0.25 - math.Cos(px)*math.Sin(py) - 0.5*math.Cos(2*px+3*py)
		}
	}
	return values
}

func openMetalFlow(t testing.TB, conf Config, initial Velocity) *MetalFlow {
	t.Helper()
	flow, err := OpenMetal(conf, initial)
	if err != nil || flow == nil {
		t.Fatalf("OpenMetal: %v, %v", flow, err)
	}
	t.Cleanup(flow.Close)
	return flow
}

func requireMetalVelocity(t testing.TB, got, want Velocity) {
	t.Helper()
	if len(got.X) != len(want.X) || len(got.Y) != len(want.Y) || len(got.X) == 0 {
		t.Fatal("invalid velocity lengths")
	}
	var difference, norm float64
	for i := range got.X {
		for _, pair := range [][2]float64{{got.X[i], want.X[i]}, {got.Y[i], want.Y[i]}} {
			if !flowFinite(pair[0]) {
				t.Fatalf("non-finite velocity at %d", i)
			}
			difference = math.Hypot(difference, pair[0]-pair[1])
			norm = math.Hypot(norm, pair[1])
		}
	}
	if difference > 1e-4*math.Max(norm, 1e-8) {
		t.Fatalf("velocity relative L2 error %g", difference/norm)
	}
}

// TestMetalFlowMatchesCPUAcrossRepeatedSteps
//
//	tests: MetalFlow.Step
//	behaviour: the device velocity and diagnostics match the float64 flow across repeated nonlinear steps
//	added: 2026-12-09
func TestMetalFlowMatchesCPUAcrossRepeatedSteps(t *testing.T) {
	for _, size := range []int{8, 32, 64} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			conf := metalFlowConfig(size)
			initial := metalFlowInitial(conf)
			cpu, err := New(conf, initial)
			if err != nil {
				t.Fatal(err)
			}
			gpu := openMetalFlow(t, conf, initial)
			for range 8 {
				want, err := cpu.Step(0.001)
				if err != nil {
					t.Fatal(err)
				}
				got, err := gpu.Step(0.001)
				if err != nil {
					t.Fatal(err)
				}
				requireMetalVelocity(t, gpu.Velocity(), cpu.Velocity())
				checkClose(t, got.TimeSeconds, want.TimeSeconds, 1e-12)
				checkClose(t, got.KineticEnergy, want.KineticEnergy, 1e-4)
				if !flowFinite(got.DivergenceL2) || got.DivergenceL2 > 3e-5 {
					t.Fatalf("divergence %g", got.DivergenceL2)
				}
			}
			actual := spectralDivergenceL2(t, conf, gpu.Velocity())
			if actual > 3e-5 {
				t.Fatalf("independent divergence %g", actual)
			}
		})
	}
}

// TestMetalUniformFlowPreservesMeans
//
//	tests: MetalFlow.Step
//	behaviour: a uniform velocity keeps its means on the device, where a varied one evolves
//	anti-test of: TestMetalFlowMatchesCPUAcrossRepeatedSteps
//	added: 2026-12-09
func TestMetalUniformFlowPreservesMeans(t *testing.T) {
	conf := metalFlowConfig(8)
	values := metalFlowInitial(conf)
	for i := range values.X {
		values.X[i], values.Y[i] = 1.25, -0.75
	}
	gpu := openMetalFlow(t, conf, values)
	if _, err := gpu.Step(0.001); err != nil {
		t.Fatal(err)
	}
	got := gpu.Velocity()
	requireMetalVelocity(t, got, values)
	checkClose(t, mean(got.X), 1.25, 1e-7)
	checkClose(t, mean(got.Y), -0.75, 1e-7)
}

// TestMetalFlowRefusedStepsAreTransactional
//
//	tests: MetalFlow.Step
//	behaviour: a refused interval leaves velocity and diagnostics as they were; the next valid one evolves the flow
//	anti-test of: TestMetalFlowMatchesCPUAcrossRepeatedSteps
//	added: 2026-12-09
func TestMetalFlowRefusedStepsAreTransactional(t *testing.T) {
	conf := metalFlowConfig(8)
	initial := metalFlowInitial(conf)
	gpu := openMetalFlow(t, conf, initial)
	before, diag := gpu.Velocity(), gpu.Diagnostics()
	for _, dt := range []float64{0, -1, math.NaN(), math.Inf(1), 0.002, 1e-100, 1e-45} {
		got, err := gpu.Step(dt)
		if err == nil || got != diag {
			t.Fatalf("refused step %g changed diagnostics: %+v, %v", dt, got, err)
		}
		after := gpu.Velocity()
		if !slices.Equal(before.X, after.X) || !slices.Equal(before.Y, after.Y) || gpu.Diagnostics() != diag {
			t.Fatal("refused step changed state")
		}
	}
	if _, err := gpu.Step(0.001); err != nil {
		t.Fatal(err)
	}
	after := gpu.Velocity()
	if slices.Equal(before.X, after.X) && slices.Equal(before.Y, after.Y) {
		t.Fatal("valid step failed to evolve fixture")
	}
}

// TestMetalFlowGuardCannotBeBypassed
//
//	tests: MetalFlow.Step
//	behaviour: a step within the caller's maximum but past the guard, on a fast uniform field, is refused
//	anti-test of: TestMetalFlowRefusedStepsAreTransactional
//	added: 2026-12-09
//
// A large uniform translation is hidden in an otherwise small interval
// the caller's maximum permits.
func TestMetalFlowGuardCannotBeBypassed(t *testing.T) {
	conf := metalFlowConfig(8)
	values := metalFlowInitial(conf)
	for i := range values.X {
		values.X[i] = 1000
		values.Y[i] = 0
	}
	gpu := openMetalFlow(t, conf, values)
	before := gpu.Diagnostics()
	if got, err := gpu.Step(0.001); err == nil || got != before {
		t.Fatal("Metal bypassed the timestep guard")
	}
	if got := gpu.Velocity(); !slices.Equal(got.X, values.X) {
		t.Fatal("guard refusal changed velocity")
	}
}

// TestMetalFlowClosedRefusesSteps
//
//	tests: MetalFlow.Step, MetalFlow.Close, MetalFlow.Velocity
//	behaviour: a flow closed once or twice refuses steps, where an open flow steps, and keeps its snapshots
//	anti-test of: TestMetalFlowMatchesCPUAcrossRepeatedSteps
//	added: 2026-12-09
//
// Snapshots stay for diagnosis. The nil and zero flows are refused in the
// test that needs no device.
func TestMetalFlowClosedRefusesSteps(t *testing.T) {
	conf := metalFlowConfig(8)
	closed := openMetalFlow(t, conf, metalFlowInitial(conf))
	before, diag := closed.Velocity(), closed.Diagnostics()
	closed.Close()
	closed.Close()
	if _, err := closed.Step(0.001); err == nil {
		t.Fatal("a closed Metal flow accepted a step")
	}
	after := closed.Velocity()
	if !slices.Equal(before.X, after.X) || !slices.Equal(before.Y, after.Y) || closed.Diagnostics() != diag {
		t.Fatal("close lost accepted snapshots")
	}
}

// TestMetalFlowAStepChangesWhatTheNextSnapshotReports
//
//	tests: MetalFlow.Step, MetalFlow.Velocity
//	behaviour: a step changes the velocity the next read reports but not a snapshot taken before it
//	anti-test of: TestMetalFlowSnapshotsAreIndependent
//	added: 2026-12-10
func TestMetalFlowAStepChangesWhatTheNextSnapshotReports(t *testing.T) {
	conf := metalFlowConfig(8)
	gpu := openMetalFlow(t, conf, metalFlowInitial(conf))
	earlier := gpu.Velocity()
	saved := slices.Clone(earlier.X)
	if _, err := gpu.Step(0.001); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(saved, earlier.X) {
		t.Fatal("a step reached into a snapshot taken before it")
	}
	if slices.Equal(saved, gpu.Velocity().X) {
		t.Fatal("a step left the velocity of the next read as it was")
	}
}

// TestMetalFlowSnapshotsAreIndependent
//
//	tests: MetalFlow.Velocity
//	behaviour: editing a velocity snapshot changes neither the accepted state nor the caller's input
//	added: 2026-12-09
func TestMetalFlowSnapshotsAreIndependent(t *testing.T) {
	conf := metalFlowConfig(8)
	initial := metalFlowInitial(conf)
	before := slices.Clone(initial.X)
	gpu := openMetalFlow(t, conf, initial)
	initial.X[0] = 99
	first := gpu.Velocity()
	saved := slices.Clone(first.X)
	first.X[0] = 123
	if !slices.Equal(saved, gpu.Velocity().X) || saved[0] == 99 {
		t.Fatal("velocity snapshot aliases accepted or caller memory")
	}
	initial.X = before
}

// TestMetalFlowRejectsInvalidOrUnrepresentableInputs
//
//	tests: OpenMetal
//	behaviour: a bad domain or shape, or finite values past the float32 range, are refused at open
//	anti-test of: TestMetalFlowViscousModeDecaysAnalytically
//	added: 2026-12-09
func TestMetalFlowRejectsInvalidOrUnrepresentableInputs(t *testing.T) {
	for _, which := range []string{"shape", "budget", "units", "viscosity", "length", "nan", "range", "coefficient", "subnormal coefficient"} {
		t.Run(which, func(t *testing.T) {
			conf := metalFlowConfig(8)
			values := metalFlowInitial(conf)
			switch which {
			case "shape":
				conf.Shape.Width = 3
			case "budget":
				conf.Shape.MaxCells = 1
			case "units":
				conf.WidthMetres = 0
			case "viscosity":
				conf.Viscosity = -1
			case "length":
				values.X = values.X[:3]
			case "nan":
				values.X[0] = math.NaN()
			case "range":
				for i := range values.X {
					values.X[i] = 1e40
				}
			case "coefficient":
				conf.WidthMetres = 1e-20
				conf.HeightMetres = 1e-20
			case "subnormal coefficient":
				conf.WidthMetres = 1e20
				conf.HeightMetres = 1e20
			}
			gpu, err := OpenMetal(conf, values)
			if gpu != nil {
				gpu.Close()
			}
			if err == nil || gpu != nil {
				t.Fatal("invalid Metal flow accepted")
			}
		})
	}
}

// TestMetalFlowViscousModeDecaysAnalytically
//
//	tests: MetalFlow.Step
//	behaviour: a valid shear mode opens on the device and decays by its analytic rate over ten steps
//	added: 2026-12-09
func TestMetalFlowViscousModeDecaysAnalytically(t *testing.T) {
	conf := metalFlowConfig(32)
	values := metalFlowInitial(conf)
	for y := range 32 {
		for x := range 32 {
			values.X[y*32+x] = math.Sin(2 * math.Pi * float64(y) / 32)
			values.Y[y*32+x] = 0
		}
	}
	gpu := openMetalFlow(t, conf, values)
	for range 10 {
		if _, err := gpu.Step(0.001); err != nil {
			t.Fatal(err)
		}
	}
	want := Velocity{X: slices.Clone(values.X), Y: slices.Clone(values.Y)}
	for i := range want.X {
		want.X[i] *= math.Exp(-0.1 * 0.01)
	}
	requireMetalVelocity(t, gpu.Velocity(), want)
}

// The comparison times full steps with final readback and diagnostics.
func BenchmarkMetalFlowComparison(b *testing.B) {
	conf := metalFlowConfig(128)
	initial := metalFlowInitial(conf)
	for _, useGPU := range []bool{false, true} {
		name := "cpu"
		if useGPU {
			name = "metal"
		}
		b.Run(name, func(b *testing.B) {
			var step func(float64) (Diagnostics, error)
			if useGPU {
				current := openMetalFlow(b, conf, initial)
				step = current.Step
			} else {
				current, err := New(conf, initial)
				if err != nil {
					b.Fatal(err)
				}
				step = current.Step
			}
			if _, err := step(0.0001); err != nil {
				b.Fatal(err)
			}
			b.ResetTimer()
			for range b.N {
				if _, err := step(0.0001); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// TestMetalFlowRectanglesPreserveIndependentTransforms
//
//	tests: MetalFlow.Step
//	behaviour: rectangles of both orientations keep the two velocity components apart through shared scratch
//	added: 2026-12-09
//
// Both FFT stage parities and both orientations must keep independent
// components when shared scratch is reused.
func TestMetalFlowRectanglesPreserveIndependentTransforms(t *testing.T) {
	for _, dimensions := range [][2]int{{16, 8}, {8, 16}, {32, 8}, {8, 32}} {
		t.Run(fmt.Sprint(dimensions), func(t *testing.T) {
			conf := metalFlowConfig(8)
			width, height := dimensions[0], dimensions[1]
			conf.Shape = spectral.Shape{Width: width, Height: height, MaxCells: width * height}
			initial := Velocity{X: make([]float64, width*height), Y: make([]float64, width*height)}
			for y := range height {
				for x := range width {
					px, py := 2*math.Pi*float64(x)/float64(width), 2*math.Pi*float64(y)/float64(height)
					initial.X[y*width+x] = 0.4 + math.Sin(px)*math.Cos(py)
					initial.Y[y*width+x] = -0.25 - math.Cos(px)*math.Sin(py)
				}
			}
			cpu, err := New(conf, initial)
			if err != nil {
				t.Fatal(err)
			}
			gpu := openMetalFlow(t, conf, initial)
			for range 4 {
				if _, err := cpu.Step(0.001); err != nil {
					t.Fatal(err)
				}
				if _, err := gpu.Step(0.001); err != nil {
					t.Fatal(err)
				}
				requireMetalVelocity(t, gpu.Velocity(), cpu.Velocity())
			}
		})
	}
}

// TestMetalFlowComparisonFixtureHasNonzeroComponents
//
//	tests: MetalFlow.Step
//	behaviour: the comparison fixture moves by more than a floor, so a solver that did nothing would fail it
//	anti-test of: TestMetalFlowRectanglesPreserveIndependentTransforms
//	added: 2026-12-09
func TestMetalFlowComparisonFixtureHasNonzeroComponents(t *testing.T) {
	conf := metalFlowConfig(32)
	initial := metalFlowInitial(conf)
	if len(initial.X) != 1024 || len(initial.Y) != 1024 || kineticEnergy(initial) < 0.1 {
		t.Fatal("comparison fixture has no resolved flow")
	}
	before, err := New(conf, initial)
	if err != nil {
		t.Fatal(err)
	}
	original := before.Velocity()
	for range 8 {
		if _, err := before.Step(0.001); err != nil {
			t.Fatal(err)
		}
	}
	evolved := before.Velocity()
	var change float64
	for i := range evolved.X {
		change = math.Hypot(change, evolved.X[i]-original.X[i])
		change = math.Hypot(change, evolved.Y[i]-original.Y[i])
	}
	if change < 0.01 {
		t.Fatalf("fixture cannot expose a frozen solver: change %g", change)
	}
}
