package spectral

import (
	"math"
	"math/cmplx"
	"math/rand/v2"
	"testing"
)

// lineClose is how far a row's transform may be from the grid's: rounding
// over ten joins of numbers near one.
const lineClose = 1e-12

// scattered is a row of numbers drawn from a seed, for a transform to take.
func scattered(count int, seed uint64) []complex128 {
	source := rand.New(rand.NewPCG(seed, seed))
	values := make([]complex128, count)
	for index := range values {
		values[index] = complex(source.NormFloat64(), source.NormFloat64())
	}
	return values
}

// furthest is the most any value of one row differs from another's.
func furthest(one, other []complex128) float64 {
	var most float64
	for index := range one {
		most = math.Max(most, cmplx.Abs(one[index]-other[index]))
	}
	return most
}

// TestLineTransformsARowAsAPlanDoes
//
//	tests: NewLine, Line.Forward, Line.Inverse
//	behaviour: a row alone transforms as it does in a grid of two equal rows
//	anti-test of: TestLineRefusesALengthThatIsNoPowerOfTwo
//	added: 2026-12-23
//
// A grid whose second row is nothing has, after both axes, its first row's
// transform in both rows, so the line can be set beside the plan.
func TestLineTransformsARowAsAPlanDoes(t *testing.T) {
	const count = 64
	row := scattered(count, 3)
	line, err := NewLine(count)
	if err != nil {
		t.Fatal(err)
	}
	if line.Count() != count {
		t.Fatalf("a line of %d says it is of %d", count, line.Count())
	}
	grid := append(append([]complex128(nil), row...),
		make([]complex128, count)...)
	want, err := Forward(Shape{Width: count, Height: 2, MaxCells: 2 * count},
		grid)
	if err != nil {
		t.Fatal(err)
	}
	made := append([]complex128(nil), row...)
	line.Forward(made)
	if off := furthest(made, want[:count]); off > lineClose {
		t.Fatalf("the row's transform is %g from the grid's", off)
	}
	line.Inverse(made)
	if off := furthest(made, row); off > lineClose {
		t.Fatalf("there and back leaves the row %g off", off)
	}
}

// TestLineRefusesALengthThatIsNoPowerOfTwo
//
//	tests: NewLine
//	behaviour: a length that is not a power of two of at least two is refused
//	anti-test of: TestLineTransformsARowAsAPlanDoes
//	added: 2026-12-23
func TestLineRefusesALengthThatIsNoPowerOfTwo(t *testing.T) {
	for _, count := range []int{-4, 0, 1, 3, 48} {
		if line, err := NewLine(count); err == nil {
			t.Errorf("a line of %d was made: %d", count, line.Count())
		}
	}
}
