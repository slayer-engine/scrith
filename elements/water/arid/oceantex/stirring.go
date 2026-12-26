package oceantex

import "math"

// stirShare is how much of the wind sea's orbital speed its eddies turn at.
var stirShare = num("stirring.share")

// speedMoment is the power of angular frequency that turns a spectrum of
// the surface's height into one of its water's speed: a wave a metre high
// at w radians a second carries the water in it round at w metres a second.
const speedMoment = 2

// Stirring is how fast the eddies in the sea's topmost water turn, in metres
// a second. It is what wears down a wave that something moving has made, as
// it trails behind (package wake). It is a share of the wind sea's own
// orbital speed, and nought where no wind blows.
//
// A swell is left out of it: its waves are far longer than a boat's, and
// carry those about whole.
func (s Sea) Stirring() float64 {
	if s.Wind <= 0 || s.Fetch <= 0 {
		return 0
	}
	peak := s.Peak()
	return stirShare * math.Sqrt(logSum(sumLow*peak, sumHigh*peak, sumSteps,
		func(omega float64) float64 {
			return s.frequency(omega) * math.Pow(omega, speedMoment)
		}))
}
