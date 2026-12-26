package oceantex

import (
	"math"
	"math/cmplx"
)

// fft is the radix-2 fast Fourier transform of [CT65], in place. The
// length must be a power of two. Forward uses exp(-i...), inverse
// exp(+i...); neither is scaled.
func fft(a []complex128, inverse bool) {
	fftBy(a, turnsOf(len(a), inverse))
}

// turnsOf is the turns fft's steps take for a length, the step of two values
// first: each step's own in a row, half as many as the values it takes. They
// are the same for every row and column of a grid, so are worked out once.
func turnsOf(n int, inverse bool) []complex128 {
	sign := -1.0
	if inverse {
		sign = 1.0
	}
	turns := make([]complex128, 0, n)
	for size := 2; size <= n; size <<= 1 {
		step := cmplx.Rect(1, sign*2*math.Pi/float64(size))
		w := complex(1, 0)
		for range size / 2 {
			turns = append(turns, w)
			w = turned(step, w)
		}
	}
	return turns
}

// turned is a times w, with its roundings written out. Which product of a
// complex multiply is rounded, and which is added whole, is otherwise the
// compiler's to choose from the code round it, and a sea's last bits with it.
func turned(a, w complex128) complex128 {
	return complex(math.FMA(-imag(a), imag(w), real(a)*real(w)),
		math.FMA(real(a), imag(w), imag(a)*real(w)))
}

// fftBy is fft by the turns of its length and its way.
func fftBy(a, turns []complex128) {
	n := len(a)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			a[i], a[j] = a[j], a[i]
		}
	}
	for size := 2; size <= n; size <<= 1 {
		half := size / 2
		own := turns[half-1 : size-1]
		for start := 0; start < n; start += size {
			near := a[start : start+half]
			far := a[start+half : start+size]
			for k, w := range own {
				u, v := near[k], turned(far[k], w)
				near[k], far[k] = u+v, u-v
			}
		}
	}
}

// fft2 is fft over the rows and then the columns of an n by n grid.
func fft2(a []complex128, n int, inverse bool) {
	fftBand(a, n, n, turnsOf(n, inverse))
}

// fftBand is fft2 of a grid whose rows past a wave number are all nought,
// whichever way they turn: a row of nought is its own transform, and is left.
func fftBand(a []complex128, n, highest int, turns []complex128) {
	for row := range n {
		if waves := wave(row, n); max(waves, -waves) <= highest {
			fftBy(a[row*n:(row+1)*n], turns)
		}
	}
	transformColumns(a, n, turns)
}

// fftColumnBlock groups nearby columns so reads touch adjacent grid cells.
const fftColumnBlock = 16

// transformColumns transforms adjacent columns from one scratch buffer.
func transformColumns(a []complex128, n int, turns []complex128) {
	width := min(n, fftColumnBlock)
	block := make([]complex128, width*n)
	for start := 0; start < n; start += width {
		for y := range n {
			for x := range width {
				block[x*n+y] = a[y*n+start+x]
			}
		}
		for x := range width {
			fftBy(block[x*n:(x+1)*n], turns)
		}
		for y := range n {
			for x := range width {
				a[y*n+start+x] = block[x*n+y]
			}
		}
	}
}
