// This file is the sea as it stood at another time, for whoever asks only
// where its surface was. Water in the air now left it a second ago, off the
// waves as they were then, and a whole Sea for each such moment would take
// minutes.

package arid

import (
	"errors"
	"slices"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
)

// Past is a sea at a time gone by, or to come: the same waves over the same
// coast, and the bodies that were on it. It says how high the water stood and
// how a body rode it. It has no slopes and cannot be drawn.
type Past struct {
	stands   *oceantex.Standing
	coast    *coast
	passages []Passage
}

// Once is the sea with nothing on it as it stood when a glance at its own
// waves found them so. It has no waves under half a metre long, and is off by
// some thirtieth of the waves' height from the sea that is drawn.
func (sea *Sea) Once(stands *oceantex.Standing) *Past {
	return &Past{stands: stands, coast: sea.coast}
}

// Crossed is the sea with bodies going across it, as Sea.Crossed has it. It
// refuses a passage with no pattern or no finite place.
func (past *Past) Crossed(passages ...Passage) (*Past, error) {
	for _, passage := range passages {
		if !passage.sound() {
			return nil, errors.New("arid: a passage over a sea at another " +
				"time needs a pattern and a finite place and heading")
		}
	}
	made := *past
	made.passages = append(slices.Clip(past.passages), passages...)
	return &made, nil
}

// Height is how high the water stood at a place east and south, in metres
// over its mean level: its waves and those of the bodies on it, by the share
// of them its coast lets stand.
func (past *Past) Height(east, south float64) float64 {
	share, _, _ := past.coast.meet(east, south)
	raised, _, _ := raisedBy(past.passages, east, south, 0)
	return share * (past.stands.Height(east, -south) + raised)
}

// Ridden is a passage with its body as this sea carried it (Sea.Ridden).
func (past *Past) Ridden(passage Passage, off Swing) Passage {
	return ridden(past.Height, passage, off)
}

// Lies is how this sea lay under a passage's body: the plane nearest to it over
// the body's waterplane. Under one that floats by nothing it lies level.
func (past *Past) Lies(passage Passage) Swing {
	lies, _, _ := liesUnder(past.Height, passage)
	return lies
}
