// Package flow defines a CPU reference for periodic two-dimensional,
// constant-density incompressible Navier–Stokes flow.
package flow

import (
	"fmt"
	"math"
	"math/cmplx"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// Config defines a periodic rectangular domain and its integration limit.
type Config struct {
	Shape          spectral.Shape
	WidthMetres    float64
	HeightMetres   float64
	Viscosity      float64
	MaxStepSeconds float64
}

// Velocity is a row-major horizontal velocity field in metres per second.
type Velocity struct {
	X []float64
	Y []float64
}

// Diagnostics describes the current periodic flow state.
type Diagnostics struct {
	TimeSeconds   float64
	DivergenceL2  float64
	KineticEnergy float64
}

// Flow holds a validated configuration, velocity field and diagnostics.
type Flow struct {
	config      Config
	plan        *spectral.Plan
	velocity    Velocity
	diagnostics Diagnostics
	initialized bool
}

// New validates, copies and projects the initial velocity field.
func New(config Config, initial Velocity) (*Flow, error) {
	plan, err := flowConfigPlan(config)
	if err != nil {
		return nil, err
	}
	cells := plan.Cells()
	if len(initial.X) != cells || len(initial.Y) != cells {
		return nil, fmt.Errorf("flow: velocity components have lengths %d and %d, want %d",
			len(initial.X), len(initial.Y), cells)
	}
	if err := flowRealValuesError("initial x velocity", initial.X); err != nil {
		return nil, err
	}
	if err := flowRealValuesError("initial y velocity", initial.Y); err != nil {
		return nil, err
	}

	velocity := flowProject(plan, config, flowVelocityCopy(initial))
	diagnostics, err := flowDiagnostics(plan, config, velocity, 0)
	if err != nil {
		return nil, fmt.Errorf("flow: initial diagnostics: %w", err)
	}
	return &Flow{
		config:      config,
		plan:        plan,
		velocity:    velocity,
		diagnostics: diagnostics,
		initialized: true,
	}, nil
}

// Step advances the flow by seconds, refusing invalid or oversized steps.
func (flow *Flow) Step(seconds float64) (Diagnostics, error) {
	if flow == nil || !flow.initialized {
		return Diagnostics{}, fmt.Errorf("flow: cannot step an uninitialized flow")
	}
	if !flowFinite(seconds) || seconds <= 0 {
		return flow.diagnostics, fmt.Errorf("flow: step must be finite and positive: %g", seconds)
	}
	if seconds > flow.config.MaxStepSeconds {
		return flow.diagnostics, fmt.Errorf("flow: step %g exceeds configured maximum %g seconds",
			seconds, flow.config.MaxStepSeconds)
	}
	if err := flowGuard(flow.config, flow.velocity, seconds); err != nil {
		return flow.diagnostics, err
	}
	nextTime := flow.diagnostics.TimeSeconds + seconds
	if !flowFinite(nextTime) {
		return flow.diagnostics, fmt.Errorf("flow: step time overflows")
	}
	// A slope too large for a float64 leaves the candidate not finite, and
	// its diagnostics refuse it; only then is the accepted state replaced.
	candidate := flowProject(flow.plan, flow.config, flow.combine(flow.slopes(seconds), seconds))
	diagnostics, err := flowDiagnostics(flow.plan, flow.config, candidate, nextTime)
	if err != nil {
		return flow.diagnostics, fmt.Errorf("flow: candidate diagnostics: %w", err)
	}
	flow.velocity = candidate
	flow.diagnostics = diagnostics
	return diagnostics, nil
}

// stageFractions are the fractions of the step at which classical RK4 takes
// its second, third and fourth slopes.
var stageFractions = [3]float64{0.5, 0.5, 1}

// slopes evaluates the four RK4 slopes of the projected, dealiased rotational
// form, each from the state the slope before it reaches.
func (flow *Flow) slopes(seconds float64) [4]Velocity {
	var slopes [4]Velocity
	state := flow.velocity
	for stage := range slopes {
		slopes[stage] = flowRHS(flow.plan, flow.config, state)
		state = flow.stageState(stage, slopes[stage], seconds)
	}
	return slopes
}

// stageState is the state the slope of a stage carries the flow to, for the
// slope of the next stage. The last stage has no next.
func (flow *Flow) stageState(stage int, slope Velocity, seconds float64) Velocity {
	if stage == len(stageFractions) {
		return Velocity{}
	}
	return flowStage(flow.plan, flow.config, flow.velocity, slope, stageFractions[stage]*seconds)
}

// combine is the weighted sum of the four slopes added to the velocity.
func (flow *Flow) combine(slopes [4]Velocity, seconds float64) Velocity {
	cells := len(flow.velocity.X)
	candidate := Velocity{X: make([]float64, cells), Y: make([]float64, cells)}
	for index := range candidate.X {
		candidate.X[index] = flow.velocity.X[index] + seconds/6*(slopes[0].X[index]+2*slopes[1].X[index]+2*slopes[2].X[index]+slopes[3].X[index])
		candidate.Y[index] = flow.velocity.Y[index] + seconds/6*(slopes[0].Y[index]+2*slopes[1].Y[index]+2*slopes[2].Y[index]+slopes[3].Y[index])
	}
	return candidate
}

// Velocity returns independent copies of the current velocity components.
func (flow *Flow) Velocity() Velocity {
	if flow == nil || !flow.initialized {
		return Velocity{}
	}
	return flowVelocityCopy(flow.velocity)
}

// Diagnostics returns a copy of the current scalar diagnostics.
func (flow *Flow) Diagnostics() Diagnostics {
	if flow == nil || !flow.initialized {
		return Diagnostics{}
	}
	return flow.diagnostics
}

// flowConfigPlan checks the grid once, as a plan, and then the physical
// units and the derived retained modes.
func flowConfigPlan(config Config) (*spectral.Plan, error) {
	plan, err := spectral.NewPlan(config.Shape)
	if err != nil {
		return nil, fmt.Errorf("flow: grid: %w", err)
	}
	if !flowFinite(config.WidthMetres) || config.WidthMetres <= 0 {
		return nil, fmt.Errorf("flow: width must be finite and positive: %g", config.WidthMetres)
	}
	if !flowFinite(config.HeightMetres) || config.HeightMetres <= 0 {
		return nil, fmt.Errorf("flow: height must be finite and positive: %g", config.HeightMetres)
	}
	if !flowFinite(config.Viscosity) || config.Viscosity < 0 {
		return nil, fmt.Errorf("flow: viscosity must be finite and nonnegative: %g", config.Viscosity)
	}
	if !flowFinite(config.MaxStepSeconds) || config.MaxStepSeconds <= 0 {
		return nil, fmt.Errorf("flow: maximum step must be finite and positive: %g",
			config.MaxStepSeconds)
	}
	kx, ky := flowMaxWavenumbers(config)
	if !flowFinite(kx) || !flowFinite(ky) ||
		!flowFinite(kx*kx) || !flowFinite(ky*ky) ||
		!flowFinite(config.Viscosity*(kx*kx+ky*ky)) {
		return nil, fmt.Errorf("flow: domain produces non-finite retained wavenumbers")
	}
	return plan, nil
}

// flowFinite excludes both infinities and NaN.
func flowFinite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// flowRealValuesError identifies the first non-finite component.
func flowRealValuesError(label string, values []float64) error {
	for index, value := range values {
		if !flowFinite(value) {
			return fmt.Errorf("flow: %s value %d is not finite: %g", label, index, value)
		}
	}
	return nil
}

// flowVelocityCopy makes both components independent of the source.
func flowVelocityCopy(velocity Velocity) Velocity {
	return Velocity{
		X: append([]float64(nil), velocity.X...),
		Y: append([]float64(nil), velocity.Y...),
	}
}

// flowMode maps a Fourier bin to its signed periodic integer mode.
func flowMode(index, size int) int {
	if index > size/2 {
		return index - size
	}
	return index
}

// flowRetained applies the rectangular two-thirds cutoff on one axis.
func flowRetained(index, size int) bool {
	mode := flowMode(index, size)
	if mode < 0 {
		mode = -mode
	}
	return mode <= size/3
}

// flowMaxWavenumbers gives the largest retained physical wavenumbers.
func flowMaxWavenumbers(config Config) (float64, float64) {
	maxX := 2 * math.Pi * float64(config.Shape.Width/3) / config.WidthMetres
	maxY := 2 * math.Pi * float64(config.Shape.Height/3) / config.HeightMetres
	return maxX, maxY
}

// flowWavenumber assigns physical derivatives with zero Nyquist derivative.
func flowWavenumber(config Config, x, y int) (float64, float64) {
	modeX, modeY := flowMode(x, config.Shape.Width), flowMode(y, config.Shape.Height)
	// A real-valued Nyquist component has no independent conjugate partner.
	if x == config.Shape.Width/2 {
		modeX = 0
	}
	if y == config.Shape.Height/2 {
		modeY = 0
	}
	return 2 * math.Pi * float64(modeX) / config.WidthMetres,
		2 * math.Pi * float64(modeY) / config.HeightMetres
}

// flowComplexVelocity independently transforms both real velocity components.
func flowComplexVelocity(plan *spectral.Plan, velocity Velocity) ([]complex128, []complex128) {
	return flowForwardReal(plan, velocity.X), flowForwardReal(plan, velocity.Y)
}

// flowForwardReal is the spectrum of one real component. A component whose
// spectrum passes the largest float64 has non-finite values in it.
func flowForwardReal(plan *spectral.Plan, values []float64) []complex128 {
	complexValues := make([]complex128, len(values))
	for index, value := range values {
		complexValues[index] = complex(value, 0)
	}
	return plan.Forward(complexValues)
}

// flowProject removes longitudinal and unresolved velocity modes.
func flowProject(plan *spectral.Plan, config Config, velocity Velocity) Velocity {
	uHat, vHat := flowComplexVelocity(plan, velocity)
	flowProjectSpectra(config, uHat, vHat)
	return Velocity{X: flowInverseReal(plan, uHat), Y: flowInverseReal(plan, vHat)}
}

// flowProjectSpectra applies the Leray projector and cutoff in place.
func flowProjectSpectra(config Config, u, v []complex128) {
	width, height := config.Shape.Width, config.Shape.Height
	for y := range height {
		for x := range width {
			index := y*width + x
			if !flowRetained(x, width) || !flowRetained(y, height) {
				u[index], v[index] = 0, 0
				continue
			}
			kx, ky := flowWavenumber(config, x, y)
			k2 := kx*kx + ky*ky
			if k2 == 0 {
				continue
			}
			longitudinal := (complex(kx, 0)*u[index] + complex(ky, 0)*v[index]) / complex(k2, 0)
			u[index] -= complex(kx, 0) * longitudinal
			v[index] -= complex(ky, 0) * longitudinal
		}
	}
}

// flowInverseReal takes the real component of an inverse.
func flowInverseReal(plan *spectral.Plan, values []complex128) []float64 {
	transformed := plan.Inverse(values)
	realValues := make([]float64, len(transformed))
	for index, value := range transformed {
		realValues[index] = real(value)
	}
	return realValues
}

// flowRHS forms projected rotational acceleration and viscous diffusion.
func flowRHS(plan *spectral.Plan, config Config, velocity Velocity) Velocity {
	uHat, vHat := flowComplexVelocity(plan, velocity)
	cells := plan.Cells()
	omegaHat := make([]complex128, cells)
	for y := range config.Shape.Height {
		for x := range config.Shape.Width {
			index := y*config.Shape.Width + x
			if !flowRetained(x, config.Shape.Width) ||
				!flowRetained(y, config.Shape.Height) {
				uHat[index], vHat[index] = 0, 0
				continue
			}
			kx, ky := flowWavenumber(config, x, y)
			omegaHat[index] = complex(0, kx)*vHat[index] -
				complex(0, ky)*uHat[index]
		}
	}
	omega := flowInverseReal(plan, omegaHat)
	nonlinearU := make([]float64, cells)
	nonlinearV := make([]float64, cells)
	for index := range omega {
		nonlinearU[index] = velocity.Y[index] * omega[index]
		nonlinearV[index] = -velocity.X[index] * omega[index]
	}
	nonlinearUHat := flowForwardReal(plan, nonlinearU)
	nonlinearVHat := flowForwardReal(plan, nonlinearV)
	for y := range config.Shape.Height {
		for x := range config.Shape.Width {
			index := y*config.Shape.Width + x
			if !flowRetained(x, config.Shape.Width) ||
				!flowRetained(y, config.Shape.Height) {
				nonlinearUHat[index], nonlinearVHat[index] = 0, 0
				continue
			}
			kx, ky := flowWavenumber(config, x, y)
			k2 := kx*kx + ky*ky
			nonlinearUHat[index] -= complex(config.Viscosity*k2, 0) * uHat[index]
			nonlinearVHat[index] -= complex(config.Viscosity*k2, 0) * vHat[index]
		}
	}
	// Periodic momentum is conserved, so roundoff in the product's mean
	// must not turn into a change of the spatially uniform velocity.
	nonlinearUHat[0], nonlinearVHat[0] = 0, 0
	flowProjectSpectra(config, nonlinearUHat, nonlinearVHat)
	return Velocity{X: flowInverseReal(plan, nonlinearUHat), Y: flowInverseReal(plan, nonlinearVHat)}
}

// flowStage builds and projects one intermediate RK state. The step guard
// bounds the step by the speed, so the slope's share of it cannot carry a
// finite state out of range.
func flowStage(plan *spectral.Plan, config Config, base, derivative Velocity, scale float64) Velocity {
	stage := Velocity{X: make([]float64, len(base.X)), Y: make([]float64, len(base.Y))}
	for index := range stage.X {
		stage.X[index] = base.X[index] + scale*derivative.X[index]
		stage.Y[index] = base.Y[index] + scale*derivative.Y[index]
	}
	return flowProject(plan, config, stage)
}

// flowGuard checks the picked advective and viscous step bound.
func flowGuard(config Config, velocity Velocity, seconds float64) error {
	maxU, maxV := 0.0, 0.0
	for index := range velocity.X {
		maxU = math.Max(maxU, math.Abs(velocity.X[index]))
		maxV = math.Max(maxV, math.Abs(velocity.Y[index]))
	}
	kx, ky := flowMaxWavenumbers(config)
	measure := seconds * (maxU*kx + maxV*ky +
		config.Viscosity*(kx*kx+ky*ky))
	if !flowFinite(measure) || measure > 0.5 {
		return fmt.Errorf("flow: step guard %g exceeds picked limit 0.5", measure)
	}
	return nil
}

// flowDiagnostics is the measure of a velocity that enters from outside,
// refused if its energy or its divergence norm is not finite.
func flowDiagnostics(plan *spectral.Plan, config Config, velocity Velocity, time float64) (Diagnostics, error) {
	diagnostics := flowMeasure(plan, config, velocity, time)
	if !flowFinite(diagnostics.KineticEnergy) {
		return Diagnostics{}, fmt.Errorf("kinetic energy is not finite")
	}
	if !flowFinite(diagnostics.DivergenceL2) {
		return Diagnostics{}, fmt.Errorf("divergence norm is not finite")
	}
	return diagnostics, nil
}

// flowMeasure measures energy and spectral divergence. Either is not
// finite when the velocity's squares or its spectrum pass the largest
// float64.
func flowMeasure(plan *spectral.Plan, config Config, velocity Velocity, time float64) Diagnostics {
	var energy float64
	for index := range velocity.X {
		u, v := velocity.X[index], velocity.Y[index]
		energy += 0.5 * (u*u + v*v)
	}
	energy /= float64(len(velocity.X))
	uHat, vHat := flowComplexVelocity(plan, velocity)
	divergenceHat := make([]complex128, len(uHat))
	for y := range config.Shape.Height {
		for x := range config.Shape.Width {
			index := y*config.Shape.Width + x
			kx, ky := flowWavenumber(config, x, y)
			divergenceHat[index] = complex(0, kx)*uHat[index] +
				complex(0, ky)*vHat[index]
		}
	}
	var square float64
	for _, value := range plan.Inverse(divergenceHat) {
		magnitude := cmplx.Abs(value)
		square += magnitude * magnitude
	}
	return Diagnostics{
		TimeSeconds:   time,
		DivergenceL2:  math.Sqrt(square / float64(len(divergenceHat))),
		KineticEnergy: energy,
	}
}
