package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// prism is a hull with upright sides, half a metre deep and a metre high: its
// outline from above, once round, as how far ahead and to starboard each
// corner is.
func prism(outline ...[2]float64) []wake.Face {
	const deep, high = -0.5, 1
	var faces []wake.Face
	at := func(corner int, up float64) maths.Vec {
		place := outline[corner%len(outline)]
		return maths.V(place[0], up, place[1])
	}
	for one := range outline {
		faces = append(faces,
			wake.Face{at(one, deep), at(one+1, deep), at(one+1, high)},
			wake.Face{at(one, deep), at(one+1, high), at(one, high)},
			wake.Face{at(0, deep), at(one, deep), at(one+1, deep)})
	}
	return faces
}

// punt is a box four metres long and two broad, with a flat upright bow.
func punt() []wake.Face {
	return prism([2]float64{2, -1}, [2]float64{2, 1}, [2]float64{-2, 1},
		[2]float64{-2, -1})
}

// skiff is a punt with a sharp bow, whose two sides open aft from the stem as
// a square's corner does.
func skiff() []wake.Face {
	return prism([2]float64{2, 0}, [2]float64{1, 1}, [2]float64{-2, 1},
		[2]float64{-2, -1}, [2]float64{1, -1})
}

// trough is a hull of one section all along, open on top: the section's
// corners as how high and how far to starboard each is, from rail to rail by
// way of the bottom, and a flat end so far ahead of its middle and behind it.
func trough(long float64, section ...[2]float64) []wake.Face {
	var faces []wake.Face
	at := func(corner int, ahead float64) maths.Vec {
		return maths.V(ahead*long/2, section[corner][0], section[corner][1])
	}
	for one := range len(section) - 1 {
		faces = append(faces,
			wake.Face{at(one, -1), at(one, 1), at(one+1, 1)},
			wake.Face{at(one, -1), at(one+1, 1), at(one+1, -1)},
			wake.Face{at(0, 1), at(one, 1), at(one+1, 1)},
			wake.Face{at(0, -1), at(one, -1), at(one+1, -1)})
	}
	return faces
}

// keeled is a hull six metres long whose sides lean out from its keel, a
// metre for each metre up.
func keeled() []wake.Face {
	return trough(6, [2]float64{1, -1.5}, [2]float64{-0.5, 0},
		[2]float64{1, 1.5})
}

// skinOf is the outside of a body of some faces.
func skinOf(t *testing.T, faces []wake.Face) *Skin {
	t.Helper()
	body, err := wake.NewBody(faces)
	if err != nil {
		t.Fatal(err)
	}
	return NewSkin(faces, body.Berth(2))
}

// flat is water that stands so high everywhere.
func flat(high float64) func(east, south float64) float64 {
	return func(float64, float64) float64 { return high }
}

// goingOn is what a skin on flat water throws in a while a twenty-fourth of a
// second long, going so by its end.
func goingOn(skin *Skin, goes maths.Vec) []Jet {
	at := func(when float64) Moment {
		return Moment{When: when, Body: maths.Subspace{
			Origin: goes.Scale(when)}, Stands: flat(0), Comes: flat(0)}
	}
	return skin.Throws(at(-1.0/24), at(0))
}

// near fails the test where a number is not within a share of what is wanted.
func near(t *testing.T, name string, got, want, within float64) {
	t.Helper()
	if !(math.Abs(got-want) <= within*math.Abs(want)) {
		t.Errorf("%s: %.5g, not %.5g", name, got, want)
	}
}
