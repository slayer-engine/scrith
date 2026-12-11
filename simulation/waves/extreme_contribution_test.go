package waves

import (
	"math"
	"math/cmplx"
	"slices"
	"testing"
)

// extremeCase is a uniform field of one displacement and one rate, evolved
// by one frequency for one time, whose one component of interest has a value
// that is finite and nonzero though the coefficient that makes it is not.
type extremeCase struct {
	name         string
	displacement float64
	rate         float64
	frequency    float64
	seconds      float64
	// want is the expected component, and ofValue says it is the value, not
	// the rate.
	want    float64
	ofValue bool
	// subnormalPhase says the phase must be a nonzero subnormal number.
	subnormalPhase bool
}

// extremeCases builds the four cases from float64 variables, so each want
// is formed by the same rounded steps a reader would write by hand.
func extremeCases() []extremeCase {
	acceleration := extremeCase{name: "a finite displacement scales an underflowed acceleration coefficient",
		displacement: 1e306, frequency: 1e-200, seconds: 1}
	acceleration.want = -(acceleration.displacement * acceleration.frequency) *
		math.Sin(acceleration.frequency*acceleration.seconds)

	underflow := extremeCase{name: "a phase that rounds to zero keeps its rate contribution",
		displacement: 1e306, frequency: 1e-200, seconds: 1e-200}
	underflow.want = -((underflow.displacement * underflow.frequency) * underflow.frequency) * underflow.seconds

	subnormal := extremeCase{name: "a nonzero subnormal phase scales the acceleration accurately",
		displacement: 1e290, frequency: 100000000.5, seconds: math.SmallestNonzeroFloat64,
		subnormalPhase: true}
	subnormal.want = -((subnormal.displacement * subnormal.seconds) * subnormal.frequency) * subnormal.frequency

	drift := extremeCase{name: "a finite rate scales an underflowed drift coefficient",
		rate: 1e306, frequency: 1e308, ofValue: true}
	drift.seconds = math.Pi / drift.frequency
	drift.want = (drift.rate / drift.frequency) * math.Sin(drift.frequency*drift.seconds)
	return []extremeCase{acceleration, underflow, subnormal, drift}
}

// TestWaveRetainsTinyContributions
//
//	tests: Field.At
//	behaviour: a finite nonzero result is kept when the acceleration, drift or phase making it underflows
//	added: 2026-12-09
//
// A finite displacement or rate can scale a coefficient that has underflowed,
// or a phase that has, back into a representable result.
func TestWaveRetainsTinyContributions(t *testing.T) {
	for _, each := range extremeCases() {
		t.Run(each.name, func(t *testing.T) {
			initial := State{Value: make([]complex128, 32), Rate: make([]complex128, 32)}
			frequency := make([]float64, 32)
			for i := range initial.Value {
				initial.Value[i] = complex(each.displacement, 0)
				initial.Rate[i] = complex(each.rate, 0)
				frequency[i] = each.frequency
			}
			phase := each.frequency * each.seconds
			if each.subnormalPhase && (phase == 0 || math.Abs(phase) >= 0x1p-1022) {
				t.Fatalf("test phase is %g, want nonzero subnormal", phase)
			}
			if each.want == 0 || math.IsNaN(each.want) || math.IsInf(each.want, 0) {
				t.Fatalf("expected result is not finite and nonzero: %g", each.want)
			}
			field := openWave(t, frequency, initial)
			got, err := field.At(each.seconds)
			if err != nil {
				t.Fatal(err)
			}
			samples := got.Rate
			if each.ofValue {
				samples = got.Value
			}
			for i, sample := range samples {
				if math.IsNaN(real(sample)) || math.IsInf(real(sample), 0) ||
					math.IsNaN(imag(sample)) || math.IsInf(imag(sample), 0) {
					t.Fatalf("sample %d is non-finite: %v", i, sample)
				}
				relativeError := cmplx.Abs(sample-complex(each.want, 0)) / math.Abs(each.want)
				if relativeError > 2e-11 {
					t.Fatalf("sample %d is %v, want %g (relative error %g)", i, sample, each.want, relativeError)
				}
			}
			zero, err := field.At(0)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(zero.Value, initial.Value) || !slices.Equal(zero.Rate, initial.Rate) {
				t.Fatal("query changed the stored initial state")
			}
		})
	}
}

// TestWaveContributionBeyondAnyFloatIsNought
//
//	tests: Field.At
//	behaviour: an acceleration of 1e-400 is held as exactly nought, where a displacement of 1e306 keeps its 1e-94
//	anti-test of: TestWaveRetainsTinyContributions
//	added: 2026-12-10
//
// Nought, not a number made up from what was lost on the way.
func TestWaveContributionBeyondAnyFloatIsNought(t *testing.T) {
	initial := State{Value: make([]complex128, 32), Rate: make([]complex128, 32)}
	frequency := make([]float64, 32)
	for i := range initial.Value {
		initial.Value[i] = 1
		frequency[i] = 1e-200
	}
	got, err := openWave(t, frequency, initial).At(1)
	if err != nil {
		t.Fatal(err)
	}
	for i, rate := range got.Rate {
		if rate != 0 {
			t.Fatalf("rate %d is %v, want exactly nought", i, rate)
		}
	}
}
