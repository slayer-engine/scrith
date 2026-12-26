// This file is how much foam lies at a place and how it goes.

package foam

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Foam is the white water at a place, in layers: how much of the kind that
// is soon gone, and how much of the kind that stays.
type Foam struct{ Brief, Lasting float64 }

// lasting is the share of fresh foam that is of the kind that stays, and
// brief and long how many seconds each kind takes to fall to 1/e.
//
// Whitecaps at sea were seen to fade in 1.4 to 4.8 seconds on the mean, and
// some of each to stay far longer (Callaghan, Deane and Stokes 2012): brief
// is the middle of those. The other two are picked by eye.
const lasting, brief, long = 0.14, 3.1, 40.0

// Fullest is the most layers that lie at a place. Four leave a fiftieth of
// the water bare, and no eye sees a fifth.
const Fullest = 4

// Reflectance is the share of the light that falls on foam that it sends
// back, matt. Fresh foam sends back 0.55 and a little less of the red, which
// the water in it takes (Whitlock, Bartlett and Gurganus 1982).
var Reflectance = maths.RGB(0.52, 0.55, 0.56)

// Plus is two lots of foam at one place, and never more than Fullest.
func (lies Foam) Plus(more Foam) Foam {
	sum := Foam{lies.Brief + more.Brief, lies.Lasting + more.Lasting}
	if all := sum.Layers(); all > Fullest {
		return sum.Times(Foam{Fullest / all, Fullest / all})
	}
	return sum
}

// Made is the foam with some layers of fresh foam more.
func (lies Foam) Made(layers float64) Foam {
	return lies.Plus(Foam{(1 - lasting) * layers, lasting * layers})
}

// Times is the foam with each kind times a share of its own, as Left gives
// them.
func (lies Foam) Times(shares Foam) Foam {
	return Foam{lies.Brief * shares.Brief, lies.Lasting * shares.Lasting}
}

// Left is the share of each kind that is left after some seconds, of foam
// that stays so many times as long as it does at sea.
func Left(seconds, times float64) Foam {
	return Foam{math.Exp(-seconds / (brief * times)),
		math.Exp(-seconds / (long * times))}
}

// Layers is how many layers lie there, of both kinds.
func (lies Foam) Layers() float64 { return lies.Brief + lies.Lasting }

// Old is how far gone the foam is: nought where it is fresh, and one where
// only what stays is left. The root has it show early, as holes do.
func (lies Foam) Old() float64 {
	stays := lies.Lasting / math.Max(lies.Layers(), least)
	return math.Sqrt(math.Max(0, (stays-lasting)/(1-lasting)))
}

// least is so little foam that none can be seen, in layers.
const least = 1e-6

// Cover is the share of the water that some layers cover.
func Cover(layers float64) float64 { return 1 - math.Exp(-layers) }
