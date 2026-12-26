// This file is one window of the pattern: a level grid of heights that goes
// along with the body, and how it is read.

package wake

import (
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// leastStep is the finest any window is stepped, in metres. The shortest
// wave a window holds is four steps, so eight centimetres here. Shorter
// ones are held up by the water's skin more than by its weight, which this
// theory leaves out.
const leastStep = 0.02

// finestLengths is how many of the body's own lengths the finest window is
// long: the body, the water before it, and one length of wake.
const finestLengths = 2.5

// finestWidths is the least the finest window is wide, in the body's
// widths, and finestSpread in its lengths: room for the waves that run out
// from its sides while they are still sharp.
const finestWidths, finestSpread = 2.2, 0.6

// mostSamples is the most samples a window has along a side, and
// leastSamples the fewest.
const mostSamples, leastSamples = 2048, 128

// nested are the windows round the finest, the outermost first: how many of
// its steps theirs is, and their samples ahead and across. The outermost
// is twenty body lengths a side for a body over sixteen metres long.
var nested = [...]struct {
	steps         float64
	ahead, across int
}{{16, 1024, 1024}, {4, 1024, 512}}

// before is the share of a window that lies ahead of the body.
const before = 0.2

// Window is one grid of the pattern, columns ahead and rows to starboard.
type Window struct {
	// Aft and Port are the place of the first sample, in the body's frame,
	// and Step the metres between samples.
	Aft, Port, Step float64
	// Ahead and Across are how many samples there are each way.
	Ahead, Across int
	// Weights are a cubic spline's, row by row (weighed). The window holds
	// the whole height of the pattern, longer waves and all, as finely as
	// its step shows it. They are nil on water that only has foam on it.
	Weights []float32
	// Reach is the furthest the pattern goes above or below the mean within
	// the window, and Climb the most it climbs in a metre, any way: clear of
	// the body by some steps, and where no window inside shows whole.
	Reach, Climb float64
	// Brief and Lasting are the foam at each sample, in layers of each kind
	// (package foam). They are nil on water that takes none.
	Brief, Lasting []float32
}

// Rise is the height of water at a place and how much it climbs there for
// each metre ahead and for each metre to starboard.
type Rise struct {
	Height, Ahead, Across float64
}

// windowsOver plans the windows for a body wet over a box, outermost first.
// The weights are not in them yet.
func windowsOver(wet maths.Box) []*Window {
	long, wide := wet.Max.X-wet.Min.X, wet.Max.Z-wet.Min.Z
	step := math.Max(finestLengths*math.Max(long, wide)/mostSamples,
		leastStep)
	var planned []*Window
	for _, round := range nested {
		planned = append(planned, windowOver(wet, step*round.steps,
			round.ahead, round.across))
	}
	return append(planned, windowOver(wet, step,
		samples(finestLengths*long/step),
		samples(math.Max(finestWidths*wide, finestSpread*long)/step)))
}

// samples is the least power of two that is count or more, held to what a
// window may have.
func samples(count float64) int {
	power := leastSamples
	for float64(power) < count && power < mostSamples {
		power *= 2
	}
	return power
}

// windowOver is a window of a step and so many samples each way, set about
// a wet box: level with its middle, and with its share of water ahead.
func windowOver(wet maths.Box, step float64, ahead, across int) *Window {
	return windowAt(wet.Max.X-(1-before)*step*float64(ahead),
		(wet.Min.Z+wet.Max.Z)/2-step*float64(across)/2, step, ahead, across)
}

// windowAt is a window with no weights yet, its first sample at a place.
func windowAt(aft, port, step float64, ahead, across int) *Window {
	return &Window{Aft: aft, Port: port, Step: step, Ahead: ahead,
		Across: across}
}

// rim is how many samples at a window's edge are not read, for a spline to
// have the four it needs, and border the share of a side over which the
// window comes in from there.
const rim, border = 2, 0.1

// steepestEase is the steepest maths.Smooth climbs, its ends one apart.
const steepestEase = 1.5

// eased is how much of a window shows so many samples along a side of
// count, and how fast that changes for each sample: nought at the rim and
// whole from the border in.
func eased(along float64, count int) (share, change float64) {
	last := float64(count - 1)
	wide := border * last
	from, sign := along-rim, 1.0
	if along > last/2 {
		from, sign = last-rim-along, -1.0
	}
	part := from / wide
	if part <= 0 || part >= 1 {
		return maths.Smooth(0, 1, part), 0
	}
	return maths.Smooth(0, 1, part), sign * 4 * steepestEase * part *
		(1 - part) / wide
}

// shown is the share of the window that shows at a place and how that
// changes for each metre, as a Rise of the share.
func (window *Window) shown(ahead, across float64) Rise {
	along, alongChange := eased((ahead-window.Aft)/window.Step,
		window.Ahead)
	athwart, athwartChange := eased((across-window.Port)/window.Step,
		window.Across)
	return Rise{Height: along * athwart,
		Ahead:  alongChange * athwart / window.Step,
		Across: along * athwartChange / window.Step}
}

// weigh takes heights at the window's samples in as its weights. The heights
// are worked on in place and are not heights after.
func (window *Window) weigh(heights []float64) {
	weighed(heights, window.Ahead, window.Across)
	window.Weights = make([]float32, len(heights))
	for index, weight := range heights {
		window.Weights[index] = float32(weight)
	}
}

// of is another window where this one is, of other heights, which are worked
// on in place as weigh does.
func (window *Window) of(heights []float64) *Window {
	made := windowAt(window.Aft, window.Port, window.Step, window.Ahead,
		window.Across)
	made.weigh(heights)
	return made
}

// place is where the sample of an index is, ahead and to starboard.
func (window *Window) place(index int) (ahead, across float64) {
	return window.Aft + float64(index%window.Ahead)*window.Step,
		window.Port + float64(index/window.Ahead)*window.Step
}

// atBorder is how high a window's own waves stand where it comes in: over
// its border and not in its middle, where it shows whole.
func (window *Window) atBorder(own []float64) float64 {
	var most float64
	for index, height := range own {
		if window.shown(window.place(index)).Height < 1 {
			most = math.Max(most, math.Abs(height))
		}
	}
	return most
}

// unseen is which of a window's samples nothing sees: those inside the body,
// and those so far in under the first of the windows inside it, which shows
// whole there, that no reading outside takes them in.
func (window *Window) unseen(inside []bool, inner []*Window) []bool {
	hidden := slices.Clone(inside)
	if len(inner) == 0 {
		return hidden
	}
	over, reach := inner[0], taps/2*window.Step
	for index := range hidden {
		ahead, across := window.place(index)
		whole := true
		for _, side := range [...]float64{-reach, reach} {
			whole = whole && over.shown(ahead+side, across+side).Height == 1
		}
		hidden[index] = hidden[index] || whole
	}
	return hidden
}

// bounds are the furthest the window's surface goes from the mean and the
// most it can climb in a metre, among the samples not hidden, its own waves
// standing coming high where it comes in.
//
// A cubic spline is a blend of its weights and its slope a blend of the
// steps between neighbours, so neither passes the greatest of them. Where
// the window comes in at its border its own waves come in with it, and the
// surface climbs by them too.
func (window *Window) bounds(coming float64, hidden []bool) (reach,
	climb float64) {
	var ahead, across float64
	apart := func(index, other int) float64 {
		if hidden[index] || hidden[other] {
			return 0
		}
		return math.Abs(float64(window.Weights[index]) -
			float64(window.Weights[other]))
	}
	for index, weight := range window.Weights {
		if !hidden[index] {
			reach = math.Max(reach, math.Abs(float64(weight)))
		}
		if index%window.Ahead > 0 {
			ahead = math.Max(ahead, apart(index, index-1))
		}
		if index >= window.Ahead {
			across = math.Max(across, apart(index, index-window.Ahead))
		}
	}
	ease := math.Hypot(1/float64(window.Ahead-1),
		1/float64(window.Across-1)) * steepestEase / border
	return reach, (math.Hypot(ahead, across) + coming*ease) / window.Step
}

// rise reads the window's spline at a place well inside its rim.
func (window *Window) rise(ahead, across float64) Rise {
	column, row := (ahead-window.Aft)/window.Step,
		(across-window.Port)/window.Step
	left, first := math.Floor(column), math.Floor(row)
	along, alongChange := splineAt(column - left)
	athwart, athwartChange := splineAt(row - first)
	var made Rise
	for down := range taps {
		start := (int(first)-1+down)*window.Ahead + int(left) - 1
		var height, change float64
		for over, weight := range window.Weights[start : start+taps] {
			height += along[over] * float64(weight)
			change += alongChange[over] * float64(weight)
		}
		made.Height += athwart[down] * height
		made.Ahead += athwart[down] * change / window.Step
		made.Across += athwartChange[down] * height / window.Step
	}
	return made
}

// pixelWhole and pixelNone are how many of a window's steps a pixel may
// cover and still show the window whole, and from how many it shows none of
// it. The window's shortest wave is four steps, so two are half of it.
const pixelWhole, pixelNone = 1, 2

// sharp is how much of what a window has over the ones round it a pixel
// width metres wide shows.
func (window *Window) sharp(width float64) float64 {
	return math.Max(0, math.Min(1, (pixelNone-width/window.Step)/
		(pixelNone-pixelWhole)))
}

// laid is the window laid over what the windows round it show at a place,
// for a pixel width metres wide: its own reading where it shows whole,
// theirs where it does not, and between them near its edge.
func (window *Window) laid(under Rise, ahead, across, width float64) Rise {
	share, sharp := window.shown(ahead, across), window.sharp(width)
	share = Rise{share.Height * sharp, share.Ahead * sharp,
		share.Across * sharp}
	if share.Height == 0 {
		return under
	}
	own := window.rise(ahead, across)
	apart := own.Height - under.Height
	return Rise{Height: under.Height + share.Height*apart,
		Ahead: under.Ahead + share.Height*(own.Ahead-under.Ahead) +
			share.Ahead*apart,
		Across: under.Across + share.Height*(own.Across-under.Across) +
			share.Across*apart}
}
