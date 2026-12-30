package film

import "math"

// OnFace is the two numbers that pick the small face of a frosted surface
// for one sample of a pixel: along and round, each nought up to one.
//
// Sample counts from nought, and along and round are the pixel's own turn,
// as OnLamp takes them. The samples of a pixel are spread evenly over the
// square of the two numbers, however many there are.
//
// They are not OnLamp's. What a face mirrors may be lit by a lamp with a
// size, whose place is the same sample's: numbers that kept step with the
// lamp's would try only some pairs of face and place. So the two turn from
// sample to sample by the plastic number's steps, and take the pixel's two
// turns the other way about.
func OnFace(sample int, along, round float64) (float64, float64) {
	first := oneHalf + alongStep*float64(sample) + round
	second := roundStep*float64(sample) + along
	return first - math.Floor(first), second - math.Floor(second)
}
