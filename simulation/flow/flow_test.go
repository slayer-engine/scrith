package flow

import (
	"math"
	"math/cmplx"
	"strconv"
	"testing"

	"github.com/slayer-engine/scrith/simulation/spectral"
	"pgregory.net/rapid"
)

func testConfig() Config {
	return Config{
		Shape:          spectral.Shape{Width: 8, Height: 8, MaxCells: 64},
		WidthMetres:    8,
		HeightMetres:   8,
		Viscosity:      0.1,
		MaxStepSeconds: 0.01,
	}
}

func field(test *testing.T, got Velocity) Velocity {
	test.Helper()
	if len(got.X) != 64 || len(got.Y) != 64 {
		test.Fatalf("velocity has component lengths %d and %d, want 64 each",
			len(got.X), len(got.Y))
	}
	return got
}

func makeFlow(test *testing.T, config Config, initial Velocity) *Flow {
	test.Helper()
	current, err := New(config, initial)
	if err != nil {
		test.Fatalf("New: %v", err)
	}
	if current == nil {
		test.Fatal("New returned a nil flow without an error")
	}
	return current
}

func mean(values []float64) float64 {
	var sum float64
	for _, value := range values {
		sum += value
	}
	return sum / float64(len(values))
}

func kineticEnergy(velocity Velocity) float64 {
	var energy float64
	for index := range velocity.X {
		energy += 0.5 * (velocity.X[index]*velocity.X[index] +
			velocity.Y[index]*velocity.Y[index])
	}
	return energy / float64(len(velocity.X))
}

func expectedGuardNumber(config Config, velocity Velocity, seconds float64) float64 {
	maxX, maxY := 0.0, 0.0
	for index := range velocity.X {
		maxX = math.Max(maxX, math.Abs(velocity.X[index]))
		maxY = math.Max(maxY, math.Abs(velocity.Y[index]))
	}
	modeX := float64(config.Shape.Width / 3)
	modeY := float64(config.Shape.Height / 3)
	kx := 2 * math.Pi * modeX / config.WidthMetres
	ky := 2 * math.Pi * modeY / config.HeightMetres
	return seconds * (maxX*kx + maxY*ky +
		config.Viscosity*(kx*kx+ky*ky))
}

func checkClose(test *testing.T, got, want, tolerance float64) {
	test.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) ||
		math.Abs(got-want) > tolerance*math.Max(1, math.Abs(want)) {
		test.Errorf("got %.16g, want %.16g within %.3g", got, want, tolerance)
	}
}

func spectralDivergenceL2(test *testing.T, config Config, velocity Velocity) float64 {
	test.Helper()
	count := config.Shape.Width * config.Shape.Height
	u := make([]complex128, count)
	v := make([]complex128, count)
	for index := 0; index < count; index++ {
		u[index] = complex(velocity.X[index], 0)
		v[index] = complex(velocity.Y[index], 0)
	}
	ux, err := spectral.Forward(config.Shape, u)
	if err != nil {
		test.Fatalf("Forward(u): %v", err)
	}
	vy, err := spectral.Forward(config.Shape, v)
	if err != nil {
		test.Fatalf("Forward(v): %v", err)
	}
	if len(ux) != count || len(vy) != count {
		test.Fatalf("spectral transforms returned lengths %d and %d, want %d",
			len(ux), len(vy), count)
	}
	for y := 0; y < config.Shape.Height; y++ {
		ky := y
		if ky > config.Shape.Height/2 {
			ky -= config.Shape.Height
		} else if ky == config.Shape.Height/2 {
			ky = 0 // the real-valued Nyquist derivative is zero
		}
		for x := 0; x < config.Shape.Width; x++ {
			kx := x
			if kx > config.Shape.Width/2 {
				kx -= config.Shape.Width
			} else if kx == config.Shape.Width/2 {
				kx = 0 // the real-valued Nyquist derivative is zero
			}
			index := y*config.Shape.Width + x
			waveX := 2 * math.Pi * float64(kx) / config.WidthMetres
			waveY := 2 * math.Pi * float64(ky) / config.HeightMetres
			ux[index] *= complex(0, waveX)
			vy[index] *= complex(0, waveY)
		}
	}
	for index := range ux {
		ux[index] += vy[index]
	}
	divergence, err := spectral.Inverse(config.Shape, ux)
	if err != nil {
		test.Fatalf("Inverse(divergence): %v", err)
	}
	if len(divergence) != count {
		test.Fatalf("inverse transform returned %d values, want %d",
			len(divergence), count)
	}
	var square float64
	for _, value := range divergence {
		square += cmplx.Abs(value) * cmplx.Abs(value)
	}
	return math.Sqrt(square / float64(count))
}

// TestNewProjectsToSolenoidalFieldAndPreservesMeans
//
//	tests: New
//	behaviour: the projected velocity has no divergence and the input's means; the input is unchanged
//	added: 2026-12-09
func TestNewProjectsToSolenoidalFieldAndPreservesMeans(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			index := y*8 + x
			initial.X[index] = 0.7 + math.Sin(2*math.Pi*float64(x)/8)
			initial.Y[index] = -0.2 + math.Cos(2*math.Pi*float64(y)/8)
		}
	}
	before := Velocity{
		X: append([]float64(nil), initial.X...),
		Y: append([]float64(nil), initial.Y...),
	}
	current := makeFlow(test, config, initial)
	projected := field(test, current.Velocity())
	checkClose(test, mean(projected.X), mean(before.X), 1e-12)
	checkClose(test, mean(projected.Y), mean(before.Y), 1e-12)
	if divergence := spectralDivergenceL2(test, config, projected); divergence > 1e-10 {
		test.Errorf("projected divergence RMS is %g, want at most 1e-10", divergence)
	}
	for index := range before.X {
		if initial.X[index] != before.X[index] || initial.Y[index] != before.Y[index] {
			test.Fatalf("New changed input velocity at cell %d", index)
		}
	}
}

// TestProjectionOracleDetectsUnprojectedInput
//
//	tests: package
//	behaviour: the divergence the tests measure is far from zero for a field that is not projected
//	anti-test of: TestNewProjectsToSolenoidalFieldAndPreservesMeans
//	added: 2026-12-09
//
// The oracle is spectralDivergenceL2, a helper of these tests, which no
// non-test file declares. It must retain nonzero divergence before projection.
func TestProjectionOracleDetectsUnprojectedInput(test *testing.T) {
	config := testConfig()
	velocity := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			velocity.X[y*8+x] = math.Sin(2 * math.Pi * float64(x) / 8)
		}
	}
	if divergence := spectralDivergenceL2(test, config, velocity); divergence < 0.1 {
		test.Fatalf("raw field divergence RMS is %g, want a detectable divergence",
			divergence)
	}
}

// TestUniformFlowRemainsUniform
//
//	tests: Flow.Step
//	behaviour: a uniform velocity is the same uniform velocity after a step, and the time is the step
//	added: 2026-12-09
func TestUniformFlowRemainsUniform(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index], initial.Y[index] = 1.25, -0.75
	}
	current := makeFlow(test, config, initial)
	if _, err := current.Step(0.01); err != nil {
		test.Fatal(err)
	}
	got := field(test, current.Velocity())
	for index := range got.X {
		checkClose(test, got.X[index], 1.25, 1e-12)
		checkClose(test, got.Y[index], -0.75, 1e-12)
	}
	checkClose(test, current.Diagnostics().TimeSeconds, 0.01, 1e-12)
}

// TestViscousFourierModeDecaysAnalytically
//
//	tests: Flow.Step
//	behaviour: a shear mode under viscosity 0.2 decays by the exponential of its rate over ten steps
//	added: 2026-12-09
func TestViscousFourierModeDecaysAnalytically(test *testing.T) {
	config := testConfig()
	config.WidthMetres = 4
	config.HeightMetres = 4
	config.Viscosity = 0.2
	config.MaxStepSeconds = 0.01
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			initial.X[y*8+x] = math.Sin(2 * math.Pi * float64(y) / 8)
		}
	}
	current := makeFlow(test, config, initial)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	got := field(test, current.Velocity())
	decay := math.Exp(-config.Viscosity * math.Pow(2*math.Pi/config.HeightMetres, 2) * 0.1)
	for y := 0; y < 8; y++ {
		want := decay * math.Sin(2*math.Pi*float64(y)/8)
		for x := 0; x < 8; x++ {
			checkClose(test, got.X[y*8+x], want, 2e-4)
			checkClose(test, got.Y[y*8+x], 0, 2e-4)
		}
	}
}

// TestInviscidShearModeKeepsItsAmplitude
//
//	tests: Flow.Step
//	behaviour: a shear mode with no viscosity is the same mode after ten steps, where under viscosity it decays
//	anti-test of: TestViscousFourierModeDecaysAnalytically
//	added: 2026-12-10
func TestInviscidShearModeKeepsItsAmplitude(test *testing.T) {
	config := testConfig()
	config.WidthMetres = 4
	config.HeightMetres = 4
	config.Viscosity = 0
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			initial.X[y*8+x] = math.Sin(2 * math.Pi * float64(y) / 8)
		}
	}
	current := makeFlow(test, config, initial)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	got := field(test, current.Velocity())
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			checkClose(test, got.X[y*8+x], math.Sin(2*math.Pi*float64(y)/8), 2e-4)
		}
	}
}

// TestTaylorGreenVortexDecaysAnalytically
//
//	tests: Flow.Step
//	behaviour: a Taylor-Green vortex under viscosity decays by the exponential of twice its rate over ten steps
//	added: 2026-12-09
func TestTaylorGreenVortexDecaysAnalytically(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			phaseX, phaseY := 2*math.Pi*float64(x)/8, 2*math.Pi*float64(y)/8
			initial.X[y*8+x] = math.Sin(phaseX) * math.Cos(phaseY)
			initial.Y[y*8+x] = -math.Cos(phaseX) * math.Sin(phaseY)
		}
	}
	current := makeFlow(test, config, initial)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	got := field(test, current.Velocity())
	decay := math.Exp(-2 * config.Viscosity * math.Pow(2*math.Pi/8, 2) * 0.1)
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			phaseX, phaseY := 2*math.Pi*float64(x)/8, 2*math.Pi*float64(y)/8
			checkClose(test, got.X[y*8+x], decay*math.Sin(phaseX)*math.Cos(phaseY), 3e-4)
			checkClose(test, got.Y[y*8+x], -decay*math.Cos(phaseX)*math.Sin(phaseY), 3e-4)
		}
	}
}

func checkGalileanTaylorGreen(test *testing.T, meanX, meanY float64) {
	test.Helper()
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			phaseX, phaseY := 2*math.Pi*float64(x)/8, 2*math.Pi*float64(y)/8
			initial.X[y*8+x] = meanX + math.Sin(phaseX)*math.Cos(phaseY)
			initial.Y[y*8+x] = meanY - math.Cos(phaseX)*math.Sin(phaseY)
		}
	}
	current := makeFlow(test, config, initial)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	got := field(test, current.Velocity())
	time := current.Diagnostics().TimeSeconds
	decay := math.Exp(-2 * config.Viscosity * math.Pow(2*math.Pi/8, 2) * time)
	shiftX := 2 * math.Pi * meanX * time / config.WidthMetres
	shiftY := 2 * math.Pi * meanY * time / config.HeightMetres
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			phaseX := 2*math.Pi*float64(x)/8 - shiftX
			phaseY := 2*math.Pi*float64(y)/8 - shiftY
			checkClose(test, got.X[y*8+x], meanX+
				decay*math.Sin(phaseX)*math.Cos(phaseY), 5e-4)
			checkClose(test, got.Y[y*8+x], meanY-
				decay*math.Cos(phaseX)*math.Sin(phaseY), 5e-4)
		}
	}
}

// TestInviscidTaylorGreenVortexKeepsItsAmplitude
//
//	tests: Flow.Step
//	behaviour: a Taylor-Green vortex with viscosity of nought has the same velocity after ten steps
//	anti-test of: TestTaylorGreenVortexDecaysAnalytically
//	added: 2026-12-10
func TestInviscidTaylorGreenVortexKeepsItsAmplitude(test *testing.T) {
	config := testConfig()
	config.Viscosity = 0
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			phaseX, phaseY := 2*math.Pi*float64(x)/8, 2*math.Pi*float64(y)/8
			initial.X[y*8+x] = math.Sin(phaseX) * math.Cos(phaseY)
			initial.Y[y*8+x] = -math.Cos(phaseX) * math.Sin(phaseY)
		}
	}
	current := makeFlow(test, config, initial)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	got := field(test, current.Velocity())
	for index := range got.X {
		checkClose(test, got.X[index], initial.X[index], 3e-4)
		checkClose(test, got.Y[index], initial.Y[index], 3e-4)
	}
}

// TestGalileanTranslatedTaylorGreenVortex
//
//	tests: Flow.Step
//	behaviour: a vortex on a mean velocity of 0.6 and -0.35 is shifted by it and decayed as the still vortex is
//	added: 2026-12-09
//
// A vortex carried by a mean velocity is the same vortex shifted by the
// mean times the time, and decayed.
func TestGalileanTranslatedTaylorGreenVortex(test *testing.T) {
	checkGalileanTaylorGreen(test, 0.6, -0.35)
}

// TestGalileanTranslationWithOppositeMeanVelocity
//
//	tests: Flow.Step
//	behaviour: with the mean velocity reversed the vortex is shifted the other way, not the same way
//	anti-test of: TestGalileanTranslatedTaylorGreenVortex
//	added: 2026-12-09
func TestGalileanTranslationWithOppositeMeanVelocity(test *testing.T) {
	checkGalileanTaylorGreen(test, -0.6, 0.35)
}

// TestPositiveViscosityDoesNotIncreaseKineticEnergy
//
//	tests: Flow.Step
//	behaviour: with positive viscosity the kinetic energy after ten steps is no more than at the start
//	added: 2026-12-09
func TestPositiveViscosityDoesNotIncreaseKineticEnergy(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			index := y*8 + x
			initial.X[index] = math.Sin(2*math.Pi*float64(x)/8) +
				0.25*math.Cos(2*math.Pi*float64(y)/8)
			initial.Y[index] = math.Cos(2*math.Pi*float64(y)/8) -
				0.25*math.Sin(2*math.Pi*float64(x)/8)
		}
	}
	current := makeFlow(test, config, initial)
	velocity := field(test, current.Velocity())
	before := kineticEnergy(velocity)
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	after := current.Diagnostics().KineticEnergy
	if after > before+1e-10 {
		test.Errorf("kinetic energy rose from %g to %g with positive viscosity",
			before, after)
	}
}

// TestZeroViscosityKeepsKineticEnergy
//
//	tests: Flow.Step
//	behaviour: with viscosity of nought the kinetic energy after ten steps is the energy at the start
//	anti-test of: TestPositiveViscosityDoesNotIncreaseKineticEnergy
//	added: 2026-12-10
func TestZeroViscosityKeepsKineticEnergy(test *testing.T) {
	config := testConfig()
	config.Viscosity = 0
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			index := y*8 + x
			initial.X[index] = math.Sin(2*math.Pi*float64(x)/8) +
				0.25*math.Cos(2*math.Pi*float64(y)/8)
			initial.Y[index] = math.Cos(2*math.Pi*float64(y)/8) -
				0.25*math.Sin(2*math.Pi*float64(x)/8)
		}
	}
	current := makeFlow(test, config, initial)
	before := kineticEnergy(field(test, current.Velocity()))
	for range 10 {
		if _, err := current.Step(0.01); err != nil {
			test.Fatal(err)
		}
	}
	checkClose(test, current.Diagnostics().KineticEnergy, before, 1e-6)
}

// TestConstructionAndVelocityAccessUseIndependentCopies
//
//	tests: New, Flow.Velocity, Flow.Diagnostics
//	behaviour: editing the caller's input, or a velocity or diagnostics taken earlier, does not change the flow
//	added: 2026-12-09
func TestConstructionAndVelocityAccessUseIndependentCopies(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index], initial.Y[index] = 2, -3
	}
	current := makeFlow(test, config, initial)
	initial.X[0], initial.Y[0] = 100, 100
	first := field(test, current.Velocity())
	checkClose(test, first.X[0], 2, 1e-12)
	checkClose(test, first.Y[0], -3, 1e-12)
	first.X[0], first.Y[0] = -90, -90
	second := field(test, current.Velocity())
	checkClose(test, second.X[0], 2, 1e-12)
	checkClose(test, second.Y[0], -3, 1e-12)
	firstDiagnostics := current.Diagnostics()
	firstDiagnostics.TimeSeconds = 99
	checkClose(test, current.Diagnostics().TimeSeconds, 0, 1e-12)
}

// TestNewRefusesInvalidConfigurationAndVelocity
//
//	tests: New
//	behaviour: a bad period, viscosity, step limit or velocity, or a velocity whose transform overflows, is refused
//	anti-test of: TestConstructionAndVelocityAccessUseIndependentCopies
//	added: 2026-12-09
func TestNewRefusesInvalidConfigurationAndVelocity(test *testing.T) {
	base := testConfig()
	valid := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	large := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range large.X {
		large.X[index] = 1e307
	}
	invalid := []struct {
		name     string
		config   Config
		velocity Velocity
	}{
		{"zero width", func() Config { c := base; c.WidthMetres = 0; return c }(), valid},
		{"negative height", func() Config { c := base; c.HeightMetres = -1; return c }(), valid},
		{"NaN width", func() Config { c := base; c.WidthMetres = math.NaN(); return c }(), valid},
		{"infinite height", func() Config { c := base; c.HeightMetres = math.Inf(1); return c }(), valid},
		{"overflowing wavenumber", func() Config { c := base; c.WidthMetres = math.SmallestNonzeroFloat64; return c }(), valid},
		{"negative viscosity", func() Config { c := base; c.Viscosity = -0.1; return c }(), valid},
		{"NaN viscosity", func() Config { c := base; c.Viscosity = math.NaN(); return c }(), valid},
		{"zero step limit", func() Config { c := base; c.MaxStepSeconds = 0; return c }(), valid},
		{"infinite step limit", func() Config { c := base; c.MaxStepSeconds = math.Inf(1); return c }(), valid},
		{"short x", base, Velocity{X: make([]float64, 63), Y: make([]float64, 64)}},
		{"nil components", base, Velocity{}},
		{"long y", base, Velocity{X: make([]float64, 64), Y: make([]float64, 65)}},
		{"NaN x", base, Velocity{X: append([]float64{math.NaN()}, make([]float64, 63)...), Y: make([]float64, 64)}},
		{"infinite y", base, Velocity{X: make([]float64, 64), Y: append([]float64{math.Inf(-1)}, make([]float64, 63)...)}},
		{"transform overflows", base, large},
	}
	for _, each := range invalid {
		test.Run(each.name, func(test *testing.T) {
			got, err := New(each.config, each.velocity)
			if err == nil || got != nil {
				test.Fatalf("New returned (%v, %v), want nil flow and error", got, err)
			}
		})
	}
}

// TestNewRefusesFiniteVelocityWhoseEnergyOverflows
//
//	tests: New
//	behaviour: a velocity of 1e200, whose square does not fit a float64, is refused though it is finite
//	anti-test of: TestNewProjectsToSolenoidalFieldAndPreservesMeans
//	added: 2026-12-09
func TestNewRefusesFiniteVelocityWhoseEnergyOverflows(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index] = 1e200
	}
	got, err := New(config, initial)
	if err == nil || got != nil {
		test.Fatalf("New returned (%v, %v), want nil flow and overflow error",
			got, err)
	}
}

// TestNewRefusesInvalidSpectralShapes
//
//	tests: New
//	behaviour: a width or height not a power of two, a bad budget or an overflowing cell count is refused
//	anti-test of: TestProjectionPreservesMeansAcrossGeneratedFields
//	added: 2026-12-09
func TestNewRefusesInvalidSpectralShapes(test *testing.T) {
	base := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for _, shape := range []spectral.Shape{
		{Width: 0, Height: 8, MaxCells: 64},
		{Width: 3, Height: 8, MaxCells: 64},
		{Width: 8, Height: 8, MaxCells: 63},
		{Width: 8, Height: 3, MaxCells: 64},
		{Width: 8, Height: 8, MaxCells: 0},
		{Width: 1 << 62, Height: 4, MaxCells: 1 << 62},
	} {
		config := base
		config.Shape = shape
		got, err := New(config, initial)
		if err == nil || got != nil {
			test.Errorf("New(%+v) returned (%v, %v), want nil flow and error",
				shape, got, err)
		}
	}
}

// TestStepRefusesInvalidIntervalsWithoutChangingState
//
//	tests: Flow.Step
//	behaviour: an interval of nought, negative, over the limit, NaN or infinite is refused; the flow is unchanged
//	anti-test of: TestUniformFlowRemainsUniform
//	added: 2026-12-09
func TestStepRefusesInvalidIntervalsWithoutChangingState(test *testing.T) {
	config := testConfig()
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index], initial.Y[index] = 0.25, -0.5
	}
	for _, interval := range []float64{0, -0.01, 0.0101, math.NaN(), math.Inf(1)} {
		test.Run(fmtInterval(interval), func(test *testing.T) {
			current := makeFlow(test, config, initial)
			before := field(test, current.Velocity())
			beforeDiagnostics := current.Diagnostics()
			got, err := current.Step(interval)
			if err == nil {
				test.Fatalf("Step(%g) returned no error", interval)
			}
			if got != beforeDiagnostics {
				test.Errorf("rejected step returned diagnostics %+v, want %+v",
					got, beforeDiagnostics)
			}
			after := field(test, current.Velocity())
			for index := range before.X {
				if before.X[index] != after.X[index] || before.Y[index] != after.Y[index] {
					test.Errorf("rejected step changed velocity at cell %d", index)
					break
				}
			}
			if current.Diagnostics() != beforeDiagnostics {
				test.Errorf("rejected step changed diagnostics from %+v to %+v",
					beforeDiagnostics, current.Diagnostics())
			}
		})
	}
}

// TestStepRefusesATimeThatOverflows
//
//	tests: Flow.Step
//	behaviour: a step that would carry the time past the largest float64 is refused and the time is unchanged
//	anti-test of: TestUniformFlowRemainsUniform
//	added: 2026-12-10
//
// A flow of no velocity, in a domain that allows steps of any size, at the
// largest time there is.
func TestStepRefusesATimeThatOverflows(test *testing.T) {
	config := testConfig()
	config.Viscosity = 0
	config.MaxStepSeconds = math.MaxFloat64
	current := makeFlow(test, config, Velocity{X: make([]float64, 64), Y: make([]float64, 64)})
	current.diagnostics.TimeSeconds = math.MaxFloat64
	if _, err := current.Step(math.MaxFloat64); err == nil {
		test.Fatal("a step past the largest time was accepted")
	}
	if current.Diagnostics().TimeSeconds != math.MaxFloat64 {
		test.Fatal("a refused step changed the time")
	}
}

// TestStepRefusesAVelocityWhoseSlopeOverflows
//
//	tests: Flow.Step
//	behaviour: a velocity of 1e153 in a millimetre domain overflows the first slope and is refused, flow unchanged
//	anti-test of: TestStepAcceptsIntervalWithinPickedGuard
//	added: 2026-12-10
//
// The product of the velocity with its own vorticity does not fit a
// float64, in a step small enough for the guard; it is refused at the first
// stage, whichever component's product goes first.
func TestStepRefusesAVelocityWhoseSlopeOverflows(test *testing.T) {
	const amplitude = 1e153
	config := testConfig()
	config.WidthMetres, config.HeightMetres = 1e-3, 1e-3
	config.Viscosity = 0
	for name, both := range map[string]bool{"both components": true, "one component": false} {
		test.Run(name, func(test *testing.T) {
			initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
			for y := 0; y < 8; y++ {
				for x := 0; x < 8; x++ {
					initial.X[y*8+x] = amplitude * math.Sin(2*math.Pi*float64(y)/8)
					if both {
						initial.Y[y*8+x] = amplitude * math.Sin(2*math.Pi*float64(x)/8)
					}
				}
			}
			current := makeFlow(test, config, initial)
			before := current.Diagnostics()
			if _, err := current.Step(1e-300); err == nil {
				test.Fatal("a step whose slope overflows was accepted")
			}
			if current.Diagnostics() != before {
				test.Fatal("a refused step changed the diagnostics")
			}
		})
	}
}

// TestStepRefusesUnderresolvedIntervalWithoutChangingState
//
//	tests: Flow.Step
//	behaviour: an interval below the caller's maximum but above the picked guard is refused; the flow is unchanged
//	added: 2026-12-09
func TestStepRefusesUnderresolvedIntervalWithoutChangingState(test *testing.T) {
	config := testConfig()
	config.MaxStepSeconds = 0.01
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index] = 100
	}
	current := makeFlow(test, config, initial)
	before := field(test, current.Velocity())
	beforeDiagnostics := current.Diagnostics()
	const interval = 0.005 // below MaxStepSeconds, above the picked guard
	if interval > config.MaxStepSeconds {
		test.Fatal("test interval must be below the caller's maximum")
	}
	if measure := expectedGuardNumber(config, initial, interval); measure <= 0.5 {
		test.Fatalf("test interval has guard measure %g, want above 0.5", measure)
	}
	if _, err := current.Step(interval); err == nil {
		test.Fatal("Step accepted an under-resolved interval below its maximum")
	}
	after := field(test, current.Velocity())
	for index := range before.X {
		if before.X[index] != after.X[index] || before.Y[index] != after.Y[index] {
			test.Fatalf("rejected under-resolved step changed velocity at cell %d", index)
		}
	}
	if current.Diagnostics() != beforeDiagnostics {
		test.Fatalf("rejected under-resolved step changed diagnostics: %+v -> %+v",
			beforeDiagnostics, current.Diagnostics())
	}
}

// TestStepAcceptsIntervalWithinPickedGuard
//
//	tests: Flow.Step
//	behaviour: an interval of 0.001 on the fast field is within the picked guard and is taken
//	anti-test of: TestStepRefusesUnderresolvedIntervalWithoutChangingState
//	added: 2026-12-09
func TestStepAcceptsIntervalWithinPickedGuard(test *testing.T) {
	config := testConfig()
	config.MaxStepSeconds = 0.01
	initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
	for index := range initial.X {
		initial.X[index] = 100
	}
	current := makeFlow(test, config, initial)
	const interval = 0.001
	if measure := expectedGuardNumber(config, initial, interval); measure > 0.5 {
		test.Fatalf("test interval has guard measure %g, want at most 0.5", measure)
	}
	if _, err := current.Step(interval); err != nil {
		test.Fatalf("Step rejected an interval within the picked guard: %v", err)
	}
	checkClose(test, current.Diagnostics().TimeSeconds, interval, 1e-12)
}

// TestNilAndZeroFlowRefuseStepAndReturnZeroSnapshots
//
//	tests: Flow.Step, Flow.Velocity, Flow.Diagnostics
//	behaviour: a nil or zero flow refuses to step and returns empty snapshots, where a live flow returns its own
//	anti-test of: TestConstructionAndVelocityAccessUseIndependentCopies
//	added: 2026-12-09
func TestNilAndZeroFlowRefuseStepAndReturnZeroSnapshots(test *testing.T) {
	var nilFlow *Flow
	var zero Flow
	for name, current := range map[string]*Flow{
		"nil":  nilFlow,
		"zero": &zero,
	} {
		test.Run(name, func(test *testing.T) {
			if _, err := current.Step(0.01); err == nil {
				test.Fatal("Step returned no error for an uninitialized flow")
			}
			velocity := current.Velocity()
			if velocity.X != nil || velocity.Y != nil {
				test.Errorf("Velocity returned nonempty components: %+v", velocity)
			}
			if got := current.Diagnostics(); got != (Diagnostics{}) {
				test.Errorf("Diagnostics returned %+v, want zero value", got)
			}
		})
	}
}

func fmtInterval(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

// TestProjectionPreservesMeansAcrossGeneratedFields
//
//	tests: New
//	behaviour: for any velocity in the unit range the projection keeps both means, is finite and has no divergence
//	added: 2026-12-09
func TestProjectionPreservesMeansAcrossGeneratedFields(test *testing.T) {
	rapid.Check(test, func(property *rapid.T) {
		config := testConfig()
		initial := Velocity{X: make([]float64, 64), Y: make([]float64, 64)}
		for index := range initial.X {
			initial.X[index] = rapid.Float64Range(-1, 1).Draw(property, "u")
			initial.Y[index] = rapid.Float64Range(-1, 1).Draw(property, "v")
		}
		wantMeanX, wantMeanY := mean(initial.X), mean(initial.Y)
		current, err := New(config, initial)
		if err != nil || current == nil {
			property.Fatalf("New returned (%v, %v)", current, err)
		}
		got := current.Velocity()
		if len(got.X) != 64 || len(got.Y) != 64 {
			property.Fatalf("velocity has component lengths %d and %d",
				len(got.X), len(got.Y))
		}
		for index := range got.X {
			for label, value := range map[string]float64{
				"u": got.X[index], "v": got.Y[index],
			} {
				if math.IsNaN(value) || math.IsInf(value, 0) {
					property.Fatalf("projected %s at cell %d is non-finite: %g",
						label, index, value)
				}
			}
		}
		diagnostics := current.Diagnostics()
		for label, value := range map[string]float64{
			"time":           diagnostics.TimeSeconds,
			"divergence":     diagnostics.DivergenceL2,
			"kinetic energy": diagnostics.KineticEnergy,
		} {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				property.Fatalf("%s diagnostic is non-finite: %g", label, value)
			}
		}
		if difference := math.Abs(mean(got.X) - wantMeanX); difference >
			1e-10*math.Max(1, math.Abs(wantMeanX)) {
			property.Fatalf("projected x mean differs by %g", difference)
		}
		if difference := math.Abs(mean(got.Y) - wantMeanY); difference >
			1e-10*math.Max(1, math.Abs(wantMeanY)) {
			property.Fatalf("projected y mean differs by %g", difference)
		}
		count := config.Shape.Width * config.Shape.Height
		u, v := make([]complex128, count), make([]complex128, count)
		for index := range got.X {
			u[index] = complex(got.X[index], 0)
			v[index] = complex(got.Y[index], 0)
		}
		ux, err := spectral.Forward(config.Shape, u)
		if err != nil || len(ux) != count {
			property.Fatalf("Forward(u) returned %d values and error %v", len(ux), err)
		}
		vy, err := spectral.Forward(config.Shape, v)
		if err != nil || len(vy) != count {
			property.Fatalf("Forward(v) returned %d values and error %v", len(vy), err)
		}
		for y := 0; y < config.Shape.Height; y++ {
			ky := y
			if ky > config.Shape.Height/2 {
				ky -= config.Shape.Height
			} else if ky == config.Shape.Height/2 {
				ky = 0
			}
			for x := 0; x < config.Shape.Width; x++ {
				kx := x
				if kx > config.Shape.Width/2 {
					kx -= config.Shape.Width
				} else if kx == config.Shape.Width/2 {
					kx = 0
				}
				index := y*config.Shape.Width + x
				ux[index] *= complex(0,
					2*math.Pi*float64(kx)/config.WidthMetres)
				vy[index] *= complex(0,
					2*math.Pi*float64(ky)/config.HeightMetres)
			}
		}
		for index := range ux {
			ux[index] += vy[index]
		}
		divergence, err := spectral.Inverse(config.Shape, ux)
		if err != nil || len(divergence) != count {
			property.Fatalf("Inverse(divergence) returned %d values and error %v",
				len(divergence), err)
		}
		var square float64
		for _, value := range divergence {
			square += cmplx.Abs(value) * cmplx.Abs(value)
		}
		rms := math.Sqrt(square / float64(count))
		if math.IsNaN(rms) || math.IsInf(rms, 0) || rms > 1e-9 {
			property.Fatalf("projected divergence RMS is %g", rms)
		}
	})
}
