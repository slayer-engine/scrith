package medium

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// What the grove anti-tests choose, each by its reason.
const (
	// antiGroveFarShare is how many times the width of the whole grid of
	// trees a place is taken from its first tree: far outside any bucket.
	antiGroveFarShare = 100
	// antiGroveBeyond is how many canopy radii from its tree a point is
	// taken, to lie outside it.
	antiGroveBeyond = 2
	// antiGroveAbove is how far above the depth of the mist a point is.
	antiGroveAbove = 1
	// antiGroveLobe is an asymmetry that is not the one the grid test gave.
	antiGroveLobe = 0.5
	// antiGroveSeconds is how long a still-weather grove is ticked.
	antiGroveSeconds = 10
	// antiGroveWalkStart and antiGroveWalkEnd are the places a still mist
	// is looked at along the x axis.
	antiGroveWalkStart, antiGroveWalkEnd = -5, 5
)

// TestAnotherSeedGroveIsNotTheAuthoredOne
//
//	tests: Grove.Density
//	behaviour: the authored grove with another seed does not have the densities authored for the first
//	anti-test of: TestAuthoredGrovePatchNoiseAtFixedCoordinates
//	added: 2026-12-10
func TestAnotherSeedGroveIsNotTheAuthoredOne(t *testing.T) {
	weather := aGrove10AppearanceContractsWeatherRead(t)
	weather.Seed++
	slope := aGrove10AppearanceContractsSlope{
		level:   picked(t, "a-grove-10-appearance-contracts-level"),
		acrossX: picked(t, "a-grove-10-appearance-contracts-across-x"),
		acrossZ: picked(t, "a-grove-10-appearance-contracts-across-z"),
	}
	grove, err := NewGrove(weather,
		aGrove10AppearanceContractsTreesRead(t), slope.height)
	if err != nil {
		t.Fatal(err)
	}
	file, err := os.Open(aGrove10AppearanceContractsRecordFile)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	tolerance := picked(t, "a-grove-10-appearance-contracts-tolerance")
	scan := bufio.NewScanner(file)
	for scan.Scan() {
		if strings.HasPrefix(scan.Text(), "#") {
			continue
		}
		var at time.Duration
		var x, y, z, want float64
		if _, err := fmt.Sscan(scan.Text(), &at, &x, &y, &z, &want); err != nil {
			t.Fatal(err)
		}
		if got := grove.Tick(at).Density(maths.V(x, y, z)); math.Abs(got-
			want) > tolerance {
			return
		}
	}
	if err := scan.Err(); err != nil {
		t.Fatal(err)
	}
	t.Errorf("a grove of another seed has every authored density")
}

// TestAQueryFarFromEveryTreeVisitsNone
//
//	tests: Grove.nearby
//	behaviour: a query far outside the grid of trees visits none of them
//	anti-test of: TestGroveQueryVisitsTheSameTreesAtAnyDepth
//	added: 2026-12-10
func TestAQueryFarFromEveryTreeVisitsNone(t *testing.T) {
	grid := groveContractSized(t)
	far := antiGroveFarShare * grid.spacing * float64(grid.across)
	at := maths.V(far, nought, far)
	for _, depth := range []float64{picked(t, "grove-contract-shallow-mist"),
		picked(t, "grove-contract-deep-mist")} {
		if got := len(gridGrove(t, depth, nought).nearby(at)); got != nought {
			t.Errorf("a query far from the trees visits %d at depth %v", got,
				depth)
		}
	}
}

// TestNoMistAboveTheDepthOfAGroveUnderACanopy
//
//	tests: Grove.Density
//	behaviour: under a canopy but above the depth of the mist there is none
//	anti-test of: TestGroveBucketsStillFindTheCanopies
//	added: 2026-12-10
func TestNoMistAboveTheDepthOfAGroveUnderACanopy(t *testing.T) {
	grid := groveContractSized(t)
	depth := picked(t, "grove-contract-shallow-mist")
	grove := gridGrove(t, depth, nought)
	above := maths.V(picked(t, "grove-contract-under-row")*grid.spacing,
		depth+antiGroveAbove,
		picked(t, "grove-contract-under-column")*grid.spacing)
	if got := grove.Density(above); got != nought {
		t.Errorf("mist %v above the depth of the mist", got)
	}
}

// TestAGroveDoesNotSayAnAsymmetryItWasNotGiven
//
//	tests: Grove.Asymmetry
//	behaviour: a grove given one asymmetry does not say another, ticked or not
//	anti-test of: TestGroveSaysItsAsymmetry
//	added: 2026-12-10
func TestAGroveDoesNotSayAnAsymmetryItWasNotGiven(t *testing.T) {
	mist := picked(t, "grove-contract-shallow-mist")
	given := picked(t, "grove-contract-lobe-sample")
	grove := gridGrove(t, mist, given)
	if grove.Asymmetry() == antiGroveLobe {
		t.Fatalf("the lobe given is the one asked against")
	}
	if other := gridGrove(t, mist, antiGroveLobe); other.Asymmetry() ==
		grove.Asymmetry() {
		t.Errorf("two groves of different lobes say %v", other.Asymmetry())
	}
	ticked, ok := grove.Tick(time.Second).(lobed)
	if !ok || ticked.Asymmetry() == antiGroveLobe {
		t.Errorf("a ticked grove says %v, %v", ticked, ok)
	}
}

// TestAStillMistIsNotCarriedByTime
//
//	tests: Grove.Tick
//	behaviour: a mist with no wind has the same density along a walk after a tick as before it
//	anti-test of: TestGroveCoverageWindAndGroundAffectTheField
//	added: 2026-12-10
func TestAStillMistIsNotCarriedByTime(t *testing.T) {
	weather, tree, level := groveMoving(t)
	weather.Wind = origin
	grove, err := NewGrove(weather, []Canopy{tree}, level.ground)
	if err != nil {
		t.Fatal(err)
	}
	later := grove.Tick(antiGroveSeconds * time.Second)
	for x := float64(antiGroveWalkStart); x < antiGroveWalkEnd; x++ {
		at := maths.V(x, picked(t, "grove-moving-height"), nought)
		if now, then := later.Density(at), grove.Density(at); now != then {
			t.Fatalf("a still mist moved at %v: %v to %v", at, then, now)
		}
	}
}

// TestAThinMistIsNothingBeyondItsWideCanopy
//
//	tests: NewGrove
//	behaviour: a thin mist under a wide canopy is nothing beyond the canopy's radius
//	anti-test of: TestThinMistDoesNotExplodeTheCanopyIndex
//	added: 2026-12-10
func TestAThinMistIsNothingBeyondItsWideCanopy(t *testing.T) {
	weather := GroveWeather{Extinction: picked(t, "grove-refused-extinction"),
		Depth: picked(t, "grove-thin-depth"), Coverage: unity}
	radius := picked(t, "grove-thin-radius")
	wide := Canopy{Radius: radius, Height: picked(t, "grove-thin-height")}
	grove, err := NewGrove(weather, []Canopy{wide}, groveLevel{nought}.ground)
	if err != nil {
		t.Fatal(err)
	}
	beyond := maths.V(antiGroveBeyond*radius,
		picked(t, "grove-thin-point-height"), nought)
	if got := grove.Density(beyond); got != nought {
		t.Errorf("mist %v beyond the canopy", got)
	}
}
