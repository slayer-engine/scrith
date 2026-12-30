package film

// A lamp with a size.
//
// A lamp that is a point throws every shadow with a knife's edge. A lamp
// with a size does not: a place behind an edge sees part of it, and is
// lit by that part. So a shadow is sharp where the sheet is near the edge
// and soft where it is far, and an eye or a wet surface shows the lamp's
// shape.
//
// It costs what the point cost. A pixel already takes many samples, and
// for each the lamp stands in one place on itself and is then a point
// again: one look for its shadow, one for its highlight.
//
// There are two shapes. A ball shines every way: it is the disc through
// its middle that faces the place lit. A rectangle faces the way its spot
// aims, and every place on it is that spot, seen at the angle it makes.
//
// As an Emitter a Broad is the lamp it was made from, at its middle, so
// whoever knows nothing of sizes goes on as before.

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Standing is a lamp at a place, whose light falls off with distance: it
// says where it is and the most it sends a point a distance away.
type Standing interface {
	Emitter
	Stands() maths.Vec
	AtMost(distance float64) float64
}

// Broad is a lamp with a size: a ball Across wide, or, where Across is
// nought, a rectangle Wide by High. Ball and Panel make one.
type Broad struct {
	// Standing is the lamp it is made from, which is its middle.
	Standing
	// Across is how wide a ball is.
	Across float64
	// Wide and High are a rectangle's sides.
	Wide, High float64
}

// The numbers a sample's place on a lamp is made of.
const (
	// alongStep and roundStep are how far the two numbers turn from one
	// lamp to the next, so that no two lamps go together: the plastic
	// number's two, one over it and one over its square.
	alongStep = .7548776662
	roundStep = .5698402910
	// goldenShare is one over the golden ratio, how far the second
	// number turns from one sample to the next.
	goldenShare = .6180339887
	// upright is how near to nought what is left of up may come, before
	// an aim counts as straight up or down.
	upright = 1e-6
)

// sized says why a size is no size for a lamp, or nothing when it is one.
func sized(name string, metres float64) error {
	if metres > 0 && !math.IsInf(metres, 1) {
		return nil
	}
	return fmt.Errorf("film: a lamp %v metres %s has no size", metres, name)
}

// Ball is a lamp that shines every way, made a ball across metres wide. A
// spot shines one way, and takes a Panel.
func Ball(lamp Standing, across float64) (Broad, error) {
	if spot, ok := lamp.(Spot); ok {
		return Broad{}, fmt.Errorf("film: a spot aimed %v is no ball: "+
			"give it two sizes", spot.Aim)
	}
	if err := sized("across", across); err != nil {
		return Broad{}, err
	}
	return Broad{Standing: lamp, Across: across}, nil
}

// Panel is a spot made a rectangle wide by high metres, facing where the
// spot aims.
func Panel(spot Spot, wide, high float64) (Broad, error) {
	if !(spot.Aim.Len() > 0) {
		return Broad{}, fmt.Errorf("film: a panel aimed %v faces no way",
			spot.Aim)
	}
	if err := sized("wide", wide); err != nil {
		return Broad{}, err
	}
	if err := sized("high", high); err != nil {
		return Broad{}, err
	}
	return Broad{Standing: spot, Wide: wide, High: high}, nil
}

// OnLamp is the two numbers that say where a lamp stands for one sample of
// a pixel's samples: along and round, each nought up to one.
//
// Sample counts from nought, lamp is the lamp's place among the world's,
// and along and round are the pixel's own turn. The samples of a pixel are
// spread evenly over the lamp.
func OnLamp(sample, samples, lamp int, along, round float64) (float64, float64) {
	a := (float64(sample)+oneHalf)/float64(samples) + along +
		alongStep*float64(lamp)
	r := goldenShare*float64(sample) + round + roundStep*float64(lamp)
	return a - math.Floor(a), r - math.Floor(r)
}

// Sides is a rectangle's two sides as ways: across it, Wide long, and up
// it, High long. Up it goes with the world's up as nearly as its aim lets
// it, and where it aims straight up or down, toward minus Z.
func (b Broad) Sides() (wide, high maths.Vec) {
	aim := b.Standing.(Spot).Aim.Unit()
	up := maths.V(0, 1, 0)
	high = up.Sub(aim.Scale(aim.Dot(up)))
	if high.Len() < upright {
		ahead := maths.V(0, 0, -1)
		high = ahead.Sub(aim.Scale(aim.Dot(ahead)))
	}
	high = high.Unit()
	return aim.Cross(high).Scale(b.Wide), high.Scale(b.High)
}

// Stand is where on the lamp its light comes from for a lit point, from
// two numbers from nought to one.
//
// A ball gives a place on the disc through its middle that faces the
// point, evenly over the disc: along is how far out, by area, and round
// how far round. A rectangle gives a place evenly over it: along is how
// far across and round how far up.
func (b Broad) Stand(point maths.Vec, along, round float64) maths.Vec {
	middle := b.Stands()
	if !(b.Across > 0) {
		wide, high := b.Sides()
		return middle.Add(wide.Scale(along - oneHalf)).
			Add(high.Scale(round - oneHalf))
	}
	toward := middle.Sub(point).Unit()
	up := maths.V(0, 1, 0)
	if math.Abs(toward.Y) >= .9 {
		up = maths.V(1, 0, 0)
	}
	across := toward.Cross(up).Unit()
	other := toward.Cross(across)
	out := b.Across * oneHalf * math.Sqrt(along)
	turn := 2 * math.Pi * round
	return middle.Add(across.Scale(out * math.Cos(turn))).
		Add(other.Scale(out * math.Sin(turn)))
}

// From is the lamp's light as it reaches a point from the place on it that
// along and round name: the way there, how far the light travels, and the
// light. It is Light's answer for a lamp that has stood somewhere.
//
// A ball gives what its middle gives, from another way. A rectangle gives
// what its spot would from that place, times how squarely the rectangle is
// seen from the point, and nothing from behind.
func (b Broad) From(point, n maths.Vec, along, round float64) (toward maths.Vec,
	far float64, light maths.Light) {
	place := b.Stand(point, along, round)
	if !(b.Across > 0) {
		spot := b.Standing.(Spot)
		spot.At = place
		toward, far, light = spot.Light(point, n)
		facing := max(0, -toward.Dot(spot.Aim.Unit()))
		return toward, far, light.Scale(facing)
	}
	toward, far, light = b.Light(point, n)
	middle := b.Stands().Sub(point).Len()
	if light == (maths.Light{}) || middle == 0 {
		return toward, far, light
	}
	to := place.Sub(point)
	length := to.Len()
	// The ways to a disc spread out, so their mean leans less on a
	// surface than the way to its middle does. Over a disc of radius r at
	// distance d it is shorter by 2d / (d + root of d squared and r
	// squared), and the light is made up by as much, so that the ball
	// lights a surface as the point did.
	q := min(1, b.Across*oneHalf/middle)
	gain := (1 + math.Sqrt(1+q*q)) * oneHalf
	return to.Scale(1 / length), max(0, far+length-middle), light.Scale(gain)
}
