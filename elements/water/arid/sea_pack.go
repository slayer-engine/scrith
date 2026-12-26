// This file hands a sea with no edge to a renderer that keeps it on a
// device: the same bands and the same step bound Hit takes, as numbers.

package arid

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/whitecap"
)

// SeaPacked is a sea with no edge as a renderer that keeps it on a device
// needs it to meet a ray as Hit does and to shade it as Seen does.
//
// It carries no coast: a device given a sea over ground draws the open
// sea's waves everywhere, the ground standing over them where it is higher.
type SeaPacked struct {
	// Bands are the sea's wave bands, each its own side and grid of
	// heights and slopes, and the push of its water. They are the sea's
	// own and must not be written. The CPU sea sums them longest first,
	// each band after the first read where the longer bands' water came
	// from (Sea.waves), by the push.
	//
	// Its slope is brought back through each band's carrying by its
	// stretch (Sea.slopeFrom). A device that sums them without the push
	// searches another surface; the GPU's reads both (gpu/sea.go,
	// trace.metal's sea_height and sea_slope).
	Bands []*oceantex.Field
	// Slopes are each band's own slope variance, along the wind and
	// across it together, in the order of Bands.
	Slopes []float64
	// Reach is how far above and below its mean the surface stays, in
	// metres: the slab Hit searches.
	Reach float64
	// Steepest bounds the surface's rise a metre in any direction: the
	// rate Hit steps by.
	Steepest float64
	// Touch is how near the surface, in metres, a ray is taken to have
	// met it.
	Touch float64
	// MostSteps is the most steps a ray takes before it ends on the mean.
	MostSteps int
	// ShownWhole and ShownNone are where a band fades from a pixel, in
	// samples the pixel covers: oceantex.PixelShareSpan.
	ShownWhole, ShownNone float64
	// Live is what goes on in the sea beside its own waves, or nil for a
	// sea of waves alone, which is packed as it always was.
	Live *SeaLive
}

// SeaLive is a sea with bodies going across it, or with whitecaps, or that lets
// its suns' light in, as a device needs it to add those and to step quickly.
type SeaLive struct {
	// Passages are the bodies, whose waves are added to the bands'.
	// SeaPacked's Reach and Steepest have them in.
	Passages []Passage
	// Caps is the foam its own waves left where they broke, or nil for a sea
	// that shows none (Sea.Capped).
	Caps *whitecap.Caps
	// Dapples is how its suns' light falls on what is in it, or nil for a sea
	// that says nothing of that (Sea.Dappled). The passages have the sheets.
	Dapples *Dappling
	// Reaches are how far each band alone goes from its mean, in the
	// order of Bands: what is left to add once the longer ones are read,
	// and the most each can rise from where it stands.
	Reaches []float64
	// Climbs are how steeply each band's own part of the surface climbs,
	// in the order of Bands, and Climb how steeply they do together,
	// without the passages, as found by looking (Sea.climbs).
	//
	// Climb is far under Steepest, which allows for the steepest place of
	// every band falling together. A device that steps by either must take
	// back a step that passed the surface.
	Climbs []float64
	Climb  float64
}

// Pack is the sea as a renderer that keeps it on a device needs it. The
// bands are not copied.
func (sea *Sea) Pack() SeaPacked {
	whole, none := oceantex.PixelShareSpan()
	packed := SeaPacked{Bands: sea.bands, Slopes: sea.slopes,
		Reach: sea.reach, Steepest: sea.steepest, Touch: seaTouch,
		MostSteps: seaMostSteps, ShownWhole: whole, ShownNone: none}
	if len(sea.passages) > 0 || sea.caps != nil || sea.dapples != nil {
		live := &SeaLive{Passages: sea.passages, Caps: sea.caps,
			Dapples: sea.dapples}
		live.Climb, live.Climbs = sea.climbs()
		for _, band := range sea.bands {
			live.Reaches = append(live.Reaches, bandReach(band))
		}
		packed.Live = live
	}
	return packed
}

// bandReach is how far a band alone goes above or below its mean.
func bandReach(band *oceantex.Field) float64 {
	var reach float64
	for _, height := range band.Height {
		reach = math.Max(reach, math.Abs(height))
	}
	return reach
}

// climbPlaces is how many places the sea is looked at to find how steeply
// it climbs, and climbSpare how much is allowed over the steepest seen.
// Picked: a wave of the finest band's length is met some thousands of times,
// and a quarter over is more than the last tenth of those places added.
const climbPlaces, climbSpare = 1 << 16, 1.25

// climbs is how steeply the sea's own waves climb, in metres a metre, all
// together and each band's part alone: the steepest found at places spread
// evenly over the longest band's side, across one sample of the finest band,
// with a quarter to spare.
func (sea *Sea) climbs() (together float64, each []float64) {
	count := len(sea.bands)
	here, east, south := make([]float64, count), make([]float64, count),
		make([]float64, count)
	each = make([]float64, count)
	for place := range climbPlaces {
		x := sea.period * fraction(float64(place)*goldenEast)
		z := sea.period * fraction(float64(place)*goldenSouth)
		sea.parts(x, z, here)
		sea.parts(x+sea.finest, z, east)
		sea.parts(x, z+sea.finest, south)
		var allEast, allSouth float64
		for index := range each {
			one, other := east[index]-here[index], south[index]-here[index]
			each[index] = math.Max(each[index], math.Hypot(one, other))
			allEast, allSouth = allEast+one, allSouth+other
		}
		together = math.Max(together, math.Hypot(allEast, allSouth))
	}
	for index := range each {
		each[index] *= climbSpare / sea.finest
	}
	return climbSpare * together / sea.finest, each
}

// parts is waves with each band's height kept apart, in the order of the
// bands.
func (sea *Sea) parts(east, south float64, heights []float64) {
	for index, band := range sea.bands {
		height, pushEast, pushNorth := carriedSample(band,
			band.Extent/2+east, band.Extent/2-south)
		heights[index] = height
		east, south = east-pushEast, south+pushNorth
	}
}
