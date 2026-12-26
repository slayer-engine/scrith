package wet

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// aslant is the way out of a flared side that leans back a little.
var aslant = maths.V(0.2, 0.5, 0.9).Unit()

// TestTheFilmIsTheOneThatWasSettledOn
//
//	tests: Reach.On, Reach.runs, Reach.shows, sloped, Look.Coats, Look.Keeps
//	behaviour: near and distant samples preserve the reference tilt, edge, gloss and darkening
//	anti-test of: TestTheWatersEdgeIsDrawnOutInFingers
//	added: 2026-12-24
func TestTheFilmIsTheOneThatWasSettledOn(t *testing.T) {
	const near = 1e-9
	reach := washedTo(3, 1)
	reach.Slid = 0.7
	for _, each := range []struct {
		ahead, up, width float64
		want             Look
	}{
		{0.37, -1, 0, Look{1, 1, maths.V(0.0366638695, 0.0041525541,
			-0.0969688318), 0.0012}},
		{2.32, 0.95, 0, Look{0.1126887070, 1, maths.V(-0.0022631457,
			-0.0004597426, 0.0006976812), 0.0012}},
		{3.42, 2.05, 0, Look{0, 0.4426728321, maths.Vec{}, 0.0012}},
		{0.37, -1, 0.03, Look{1, 1, maths.V(-0.0039408145, -0.0012572202,
			0.0107617557), 0.0127318311}},
		{1.77, 0.4, 0.05, Look{1, 1, maths.V(0.0118934899, -0.0122554191,
			0.0295873232), 0.0126359650}},
		{2.17, 0.8, 0.08, Look{1, 1, maths.V(-0.0037428127, 0.0014976530,
			-0.0056123487), 0.0050612462}}} {
		got := reach.On(maths.V(each.ahead, each.up, 1.9), aslant, each.width)
		if !(math.Abs(got.Film-each.want.Film) <= near &&
			math.Abs(got.Damp-each.want.Damp) <= near &&
			math.Abs(got.Lost-each.want.Lost) <= near &&
			got.Tilts.Near(each.want.Tilts, near)) {
			t.Errorf("%g up it is %+v, not %+v", each.up, got, each.want)
		}
	}
	gloss, index := Look{Film: half}.Coats(0.3, 0)
	keeps := Look{Damp: half}.Keeps(0.2)
	if !(math.Abs(gloss-0.65) <= near && math.Abs(index-1.4165) <= near &&
		math.Abs(keeps-0.856) <= near) || Films != (Drying{0.35, 6}) ||
		Damps != (Drying{0.02, 48}) {
		t.Errorf("half wet its gloss is %g, its index %g, and it keeps %g; it "+
			"dries by %v and %v", gloss, index, keeps, Films, Damps)
	}
}

// half is a half.
const half = 0.5

// TestTheWatersEdgeIsDrawnOutInFingers
//
//	tests: Reach.shows, Reach.On
//	behaviour: film and damp edges vary above and below their lines within the stated limits
//	anti-test of: TestTheFilmIsTheOneThatWasSettledOn
//	added: 2026-12-24
func TestTheWatersEdgeIsDrawnOutInFingers(t *testing.T) {
	const looks = 2000
	reach, most := washedTo(1, 1), Known().Frays+Known().Soft
	for name, each := range map[string]struct {
		line  float64
		shown func(Look) float64
	}{"film": {1, func(look Look) float64 { return look.Film }},
		"damp": {2, func(look Look) float64 { return look.Damp }}} {
		over, under := 0, 0
		for index := range looks {
			ahead := 8*float64(index)/looks - 4
			at := func(up float64) float64 {
				return each.shown(reach.On(maths.V(ahead, each.line+up, 2),
					toStarboard, 0))
			}
			if at(most) != 0 || at(-most) != 1 {
				t.Fatalf("%g ahead the %s runs too far", ahead, name)
			}
			if at(0.12) > 0 {
				over++
			}
			if at(-0.12) < 1 {
				under++
			}
		}
		if over < looks/20 || under < looks/20 || over+under > looks {
			t.Errorf("of %d places the %s is over its line in %d, and short "+
				"of it in %d", looks, name, over, under)
		}
	}
}
