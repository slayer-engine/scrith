package wake

import (
	"math"
	"testing"
)

// breadth is how broad the loads of these tests are, in metres.
const breadth = 8.0

// loaded is the water behind a round load that presses the surface as
// exp(-(pi r/b)²), b being its breadth, as Darmon, Benzaquen and Raphael
// (Journal of Fluid Mechanics 738, R3, 2014) load it, going at a Froude
// number U/sqrt(g b) through water stirred at a speed. The load is a
// millimetre deep, and the window holds so many steps to a breadth and so
// many ahead.
func loaded(t *testing.T, froude, stirring, steps float64, ahead int) (
	*Window, []float64) {
	t.Helper()
	const deep, squares, side = 1e-3, 81, 0.05
	window := &Window{Step: breadth / steps, Ahead: ahead, Across: 2048}
	window.Aft = -0.8 * window.Step * float64(window.Ahead)
	window.Port = -window.Step * float64(window.Across) / 2
	grid := plan{step: side * breadth, ahead: squares, across: squares}
	grid.aft = -grid.step * (squares - 1) / 2
	grid.port = grid.aft
	cut := layer{bottom: -deep, share: make([]float32, squares*squares)}
	for index := range cut.share {
		ahead, across := grid.middle(index%squares, index/squares)
		cut.share[index] = float32(math.Exp(-math.Pow(
			math.Pi*math.Hypot(ahead, across)/breadth, 2)))
	}
	heights, err := window.heights([]layer{cut}, grid,
		going{froude * math.Sqrt(gravity*breadth), Water{Stirred: stirring}},
		0)
	if err != nil {
		t.Fatal(err)
	}
	return window, heights
}

// tallest is the angle from the track, in degrees, along which the waves
// behind a load stand tallest, and how tall they stand along each angle
// asked of it: the greatest height times the root of the distance, which
// far waves keep, over the after half of the window.
func tallest(window *Window, heights []float64) (angle float64,
	along func(degrees float64) float64) {
	along = func(degrees float64) float64 {
		sin, cos := math.Sincos(degrees * math.Pi / 180)
		var most float64
		for index := 0.4; index < 0.7; index += 1e-4 {
			distance := index * window.Step * float64(window.Ahead)
			column := int((-distance*cos - window.Aft) / window.Step)
			row := int((distance*sin - window.Port) / window.Step)
			if row >= window.Across {
				break
			}
			height := heights[row*window.Ahead+column]
			most = math.Max(most, math.Abs(height)*math.Sqrt(distance))
		}
		return most
	}
	var most float64
	for degrees := 0.0; degrees < 25; degrees += 0.1 {
		if here := along(degrees); here > most {
			angle, most = degrees, here
		}
	}
	return angle, along
}

// kelvin is the half angle of Kelvin's wedge, in degrees: the arc sine of
// a third.
var kelvin = math.Asin(1.0/3) * 180 / math.Pi

// TestSlowLoadsWavesStandTallestAtKelvinsAngle
//
//	tests: Window.heights, working.answer
//	behaviour: at Froude number 0.5 the tallest waves lie by 19.47 degrees
//	anti-test of: TestFastLoadsWavesStandTallestWellInside
//	added: 2026-12-23
func TestSlowLoadsWavesStandTallestAtKelvinsAngle(t *testing.T) {
	window, heights := loaded(t, 0.5, 0, 16, 2048)
	angle, along := tallest(window, heights)
	if math.Abs(angle-kelvin) > 1.5 {
		t.Errorf("the tallest waves lie at %.2f degrees", angle)
	}
	if outside := along(24); outside > along(angle)/5 {
		t.Errorf("outside the wedge they stand %.3g, inside %.3g", outside,
			along(angle))
	}
}

// TestFastLoadsWavesStandTallestWellInside
//
//	tests: Window.heights, working.answer
//	behaviour: from Froude 1.5 the angle is Darmon's 0.2243 over the number
//	anti-test of: TestSlowLoadsWavesStandTallestAtKelvinsAngle
//	added: 2026-12-23
func TestFastLoadsWavesStandTallestWellInside(t *testing.T) {
	const law = 0.2243 * 180 / math.Pi
	for _, froude := range []float64{1.5, 2} {
		window, heights := loaded(t, froude, 0, 8, 4096)
		angle, _ := tallest(window, heights)
		if want := law / froude; math.Abs(angle-want) > 0.12*want {
			t.Errorf("at Froude number %v the tallest waves lie at %.2f "+
				"degrees, not %.2f", froude, angle, want)
		}
	}
}

// onTrack is the heights along the row nearest the middle of the track.
func onTrack(window *Window, heights []float64) []float64 {
	row := window.Across / 2
	return heights[row*window.Ahead : (row+1)*window.Ahead]
}

// TestWavesBehindABodyAreAsLongAsItsSpeedMakesThem
//
//	tests: Window.heights, numbers
//	behaviour: waves square to the track are 2 pi U²/g long, within a fiftieth
//	anti-test of: TestNoWaveRunsAheadOfABody
//	added: 2026-12-23
func TestWavesBehindABodyAreAsLongAsItsSpeedMakesThem(t *testing.T) {
	const froude = 0.6
	window, heights := loaded(t, froude, 0, 16, 2048)
	line := onTrack(window, heights)
	var crossings []float64
	for index := len(line) / 4; index < len(line)*7/10; index++ {
		one, other := line[index-1], line[index]
		if one < 0 && other >= 0 {
			crossings = append(crossings, float64(index)-other/(other-one))
		}
	}
	count := len(crossings) - 1
	if count < 5 {
		t.Fatalf("only %d waves trail", count)
	}
	length := (crossings[count] - crossings[0]) * window.Step /
		float64(count)
	want := 2 * math.Pi * froude * froude * breadth
	if math.Abs(length-want) > want/50 {
		t.Fatalf("the waves are %.3f metres long, not %.3f", length, want)
	}
}

// TestNoWaveRunsAheadOfABody
//
//	tests: Window.heights, working.fade, working.slant
//	behaviour: three breadths ahead the water is flat, and behind it waves
//	anti-test of: TestWavesBehindABodyAreAsLongAsItsSpeedMakesThem
//	added: 2026-12-23
func TestNoWaveRunsAheadOfABody(t *testing.T) {
	window, heights := loaded(t, 0.6, 0, 16, 2048)
	line := onTrack(window, heights)
	var ahead, behind float64
	for index, height := range line {
		place := window.Aft + float64(index)*window.Step
		switch {
		case place > 3*breadth:
			ahead = math.Max(ahead, math.Abs(height))
		case place < -3*breadth:
			behind = math.Max(behind, math.Abs(height))
		}
	}
	if ahead > 0.03*behind {
		t.Fatalf("ahead the water stands %.3g, behind %.3g", ahead, behind)
	}
}

// crests are the heights of the waves on the track behind a load, crest by
// crest, against how far behind it each stands, from so far to so far.
func crests(window *Window, heights []float64, from, to float64) (far,
	high []float64) {
	line := onTrack(window, heights)
	for index := 1; index < len(line)-1; index++ {
		behind := -window.Aft - float64(index)*window.Step
		if behind > from && behind < to && line[index] > line[index-1] &&
			line[index] >= line[index+1] {
			far, high = append(far, behind), append(high, line[index])
		}
	}
	return far, high
}

// TestStirredWaterWearsWavesByTheirLength
//
//	tests: Window.heights, working.answer, going
//	behaviour: waves square to the track fall as exp(-2sg/U³) of the way aft
//	anti-test of: TestStillWaterWearsNoWave
//	added: 2026-12-23
func TestStirredWaterWearsWavesByTheirLength(t *testing.T) {
	const stirring = 0.05
	for _, froude := range []float64{0.5, 0.6} {
		speed := froude * math.Sqrt(gravity*breadth)
		rate := 2 * stirring * gravity / math.Pow(speed, 3)
		window, whole := loaded(t, froude, 0, 16, 2048)
		_, worn := loaded(t, froude, stirring, 16, 2048)
		far, high := crests(window, whole, 40, 300)
		_, low := crests(window, worn, 40, 300)
		if len(low) != len(high) || len(high) < 8 {
			t.Fatalf("%d crests became %d", len(high), len(low))
		}
		for index, behind := range far {
			got, want := low[index]/high[index], math.Exp(-rate*behind)
			if math.Abs(got-want) > 0.06*want {
				t.Errorf("at Froude number %v, %.0f metres aft %.3f of the "+
					"wave is left, not %.3f", froude, behind, got, want)
			}
		}
	}
}

// TestStillWaterWearsNoWave
//
//	tests: Window.heights, working.fade
//	behaviour: in still water crests fall only as the root of the way aft
//	anti-test of: TestStirredWaterWearsWavesByTheirLength
//	added: 2026-12-23
func TestStillWaterWearsNoWave(t *testing.T) {
	window, heights := loaded(t, 0.6, 0, 16, 2048)
	far, high := crests(window, heights, 60, 500)
	first := high[0] * math.Sqrt(far[0])
	for index, behind := range far {
		if part := high[index] * math.Sqrt(behind) / first; part < 0.85 ||
			part > 1.15 {
			t.Errorf("%.0f metres aft a crest is %.3f of what it was",
				behind, part)
		}
	}
}

// TestWindowHoldsLongWavesAndSharesShortOnes
//
//	tests: holding, numbers
//	behaviour: a grid holds waves of eight steps whole and of four not at all
//	anti-test of: TestWindowInsideTakesWhatTheOuterLeaves
//	added: 2026-12-23
func TestWindowHoldsLongWavesAndSharesShortOnes(t *testing.T) {
	for _, each := range []struct{ steps, want float64 }{{8, 1}, {20, 1},
		{4, 0}, {3, 0}, {16.0 / 3, 0.5}} {
		if got := holding(2*math.Pi/each.steps, 1); math.Abs(got-
			each.want) > 1e-9 {
			t.Errorf("a wave of %.3g steps is held by %v", each.steps, got)
		}
	}
	held := numbers(16, 0.5)
	if len(held) != 7 || held[0].value != 0 ||
		math.Abs(held[6].value+2*math.Pi/8) > 1e-12 {
		t.Errorf("of 16 samples it holds %v", held)
	}
}

// TestWindowInsideTakesWhatTheOuterLeaves
//
//	tests: felt, dealt, working.answer
//	behaviour: an inner window feels only the layers its waves reach down to
//	anti-test of: TestWindowHoldsLongWavesAndSharesShortOnes
//	added: 2026-12-23
func TestWindowInsideTakesWhatTheOuterLeaves(t *testing.T) {
	cuts := []layer{{top: 0, bottom: -1}, {top: -1, bottom: -4},
		{top: -4, bottom: -20}, {top: -20, bottom: -40}}
	if got := len(felt(cuts, 0)); got != 4 {
		t.Errorf("the outermost feels %d layers", got)
	}
	if got := len(felt(cuts, 0.2)); got != 2 {
		t.Errorf("inside a window stepped 0.2 it feels %d layers", got)
	}
	if got := len(felt(cuts, 100)); got != 4 {
		t.Errorf("inside a window stepped 100 it feels %d layers", got)
	}
	if dealt(0) != 1 || math.Abs(dealt(math.Pi)-4/(math.Pi*math.Pi)) >
		1e-12 {
		t.Errorf("dealing leaves %v of a wave of two steps",
			dealt(math.Pi))
	}
}

// TestWindowWhoseSidesAreNoPowersOfTwoIsRefused
//
//	tests: Window.heights, Body.raise
//	behaviour: a side of 48 samples is refused either way, by name
//	anti-test of: TestPatternIsTheSameWhicheverWayTheFacesAreGiven
//	added: 2026-12-23
func TestWindowWhoseSidesAreNoPowersOfTwoIsRefused(t *testing.T) {
	body := bodyOf(t, box(-1, 1, -0.3, 0.3, -0.5, 0.5))
	for _, sides := range [][2]int{{48, 64}, {64, 48}} {
		window := windowOver(body.Wetted(), 0.1, sides[0], sides[1])
		_, err := body.raise(going{speed: 3}, []*Window{window})
		if err == nil {
			t.Errorf("a window %d by %d was worked out", sides[0], sides[1])
		}
	}
}

// TestPatternIsTheSameWhicheverWayTheFacesAreGiven
//
//	tests: Body.raise, Window.heights
//	behaviour: faces turned over and in another order raise the same waves
//	anti-test of: TestWindowWhoseSidesAreNoPowersOfTwoIsRefused
//	added: 2026-12-23
func TestPatternIsTheSameWhicheverWayTheFacesAreGiven(t *testing.T) {
	faces := box(-1, 1, -0.3, 0.3, -0.5, 0.5)
	turned := make([]Face, len(faces))
	for index, face := range faces {
		turned[len(faces)-1-index] = Face{face[2], face[1], face[0]}
	}
	one, other := raisedBy(t, faces, 3), raisedBy(t, turned, 3)
	for index := range 50 {
		ahead := 1.5 - 0.1*float64(index)
		if apart := math.Abs(one.At(ahead, 0.7).Height -
			other.At(ahead, 0.7).Height); apart > 1e-3 {
			t.Fatalf("at %.1f they are %.4g apart", ahead, apart)
		}
	}
}
