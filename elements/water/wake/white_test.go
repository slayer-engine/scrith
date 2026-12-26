package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/foam"
)

// foamingAt is the pattern of the skiff at a speed, on the sea with nothing
// stirring it.
func foamingAt(t *testing.T, speed float64) *Raised {
	t.Helper()
	raised, err := bodyOf(t, skiff()).Raise(speed, Seawater(0))
	if err != nil {
		t.Fatal(err)
	}
	return raised
}

// TestAFastBodyLeavesALaneThatFades
//
//	tests: whitening.over, whitening.follow, Raised.White, Raised.Whitens
//	behaviour: it is white astern, less so further on, and less when slower
//	anti-test of: TestWaterThatTakesNoFoamStaysClear
//	added: 2026-12-23
func TestAFastBodyLeavesALaneThatFades(t *testing.T) {
	fast, slow := foamingAt(t, 8), foamingAt(t, 5)
	// its after end is four metres aft
	near, far := fast.White(-8, 0).Layers(), fast.White(-30, 0).Layers()
	if !(near > 1 && far < 0.7*near && far > 0.05) {
		t.Errorf("four metres astern lie %g layers, and 26 astern %g", near,
			far)
	}
	if less := slow.White(-8, 0).Layers(); !(less < near/2) ||
		!(slow.Whitens() < fast.Whitens()/2) || !(slow.Whitens() > 1) {
		t.Errorf("slower it leaves %g over %g square metres, and faster %g "+
			"over %g", less, slow.Whitens(), near, fast.Whitens())
	}
	for name, place := range map[string][2]float64{"ahead": {1, 0},
		"far to the side": {-3, 15}, "past the pattern": {900, 0}} {
		if lies := fast.White(place[0], place[1]); lies != (foam.Foam{}) {
			t.Errorf("%s of it lies %+v", name, lies)
		}
	}
}

// TestWaterThatTakesNoFoamStaysClear
//
//	tests: whitening.over, Raised.White, Raised.Whitens
//	behaviour: at the same speed water that takes no foam has none anywhere
//	anti-test of: TestAFastBodyLeavesALaneThatFades
//	added: 2026-12-23
func TestWaterThatTakesNoFoamStaysClear(t *testing.T) {
	raised := raisedBy(t, skiff(), 8)
	for index, window := range raised.Windows() {
		if window.Brief != nil || window.Lasting != nil {
			t.Errorf("window %d has room for foam", index)
		}
	}
	if lies := raised.White(-8, 0); lies != (foam.Foam{}) ||
		raised.Whitens() != 0 || (&Raised{}).Whitens() != 0 {
		t.Errorf("astern lies %+v, and %g square metres in all", lies,
			raised.Whitens())
	}
}

// sloped is a small window's heights where they climb so much for each metre
// ahead and across.
func sloped(window *Window, ahead, across float64) []float64 {
	heights := make([]float64, window.Ahead*window.Across)
	for index := range heights {
		x, z := window.place(index)
		heights[index] = ahead*x + across*z
	}
	return heights
}

// TestASteepFrontSpills
//
//	tests: Window.spilling
//	behaviour: water that falls away ahead at a half whitens, but not in a body
//	anti-test of: TestABackAndAGentleFaceDoNotSpill
//	added: 2026-12-23
func TestASteepFrontSpills(t *testing.T) {
	window := pond()
	inside := make([]bool, window.Ahead*window.Across)
	middle := len(inside)/2 + window.Ahead/2
	inside[middle] = true
	made := window.spilling(sloped(window, -0.5, 0), inside)
	steeper := window.spilling(sloped(window, -mostLean, 0), inside)
	if !(made[middle+1] > 0 && made[middle+1] < steeper[middle+1]) ||
		steeper[middle+1] != spilled {
		t.Errorf("a front at a half makes %g, and the steepest %g",
			made[middle+1], steeper[middle+1])
	}
	if made[middle] != 0 || made[0] != 0 {
		t.Errorf("in the body it makes %g, and at the edge %g", made[middle],
			made[0])
	}
}

// TestABackAndAGentleFaceDoNotSpill
//
//	tests: Window.spilling
//	behaviour: a gentle front, a steep back and a slope to the side make none
//	anti-test of: TestASteepFrontSpills
//	added: 2026-12-23
func TestABackAndAGentleFaceDoNotSpill(t *testing.T) {
	window := pond()
	inside := make([]bool, window.Ahead*window.Across)
	for name, climbs := range map[string][2]float64{"a gentle front": {-0.25, 0},
		"a back": {0.5, 0}, "a side": {0, 0.5}} {
		for index, made := range window.spilling(sloped(window, climbs[0],
			climbs[1]), inside) {
			if made != 0 {
				t.Fatalf("%s makes %g at sample %d", name, made, index)
			}
		}
	}
}

// followed is how much foam lies in each column of a pond, in layers over its
// rows, where a second of making whitens one spot of it by 100 and the water
// goes aft at five metres a second past a body that is on some samples.
func followed(water Water, spot int, inside []bool) (*Window, []foam.Foam) {
	window := pond()
	makes := make([]float64, len(inside))
	makes[spot] = 100
	foaming{window, makes, inside}.whiten(going{5, water}, 1, nil)
	columns := make([]foam.Foam, window.Ahead)
	for index, brief := range window.Brief {
		if !inside[index] {
			column := index % window.Ahead
			columns[column].Brief += float64(brief)
			columns[column].Lasting += float64(window.Lasting[index])
		}
	}
	return window, columns
}

// openWater is a pond's samples with no body on any.
func openWater() []bool { return make([]bool, 200*100) }

// TestFoamGoesAftAndAges
//
//	tests: foaming.whiten, Window.foams, Window.keep, strew
//	behaviour: what is made at a spot is all still there aft, less what faded
//	anti-test of: TestNoFoamGoesAhead
//	added: 2026-12-23
func TestFoamGoesAftAndAges(t *testing.T) {
	const row, column = 50, 150
	for _, water := range []Water{{Foams: 1, Lasts: 1}, {Foams: 0.5, Lasts: 3}} {
		_, columns := followed(water, row*200+column, openWater())
		// a step of a tenth at five metres a second is a fiftieth of a second
		fresh := foam.Foam{}.Made(100.0 / 50 * water.Foams)
		for _, back := range []int{0, 1, 90} {
			want := fresh.Times(foam.Left(float64(back)/50, water.Lasts))
			got := columns[column-back]
			if math.Abs(got.Brief-want.Brief) > 1e-5 ||
				math.Abs(got.Lasting-want.Lasting) > 1e-5 {
				t.Errorf("%+v: %d columns aft lies %+v, not %+v", water, back,
					got, want)
			}
		}
	}
}

// TestNoFoamGoesAhead
//
//	tests: foaming.whiten, strew
//	behaviour: ahead of where it is made there is none, and it spreads slowly
//	anti-test of: TestFoamGoesAftAndAges
//	added: 2026-12-23
func TestNoFoamGoesAhead(t *testing.T) {
	const row, column = 50, 150
	window, columns := followed(Water{Foams: 1, Lasts: 1}, row*200+column,
		openWater())
	for ahead := column + 1; ahead < window.Ahead; ahead++ {
		if columns[ahead] != (foam.Foam{}) {
			t.Fatalf("column %d has %+v", ahead, columns[ahead])
		}
	}
	// nine metres aft it has spread as what is mixed does, by the root of the
	// way it came: half a metre off lies this much of what lies in the middle
	at := row*window.Ahead + column - 90
	got := float64(window.Brief[at+5*window.Ahead] / window.Brief[at])
	if want := math.Exp(-0.5 * 0.5 / (4 * strewn * 9)); math.Abs(got-want) >
		0.03*want {
		t.Errorf("half a metre off lies %g of the middle's, not %g", got, want)
	}
}

// TestABodyPushesFoamOutToItsSides
//
//	tests: foaming.swept, push, foaming.toTheSide
//	behaviour: foam that a body comes over lies beside it after, none of it lost
//	anti-test of: TestPushedFoamKeepsToItsBelt
//	added: 2026-12-23
func TestABodyPushesFoamOutToItsSides(t *testing.T) {
	const row, column = 50, 150
	inside := openWater()
	for across := 46; across < 56; across++ {
		for ahead := 90; ahead < 120; ahead++ {
			inside[across*200+ahead] = true
		}
	}
	water := Water{Foams: 1, Lasts: 1}
	window, columns := followed(water, row*200+column, inside)
	_, open := followed(water, row*200+column, openWater())
	if got, want := columns[80], open[80]; math.Abs(got.Brief-want.Brief) >
		1e-5 || math.Abs(got.Lasting-want.Lasting) > 1e-5 {
		t.Errorf("past the body lies %+v, not %+v", got, want)
	}
	middle, side := row*200+80, 45*200+80
	if !(window.Brief[side] > 3*window.Brief[middle]) {
		t.Errorf("behind it lies %g, and beside that %g",
			window.Brief[middle], window.Brief[side])
	}
	// the water right by it runs on under what counts as the body
	if by, in := window.Brief[45*200+100], window.Brief[46*200+100]; !(in > 0) ||
		in > by {
		t.Errorf("by the body lies %g, and at its edge %g", by, in)
	}
}

// TestPushedFoamKeepsToItsBelt
//
//	tests: push
//	behaviour: it is most by the side and none is laid past the belt's width
//	anti-test of: TestABodyPushesFoamOutToItsSides
//	added: 2026-12-23
func TestPushedFoamKeepsToItsBelt(t *testing.T) {
	rows := make([]foam.Foam, 20)
	rows[10], rows[11] = foam.Foam{Brief: 1}, foam.Foam{Lasting: 2}
	push(rows, rows[10:12], 9, -1, 4)
	var all foam.Foam
	for row, lies := range rows {
		all = all.Plus(lies)
		if (row < 6 || row > 9) && lies != (foam.Foam{}) {
			t.Errorf("row %d has %+v", row, lies)
		}
		if row > 6 && row < 10 && lies.Brief <= rows[row-1].Brief {
			t.Errorf("row %d has %g, and the one further off %g", row,
				lies.Brief, rows[row-1].Brief)
		}
	}
	if math.Abs(all.Brief-1) > 1e-12 || math.Abs(all.Lasting-2) > 1e-12 {
		t.Errorf("all of it is %+v", all)
	}
}

// painted is a window with the same foam at every sample.
func painted(window *Window, layers float32) *Window {
	window.foams()
	for index := range window.Brief {
		window.Brief[index], window.Lasting[index] = layers, layers/2
	}
	return window
}

// TestTheFinestWindowShowsItsOwnFoam
//
//	tests: Raised.White, Window.white, Window.take
//	behaviour: in its middle a window's own foam shows, and round it the other's
//	anti-test of: TestNoFoamIsReadPastTheWindows
//	added: 2026-12-23
func TestTheFinestWindowShowsItsOwnFoam(t *testing.T) {
	outer := painted(windowAt(-50, -25, 1, 100, 50), 0.25)
	inner := painted(pond(), 0.75)
	raised := &Raised{windows: []*Window{outer, inner}}
	for name, each := range map[string]struct{ ahead, least, most float64 }{
		"the inner's middle": {0.33, 0.75, 0.75},
		"the inner's border": {-9, 0.3, 0.7},
		"the outer's own":    {-35.2, 0.25, 0.25}} {
		got := raised.White(each.ahead, 0.17)
		if got.Brief < each.least-1e-7 || got.Brief > each.most+1e-7 ||
			math.Abs(got.Lasting-got.Brief/2) > 1e-7 {
			t.Errorf("in %s lies %+v", name, got)
		}
	}
	rows := make([]foam.Foam, outer.Across)
	outer.take(inner, 50, rows)
	if rows[25].Brief != 0.75 || rows[2] != (foam.Foam{}) {
		t.Errorf("it took %+v at its middle and %+v at its side", rows[25],
			rows[2])
	}
}

// TestNoFoamIsReadPastTheWindows
//
//	tests: Raised.White
//	behaviour: past a pattern's edge, and in a window with none, there is none
//	anti-test of: TestTheFinestWindowShowsItsOwnFoam
//	added: 2026-12-23
func TestNoFoamIsReadPastTheWindows(t *testing.T) {
	raised := &Raised{windows: []*Window{painted(pond(), 1)}}
	for _, place := range [][2]float64{{-9.9, 0}, {500, 0}, {0, -40}} {
		if lies := raised.White(place[0], place[1]); lies != (foam.Foam{}) {
			t.Errorf("at %v lies %+v", place, lies)
		}
	}
	bare := &Raised{windows: []*Window{pond()}}
	if lies := bare.White(0, 0); lies != (foam.Foam{}) {
		t.Errorf("on bare water lies %+v", lies)
	}
}
