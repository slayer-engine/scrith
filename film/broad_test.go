package film_test

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/film/mocks"
	"github.com/slayer-engine/scrith/maths"
)

// bulbAt is where the test's bulb stands.
var bulbAt = maths.V(0, 2, 0)

// bulb is a mock of a lamp that shines every way from bulbAt, four units a
// metre away, by the inverse square, its light starting beyond metres out.
func bulb(t *testing.T, beyond float64) *mocks.MockStanding {
	t.Helper()
	lamp := mocks.NewMockStanding(gomock.NewController(t))
	lamp.EXPECT().Stands().Return(bulbAt).AnyTimes()
	lamp.EXPECT().AtMost(gomock.Any()).DoAndReturn(func(d float64) float64 {
		return 4 / (d * d)
	}).AnyTimes()
	lamp.EXPECT().Light(gomock.Any(), gomock.Any()).DoAndReturn(
		func(p, _ maths.Vec) (maths.Vec, float64, maths.Light) {
			to := bulbAt.Sub(p)
			d := to.Len()
			if d <= beyond {
				return maths.Vec{}, 0, maths.Light{}
			}
			return to.Unit(), d - beyond, maths.Grey(4 / (d * d))
		}).AnyTimes()
	return lamp
}

// ball is the test's bulb made a ball across metres wide.
func ball(t *testing.T, beyond, across float64) film.Broad {
	t.Helper()
	made, err := film.Ball(bulb(t, beyond), across)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// hung is a spot above the floor, aimed down, made a rectangle.
func hung(t *testing.T, wide, high float64) film.Broad {
	t.Helper()
	made, err := film.Panel(film.Spot{At: bulbAt, Aim: maths.V(0, -3, 0),
		Strength: maths.Grey(4), Cone: 80 * maths.Degree,
		Soft: 20 * maths.Degree}, wide, high)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// each calls with every one of a pixel's samples' two numbers.
func each(samples int, along, round float64, call func(a, r float64)) {
	for i := range samples {
		call(film.OnLamp(i, samples, 0, along, round))
	}
}

// TestABallStandsEvenlyOnTheDiscThatFacesThePoint
//
//	tests: Broad.Stand, Ball
//	behaviour: a ball's places lie on the disc facing the point, half of them within root half its radius
//	added: 2026-12-28
//
//	ft:id=film.broad.a_ball_stands_evenly_on_its_disc
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallStandsEvenlyOnTheDiscThatFacesThePoint(t *testing.T) {
	t.Parallel()
	lamp := ball(t, 0, 1)
	for _, p := range []maths.Vec{maths.V(3, 0, 1), maths.V(0, -4, 0)} {
		facing := bulbAt.Sub(p).Unit()
		inner, sum := 0, maths.Vec{}
		each(4096, 0, 0, func(a, r float64) {
			off := lamp.Stand(p, a, r).Sub(bulbAt)
			sum = sum.Add(off)
			if off.Len() > .5+1e-12 || math.Abs(off.Dot(facing)) > 1e-12 {
				t.Fatalf("seen from %v, %v is off the disc", p, off)
			}
			if off.Len() < .5/math.Sqrt2 {
				inner++
			}
		})
		if math.Abs(float64(inner)/4096-.5) > .005 || sum.Len()/4096 > .005 {
			t.Errorf("from %v: %d inside half the area, mean off by %v",
				p, inner, sum.Scale(1.0/4096))
		}
	}
}

// TestABallsMiddleAndRimAreWhereAlongSays
//
//	tests: Broad.Stand
//	behaviour: along nought is a ball's very middle and along one its rim, whichever way round
//	anti-test of: TestABallStandsEvenlyOnTheDiscThatFacesThePoint
//	added: 2026-12-28
//
//	ft:id=film.broad.a_balls_middle_and_rim
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallsMiddleAndRimAreWhereAlongSays(t *testing.T) {
	t.Parallel()
	lamp, p := ball(t, 0, 3), maths.V(1, 0, 0)
	for _, round := range []float64{0, .25, .7} {
		if got := lamp.Stand(p, 0, round); got != bulbAt {
			t.Errorf("along nought, round %v: %v", round, got)
		}
		if got := lamp.Stand(p, 1, round).Sub(bulbAt).Len(); math.Abs(got-1.5) > 1e-12 {
			t.Errorf("along one, round %v: %v out", round, got)
		}
	}
}

// TestAPanelStandsEvenlyOverItsRectangle
//
//	tests: Broad.Stand, Broad.Sides, Panel
//	behaviour: a panel's places fill its rectangle, high going with up as nearly as its aim lets it
//	added: 2026-12-28
//
//	ft:id=film.broad.a_panel_stands_evenly_over_its_rectangle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPanelStandsEvenlyOverItsRectangle(t *testing.T) {
	t.Parallel()
	aim := maths.V(1, -1, 0)
	lamp, err := film.Panel(film.Spot{At: bulbAt, Aim: aim}, 1.6, .5)
	if err != nil {
		t.Fatal(err)
	}
	wide, high := lamp.Sides()
	if math.Abs(wide.Len()-1.6) > 1e-12 || math.Abs(high.Len()-.5) > 1e-12 ||
		math.Abs(wide.Y) > 1e-12 || !(high.Y > 0) ||
		math.Abs(wide.Dot(high)) > 1e-12 || math.Abs(high.Dot(aim)) > 1e-12 {
		t.Fatalf("sides %v and %v", wide, high)
	}
	var left, low int
	each(4096, 0, 0, func(a, r float64) {
		off := lamp.Stand(maths.Vec{}, a, r).Sub(bulbAt)
		x, y := off.Dot(wide)/(1.6*1.6), off.Dot(high)/(.5*.5)
		if math.Abs(x) > .5 || math.Abs(y) > .5 || math.Abs(off.Dot(aim)) > 1e-12 {
			t.Fatalf("%v is off the rectangle", off)
		}
		if x < 0 {
			left++
		}
		if y < 0 {
			low++
		}
	})
	if math.Abs(float64(left)/4096-.5) > .005 ||
		math.Abs(float64(low)/4096-.5) > .005 {
		t.Errorf("%d left of the middle and %d below it", left, low)
	}
}

// TestAPanelAimedStraightUpOrDownStillHasSides
//
//	tests: Broad.Sides
//	behaviour: a panel aimed straight up or down has its sides level, high toward minus Z
//	anti-test of: TestAPanelStandsEvenlyOverItsRectangle
//	added: 2026-12-28
//
//	ft:id=film.broad.a_panel_aimed_down_still_has_sides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPanelAimedStraightUpOrDownStillHasSides(t *testing.T) {
	t.Parallel()
	for _, aim := range []float64{-1, 1} {
		lamp, err := film.Panel(film.Spot{Aim: maths.V(0, aim, 0)}, 2, 3)
		if err != nil {
			t.Fatal(err)
		}
		wide, high := lamp.Sides()
		if !high.Near(maths.V(0, 0, -3), 1e-12) || math.Abs(wide.Y) > 1e-12 ||
			math.Abs(math.Abs(wide.X)-2) > 1e-12 {
			t.Errorf("aimed %v: sides %v and %v", aim, wide, high)
		}
	}
}

// TestABallLightsAsThePointAtItsMiddleDid
//
//	tests: Broad.From
//	behaviour: with nothing in the way a ball lights a tilted surface as its middle does, near and far
//	added: 2026-12-28
//
//	ft:id=film.broad.a_ball_lights_as_its_middle_did
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallLightsAsThePointAtItsMiddleDid(t *testing.T) {
	t.Parallel()
	const beyond = .1
	lamp := ball(t, beyond, .5)
	n := maths.V(.4, 1, .2).Unit()
	for _, p := range []maths.Vec{maths.V(0, 1.5, 0), maths.V(.6, 1, .1),
		maths.V(.3, .5, 0), maths.V(2, -28, 1)} {
		toward, _, light := lamp.Light(p, n)
		want := light.R * n.Dot(toward)
		var got float64
		each(4096, .2, .7, func(a, r float64) {
			way, far, l := lamp.From(p, n, a, r)
			got += l.R * max(0, n.Dot(way)) / 4096
			s := lamp.Stand(p, a, r)
			if !way.Near(s.Sub(p).Unit(), 1e-12) ||
				math.Abs(far-(s.Sub(p).Len()-beyond)) > 1e-12 {
				t.Fatalf("from %v: way %v, far %v for the place %v", p, way, far, s)
			}
		})
		if math.Abs(got/want-1) > .005 {
			t.Errorf("at %v the ball gives %v and the point %v", p, got, want)
		}
	}
}

// TestABallThatSendsNothingSendsNothingFromAnywhere
//
//	tests: Broad.From
//	behaviour: where its middle sends no light, and at its very middle, a ball answers as the point does
//	anti-test of: TestABallLightsAsThePointAtItsMiddleDid
//	added: 2026-12-28
//
//	ft:id=film.broad.a_dark_ball_is_dark_from_anywhere
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABallThatSendsNothingSendsNothingFromAnywhere(t *testing.T) {
	t.Parallel()
	p := maths.V(0, 1.95, 0)
	if _, _, light := ball(t, .1, 2).From(p, p, .5, .5); light != (maths.Light{}) {
		t.Errorf("inside where the light starts: %v", light)
	}
	middle := mocks.NewMockStanding(gomock.NewController(t))
	middle.EXPECT().Stands().Return(bulbAt).AnyTimes()
	middle.EXPECT().Light(bulbAt, gomock.Any()).
		Return(maths.V(0, 1, 0), 0.0, maths.Grey(7))
	lamp, err := film.Ball(middle, 1)
	if err != nil {
		t.Fatal(err)
	}
	way, far, light := lamp.From(bulbAt, maths.Vec{}, .5, .5)
	if way != maths.V(0, 1, 0) || far != 0 || light != maths.Grey(7) {
		t.Errorf("at the middle: %v, %v, %v", way, far, light)
	}
}

// summed is the light on a surface at p facing n from a rectangle aimed
// down, added up from side by side small spots, those hidden left out.
func summed(spot film.Spot, wide, high float64, p, n maths.Vec, side int,
	hidden func(maths.Vec) bool) float64 {
	var sum float64
	for x := range side {
		for z := range side {
			small := spot
			small.At = spot.At.Add(maths.V(
				wide*((float64(x)+.5)/float64(side)-.5), 0,
				high*((float64(z)+.5)/float64(side)-.5)))
			if hidden != nil && hidden(small.At) {
				continue
			}
			toward, _, light := small.Light(p, n)
			facing := max(0, -toward.Dot(spot.Aim.Unit()))
			sum += light.R * facing * max(0, n.Dot(toward))
		}
	}
	return sum / float64(side*side)
}

// TestAPanelLightsAsSoManySmallSpotsDo
//
//	tests: Broad.From, OnLamp
//	behaviour: a panel gives what 200 by 200 small spots over it give, close by, far and at the cone's edge
//	added: 2026-12-28
//
//	ft:id=film.broad.a_panel_lights_as_small_spots_do
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPanelLightsAsSoManySmallSpotsDo(t *testing.T) {
	t.Parallel()
	lamp := hung(t, 1.6, 1.9)
	spot := lamp.Standing.(film.Spot)
	up := maths.V(0, 1, 0)
	for _, p := range []maths.Vec{maths.V(0, 1.2, 0), maths.V(.9, 0, -.3),
		maths.V(5, 0, 2), maths.V(0, -60, 0)} {
		want := summed(spot, 1.6, 1.9, p, up, 200, nil)
		var got float64
		each(4096, .1, .3, func(a, r float64) {
			way, _, light := lamp.From(p, up, a, r)
			got += light.R * max(0, up.Dot(way)) / 4096
		})
		if math.Abs(got/want-1) > .005 {
			t.Errorf("at %v the panel gives %v, the small spots %v", p, got, want)
		}
	}
	far := maths.V(0, -60, 0)
	toward, _, light := spot.Light(far, up)
	_, _, panel := lamp.From(far, up, .5, .5)
	if math.Abs(panel.R/(light.R*-toward.Dot(spot.Aim.Unit()))-1) > .005 {
		t.Errorf("far off and straight on: %v, the spot %v", panel, light)
	}
}

// TestAPanelLightsNothingBehindIt
//
//	tests: Broad.From
//	behaviour: a place behind a panel is dark, even inside a cone wider than a quarter turn
//	anti-test of: TestAPanelLightsAsSoManySmallSpotsDo
//	added: 2026-12-28
//
//	ft:id=film.broad.a_panel_lights_nothing_behind_it
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPanelLightsNothingBehindIt(t *testing.T) {
	t.Parallel()
	lamp, err := film.Panel(film.Spot{At: bulbAt, Aim: maths.V(0, -1, 0),
		Strength: maths.Grey(4), Cone: 170 * maths.Degree}, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	p := maths.V(2, 3, 0)
	if _, _, light := lamp.Light(p, p); light == (maths.Light{}) {
		t.Fatal("the spot itself should reach behind, or this holds nothing")
	}
	each(64, 0, 0, func(a, r float64) {
		if _, _, light := lamp.From(p, p, a, r); light != (maths.Light{}) {
			t.Errorf("behind the panel: %v", light)
		}
	})
}

// beyondChord is the area of a disc of radius r that lies further than d
// from its middle, to one side of a straight line.
func beyondChord(r, d float64) float64 {
	d = max(-r, min(r, d))
	return r*r*math.Acos(d/r) - d*math.Sqrt(r*r-d*d)
}

// behindEdge is whether the way from p, on the floor, to place passes
// through a screen at height one that covers everything where axis is
// under nought.
func behindEdge(p, place, axis maths.Vec) bool {
	return p.Add(place.Sub(p).Scale(1/place.Y)).Dot(axis) < 0
}

// TestAnEdgeShadesAsMuchOfALampAsItHides
//
//	tests: Broad.From, OnLamp
//	behaviour: behind an edge, pixels of 64 samples see on average the share of a lamp paper says
//	added: 2026-12-28
//
//	ft:id=film.broad.an_edge_shades_as_much_as_it_hides
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEdgeShadesAsMuchOfALampAsItHides(t *testing.T) {
	t.Parallel()
	disc, window := ball(t, 0, 1), hung(t, 1, 1)
	shown := func(lamp film.Broad, p, axis maths.Vec, along, round float64) float64 {
		seen := 0
		each(64, along, round, func(a, r float64) {
			if !behindEdge(p, lamp.Stand(p, a, r), axis) {
				seen++
			}
		})
		return float64(seen) / 64
	}
	// the screen's edge lies along Z and then along X: across a panel's
	// wide side, and across its high side
	for _, axis := range []maths.Vec{maths.V(1, 0, 0), maths.V(0, 0, 1)} {
		for step := -12; step <= 12; step++ {
			p := axis.Scale(float64(step) * .05)
			// the plane through p and the edge cuts the disc's plane in
			// a line this far from its middle
			facing := bulbAt.Sub(p).Unit()
			normal := axis.Add(maths.V(0, p.Dot(axis), 0))
			in := normal.Sub(facing.Scale(normal.Dot(facing)))
			off := normal.Dot(bulbAt.Sub(p)) / in.Len()
			wantDisc := beyondChord(.5, -off) / (math.Pi * .25)
			// a rectangle at height two is hidden past minus p
			wantWindow := max(0, min(1, .5+p.Dot(axis)))
			// a pixel is turned as chance has it: the pixels agree with
			// paper on average, and no one of them is out by more than
			// four samples of its 64, which is what two numbers in 64
			// places can promise of a straight edge
			for _, c := range []struct {
				name string
				lamp film.Broad
				want float64
			}{{"ball", disc, wantDisc}, {"panel", window, wantWindow}} {
				var mean float64
				for turn := range 97 {
					got := shown(c.lamp, p, axis, float64(turn)/97,
						math.Mod(float64(turn)*(math.Sqrt2-1), 1))
					mean += got / 97
					if math.Abs(got-c.want) > 4.0/64 {
						t.Errorf("%s at %v turned %d: %v, paper says %v",
							c.name, p, turn, got, c.want)
					}
				}
				if math.Abs(mean-c.want) > .003 {
					t.Errorf("%s at %v: %v on average, paper says %v", c.name,
						p, mean, c.want)
				}
			}
		}
	}
}

// TestAPanelsLightBehindAnEdgeIsWhatShowsOfItGives
//
//	tests: Broad.From
//	behaviour: behind an edge a panel lights a sheet as the small spots that show over it do
//	added: 2026-12-28
//
//	ft:id=film.broad.a_panels_light_behind_an_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPanelsLightBehindAnEdgeIsWhatShowsOfItGives(t *testing.T) {
	t.Parallel()
	lamp, up := hung(t, 1.6, 1.9), maths.V(0, 1, 0)
	spot := lamp.Standing.(film.Spot)
	for _, axis := range []maths.Vec{maths.V(1, 0, 0), maths.V(0, 0, 1)} {
		for _, at := range []float64{-.5, -.2, 0, .3} {
			p := axis.Scale(at)
			hidden := func(s maths.Vec) bool { return behindEdge(p, s, axis) }
			want := summed(spot, 1.6, 1.9, p, up, 200, hidden)
			full := summed(spot, 1.6, 1.9, p, up, 200, nil)
			var got float64
			for turn := range 32 {
				each(64, float64(turn)/32, math.Mod(float64(turn)*(math.Sqrt2-1), 1),
					func(a, r float64) {
						if hidden(lamp.Stand(p, a, r)) {
							return
						}
						way, _, light := lamp.From(p, up, a, r)
						got += light.R * max(0, up.Dot(way)) / (64 * 32)
					})
			}
			if math.Abs(got-want) > .005*full {
				t.Errorf("at %v: %v, the small spots %v of %v", p, got, want, full)
			}
		}
	}
}

// TestALampNextToNoSizeShadesAllOrNothing
//
//	tests: Broad.Stand
//	behaviour: a ball a micrometre across shows all of itself past an edge or none, as a point does
//	anti-test of: TestAnEdgeShadesAsMuchOfALampAsItHides
//	added: 2026-12-28
//
//	ft:id=film.broad.a_tiny_ball_shades_all_or_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampNextToNoSizeShadesAllOrNothing(t *testing.T) {
	t.Parallel()
	lamp, axis := ball(t, 0, 1e-6), maths.V(1, 0, 0)
	for _, at := range []float64{-.01, .01} {
		p := axis.Scale(at)
		each(64, .3, .6, func(a, r float64) {
			if behindEdge(p, lamp.Stand(p, a, r), axis) != (at < 0) {
				t.Errorf("at %v a tiny ball is not all one side", p)
			}
		})
	}
}

// TestABroadLampIsItsMiddleToWhoeverAsksNoMore
//
//	tests: Broad
//	behaviour: as a lamp, a broad lamp is the lamp it was made from, where it stands and at its most
//	added: 2026-12-28
//
//	ft:id=film.broad.a_broad_lamp_is_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestABroadLampIsItsMiddleToWhoeverAsksNoMore(t *testing.T) {
	t.Parallel()
	lamp := hung(t, 2, 2)
	var emitter film.Emitter = lamp
	p, n := maths.V(1, 0, 1), maths.V(0, 1, 0)
	way, far, light := emitter.Light(p, n)
	w, f, l := lamp.Standing.Light(p, n)
	if way != w || far != f || light != l || lamp.Stands() != bulbAt ||
		lamp.AtMost(2) != 1 {
		t.Errorf("%v %v %v at %v, at most %v", way, far, light, lamp.Stands(),
			lamp.AtMost(2))
	}
}

// TestALampThatHasStoodSomewhereIsNotItsMiddle
//
//	tests: Broad.From
//	behaviour: the light from a place on a lamp comes another way than the light from its middle
//	anti-test of: TestABroadLampIsItsMiddleToWhoeverAsksNoMore
//	added: 2026-12-28
//
//	ft:id=film.broad.a_stood_lamp_is_not_its_middle
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampThatHasStoodSomewhereIsNotItsMiddle(t *testing.T) {
	t.Parallel()
	lamp, p, n := hung(t, 2, 2), maths.V(1, 0, 1), maths.V(0, 1, 0)
	way, _, _ := lamp.From(p, n, .9, .1)
	middle, _, _ := lamp.Light(p, n)
	if way.Near(middle, .1) {
		t.Errorf("from the corner the light comes as from the middle: %v", way)
	}
}

// TestNoSizeIsNoBroadLamp
//
//	tests: Ball, Panel
//	behaviour: a size that is not a positive number, a spot as a ball and a panel aimed nowhere refused
//	anti-test of: TestASizeThatIsANumberMakesABroadLamp
//	added: 2026-12-28
//
//	ft:id=film.broad.no_size_is_no_broad_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestNoSizeIsNoBroadLamp(t *testing.T) {
	t.Parallel()
	spot := film.Spot{Aim: maths.V(0, -1, 0)}
	for _, size := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := film.Ball(bulb(t, 0), size); err == nil {
			t.Errorf("a ball %v across was made", size)
		}
		if _, err := film.Panel(spot, size, 1); err == nil {
			t.Errorf("a panel %v wide was made", size)
		}
		if _, err := film.Panel(spot, 1, size); err == nil {
			t.Errorf("a panel %v high was made", size)
		}
	}
	if _, err := film.Ball(spot, 1); err == nil {
		t.Error("a spot was made a ball")
	}
	if _, err := film.Panel(film.Spot{}, 1, 1); err == nil {
		t.Error("a panel aimed no way was made")
	}
}

// TestEveryLampStandsInItsOwnPlace
//
//	tests: OnLamp
//	behaviour: a pixel's samples spread along a lamp one to a part, and no two lamps go together
//	added: 2026-12-28
//
//	ft:id=film.broad.every_lamp_stands_in_its_own_place
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestEveryLampStandsInItsOwnPlace(t *testing.T) {
	t.Parallel()
	var parts [64]int
	for i := range 64 {
		a, r := film.OnLamp(i, 64, 0, .25, .5)
		b, s := film.OnLamp(i, 64, 1, .25, .5)
		parts[int(a*64)]++
		if a < 0 || a >= 1 || r < 0 || r >= 1 {
			t.Fatalf("sample %d is at %v, %v", i, a, r)
		}
		if math.Abs(a-b) < .1 || math.Abs(r-s) < .1 {
			t.Fatalf("sample %d: two lamps at %v, %v and %v, %v", i, a, r, b, s)
		}
	}
	for part, count := range parts {
		if count != 1 {
			t.Fatalf("part %d has %d samples", part, count)
		}
	}
}

// TestOneSampleOfOneStandsInTheTurnsPlace
//
//	tests: OnLamp
//	behaviour: a pixel of one sample stands half way along past its turn, and at its turn round
//	anti-test of: TestEveryLampStandsInItsOwnPlace
//	added: 2026-12-28
//
//	ft:id=film.broad.one_sample_stands_at_the_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestOneSampleOfOneStandsInTheTurnsPlace(t *testing.T) {
	t.Parallel()
	a, r := film.OnLamp(0, 1, 0, .75, .25)
	if math.Abs(a-.25) > 1e-12 || r != .25 {
		t.Errorf("one sample stands at %v, %v", a, r)
	}
}

// TestWithNoEdgeInTheWayAPanelShowsWhole
//
//	tests: Broad.Stand
//	behaviour: with its edge far off to one side every place on a panel is seen from the sheet
//	anti-test of: TestAPanelsLightBehindAnEdgeIsWhatShowsOfItGives
//	added: 2026-12-28
//
//	ft:id=film.broad.with_no_edge_a_panel_shows_whole
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWithNoEdgeInTheWayAPanelShowsWhole(t *testing.T) {
	t.Parallel()
	lamp, p := hung(t, 1.6, 1.9), maths.V(3, 0, 0)
	each(64, .4, .8, func(a, r float64) {
		if behindEdge(p, lamp.Stand(p, a, r), maths.V(1, 0, 0)) {
			t.Errorf("a place at %v, %v is hidden", a, r)
		}
	})
}

// TestASizeThatIsANumberMakesABroadLamp
//
//	tests: Ball, Panel
//	behaviour: a positive size makes a ball of a bulb and a panel of a spot, holding what it was given
//	added: 2026-12-28
//
//	ft:id=film.broad.a_size_makes_a_broad_lamp
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestASizeThatIsANumberMakesABroadLamp(t *testing.T) {
	t.Parallel()
	if lamp := ball(t, 0, .5); lamp.Across != .5 || lamp.Wide != 0 {
		t.Errorf("%+v", lamp)
	}
	if lamp := hung(t, 1.6, 1.9); lamp.Across != 0 || lamp.Wide != 1.6 ||
		lamp.High != 1.9 {
		t.Errorf("%+v", lamp)
	}
}
