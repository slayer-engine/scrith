package warp

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A round rod that tapers on a bent line is made of balls, one at every place along the line.
// A ball that touches a cone from inside is smaller than the cone is at the ball's centre, and
// it touches the wall a little way off, towards the thin end. So the thick end needs balls
// from further back: their centres run on past the cut, straight, until the last of them
// touches the wall at the cut itself. The flat cuts take off whatever is over at either end.

// coneBalls is where the balls of a tapered round rod are, and how big.
type coneBalls struct {
	taper  float64 // growth of the rod's radius per metre of line
	growth float64 // growth of a ball's radius per metre of line, always less than one
	first  float64 // radius of the ball at the start of the line
	last   float64 // radius of the ball at the end of the line
	runOn  float64 // how far the centres run on past the thick end
}

// ballsInCone returns the balls of a rod whose radius goes from first to last over length.
func ballsInCone(first, last, length float64) *coneBalls {
	taper := (last - first) / length
	lean := math.Hypot(1, taper)
	return &coneBalls{taper: taper, growth: taper / lean, first: first / lean,
		last: last / lean, runOn: math.Abs(taper) * max(first, last)}
}

// touches returns how far along the line the ball centred at s touches the wall. The centre
// may be past either end of the line.
func (balls *coneBalls) touches(s float64) float64 {
	return s - (balls.first+balls.growth*s)*balls.growth
}

// pastThickEnd finds the ball nearest to at among those past the thick end of the line, which
// is at end and faces out. It returns how far past the end that ball's centre is, and the
// signed distance to the ball.
func (balls *coneBalls) pastThickEnd(at, end, out maths.Vec) (past, distance float64) {
	rel := at.Sub(end)
	along := rel.Dot(out)
	aside := rel.Sub(out.Scale(along)).Len()
	past = min(max(along+math.Abs(balls.taper)*aside, 0), balls.runOn)
	radius := max(balls.first, balls.last) + math.Abs(balls.growth)*past
	return past, math.Hypot(along-past, aside) - radius
}
