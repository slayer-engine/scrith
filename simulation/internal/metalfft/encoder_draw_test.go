//go:build draw && darwin

package metalfft

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// the fixture grid: wide and short, so the row and column passes differ
var fixtureShape = Shape{Width: 8, Height: 4, MaxCells: 32}

// fixtureCells is the cells of fixtureShape.
const fixtureCells = 32

// tolerance is how far a float32 transform may sit from the exact one.
const tolerance = 1e-4

// fixture is a session holding the kernels, its encoder and three buffers.
type fixture struct {
	session             *metal.Session
	encoder             *Encoder
	input, output, work metal.Buffer
}

// newFixture opens a session with the transform's kernels, or skips.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	session, err := metal.OpenSession(Source(), Kernels()...)
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(session.Close)
	encoder, err := New(session, fixtureShape)
	if err != nil {
		t.Fatal(err)
	}
	made := &fixture{session: session, encoder: encoder}
	for _, buffer := range []*metal.Buffer{&made.input, &made.output,
		&made.work} {
		if *buffer, err = session.Buffer(2 * fixtureCells); err != nil {
			t.Fatal(err)
		}
	}
	return made
}

// TestAForwardTransformOfAnImpulseIsFlat
//
//	tests: Encoder.Append
//	behaviour: the forward transform of a unit impulse at the origin is one in every cell, rows and columns both
//	added: 2026-12-10
func TestAForwardTransformOfAnImpulseIsFlat(t *testing.T) {
	made := newFixture(t)
	made.input.Numbers()[0] = 1
	result, err := made.encoder.Append(made.input, made.output, made.work, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.session.Commit(); err != nil {
		t.Fatal(err)
	}
	for cell := range fixtureCells {
		across, up := result.Numbers()[2*cell], result.Numbers()[2*cell+1]
		if math.Abs(float64(across)-1) > tolerance ||
			math.Abs(float64(up)) > tolerance {
			t.Fatalf("cell %d is %v+%vi, want 1", cell, across, up)
		}
	}
}

// TestAnInverseTransformUndoesTheForward
//
//	tests: Encoder.Append
//	behaviour: the inverse, scaled by the cell count, gives back what the forward took
//	added: 2026-12-10
func TestAnInverseTransformUndoesTheForward(t *testing.T) {
	want, back := transformedTwice(t, true)
	for index, value := range back {
		if math.Abs(float64(value-want[index])) > tolerance {
			t.Fatalf("number %d came back %v, want %v", index, value,
				want[index])
		}
	}
}

// TestAForwardTransformTwiceDoesNotUndoItself
//
//	tests: Encoder.Append
//	behaviour: the forward transform taken again, in place of the inverse, does not give back what it took
//	anti-test of: TestAnInverseTransformUndoesTheForward
//	added: 2026-12-10
func TestAForwardTransformTwiceDoesNotUndoItself(t *testing.T) {
	want, back := transformedTwice(t, false)
	for index, value := range back {
		if math.Abs(float64(value-want[index])) > tolerance {
			return
		}
	}
	t.Fatal("the forward transform taken twice gave back its input")
}

// transformedTwice fills the input with a signal that is not symmetric,
// takes the forward transform, then a second transform in the direction
// asked, and returns the signal and what came out of the second.
func transformedTwice(t *testing.T, inverse bool) (want, back []float32) {
	t.Helper()
	made := newFixture(t)
	numbers := made.input.Numbers()
	for index := range numbers {
		numbers[index] = float32(index%7) - 3
	}
	want = append([]float32(nil), numbers...)
	forward, err := made.encoder.Append(made.input, made.output, made.work, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.session.Commit(); err != nil {
		t.Fatal(err)
	}
	spare := made.output
	if sameBuffer(forward, made.output) {
		spare = made.work
	}
	again, err := made.encoder.Append(forward, made.input, spare, inverse)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.session.Commit(); err != nil {
		t.Fatal(err)
	}
	return want, again.Numbers()
}

// TestAnEncoderRefusesWhatItCannotUse
//
//	tests: New, Encoder.Append
//	behaviour: a bad shape, no session or encoder, a wrongly sized buffer or an aliased scratch is refused
//	anti-test of: TestAForwardTransformOfAnImpulseIsFlat
//	added: 2026-12-10
//
// An aliased scratch is one that is the input or the output. Every refusal
// comes before any dispatch.
func TestAnEncoderRefusesWhatItCannotUse(t *testing.T) {
	made := newFixture(t)
	if _, err := New(made.session, Shape{Width: 3, Height: 4, MaxCells: 12}); err == nil {
		t.Error("a shape of width 3 was planned")
	}
	if _, err := New(nil, fixtureShape); err == nil ||
		!strings.Contains(err.Error(), "needs a session") {
		t.Errorf("an encoder with no session: %v", err)
	}
	short, err := made.session.Buffer(2)
	if err != nil {
		t.Fatal(err)
	}
	var none *Encoder
	for _, each := range []struct {
		name                string
		encoder             *Encoder
		input, output, work metal.Buffer
		want                string
	}{
		{"no encoder", none, made.input, made.output, made.work, "no live encoder"},
		{"short input", made.encoder, short, made.output, made.work, "components"},
		{"scratch is the output", made.encoder, made.input, made.output,
			made.output, "scratch must differ"},
		{"scratch is the input", made.encoder, made.input, made.output,
			made.input, "scratch must differ"},
	} {
		_, err := each.encoder.Append(each.input, each.output, each.work, false)
		if err == nil || !strings.Contains(err.Error(), each.want) {
			t.Errorf("%s: got %v, want %q", each.name, err, each.want)
		}
	}
}

// TestADispatchThatFailsIsRememberedAndRefusesTheNext
//
//	tests: Encoder.Append, Encoder.queue
//	behaviour: an encoder over a session without the kernels fails its first append, and says so again on the next
//	anti-test of: TestAForwardTransformOfAnImpulseIsFlat
//	added: 2026-12-10
func TestADispatchThatFailsIsRememberedAndRefusesTheNext(t *testing.T) {
	made := newFixture(t)
	bare, err := metal.OpenSession(`#include <metal_stdlib>
kernel void idle(device float *out [[buffer(0)]]) {}`, "idle")
	requireDevice(t, err)
	defer bare.Close()
	encoder, err := New(bare, fixtureShape)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encoder.Append(made.input, made.output, made.work, false); err == nil ||
		!strings.Contains(err.Error(), "dispatch "+permutationKernel) {
		t.Fatalf("a dispatch of an absent kernel gave %v", err)
	}
	if _, err := encoder.Append(made.input, made.output, made.work, false); err == nil ||
		!strings.Contains(err.Error(), "failed earlier") {
		t.Errorf("the encoder after its failure gave %v", err)
	}
}

// requireDevice skips for a missing device and fails any other error.
func requireDevice(t *testing.T, err error) {
	t.Helper()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
}
