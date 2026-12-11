package metalfft

import (
	"math"
	"math/bits"
	"strings"
	"testing"
)

// TestCellsCountsAValidShape
//
//	tests: Shape.Cells
//	behaviour: a power-of-two shape within its budget has width times height cells
//	added: 2026-12-10
func TestCellsCountsAValidShape(t *testing.T) {
	for _, shape := range []Shape{{8, 4, 32}, {2, 2, 100}, {4, 2, 8}} {
		cells, err := shape.Cells()
		if err != nil || cells != shape.Width*shape.Height {
			t.Errorf("%+v gave %d, %v", shape, cells, err)
		}
	}
}

// TestCellsRefusesAShapeItCannotPlan
//
//	tests: Shape.Cells
//	behaviour: a bad side, no budget, an int overflow, a budget overrun or too many cells is refused
//	anti-test of: TestCellsCountsAValidShape
//	added: 2026-12-10
//
// A bad side is one that is no power of two or under 2. Too many cells is a
// count past the device's index range.
func TestCellsRefusesAShapeItCannotPlan(t *testing.T) {
	overflowing := 1 << (bits.UintSize - 2)
	pastIndexes := maximumDimension + 1
	for _, each := range []struct {
		name  string
		shape Shape
		want  string
	}{
		{"width not a power of two", Shape{6, 4, 100}, "powers of two"},
		{"width of one", Shape{1, 4, 100}, "powers of two"},
		{"height of nought", Shape{4, 0, 100}, "powers of two"},
		{"no budget", Shape{4, 4, 0}, "must be positive"},
		{"overflowing count", Shape{overflowing, 4, math.MaxInt},
			"overflows int"},
		{"over budget", Shape{8, 4, 31}, "exceed budget"},
		{"past the device's indexes", Shape{pastIndexes, 2, math.MaxInt},
			"device index"},
		{"too many cells for 32 bits", Shape{1 << 30, 4, math.MaxInt},
			"device index"},
	} {
		if _, err := each.shape.Cells(); err == nil ||
			!strings.Contains(err.Error(), each.want) {
			t.Errorf("%s: got %v, want %q", each.name, err, each.want)
		}
	}
}

// TestSourceHoldsEveryKernelTheListNames
//
//	tests: Source, Kernels
//	behaviour: the shader source defines each kernel Kernels lists
//	added: 2026-12-10
func TestSourceHoldsEveryKernelTheListNames(t *testing.T) {
	for _, name := range Kernels() {
		if !strings.Contains(Source(), "kernel void "+name) {
			t.Errorf("the source has no kernel %s", name)
		}
	}
}

// TestAKernelListChangedByItsCallerDoesNotChangeTheNext
//
//	tests: Kernels
//	behaviour: each call gives a fresh list, so what a caller does to one is not seen in the next
//	anti-test of: TestSourceHoldsEveryKernelTheListNames
//	added: 2026-12-10
func TestAKernelListChangedByItsCallerDoesNotChangeTheNext(t *testing.T) {
	first := Kernels()
	want := first[0]
	first[0] = "spoiled"
	if got := Kernels()[0]; got != want {
		t.Errorf("the next list starts %q, want %q", got, want)
	}
}
