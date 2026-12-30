package arid

import (
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/recall"
)

// A whole sea of waves is a second and more of work, and a film's still, its
// log and its first frame each ask for the same one. The last few made are
// kept, for whoever asks for one of them next. A calm sea is nothing to make.

// seasKept is how many whole seas are kept at the most. Each is four bands of
// eight grids of a million numbers: a quarter of a gigabyte.
const seasKept = 2

// seas is the whole seas kept, with nothing on them.
var seas = recall.New[oceantex.Moment, *Sea](seasKept)

// NewSea is the sea of the oceantex wave bands at one moment: the same
// bands, seed and time NewHeightField samples, kept whole instead. It
// refuses a time that is negative or not finite, and a sea that makes no
// band or a band that is not a square of finite heights and slopes. Seas of
// one moment share their bands, which none writes on; each counts its own
// rays.
func NewSea(sea oceantex.Sea, seconds float64, seed uint64) (*Sea, error) {
	work := func() (*Sea, error) {
		return newSea(oceanSource{sea}, seconds, seed)
	}
	if sea.Calm() {
		return work()
	}
	kept, err := seas.Of(oceantex.MomentOf(sea, seed, seconds), work)
	if err != nil {
		return nil, err
	}
	return kept.meeting(nil), nil
}
