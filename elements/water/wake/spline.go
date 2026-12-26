// This file reads a grid of heights as one smooth surface: the cubic
// spline that passes through every one of them (Unser, Aldroubi and Eden,
// IEEE Transactions on Signal Processing 41, 1993). The slope comes from
// the same sixteen numbers as the height, so what a mirror shows of the
// water is the water a ray meets.

package wake

import "math"

// pole is how much of one sample's sum the recursion that finds a cubic
// spline's weights carries to the next: the root of z² + 4z + 1 within the
// unit circle.
var pole = math.Sqrt(3) - 2

// gain is what the recursion's sums are scaled by: a cubic spline's six.
const gain = 6

// taps is how many samples a side a cubic spline reads.
const taps = 4

// echoed is how many samples in from its edge a grid's own image beyond the
// edge is summed over: the pole to that power is under a part in 10^18.
const echoed = 32

// weighed turns a grid of values into the weights of the cubic spline that
// passes through them, in place: along every row, then down the columns.
// Beyond its edges the grid is taken as its own mirror image, so that a
// grid that is not nought there does not ring.
func weighed(values []float64, ahead, across int) {
	inParallel(across, func(row int) {
		line := values[row*ahead : (row+1)*ahead]
		for index := range line {
			line[index] *= gain * gain
		}
		for index := 1; index < min(ahead, echoed); index++ {
			line[0] += math.Pow(pole, float64(index)) * line[index]
		}
		for index := 1; index < ahead; index++ {
			line[index] += pole * line[index-1]
		}
		line[ahead-1] = (line[ahead-1] + pole*line[ahead-2]) * mirrored
		for index := ahead - 2; index >= 0; index-- {
			line[index] = pole * (line[index+1] - line[index])
		}
	})
	weighedDown(values, ahead, across)
}

// mirrored is what the recursion's last sum and its neighbour's share are
// scaled by to turn it back, the grid being its own image past there.
var mirrored = -pole / (1 - pole*pole)

// weighedDown is weighed's second pass, the same recursion from each row
// to the next, whole rows at a time.
func weighedDown(values []float64, ahead, across int) {
	line := func(row int) []float64 {
		return values[row*ahead : (row+1)*ahead]
	}
	for row := 1; row < min(across, echoed); row++ {
		added(line(0), line(row), math.Pow(pole, float64(row)))
	}
	for row := 1; row < across; row++ {
		added(line(row), line(row-1), pole)
	}
	last := line(across - 1)
	added(last, line(across-2), pole)
	for index := range last {
		last[index] *= mirrored
	}
	for row := across - 2; row >= 0; row-- {
		here, after := line(row), line(row+1)
		for index := range here {
			here[index] = pole * (after[index] - here[index])
		}
	}
}

// added adds a share of one row to another, in place.
func added(to, from []float64, share float64) {
	for index, value := range from {
		to[index] += share * value
	}
}

// splineAt is a cubic spline's four weights at a fraction of the way from
// its second sample to its third, and how fast each changes for a step of
// one sample.
func splineAt(part float64) (weight, change [taps]float64) {
	left := 1 - part
	weight = [taps]float64{left * left * left / gain,
		(4 + 3*part*part*(part-2)) / gain,
		(4 + 3*left*left*(left-2)) / gain, part * part * part / gain}
	change = [taps]float64{-left * left / 2, part * (3*part - 4) / 2,
		left * (4 - 3*left) / 2, part * part / 2}
	return weight, change
}
