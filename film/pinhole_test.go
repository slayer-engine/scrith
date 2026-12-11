package film_test

import (
	"github.com/slayer-engine/scrith/film"
	"math"
	"testing"
)

// zeroAngle is defined as no field of view.
const zeroAngle = 0

// unitAngle is defined as one radian, also the positive infinity sign.
const unitAngle = 1

// TestPinholeOfKeepsTheRequestedFieldOfView
//
//	tests: PinholeOf
//	behaviour: a pinhole is made with exactly the field of view asked for, and a square pixel
//	added: 2026-11-09
func TestPinholeOfKeepsTheRequestedFieldOfView(test *testing.T) {
	sensor, err := film.PinholeOf(unitAngle)
	if err != nil {
		test.Fatal(err)
	}
	if sensor.Wide != unitAngle || sensor.Pixel != zeroAngle {
		test.Fatalf("changed the requested pinhole: %+v", sensor)
	}
}

// TestPinholeOfRefusesInvalidAngles
//
//	tests: PinholeOf
//	behaviour: a field of nought, below nought, a half turn, endless either way or no number is refused
//	anti-test of: TestPinholeOfKeepsTheRequestedFieldOfView
//	added: 2026-11-09
func TestPinholeOfRefusesInvalidAngles(test *testing.T) {
	for _, angle := range []float64{zeroAngle, -unitAngle, math.Pi,
		math.Inf(unitAngle), math.Inf(-unitAngle), math.NaN()} {
		sensor, err := film.PinholeOf(angle)
		if err == nil || sensor != nil {
			test.Fatalf("accepted angle %g", angle)
		}
	}
}
