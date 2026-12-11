package weather

import (
	"math"
	"math/cmplx"
	"testing"
)

// transformRows is the length of the rows the fft tests transform.
const transformRows = 16

// oddRow is a row of rough, unrepeating numbers.
func oddRow() []complex128 {
	row := make([]complex128, transformRows)
	for i := range row {
		sine := math.Sin(float64(3*i) + 0.5)
		cosine := math.Cos(float64(i * i))
		row[i] = complex(sine, cosine)
	}
	return row
}

// TestTheFFTForwardTwiceIsNotTheInverse
//
//	tests: fft
//	behaviour: the forward transform taken twice does not give the row back, as the forward and back pair does
//	anti-test of: TestFFTIsTheDiscreteTransform
//	added: 2026-12-10
func TestTheFFTForwardTwiceIsNotTheInverse(t *testing.T) {
	row := oddRow()
	got := append([]complex128(nil), row...)
	fft(got, -1)
	fft(got, -1)
	for i := range row {
		if cmplx.Abs(got[i]/transformRows-row[i]) > 1e-3 {
			return
		}
	}
	t.Error("two forward transforms returned the row")
}

// TestFFTIsTheDiscreteTransform
//
//	tests: fft
//	behaviour: the fft of a row is its defining sum, term by term, and back again returns the row n times over
//	added: 2026-11-01
func TestFFTIsTheDiscreteTransform(t *testing.T) {
	const n = transformRows
	row := oddRow()
	want := make([]complex128, n)
	for k := range want {
		for i, x := range row {
			angle := -2 * math.Pi * float64(k*i) / n
			want[k] += x * cmplx.Exp(complex(0, angle))
		}
	}
	got := append([]complex128(nil), row...)
	fft(got, -1)
	for k := range want {
		if cmplx.Abs(got[k]-want[k]) > 1e-9 {
			t.Errorf("term %d: %v, want %v", k, got[k], want[k])
		}
	}
	fft(got, 1)
	for i := range row {
		if cmplx.Abs(got[i]/n-row[i]) > 1e-12 {
			t.Errorf("back %d: %v, want %v", i, got[i]/n, row[i])
		}
	}
}

// TestWavenumbersWrapNegative
//
//	tests: wavenumber
//	behaviour: the upper half of a row's terms are the negative wavenumbers
//	added: 2026-11-01
func TestWavenumbersWrapNegative(t *testing.T) {
	for k, want := range map[int]int{9: -7, 15: -1} {
		if got := wavenumber(k, transformRows); got != want {
			t.Errorf("term %d: %d, want %d", k, got, want)
		}
	}
}

// TestTheLowerHalfOfARowsTermsAreTheirOwnWavenumbers
//
//	tests: wavenumber
//	behaviour: the terms up to the middle of a row, the middle included, are their own wavenumbers
//	anti-test of: TestWavenumbersWrapNegative
//	added: 2026-11-01
func TestTheLowerHalfOfARowsTermsAreTheirOwnWavenumbers(t *testing.T) {
	for k, want := range map[int]int{0: 0, 3: 3, 8: 8} {
		if got := wavenumber(k, transformRows); got != want {
			t.Errorf("term %d: %d, want %d", k, got, want)
		}
	}
}
