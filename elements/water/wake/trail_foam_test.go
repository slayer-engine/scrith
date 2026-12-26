package wake

import (
	"math"
	"testing"
)

// foamyRound is the way of the skiff going round to starboard fast on a wide
// circle, its pattern on the sea after some seconds, and the one it would have
// if it had come straight.
func foamyRound(t *testing.T, speed, now float64) (way Way, raised,
	steady *Raised) {
	t.Helper()
	way = roundabout(80, speed)
	voyage, err := NewVoyage(skiff(), way, Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	return way, roundAt(t, voyage, now), foamingAt(t, speed)
}

// TestFoamLiesAlongTheWayABodyCame
//
//	tests: trail.white, trail.pattern, Voyage.At
//	behaviour: round a bend as much lies on its track as if it had come straight
//	anti-test of: TestNoFoamLiesAsternOfABodyThatTurned
//	added: 2026-12-23
func TestFoamLiesAlongTheWayABodyCame(t *testing.T) {
	const speed, now, aft = 6, 7, -4
	way, raised, steady := foamyRound(t, speed, now)
	for back := 4.0; back < 30; back += 2 {
		for _, off := range []float64{-0.3, 0, 0.3} {
			ahead, across := cameTo(way, now, now-back/speed, aft, off)
			got := raised.White(ahead, across).Layers()
			want := steady.White(aft-back, off).Layers()
			if !(want > 0.2) || math.Abs(got-want) > 0.15*want+0.05 {
				t.Errorf("%g back and %g off lie %g layers, not %g", back, off,
					got, want)
			}
		}
	}
}

// TestNoFoamLiesAsternOfABodyThatTurned
//
//	tests: trail.white
//	behaviour: straight astern, where it never was, the water is all but clear
//	anti-test of: TestFoamLiesAlongTheWayABodyCame
//	added: 2026-12-23
func TestNoFoamLiesAsternOfABodyThatTurned(t *testing.T) {
	const speed, now, aft = 6, 7, -4
	_, raised, steady := foamyRound(t, speed, now)
	for back := 26.0; back < 36; back += 2 {
		got := raised.White(aft-back, 0).Layers()
		if was := steady.White(aft-back, 0).Layers(); got > was/10 {
			t.Errorf("%g astern lie %g layers, and %g had it come straight",
				back, got, was)
		}
	}
}

// drawnAt is how far back a lane of a state that goes at four metres a second
// has its waves and its foam, at three marks three metres apart that the body
// went past at some paces and times.
func drawnAt(paces, when []float64) (back, gone []float64) {
	one := &lane{state: &state{stand: Stand{Speed: 4}}}
	one.drawn(paces, &track{step: 3, when: when})
	return one.back, one.gone
}

// TestFoamIsAsFarBackAsItIsOld
//
//	tests: lane.drawn
//	behaviour: past a slower stretch foam is back by its age, waves by length
//	anti-test of: TestABodyThatNeverChangedHasAllWhereItWent
//	added: 2026-12-23
func TestFoamIsAsFarBackAsItIsOld(t *testing.T) {
	back, gone := drawnAt([]float64{2, 2, 3}, []float64{10, 8.5, 7.3})
	for index, want := range [][2]float64{{0, 0}, {12, 6}, {19.68, 10.8}} {
		if math.Abs(back[index]-want[0]) > 1e-9 ||
			math.Abs(gone[index]-want[1]) > 1e-9 {
			t.Errorf("mark %d has its waves %g back and its foam %g, not %v",
				index, back[index], gone[index], want)
		}
	}
}

// TestABodyThatNeverChangedHasAllWhereItWent
//
//	tests: lane.drawn
//	behaviour: at one pace waves and foam both lie as far back as the track goes
//	anti-test of: TestFoamIsAsFarBackAsItIsOld
//	added: 2026-12-23
func TestABodyThatNeverChangedHasAllWhereItWent(t *testing.T) {
	back, gone := drawnAt([]float64{4, 4, 4}, []float64{10, 9.25, 8.5})
	for index := range back {
		if want := 3 * float64(index); math.Abs(back[index]-want) > 1e-9 ||
			math.Abs(gone[index]-want) > 1e-9 {
			t.Errorf("mark %d has its waves %g back and its foam %g, not %g",
				index, back[index], gone[index], want)
		}
	}
}
