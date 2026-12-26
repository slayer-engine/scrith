// This file is a sea's whitecaps at every time, and what they are at one.

package whitecap

import (
	"math"
	"sync"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/maths"
)

// bands is how many of a sea's bands of waves break, the longest first. They
// hold every wave over four metres long. A shorter one that breaks takes next
// to no air down with it.
const bands = 2

// short is how long a wave is, in metres, that counts for half in where the
// sea breaks, and together the power of the cosine of its way off the wind's
// that it counts by. Both are art. They make the crests that break as long and
// as straight as those seen at sea, where a wave in earnest spills along all
// of its crest. The waves of the sea itself run every way at once.
const short, together = 8, 6

// longer and longest are how long a wave is, as a share of the sea's peak wave,
// that counts for a little less, and for nothing. The longest waves go as fast
// as the wind that made them, and seldom break. Picked by eye.
const longer, longest = 0.4, 0.9

// mostWhite is the most of the sea that whitecaps may be asked to cover. Past
// it a whitecap is no longer a thing to see on the water.
const mostWhite = 0.5

// counted is how much of a wave counts in where the sea breaks, given its
// length and the cosine of its way off the wind's, for a sea whose peak wave is
// so long.
func counted(peak float64) func(length, along float64) float64 {
	return func(length, along float64) float64 {
		runs := math.Pow(math.Max(along, 0), together)
		return runs / (1 + math.Pow(short/length, 2)) *
			(1 - maths.Smooth(longer, longest, length/peak))
	}
}

// Whitecaps is the white a wind makes of a sea, at every time. It is worked
// out from the wind, the sea's seed and the time and nothing else, so a frame
// drawn by itself has the whitecaps the same frame of a film has.
type Whitecaps struct {
	breakers []*breaker
	wind     foam.Wind
	lasts    float64
	// lock guards what each breaker keeps.
	lock sync.Mutex
}

// New is the white a wind makes of the sea of a seed that oceantex.WaveCascades
// has: so many times as much of it as was counted at sea, whose foam lasts so
// many times as long. It refuses what WaveCascades does.
func New(sea oceantex.Sea, seed uint64, amount, lasts float64) (*Whitecaps,
	error) {
	made := &Whitecaps{lasts: lasts}
	made.wind.Sin, made.wind.Cos = math.Sincos(sea.Toward)
	counts := counted(sea.PeakWavelength())
	falling := make([]*oceantex.Falling, bands)
	var all float64
	for band := range falling {
		var err error
		falling[band], err = oceantex.NewFalling(sea, seed, band, counts)
		if err != nil {
			return nil, err
		}
		all += math.Pow(falling[band].Spread(), 2)
	}
	white := math.Min(amount*oceantex.Whitecaps(sea.Wind), mostWhite)
	for _, falls := range falling {
		share := math.Pow(falls.Spread(), 2) / all
		made.breakers = append(made.breakers,
			newBreaker(falls, white*share))
	}
	return made, nil
}

// At is the whitecaps at a time in seconds.
func (caps *Whitecaps) At(seconds float64) *Caps {
	caps.lock.Lock()
	defer caps.lock.Unlock()
	made := &Caps{Wind: caps.wind}
	for _, one := range caps.breakers {
		made.Sheets = append(made.Sheets, one.sheet(seconds, caps.lasts))
	}
	return made
}

// Caps is a sea's whitecaps at one moment.
type Caps struct {
	// Sheets are the foam that the waves of each of the sea's bands have left,
	// the longest first, or nil for a band that breaks nowhere. A place on one
	// is where the water there would lie had that band, and the longer ones,
	// not moved it.
	Sheets []*foam.Sheet
	// Wind is the way the wind blows that made them.
	Wind foam.Wind
}

// Lying is the foam the waves of one band have left at a place in metres east
// and south, as a pixel width metres wide sees it. A band that breaks nowhere,
// and a sea with no whitecaps, have none.
func (caps *Caps) Lying(band int, east, south, width float64) foam.Foam {
	if caps == nil || band >= len(caps.Sheets) || caps.Sheets[band] == nil {
		return foam.Foam{}
	}
	return caps.Sheets[band].Seen(east, south, caps.Wind, width)
}
