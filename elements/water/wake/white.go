// This file is the white water a body leaves. It is made where a wave's front
// spills and beside the body (edge.go). The water runs aft past the body and
// takes along what is made in it, so each row of a window is followed from
// before the body to far behind it, and the foam on it goes as it ages.

package wake

import (
	"math"

	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/maths"
)

// spills is how far a wave's front face leans, in metres a metre, when it
// begins to spill: a steady wave can be made to break from a slope of 17
// degrees (Duncan 1983). All of it does where it leans as far as water
// stands at all (mostLean).
var spills = math.Tan(17 * math.Pi / 180)

// spilled is how many layers a second water on a spilling face whitens by.
// Picked by eye: a yacht's face is crossed in some tenths of a second.
const spilled = 2.0

// strewn is how fast foam spreads to the side, as a share of the body's
// speed times its breadth. A wake is some hundredths of its speed astir over
// its own breadth, and mixes at a tenth of that.
const strewn = 0.003

// mostStrewn is the most of a sample that spreads to its two neighbours from
// one column to the next. At a half and over, neighbours would swing.
const mostStrewn = 0.4

// swath is how wide the belt is that the body's side sweeps foam into, as a
// share of the body's breadth.
const swath = 0.08

// whitening is the foam of a pattern as it is worked out: the body, how it
// goes, its line on the water, and its windows, the outermost first.
type whitening struct {
	*Body
	way    going
	line   []edge
	foamed []foaming
}

// foaming is a window whose foam is being worked out: how many layers a
// second each of its samples makes, and which of them the body stands on.
type foaming struct {
	*Window
	makes  []float64
	inside []bool
}

// over finds where foam is made over a window, from its heights and what of
// it is in the body. Water that takes no foam is not looked at.
func (white *whitening) over(window *Window, heights []float64,
	inside []bool) {
	if white.way.Foams == 0 {
		return
	}
	makes := window.spilling(heights, inside)
	window.whitens(makes, white.line, white.way.speed, white.wet.Max.X)
	for _, one := range white.churns {
		window.churned(makes, one)
	}
	white.foamed = append(white.foamed, foaming{window, makes, inside})
}

// follow follows the water through every window, the finest first, since the
// others take from it what it has of the water by the body.
func (white *whitening) follow() {
	var inner *Window
	broad := white.wet.Max.Z - white.wet.Min.Z
	for index := len(white.foamed) - 1; index >= 0; index-- {
		white.foamed[index].whiten(white.way, broad, inner)
		inner = white.foamed[index].Window
	}
}

// spilling is how many layers a second each of a window's samples makes on
// the front face of a wave that spills, from its heights. None is in the
// body.
//
// The body goes ahead and so do its waves, so a face that looks ahead is a
// front one.
func (window *Window) spilling(heights []float64, inside []bool) []float64 {
	made := make([]float64, len(heights))
	inParallel(window.Across-2, func(index int) {
		for column := 1; column < window.Ahead-1; column++ {
			at := (index+1)*window.Ahead + column
			if inside[at] {
				continue
			}
			ahead := (heights[at+1] - heights[at-1]) / (2 * window.Step)
			across := (heights[at+window.Ahead] -
				heights[at-window.Ahead]) / (2 * window.Step)
			lean := math.Hypot(ahead, across)
			made[at] = spilled * maths.Smooth(spills, mostLean, lean) *
				maths.Smooth(0, 1.0/4, -ahead/math.Max(lean, spills))
		}
	})
	return made
}

// whiten follows the water through the window, past a body so broad, and
// keeps the foam that lies on it. inner is the window inside this one, which
// has been followed already and is right where it shows whole, or nil.
func (window foaming) whiten(way going, broad float64, inner *Window) {
	window.foams()
	rows := make([]foam.Foam, window.Across)
	time := window.Step / way.speed
	left := foam.Left(time, way.Lasts)
	spread := math.Min(strewn*broad/window.Step, mostStrewn)
	wide := int(swath*broad/window.Step) + 1
	for column := window.Ahead - 1; column >= 0; column-- {
		for row, lies := range rows {
			rows[row] = lies.Times(left).Made(way.Foams * time *
				window.makes[row*window.Ahead+column])
		}
		window.swept(column, rows, wide)
		strew(rows, spread)
		if inner != nil {
			window.take(inner, column, rows)
		}
		for row, lies := range rows {
			window.keep(row*window.Ahead+column, lies)
		}
	}
	window.toTheSide(window.Brief)
	window.toTheSide(window.Lasting)
}

// foams gives a window room for foam, with none on it yet.
func (window *Window) foams() {
	window.Brief = make([]float32, window.Ahead*window.Across)
	window.Lasting = make([]float32, len(window.Brief))
}

// keep keeps the foam that lies at one of the window's samples.
func (window *Window) keep(at int, lies foam.Foam) {
	window.Brief[at] = float32(lies.Brief)
	window.Lasting[at] = float32(lies.Lasting)
}

// swept pushes the foam that has come in under the body's sides out to the
// nearer of them, as they push the water, onto a belt so many samples wide.
// The body is never at a window's edge.
func (window foaming) swept(column int, rows []foam.Foam, wide int) {
	first := 0
	for row := 1; row < len(rows); row++ {
		was := window.inside[(row-1)*window.Ahead+column]
		is := window.inside[row*window.Ahead+column]
		if is && !was {
			first = row
		}
		if was && !is {
			middle := (first + row) / 2
			push(rows, rows[first:middle], first-1, -1, wide)
			push(rows, rows[middle:row], row, 1, wide)
		}
	}
}

// push takes the foam from some rows and lays it on a belt so many rows wide
// that begins at a row and goes one way from there, the most of it at the
// beginning.
func push(rows, from []foam.Foam, begins, way, wide int) {
	var all foam.Foam
	for _, lies := range from {
		all.Brief += lies.Brief
		all.Lasting += lies.Lasting
	}
	clear(from)
	for index := range wide {
		part := float64(2*(wide-index)) / float64(wide*(wide+1))
		row := begins + way*index
		rows[row] = rows[row].Plus(all.Times(foam.Foam{Brief: part,
			Lasting: part}))
	}
}

// strew spreads each row's foam a little to the rows beside it.
func strew(rows []foam.Foam, spread float64) {
	before := rows[0]
	for row := 1; row < len(rows)-1; row++ {
		here, after := rows[row], rows[row+1]
		rows[row].Brief += spread * (before.Brief - 2*here.Brief +
			after.Brief)
		rows[row].Lasting += spread * (before.Lasting - 2*here.Lasting +
			after.Lasting)
		before = here
	}
}

// take puts what a window inside this one has of a column in the place of the
// rows', where it shows whole.
func (window *Window) take(inner *Window, column int, rows []foam.Foam) {
	ahead := window.Aft + float64(column)*window.Step
	for row := range rows {
		across := window.Port + float64(row)*window.Step
		if inner.shown(ahead, across).Height == 1 {
			rows[row] = inner.white(ahead, across)
		}
	}
}

// toTheSide runs some numbers at the window's samples on into the body from
// its sides, in place. What counts as in the body is a little more than the
// body, and the water right by its side must not come out clear.
func (window foaming) toTheSide(values []float32) {
	run := &sheet{ahead: window.Ahead, across: window.Across,
		step: window.Step, height: make([]float64, len(values)),
		body: window.inside}
	for index, value := range values {
		run.height[index] = float64(value)
	}
	run.filled()
	for index, value := range run.height {
		values[index] = float32(value)
	}
}

// white is the window's own foam at a place well inside it, on straight lines
// between its samples.
func (window *Window) white(ahead, across float64) foam.Foam {
	column, row := (ahead-window.Aft)/window.Step,
		(across-window.Port)/window.Step
	left, first := math.Floor(column), math.Floor(row)
	over, down := column-left, row-first
	at := int(first)*window.Ahead + int(left)
	var lies foam.Foam
	for index, share := range [...]float64{(1 - over) * (1 - down),
		over * (1 - down), (1 - over) * down, over * down} {
		from := at + index%2 + index/2*window.Ahead
		lies.Brief += share * float64(window.Brief[from])
		lies.Lasting += share * float64(window.Lasting[from])
	}
	return lies
}

// Whitens is how many square metres of water the pattern's foam covers, as far
// as the pattern goes.
func (raised *Raised) Whitens() float64 {
	if len(raised.windows) == 0 {
		return 0
	}
	outer, covered := raised.windows[0], 0.0
	for at, brief := range outer.Brief {
		covered += foam.Cover(float64(brief) + float64(outer.Lasting[at]))
	}
	return covered * outer.Step * outer.Step
}

// White is the foam that lies at a place in the body's frame. There is none
// before the body has made any, nor past the pattern's edge, nor on water
// that takes none.
func (raised *Raised) White(ahead, across float64) foam.Foam {
	var all foam.Foam
	for _, window := range raised.windows {
		share := window.shown(ahead, across).Height
		if share == 0 || window.Brief == nil {
			continue
		}
		own := window.white(ahead, across)
		all.Brief += share * (own.Brief - all.Brief)
		all.Lasting += share * (own.Lasting - all.Lasting)
	}
	return all
}
