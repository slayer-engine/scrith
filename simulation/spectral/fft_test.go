package spectral

import (
	"math"
	"math/cmplx"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

const cellBudget = 256

func shape(width, height int) Shape {
	return Shape{Width: width, Height: height, MaxCells: cellBudget}
}

func direct(values []complex128, grid Shape, inverse bool) []complex128 {
	result := make([]complex128, len(values))
	sign := -1.0
	if inverse {
		sign = 1
	}
	for ky := range grid.Height {
		for kx := range grid.Width {
			var sum complex128
			for y := range grid.Height {
				for x := range grid.Width {
					turns := float64(kx*x)/float64(grid.Width) +
						float64(ky*y)/float64(grid.Height)
					angle := sign * 2 * math.Pi * turns
					sum += values[y*grid.Width+x] * cmplx.Exp(complex(0, angle))
				}
			}
			if inverse {
				sum /= complex(float64(grid.Width*grid.Height), 0)
			}
			result[ky*grid.Width+kx] = sum
		}
	}
	return result
}

func checkComplexes(test *testing.T, got, want []complex128, tolerance float64) {
	test.Helper()
	if len(got) != len(want) {
		test.Fatalf("got %d values, want %d", len(got), len(want))
	}
	for index := range want {
		if !finite(real(got[index])) || !finite(imag(got[index])) {
			test.Errorf("value %d is non-finite: %v", index, got[index])
			continue
		}
		limit := tolerance * math.Max(1, cmplx.Abs(want[index]))
		if difference := cmplx.Abs(got[index] - want[index]); difference > limit {
			test.Errorf("value %d is %v, want %v (difference %g, limit %g)",
				index, got[index], want[index], difference, limit)
		}
	}
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

func checkUnchanged(test *testing.T, before, after []complex128) {
	test.Helper()
	if len(before) != len(after) {
		test.Fatalf("input length changed from %d to %d", len(before), len(after))
	}
	for index := range before {
		if after[index] != before[index] {
			test.Errorf("input value %d changed from %v to %v",
				index, before[index], after[index])
		}
	}
}

// TestForwardMatchesDirectDFTForRectangles
//
//	tests: Forward
//	behaviour: the forward transform of four rectangles equals the defining double sum, input untouched
//	added: 2026-12-09
func TestForwardMatchesDirectDFTForRectangles(test *testing.T) {
	for _, grid := range []Shape{shape(2, 2), shape(4, 2), shape(2, 8), shape(8, 4)} {
		test.Run(strconv.Itoa(grid.Width)+"x"+strconv.Itoa(grid.Height),
			func(test *testing.T) {
				values := make([]complex128, grid.Width*grid.Height)
				for index := range values {
					sine := math.Sin(float64(index*3) + 0.25)
					cosine := math.Cos(float64(index*index) + 0.75)
					values[index] = complex(
						sine,
						cosine)
				}
				before := append([]complex128(nil), values...)
				got, err := Forward(grid, values)
				if err != nil {
					test.Fatal(err)
				}
				checkComplexes(test, got, direct(values, grid, false), 1e-11)
				checkUnchanged(test, before, values)
			})
	}
}

// TestInverseMatchesDirectDFTForRectangles
//
//	tests: Inverse
//	behaviour: the inverse transform of three rectangles equals the defining sum over the cell count
//	added: 2026-12-09
//
// The input is left untouched.
func TestInverseMatchesDirectDFTForRectangles(test *testing.T) {
	for _, grid := range []Shape{shape(2, 4), shape(8, 2), shape(4, 8)} {
		test.Run(strconv.Itoa(grid.Width)+"x"+strconv.Itoa(grid.Height),
			func(test *testing.T) {
				values := make([]complex128, grid.Width*grid.Height)
				for index := range values {
					cosine := math.Cos(float64(index) + 0.4)
					sine := math.Sin(float64(index*index) + 0.2)
					values[index] = complex(
						cosine,
						sine)
				}
				before := append([]complex128(nil), values...)
				got, err := Inverse(grid, values)
				if err != nil {
					test.Fatal(err)
				}
				checkComplexes(test, got, direct(values, grid, true), 1e-11)
				checkUnchanged(test, before, values)
			})
	}
}

// TestImpulseAndConstantHaveExpectedForwardTerms
//
//	tests: Forward
//	behaviour: an impulse transforms to ones in every bin and a constant to its cell count in the first bin alone
//	added: 2026-12-09
func TestImpulseAndConstantHaveExpectedForwardTerms(test *testing.T) {
	grid := shape(4, 2)
	impulse := make([]complex128, grid.Width*grid.Height)
	impulse[0] = 1
	got, err := Forward(grid, impulse)
	if err != nil {
		test.Fatal(err)
	}
	wantImpulse := make([]complex128, len(impulse))
	for index := range wantImpulse {
		wantImpulse[index] = 1
	}
	checkComplexes(test, got, wantImpulse, 1e-12)

	constant := make([]complex128, grid.Width*grid.Height)
	for index := range constant {
		constant[index] = complex(2, -3)
	}
	got, err = Forward(grid, constant)
	if err != nil {
		test.Fatal(err)
	}
	wantConstant := make([]complex128, len(constant))
	length := float64(len(constant))
	wantConstant[0] = complex(length*2,
		-length*3)
	checkComplexes(test, got, wantConstant, 1e-11)
}

// TestForwardFindsSingleFourierModeWithNegativeExponent
//
//	tests: Forward
//	behaviour: a positive-turning mode lands in its own bin with the cell count as its amplitude
//	added: 2026-12-09
func TestForwardFindsSingleFourierModeWithNegativeExponent(test *testing.T) {
	grid := shape(8, 4)
	const modeX, modeY = 3, 1
	values := make([]complex128, grid.Width*grid.Height)
	for y := range grid.Height {
		for x := range grid.Width {
			turns := float64(modeX*x)/float64(grid.Width) +
				float64(modeY*y)/float64(grid.Height)
			values[y*grid.Width+x] = cmplx.Exp(complex(0, 2*math.Pi*turns))
		}
	}
	got, err := Forward(grid, values)
	if err != nil {
		test.Fatal(err)
	}
	want := make([]complex128, len(values))
	length := float64(len(values))
	want[modeY*grid.Width+modeX] = complex(length, 0)
	checkComplexes(test, got, want, 1e-11)
}

// TestForwardInverseRoundTripAndParseval
//
//	tests: Forward, Inverse
//	behaviour: the inverse of the forward transform returns the input; the spectrum holds its power times cells
//	added: 2026-12-09
func TestForwardInverseRoundTripAndParseval(test *testing.T) {
	grid := shape(8, 4)
	values := make([]complex128, grid.Width*grid.Height)
	for index := range values {
		sine := math.Sin(float64(index) * 0.7)
		cosine := math.Cos(float64(index) * 0.31)
		values[index] = complex(sine,
			cosine)
	}
	forward, err := Forward(grid, values)
	if err != nil {
		test.Fatal(err)
	}
	back, err := Inverse(grid, forward)
	if err != nil {
		test.Fatal(err)
	}
	checkComplexes(test, back, values, 1e-11)

	var inputPower, spectrumPower float64
	for _, value := range values {
		inputPower += cmplx.Abs(value) * cmplx.Abs(value)
	}
	for _, value := range forward {
		spectrumPower += cmplx.Abs(value) * cmplx.Abs(value)
	}
	spectrumPower /= float64(len(values))
	if difference := math.Abs(inputPower - spectrumPower); difference > 1e-10*inputPower {
		test.Errorf("Parseval powers are %g and %g", inputPower, spectrumPower)
	}
}

// TestInverseOfAnotherShapeIsNotTheRoundTrip
//
//	tests: Forward, Inverse
//	behaviour: the inverse read as a 4 by 8 grid of the forward transform of an 8 by 4 grid is not the input
//	anti-test of: TestForwardInverseRoundTripAndParseval
//	added: 2026-12-10
func TestInverseOfAnotherShapeIsNotTheRoundTrip(test *testing.T) {
	grid := shape(8, 4)
	values := make([]complex128, grid.Width*grid.Height)
	for index := range values {
		values[index] = complex(math.Sin(float64(index)*0.7), math.Cos(float64(index)*0.31))
	}
	forward, err := Forward(grid, values)
	if err != nil {
		test.Fatal(err)
	}
	back, err := Inverse(shape(4, 8), forward)
	if err != nil {
		test.Fatal(err)
	}
	const separation = 1e-3
	for index := range values {
		if cmplx.Abs(back[index]-values[index]) > separation {
			return
		}
	}
	test.Fatal("a grid of another shape returned the input")
}

// TestTransformsRefuseInvalidShapesAndReturnNoResult
//
//	tests: Forward, Inverse
//	behaviour: a width or height not a power of two, a bad budget, a wrong length or an overflowing count: refused
//	anti-test of: TestForwardMatchesDirectDFTForRectangles
//	added: 2026-12-09
func TestTransformsRefuseInvalidShapesAndReturnNoResult(test *testing.T) {
	transformations := map[string]func(Shape, []complex128) ([]complex128, error){
		"forward": Forward,
		"inverse": Inverse,
	}
	invalid := []struct {
		name   string
		grid   Shape
		length int
	}{
		{"negative width", Shape{Width: -2, Height: 2, MaxCells: 8}, 0},
		{"zero width", Shape{Width: 0, Height: 2, MaxCells: 8}, 0},
		{"unit width", Shape{Width: 1, Height: 2, MaxCells: 8}, 2},
		{"non power width", Shape{Width: 3, Height: 2, MaxCells: 8}, 6},
		{"negative height", Shape{Width: 2, Height: -2, MaxCells: 8}, 0},
		{"zero height", Shape{Width: 2, Height: 0, MaxCells: 8}, 0},
		{"unit height", Shape{Width: 2, Height: 1, MaxCells: 8}, 2},
		{"non power height", Shape{Width: 2, Height: 3, MaxCells: 8}, 6},
		{"zero budget", Shape{Width: 2, Height: 2, MaxCells: 0}, 4},
		{"negative budget", Shape{Width: 2, Height: 2, MaxCells: -1}, 4},
		{"over budget", Shape{Width: 4, Height: 4, MaxCells: 15}, 16},
		{"short input", Shape{Width: 4, Height: 2, MaxCells: 8}, 7},
		{"long input", Shape{Width: 2, Height: 2, MaxCells: 8}, 5},
		{"cell count overflows int", Shape{
			Width: int(uint(1) << (strconv.IntSize - 2)), Height: 2,
			MaxCells: int(^uint(0) >> 1),
		}, 0},
	}
	for name, transform := range transformations {
		for _, each := range invalid {
			test.Run(name+"/"+each.name, func(test *testing.T) {
				values := make([]complex128, each.length)
				got, err := transform(each.grid, values)
				if err == nil || got != nil {
					test.Fatalf("got (%v, %v), want an error and nil result", got, err)
				}
			})
		}
	}
}

// TestCheckedShapeCountsTheCellsOfAValidShape
//
//	tests: checkedShape
//	behaviour: a power-of-two shape within its budget gives its width times height and no error
//	added: 2026-12-10
//
// The shape check Metal's open makes before it asks for a device, and the
// positive its refusals are held against.
func TestCheckedShapeCountsTheCellsOfAValidShape(test *testing.T) {
	for _, grid := range []Shape{
		{Width: 2, Height: 2, MaxCells: 4},
		{Width: 8, Height: 4, MaxCells: 32},
		{Width: 4, Height: 2, MaxCells: 100},
	} {
		cells, err := checkedShape(grid)
		if err != nil || cells != grid.Width*grid.Height {
			test.Errorf("checkedShape(%+v) gave (%d, %v)", grid, cells, err)
		}
	}
}

// TestTransformsRefuseNonFiniteComplexInputs
//
//	tests: Forward, Inverse
//	behaviour: a NaN or infinite part in any sample is refused by both transforms with no result
//	anti-test of: TestInverseMatchesDirectDFTForRectangles
//	added: 2026-12-09
func TestTransformsRefuseNonFiniteComplexInputs(test *testing.T) {
	transformations := map[string]func(Shape, []complex128) ([]complex128, error){
		"forward": Forward,
		"inverse": Inverse,
	}
	invalid := map[string]complex128{
		"nan real":               complex(math.NaN(), 0),
		"nan imaginary":          complex(0, math.NaN()),
		"positive inf real":      complex(math.Inf(1), 0),
		"negative inf imaginary": complex(0, math.Inf(-1)),
	}
	for name, transform := range transformations {
		for label, value := range invalid {
			test.Run(name+"/"+label, func(test *testing.T) {
				values := []complex128{0, 0, 0, value}
				got, err := transform(shape(2, 2), values)
				if err == nil || got != nil {
					test.Fatalf("got (%v, %v), want an error and nil result", got, err)
				}
			})
		}
	}
}

// TestForwardRefusesFiniteInputsThatOverflowTheResult
//
//	tests: Forward
//	behaviour: a constant of half the largest float64, whose sum does not fit, is refused with the input unchanged
//	anti-test of: TestImpulseAndConstantHaveExpectedForwardTerms
//	added: 2026-12-09
func TestForwardRefusesFiniteInputsThatOverflowTheResult(test *testing.T) {
	grid := shape(2, 2)
	halfMaximum := math.MaxFloat64 / 2
	values := []complex128{
		complex(halfMaximum, 0),
		complex(halfMaximum, 0),
		complex(halfMaximum, 0),
		complex(halfMaximum, 0),
	}
	before := append([]complex128(nil), values...)
	got, err := Forward(grid, values)
	if err == nil || got != nil {
		test.Fatalf("got (%v, %v), want an error and nil result", got, err)
	}
	checkUnchanged(test, before, values)
}

// TestForwardRefusesARowThatOverflowsBeforeAnyColumn
//
//	tests: Forward
//	behaviour: a row whose sum overflows is refused with no result, naming the row
//	anti-test of: TestForwardAcceptsRowsThatStayInRange
//	added: 2026-12-10
func TestForwardRefusesARowThatOverflowsBeforeAnyColumn(test *testing.T) {
	grid := shape(2, 2)
	large := 0.75 * math.MaxFloat64
	values := []complex128{complex(large, 0), complex(large, 0), 0, 0}
	got, err := Forward(grid, values)
	if err == nil || got != nil {
		test.Fatalf("got (%v, %v), want an error and nil result", got, err)
	}
	if !strings.Contains(err.Error(), "row 0") {
		test.Fatalf("error %q does not name row 0", err)
	}
}

// TestForwardAcceptsRowsThatStayInRange
//
//	tests: Forward
//	behaviour: rows whose sums stay in range are transformed to their exact sums
//	added: 2026-12-10
func TestForwardAcceptsRowsThatStayInRange(test *testing.T) {
	grid := shape(2, 2)
	large := 0.25 * math.MaxFloat64
	values := []complex128{complex(large, 0), complex(large, 0), 0, 0}
	got, err := Forward(grid, values)
	if err != nil || len(got) != 4 || real(got[0]) != 2*large {
		test.Fatalf("got (%v, %v), want a finite transform", got, err)
	}
}

// TestTransformsLeaveInputsUntouched
//
//	tests: Forward, Inverse
//	behaviour: neither transform changes the slice it was given
//	added: 2026-12-09
func TestTransformsLeaveInputsUntouched(test *testing.T) {
	grid := shape(4, 2)
	values := []complex128{1 + 2i, 3 - 4i, -2 + 5i, 7, 8i, -9, 2 - 3i, 4 + 6i}
	for name, transform := range map[string]func(Shape, []complex128) ([]complex128, error){
		"forward": Forward,
		"inverse": Inverse,
	} {
		test.Run(name, func(test *testing.T) {
			before := append([]complex128(nil), values...)
			if _, err := transform(grid, values); err != nil {
				test.Fatal(err)
			}
			checkUnchanged(test, before, values)
		})
	}
}

// TestTransformResultsDoNotAliasTheirInputs
//
//	tests: Forward, Inverse
//	behaviour: editing a transform's result leaves the input it came from as it was
//	anti-test of: TestTransformsLeaveInputsUntouched
//	added: 2026-12-09
func TestTransformResultsDoNotAliasTheirInputs(test *testing.T) {
	grid := shape(2, 2)
	for name, transform := range map[string]func(Shape, []complex128) ([]complex128, error){
		"forward": Forward,
		"inverse": Inverse,
	} {
		test.Run(name, func(test *testing.T) {
			input := []complex128{1, 2 + 3i, -4i, 5 - 6i}
			before := append([]complex128(nil), input...)
			result, err := transform(grid, input)
			if err != nil {
				test.Fatal(err)
			}
			if len(result) != len(input) || result == nil {
				test.Fatalf("got result %v; want %d values", result, len(input))
			}
			result[0] += 1
			checkUnchanged(test, before, input)
		})
	}
}

// TestForwardPutsTheOppositeModeAtTheWrappedBin
//
//	tests: Forward
//	behaviour: a mode turning the other way lands at the wrapped bin on both axes, not at the bin of the first mode
//	anti-test of: TestForwardFindsSingleFourierModeWithNegativeExponent
//	added: 2026-12-09
func TestForwardPutsTheOppositeModeAtTheWrappedBin(test *testing.T) {
	grid := shape(8, 4)
	const modeX, modeY = 3, 1
	values := make([]complex128, grid.Width*grid.Height)
	for y := range grid.Height {
		for x := range grid.Width {
			turns := float64(modeX*x)/float64(grid.Width) +
				float64(modeY*y)/float64(grid.Height)
			values[y*grid.Width+x] = cmplx.Exp(complex(0, -2*math.Pi*turns))
		}
	}
	got, err := Forward(grid, values)
	if err != nil {
		test.Fatal(err)
	}
	want := make([]complex128, len(values))
	length := float64(len(values))
	want[(grid.Height-modeY)*grid.Width+(grid.Width-modeX)] =
		complex(length, 0)
	checkComplexes(test, got, want, 1e-11)
}

// TestForwardIsNotTheInverseOracle
//
//	tests: Forward
//	behaviour: the forward transform of a complex input is far from the positive-exponent sum of the same input
//	anti-test of: TestTransformsAgreeWithDirectOracleForSmallRectangles
//	added: 2026-12-10
//
// The sign of the exponent is what the direct oracle of the property test
// fixes.
func TestForwardIsNotTheInverseOracle(test *testing.T) {
	grid := shape(8, 4)
	values := make([]complex128, grid.Width*grid.Height)
	for index := range values {
		values[index] = complex(math.Sin(float64(index*3)+0.25), math.Cos(float64(index*index)+0.75))
	}
	got, err := Forward(grid, values)
	if err != nil {
		test.Fatal(err)
	}
	wrong := direct(values, grid, true)
	const separation = 1e-3
	for index := range wrong {
		if cmplx.Abs(got[index]-wrong[index]) > separation {
			return
		}
	}
	test.Fatal("the forward transform matched the positive-exponent sum")
}

// TestTransformsAgreeWithDirectOracleForSmallRectangles
//
//	tests: Forward, Inverse
//	behaviour: for any small rectangle, forward equals the direct sum and the inverse returns the samples
//	added: 2026-12-09
func TestTransformsAgreeWithDirectOracleForSmallRectangles(test *testing.T) {
	rapid.Check(test, func(test *rapid.T) {
		width := 1 << rapid.IntRange(1, 3).Draw(test, "width power")
		height := 1 << rapid.IntRange(1, 3).Draw(test, "height power")
		grid := shape(width, height)
		values := make([]complex128, width*height)
		for index := range values {
			values[index] = complex(
				rapid.Float64Range(-4, 4).Draw(test, "real"),
				rapid.Float64Range(-4, 4).Draw(test, "imaginary"))
		}
		got, err := Forward(grid, values)
		if err != nil {
			test.Fatalf("Forward: %v", err)
		}
		if len(got) != len(values) {
			test.Fatalf("Forward returned %d values, want %d", len(got), len(values))
		}
		want := direct(values, grid, false)
		for index := range want {
			if !finite(real(got[index])) || !finite(imag(got[index])) {
				test.Fatalf("forward value %d is non-finite: %v", index, got[index])
			}
			limit := 1e-10 * math.Max(1, cmplx.Abs(want[index]))
			if difference := cmplx.Abs(got[index] - want[index]); difference > limit {
				test.Fatalf("forward value %d is %v, want %v", index,
					got[index], want[index])
			}
		}
		back, err := Inverse(grid, got)
		if err != nil {
			test.Fatalf("Inverse: %v", err)
		}
		if len(back) != len(values) {
			test.Fatalf("Inverse returned %d values, want %d", len(back), len(values))
		}
		for index := range values {
			if !finite(real(back[index])) || !finite(imag(back[index])) {
				test.Fatalf("inverse value %d is non-finite: %v", index, back[index])
			}
			limit := 1e-10 * math.Max(1, cmplx.Abs(values[index]))
			if difference := cmplx.Abs(back[index] - values[index]); difference > limit {
				test.Fatalf("inverse value %d is %v, want %v", index,
					back[index], values[index])
			}
		}
	})
}
