package spectral

import (
	"math"
	"math/bits"
)

// Line is the transform of one row of values, in place, for a caller that
// holds its own grid and wants many rows done quickly: the turns and the
// swaps of its length are worked out once. It is read-only after that and
// safe to share between goroutines.
type Line struct {
	count         int
	swaps         [][2]int32
	forward, back []complex128
}

// NewLine is the transform of rows of count values. It refuses a count that
// is not a power of two of at least two, as a Plan refuses such a side.
func NewLine(count int) (*Line, error) {
	if _, err := checkedShape(Shape{Width: count, Height: leastSide,
		MaxCells: math.MaxInt32}); err != nil {
		return nil, err
	}
	line := &Line{count: count, forward: make([]complex128, count/2),
		back: make([]complex128, count/2)}
	for index := range line.forward {
		sin, cos := math.Sincos(2 * math.Pi * float64(index) /
			float64(count))
		line.forward[index] = complex(cos, -sin)
		line.back[index] = complex(cos, sin)
	}
	spare := bits.UintSize - bits.TrailingZeros(uint(count))
	for index := range count {
		other := int(bits.Reverse(uint(index)) >> spare)
		if index < other {
			line.swaps = append(line.swaps, [2]int32{int32(index),
				int32(other)})
		}
	}
	return line, nil
}

// leastSide is the fewest values a side of a transform has.
const leastSide = 2

// Count is how many values a row of the line has.
func (line *Line) Count() int { return line.count }

// Forward transforms a row in place with the negative exponent, unscaled,
// as Plan.Forward does a grid. The row has the line's count of values.
func (line *Line) Forward(values []complex128) {
	line.turned(values, line.forward)
}

// Inverse transforms a row in place with the positive exponent, divided by
// the count, as Plan.Inverse does a grid.
func (line *Line) Inverse(values []complex128) {
	line.turned(values, line.back)
	share := complex(1/float64(line.count), 0)
	for index := range values {
		values[index] *= share
	}
}

// turned is the radix-two transform of a row by the turns given: the row
// put in bit-reversed order, then its halves joined, twos first.
func (line *Line) turned(values, turns []complex128) {
	values = values[:line.count]
	for _, swap := range line.swaps {
		values[swap[0]], values[swap[1]] = values[swap[1]], values[swap[0]]
	}
	for size := leastSide; size <= line.count; size *= 2 {
		half, stride := size/2, line.count/size
		for start := 0; start < line.count; start += size {
			near := values[start : start+half]
			far := values[start+half : start+size]
			for offset := range near {
				turned := far[offset] * turns[offset*stride]
				far[offset] = near[offset] - turned
				near[offset] += turned
			}
		}
	}
}
