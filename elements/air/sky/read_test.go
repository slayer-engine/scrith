package sky

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/spectrum"
)

// stepped is a sky whose table is worked out by hand, not by the air:
// the red of a point is its row and the green its column, so that a
// reading between points is the index it falls at.
func stepped() *Sky {
	sky := &Sky{source: maths.V(0, 0, -1)}
	for rise := range skyRises {
		for round := range skyRounds {
			sky.table[rise][round] = maths.RGB(float64(rise),
				float64(round), 1)
		}
	}
	return sky
}

// toward is the way at an altitude and a way round from the source of
// stepped, which looks along minus z.
func toward(altitude, about float64) maths.Vec {
	return maths.V(math.Sin(about)*math.Cos(altitude), math.Sin(altitude),
		-math.Cos(about)*math.Cos(altitude))
}

// TestLightIsTheTableReadBetweenItsPoints
//
//	tests: Sky.Light
//	behaviour: a way between table points reads the blend of the four near
//	anti-test of: TestLightBelowTheHorizonIsTheHorizons
//	added: 2026-12-10
func TestLightIsTheTableReadBetweenItsPoints(t *testing.T) {
	altitude, about := 0.6, 1.1
	got := stepped().Light(toward(altitude, about))
	row := math.Sqrt(altitude/(math.Pi/2)) * (skyRises - 1)
	column := about / math.Pi * (skyRounds - 1)
	if math.Abs(got.R-row) > 1e-9 || math.Abs(got.G-column) > 1e-9 ||
		math.Abs(got.B-1) > 1e-9 {
		t.Errorf("light %v, wanted row %v column %v", got, row, column)
	}
}

// TestLightBelowTheHorizonIsTheHorizons
//
//	tests: Sky.Light
//	behaviour: a way below the horizon reads the horizon's light; both sides read alike
//	anti-test of: TestLightIsTheTableReadBetweenItsPoints
//	added: 2026-12-10
func TestLightBelowTheHorizonIsTheHorizons(t *testing.T) {
	sky := stepped()
	if below, level := sky.Light(toward(-0.5, 1.1)),
		sky.Light(toward(0, 1.1)); below != level {
		t.Errorf("below the horizon %v, at it %v", below, level)
	}
	if east, west := sky.Light(toward(0.6, 1.1)),
		sky.Light(toward(0.6, -1.1)); math.Abs(east.G-west.G) > 1e-9 {
		t.Errorf("one side %v, the other %v", east, west)
	}
	if high := sky.Light(toward(0.6, 1.1)); high == sky.Light(toward(0, 1.1)) {
		t.Error("a high way read the same as the horizon")
	}
}

// TestSkiesAddEachSkysLight
//
//	tests: Skies.Light
//	behaviour: the skies' light is each one's added, and no skies are dark
//	anti-test of: TestOneSkyAmongSkiesIsNotDoubled
//	added: 2026-12-10
func TestSkiesAddEachSkysLight(t *testing.T) {
	way := toward(0.3, 0.7)
	one := stepped().Light(way)
	if got := (Skies{stepped(), stepped()}).Light(way); got != one.Add(one) {
		t.Errorf("two skies gave %v, wanted %v", got, one.Add(one))
	}
	if got := (Skies{}).Light(way); got != (maths.Light{}) {
		t.Errorf("no skies gave %v", got)
	}
}

// TestOneSkyAmongSkiesIsNotDoubled
//
//	tests: Skies.Light
//	behaviour: skies of one sky give that sky's light once, never twice
//	anti-test of: TestSkiesAddEachSkysLight
//	added: 2026-12-10
func TestOneSkyAmongSkiesIsNotDoubled(t *testing.T) {
	way := toward(0.3, 0.7)
	one := stepped().Light(way)
	got := (Skies{stepped()}).Light(way)
	if got != one {
		t.Errorf("one sky among skies gave %v, wanted %v", got, one)
	}
	if got == one.Add(one) {
		t.Errorf("one sky among skies gave its light twice: %v", got)
	}
}

// TestASkyReadBackIsTheSameLight
//
//	tests: FromBytes, Sky.Bytes
//	behaviour: bytes of a sky read back as the same sky
//	anti-test of: TestFromBytesRefusesBytesOfAnotherLength
//	added: 2026-12-10
func TestASkyReadBackIsTheSameLight(t *testing.T) {
	sky := stepped()
	read, err := FromBytes(sky.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if *read != *sky {
		t.Fatal("the sky read back is not the sky written")
	}
}

// TestNewWorksOutABlueSkyOverhead
//
//	tests: New
//	behaviour: a sky lit by a low sun from 1222 m is lit overhead, bluer
//	anti-test of: TestNewRefusesAHeightOutsideTheAir
//	added: 2026-12-10
func TestNewWorksOutABlueSkyOverhead(t *testing.T) {
	overhead := tableSky(t).Light(maths.V(0, 1, 0))
	if overhead.R <= 0 || overhead.G <= 0 || overhead.B <= overhead.R {
		t.Errorf("light overhead %v, wanted lit and bluer than red",
			overhead)
	}
}

// TestNewRefusesAWayThatPointsNowhere
//
//	tests: New
//	behaviour: a light with no direction is refused, with no table worked
//	anti-test of: TestNewWorksOutABlueSkyOverhead
//	added: 2026-12-10
func TestNewRefusesAWayThatPointsNowhere(t *testing.T) {
	_, err := New(measure.Metres(1222), maths.V(0, 0, 0),
		spectrum.Sunlight(), 1e5)
	if err == nil {
		t.Fatal("a light from nowhere gave a sky")
	}
}

// TestNewRefusesAHeightOutsideTheAir
//
//	tests: New
//	behaviour: a height below the ground is refused by the first look
//	anti-test of: TestNewWorksOutABlueSkyOverhead
//	added: 2026-12-10
func TestNewRefusesAHeightOutsideTheAir(t *testing.T) {
	_, err := New(measure.Metres(-1), maths.V(0, 1, 0),
		spectrum.Sunlight(), 1e5)
	if err == nil {
		t.Fatal("a height under the ground gave a sky")
	}
}
