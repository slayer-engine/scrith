package wet

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// anyReach draws a body six metres long and four broad with water up to three
// metres over its middle at each of five stations, no film higher than what is
// damp, that has run on by some way.
func anyReach(t *rapid.T) *Reach {
	up, more := rapid.Float64Range(-3, 3), rapid.Float64Range(0, 1)
	made := &Reach{Aft: -3, Step: 1.5, Half: 2,
		Slants: rapid.Float64Range(-1, 1).Draw(t, "slants"),
		Slid:   rapid.Float64Range(0, 9).Draw(t, "slid"),
		Amount: rapid.Float64Range(0, 3).Draw(t, "amount")}
	for range 5 {
		film := Height{up.Draw(t, "film, port"), up.Draw(t, "film, starboard")}

		made.Damp = append(made.Damp, Height{
			film[0] + more.Draw(t, "damp over that, port"),
			film[1] + more.Draw(t, "damp over that, starboard")})
		for side := range film {
			if rapid.Bool().Draw(t, "film gone") {
				film[side] = math.Inf(-1)
				if rapid.Bool().Draw(t, "damp gone") {
					made.Damp[len(made.Damp)-1][side] = math.Inf(-1)
				}
			}
		}
		made.Film = append(made.Film, film)
	}
	return made
}

// anyPlace draws a place about such a body so high over its middle, and how wide
// a pixel sees it.
func anyPlace(t *rapid.T, up float64) (place maths.Vec, width float64) {
	return maths.V(rapid.Float64Range(-5, 5).Draw(t, "ahead"), up,
			rapid.Float64Range(-3, 3).Draw(t, "to starboard")),
		rapid.Float64Range(0, 0.4).Draw(t, "pixel")
}

// TestNoPlaceHasAFilmThatIsNotDamp
//
//	tests: Reach.On, Reach.shows, Look.Keeps, Look.Coats
//	behaviour: film never exceeds damp and gloss, normals and reflected light stay bounded
//	anti-test of: TestAnyBodyIsDryOverItsWater
//	added: 2026-12-24
func TestNoPlaceHasAFilmThatIsNotDamp(t *testing.T) {
	const hair = 1e-12
	rapid.Check(t, func(t *rapid.T) {
		place, width := anyPlace(t, rapid.Float64Range(-4, 5).Draw(t, "up"))
		look := anyReach(t).On(place, aslant, width)
		if !(look.Film >= 0 && look.Film <= look.Damp && look.Damp <= 1 &&
			look.Lost >= 0 && !math.IsNaN(look.Tilts.Len())) {
			t.Errorf("at %v it is %+v", place, look)
		}
		dry := rapid.Float64Range(0, 1).Draw(t, "gloss")
		gloss, index := look.Coats(dry, 0)
		if !(gloss >= dry-hair && gloss <= 1+hair &&
			index <= numbers.Glass+hair && index >= numbers.Index-hair) {
			t.Errorf("gloss %g is %g wet, and its index %g", dry, gloss, index)
		}
		if keeps := look.Keeps(dry); !(keeps <= 1 && keeps >= 1-numbers.Dark) {
			t.Errorf("wet as %+v it keeps %g of its light", look, keeps)
		}
	})
}

// TestAnyBodyIsDryOverItsWater
//
//	tests: Reach.On, Reach.under, Highest
//	behaviour: nowhere higher than its highest water, and what that frays by, is there film or damp
//	anti-test of: TestNoPlaceHasAFilmThatIsNotDamp
//	added: 2026-12-24
func TestAnyBodyIsDryOverItsWater(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		reach := anyReach(t)
		place, width := anyPlace(t, math.Max(-4, Highest(reach.Damp))+numbers.Frays+
			numbers.Soft+rapid.Float64Range(0, 2).Draw(t, "over that"))
		if look := reach.On(place, aslant, width); look.Film != 0 ||
			look.Damp != 0 || look.Tilts.Len() != 0 {
			t.Errorf("at %v it is %+v", place, look)
		}
	})
}
