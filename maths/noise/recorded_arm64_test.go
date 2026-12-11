//go:build arm64

package noise_test

import (
	"math"
	"testing"
)

// TestTheNoiseIsTheRecorded
//
//	tests: Gradient, Fractal
//	behaviour: the Gradient and Fractal rows of recorded.csv are held bit for bit, as recorded on arm64
//	added: 2026-11-20
//
// On arm64 the multiplies and adds fuse.
func TestTheNoiseIsTheRecorded(test *testing.T) {
	holdToRecorded(test, recordedRows(test, true))
}

// TestAWrongOctaveRiseMovesTheRecordedFractals
//
//	tests: Fractal
//	behaviour: with octaves finer by a hair more than the rise the reference fractal is not the recorded number
//	anti-test of: TestTheNoiseIsTheRecorded
//	added: 2026-11-20
//
// With the rise it is the recorded number.
func TestAWrongOctaveRiseMovesTheRecordedFractals(test *testing.T) {
	wrong := octaveRise + picked(test, "rise-error")
	counted := nought
	for _, row := range recordedRows(test, true) {
		if row["call"] != "Fractal" {
			continue
		}
		counted++
		seeded, at := seed(test, row, "seed"), place{float(test, row, "a"),
			float(test, row, "b"), float(test, row, "c")}
		octaves, recorded := int(whole(test, row, "octaves")),
			bits(test, row, "want")
		right := math.Float64bits(fractalRising(octaveRise, seeded, at.x, at.y,
			at.z, octaves))
		if right != recorded {
			test.Errorf("%s: the reference fractal is %#016x, recorded is %s",
				row["name"], right, row["want"])
		}
		moved := math.Float64bits(fractalRising(wrong, seeded, at.x, at.y,
			at.z, octaves))
		if moved == recorded {
			test.Errorf("%s: a wrong rise still gives the recorded number",
				row["name"])
		}
	}
	if counted == nought {
		test.Fatal("no Fractal rows were tried")
	}
}
