package embers

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/celestial/measure"
)

// TestEmitterLimitsAcceptTheirEndpoints
//
//	tests: New
//	behaviour: a rate under one, the largest rate, the largest live budget and a constant temperature are taken
//	added: 2026-11-09
func TestEmitterLimitsAcceptTheirEndpoints(t *testing.T) {
	for _, example := range []struct {
		name string
		rate float64
		life time.Duration
	}{
		{"sub-unit rate", .5, time.Second},
		{"maximum rate", 1e6, time.Millisecond},
		{"maximum live budget", 8190, time.Second},
	} {
		t.Run(example.name, func(t *testing.T) {
			spec := fixture()
			spec.Rate, spec.Life = example.rate, example.life
			if _, err := New(spec); err != nil {
				t.Fatalf("rate %.18g life %s: %v", spec.Rate, spec.Life, err)
			}
		})
	}
	spec := fixture()
	spec.Hot = spec.Cool
	if _, err := New(spec); err != nil {
		t.Fatalf("constant-temperature particle refused: %v", err)
	}
}

// TestEmitterLimitsRefuseTheNextValue
//
//	tests: New
//	behaviour: the next rate past the largest, and half a particle past the live budget, are refused
//	anti-test of: TestEmitterLimitsAcceptTheirEndpoints
//	added: 2026-11-09
func TestEmitterLimitsRefuseTheNextValue(t *testing.T) {
	for _, example := range []struct {
		name string
		rate float64
		life time.Duration
	}{
		{"past maximum rate", math.Nextafter(1e6, math.Inf(1)), time.Millisecond},
		{"one past live budget", 8190.5, time.Second},
	} {
		t.Run(example.name, func(t *testing.T) {
			spec := fixture()
			spec.Rate, spec.Life = example.rate, example.life
			if _, err := New(spec); err == nil {
				t.Fatalf("rate %.18g life %s was taken", spec.Rate, spec.Life)
			}
		})
	}
}

// TestAConstantTemperatureFirebrandKeepsItsHeat
//
//	tests: emitter.particle
//	behaviour: with hot equal to cool a firebrand has the same heat at birth and near its end
//	anti-test of: TestFirebrandsRetainTheirIdentityRadiusAndAuthoredCoolingLine
//	added: 2026-12-10
func TestAConstantTemperatureFirebrandKeepsItsHeat(t *testing.T) {
	spec := fixture()
	spec.Hot = spec.Cool
	source, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	for _, age := range []time.Duration{0, time.Second, 2900 * time.Millisecond} {
		if got := source.particle(5, age).Heat().InKelvin(); got != spec.Cool.InKelvin() {
			t.Errorf("at %s heat %g K, want %g", age, got, spec.Cool.InKelvin())
		}
	}
}

// TestFirebrandsRetainTheirIdentityRadiusAndAuthoredCoolingLine
//
//	tests: emitter.particle
//	behaviour: a firebrand keeps its ID, age and radius, and cools in a straight line from hot to cool
//	added: 2026-11-09
func TestFirebrandsRetainTheirIdentityRadiusAndAuthoredCoolingLine(t *testing.T) {
	source, err := New(fixture())
	if err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		age    time.Duration
		kelvin float64
	}{
		{0, 1400}, {750 * time.Millisecond, 1225}, {1500 * time.Millisecond, 1050}, {2250 * time.Millisecond, 875},
	} {
		particle := source.particle(5, sample.age)
		if particle.ID() != 5 || particle.Age() != sample.age || particle.Radius() != measure.Metres(.02) {
			t.Fatal("particle lost identity, time or physical radius")
		}
		if got := particle.Heat().InKelvin(); !(math.Abs(got-sample.kelvin) <= 1e-10) {
			t.Fatalf("at %s heat %g K, authored linear value %g K", sample.age, got, sample.kelvin)
		}
	}
}

// TestAZeroDiskReleasesEveryFirebrandOnTheAxis
//
//	tests: emitter.particle
//	behaviour: with a disk of no width every firebrand is born at the axis, at the release height
//	anti-test of: TestReleasePositionsFillTheDiskWithoutAnAngularBias
//	added: 2026-12-10
func TestAZeroDiskReleasesEveryFirebrandOnTheAxis(t *testing.T) {
	spec := fixture()
	spec.Disk = measure.Metres(0)
	source, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	for id := range int64(64) {
		if p := source.particle(id, 0).Position(); p.X != 0 || p.Z != 0 || p.Y != spec.Height.InMetres() {
			t.Fatalf("birth %d at %v, off the axis", id, p)
		}
	}
}

// TestReleasePositionsFillTheDiskWithoutAnAngularBias
//
//	tests: emitter.particle
//	behaviour: births over a disk have no mean off centre and the radial moments of a uniform disk
//	added: 2026-11-09
func TestReleasePositionsFillTheDiskWithoutAnAngularBias(t *testing.T) {
	spec := fixture()
	source, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	const count = 2048
	radius := spec.Disk.InMetres()
	meanX, meanZ, meanSquared, meanFourth := 0.0, 0.0, 0.0, 0.0
	for id := range int64(count) {
		p := source.particle(id, 0).Position()
		if p.Y != spec.Height.InMetres() {
			t.Fatal("birth height changed")
		}
		squared := (p.X*p.X + p.Z*p.Z) / (radius * radius)
		if !(squared >= 0 && squared <= 1) {
			t.Fatalf("birth outside disk: %v", p)
		}
		meanX += p.X / radius
		meanZ += p.Z / radius
		meanSquared += squared
		meanFourth += squared * squared
	}
	// Uniform disk area makes squared radius uniform on [0,1].
	if !(math.Abs(meanX/count) <= .05) || !(math.Abs(meanZ/count) <= .05) ||
		!(math.Abs(meanSquared/count-.5) <= .03) || !(math.Abs(meanFourth/count-1.0/3) <= .03) {
		t.Fatalf("release disk bias: means %g,%g radial moments %g,%g", meanX/count, meanZ/count, meanSquared/count, meanFourth/count)
	}
}
