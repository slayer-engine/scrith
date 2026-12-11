package terrace

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/slayer-engine/scrith/mesh"
)

// the numbers the anti-tests are made with
const (
	// oneTreadRise is a rise taller than any test map, metres, so the
	// flight has one tread and no riser. Picked.
	oneTreadRise = 1000.0
	// finerFall is the fall of the channel the deterministic anti-test
	// lays beside the test's: twice it. Picked: any other fall.
	finerFall = 2 * testFall
	// atTheEnd is where the channel's water lands for the run-back
	// anti-test: the far end of the longer channel. Picked.
	atTheEnd = 120.0
)

// TestTheMarginIsNotATreadsLevel
//
//	tests: Laid.Level
//	behaviour: a place in the margin has no tread's level, only the graded
//	anti-test of: TestEachTreadIsLevel
//	added: 2026-12-10
func TestTheMarginIsNotATreadsLevel(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		margins := 0
		for x := probeStep; x < float64(samples-1)*spacing; x += probeStep {
			for z := probeStep; z < float64(samples-1)*spacing; z += probeStep {
				depth := laid.depth(x, z)
				if !laid.Holds(x, z) || depth < clearOfOutline ||
					depth > laid.Margin()-clearOfOutline {
					continue
				}
				margins++
				if _, held := laid.Level(x, z); held {
					t.Fatalf("%s: (%g, %g) is in the margin and "+
						"holds a tread's level", name, x, z)
				}
			}
		}
		if margins == 0 {
			t.Fatalf("%s: no place in the margin was probed", name)
		}
	}
}

// TestTheMarginsOwnEarthDoesNotBalance
//
//	tests: Tread
//	behaviour: a margin's cut and fill differ where it is graded
//	anti-test of: TestCutAndFillBalance
//	added: 2026-12-10
func TestTheMarginsOwnEarthDoesNotBalance(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		unbalanced := false
		for _, tread := range laid.Treads {
			larger := max(tread.MarginCut, tread.MarginFill)
			unbalanced = unbalanced || math.Abs(tread.MarginCut-
				tread.MarginFill) > balanceShare*larger
		}
		if !unbalanced {
			t.Errorf("%s: every margin balances by itself", name)
		}
	}
}

// TestAFlightOfOneTreadHasNoRiserAndNoWall
//
//	tests: Riser, Laid.Walls
//	behaviour: a flight whose rise tops the hill has no riser and no wall
//	anti-test of: TestWallsStandAtTheRiserEdges
//	added: 2026-12-10
func TestAFlightOfOneTreadHasNoRiserAndNoWall(t *testing.T) {
	flight := testFlight(slanted)
	flight.Rise = oneTreadRise
	flight.Grade = oneTreadRise
	laid, err := Lay(flight, plane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(laid.Treads) != 1 || len(laid.Risers) != 0 ||
		len(laid.Walls()) != 0 {
		t.Errorf("%d treads, %d risers and %d walls", len(laid.Treads),
			len(laid.Risers), len(laid.Walls()))
	}
}

// TestInsideTheOutlineTheGroundIsMade
//
//	tests: Laid.Cut, Laid.Topsoil
//	behaviour: past the margin the made ground stands off the natural
//	anti-test of: TestNothingOutsideTheOutlineChanges
//	added: 2026-12-10
func TestInsideTheOutlineTheGroundIsMade(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		drawn := surveyMesh(t, each.ground)
		_, soil := madeGround(t, laid, each.ground)
		moved := 0
		for x := probeStep; x < float64(samples-1)*spacing; x += probeStep {
			for z := probeStep; z < float64(samples-1)*spacing; z += probeStep {
				if laid.depth(x, z) < laid.Margin()+clearOfOutline ||
					!laid.Holds(x, z) {
					continue
				}
				was, _ := heightOn(drawn, x, z)
				now, onTread := heightOn(soil, x, z)
				if onTread && math.Abs(now-was) > levelTolerance {
					moved++
				}
			}
		}
		if moved == 0 {
			t.Errorf("%s: no place past the margin moved", name)
		}
	}
}

// TestTheCutGroundTurnsTheWayTheDrawnGroundDoes
//
//	tests: Laid.Cut
//	behaviour: ground wound up is cut up, and wound down is cut down
//	anti-test of: TestTheCutGroundIsWoundOneWay
//	added: 2026-12-10
func TestTheCutGroundTurnsTheWayTheDrawnGroundDoes(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		drawn := surveyMesh(t, each.ground)
		var turned [][3]int
		for _, face := range drawn.Faces() {
			turned = append(turned, [3]int{face[0], face[2], face[1]})
		}
		over, err := mesh.New(drawn.Points(), turned, nil, false)
		if err != nil {
			t.Fatal(err)
		}
		for way, ground := range map[string]*mesh.Mesh{"up": drawn,
			"down": over} {
			cut, err := laid.Cut(ground)
			if err != nil {
				t.Fatalf("%s, wound %s: %v", name, way, err)
			}
			if woundDown(cut) != (way == "down") {
				t.Errorf("%s: ground wound %s is cut wound the other way",
					name, way)
			}
		}
	}
}

// TestTheMadeGroundStepsAtARiser
//
//	tests: Laid.Cut, Laid.Topsoil
//	behaviour: across a riser's contour the made ground steps
//	anti-test of: TestNoStepAlongTheOutline
//	added: 2026-12-10
func TestTheMadeGroundStepsAtARiser(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	cut, soil := madeGround(t, laid, plane())
	var line [][2]float64
	for _, riser := range laid.Risers {
		for _, each := range riser.Lines {
			if len(each) > len(line) {
				line = each
			}
		}
	}
	deep := 1
	for at := 1; at+1 < len(line); at++ {
		if laid.depth(line[at][0], line[at][1]) >
			laid.depth(line[deep][0], line[deep][1]) {
			deep = at
		}
	}
	place := line[deep]
	way := rightOf(line[deep-1], line[deep+1])
	right := topOf(t, place[0]+way[0]*reachAcross,
		place[1]+way[1]*reachAcross, cut, soil)
	left := topOf(t, place[0]-way[0]*reachAcross,
		place[1]-way[1]*reachAcross, cut, soil)
	if math.Abs(right-left) <= stepTolerance {
		t.Errorf("the ground at a riser steps %g m", right-left)
	}
}

// TestATaperHoldsNothingWhereItMeetsTheOutline
//
//	tests: Taper
//	behaviour: a taper holds nothing at the outline and more further in
//	anti-test of: TestTapersHoldTheirDrops
//	added: 2026-12-10
func TestATaperHoldsNothingWhereItMeetsTheOutline(t *testing.T) {
	for name, each := range maps {
		laid := laidOn(t, each.ground, each.outline)
		met := 0
		for _, taper := range laid.Tapers {
			most, outline := 0.0, 0.0
			for at, place := range taper.Line {
				most = max(most, taper.Drops[at])
				if laid.depth(place[0], place[1]) < clearOfOutline {
					met++
					outline = max(outline, math.Abs(taper.Drops[at]))
				}
			}
			if outline > stepTolerance {
				t.Errorf("%s: a taper holds %g m on the outline", name,
					outline)
			}
			if most <= stepTolerance {
				t.Errorf("%s: a taper holds nothing anywhere", name)
			}
		}
		if met == 0 {
			t.Errorf("%s: no taper met the outline", name)
		}
	}
}

// TestADifferentOutlineLaysDifferentTreads
//
//	tests: Lay
//	behaviour: the same ground under another outline gives other treads
//	anti-test of: TestTerracesAreDeterministic
//	added: 2026-12-10
func TestADifferentOutlineLaysDifferentTreads(t *testing.T) {
	one := laidOn(t, plane(), slanted)
	other := laidOn(t, plane(), overTop)
	if reflect.DeepEqual(one.Treads, other.Treads) {
		t.Error("two outlines laid the same treads")
	}
}

// TestAFlightThatCanBeLaidIsNotRefused
//
//	tests: Lay, Laid.Topsoil
//	behaviour: a convex flight, a rise on level ground and a convex tilled outline are taken
//	anti-test of: TestAFlightThatCannotBeLaidIsRefused
//	added: 2026-12-10
func TestAFlightThatCanBeLaidIsNotRefused(t *testing.T) {
	laid, err := Lay(testFlight(slanted), plane(), 0)
	if err != nil {
		t.Fatalf("a convex flight: %v", err)
	}
	flat := Flight{Outline: slanted, Rise: testRise, Stone: testStone,
		Grade: testGrade}
	if _, err := Lay(flat, level(), 0); err != nil {
		t.Errorf("a rise said on level ground: %v", err)
	}
	if _, _, err := laid.Topsoil([][][2]float64{overTop}); errors.Is(err,
		ErrTilled) {
		t.Errorf("a convex tilled outline: %v", err)
	}
}

// TestEveryCornerOfAConvexOutlineTurnsOneWay
//
//	tests: Convex
//	behaviour: a square and a triangle are convex, wound either way round
//	anti-test of: TestConvexOutlines
//	added: 2026-12-10
func TestEveryCornerOfAConvexOutlineTurnsOneWay(t *testing.T) {
	triangle := [][2]float64{{0, 0}, {10, 0}, {5, 8}}
	backwards := [][2]float64{{5, 8}, {10, 0}, {0, 0}}
	for name, outline := range map[string][][2]float64{"square": square,
		"triangle": triangle, "backwards": backwards} {
		if !Convex(outline) {
			t.Errorf("a %s is not taken as convex", name)
		}
	}
}

// TestPlacesACropMayNotStandAtAreNotCounted
//
//	tests: Laid.unsown
//	behaviour: the margin and the water are left out of the places counted
//	anti-test of: TestEveryTreadIsSownToItsEdges
//	added: 2026-12-10
func TestPlacesACropMayNotStandAtAreNotCounted(t *testing.T) {
	flight := testFlight(slanted)
	flight.Water = testWater()
	laid, err := Lay(flight, plane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	_, sowable := laid.unsown(testRows, sowStep)
	inside := 0
	west, north, east, south := laid.bounds()
	for x := west; x <= east; x += sowStep {
		for z := north; z <= south; z += sowStep {
			if laid.Holds(x, z) {
				inside++
			}
		}
	}
	if sowable == 0 || sowable >= inside {
		t.Errorf("%d of %d places inside are sowable", sowable, inside)
	}
}

// TestATaperHoldingADropAtItsCornersLaysAWall
//
//	tests: Laid.Walls
//	behaviour: a taper whose corners hold a drop adds a wall of that height
//	anti-test of: TestATaperHoldingNoDropAtItsCornersLaysNoWall
//	added: 2026-12-10
func TestATaperHoldingADropAtItsCornersLaysAWall(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	before := len(laid.Walls())
	taper := Taper{Riser: 0}
	for place := range taperPlaces {
		taper.Line = append(taper.Line, [2]float64{float64(place) *
			testStone / samplesPerStone, 0})
		taper.Drops = append(taper.Drops, testRise)
	}
	laid.Tapers = append(laid.Tapers, taper)
	walls := laid.Walls()
	if len(walls) != before+1 || walls[before].Height != testRise {
		t.Errorf("%d walls, then %d, the last %g m high", before,
			len(walls), walls[len(walls)-1].Height)
	}
}

// TestAFlightCarryingNoWaterHasNoWater
//
//	tests: Laid.Watered, Run
//	behaviour: a dry flight has no runs and no lining or water mesh
//	anti-test of: TestEachRunsWaterIsWoundOneWay
//	added: 2026-12-10
func TestAFlightCarryingNoWaterHasNoWater(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	lining, water, err := laid.Watered()
	if err != nil || lining != nil || water != nil || len(laid.Runs) != 0 {
		t.Errorf("a dry flight has %d runs, %v and %v: %v",
			len(laid.Runs), lining, water, err)
	}
}

// TestABedLiesUnderItsTreadsLevel
//
//	tests: Run
//	behaviour: a run's bed begins under its tread's level, not at it
//	anti-test of: TestChannelBedsFallAtTheirGradient
//	added: 2026-12-10
func TestABedLiesUnderItsTreadsLevel(t *testing.T) {
	laid := wateredOn(t)
	for index, run := range laid.Runs {
		if !(run.Beds[0] < laid.Treads[run.Tread].Level) {
			t.Errorf("run %d's bed begins at %g, its tread at %g", index,
				run.Beds[0], laid.Treads[run.Tread].Level)
		}
	}
}

// TestAFlightWithNoWaterHasNoWayForIt
//
//	tests: Lay
//	behaviour: a flight with no water laid runs none from head to foot
//	anti-test of: TestTheWaterRunsHeadToFootAsOnePath
//	added: 2026-12-10
func TestAFlightWithNoWaterHasNoWayForIt(t *testing.T) {
	flight := testFlight(slanted)
	flight.Water = testWater()
	wet, err := Lay(flight, plane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	dry := laidOn(t, plane(), slanted)
	if len(dry.Runs) != 0 || len(wet.Runs) == 0 {
		t.Errorf("%d runs dry and %d wet", len(dry.Runs), len(wet.Runs))
	}
}

// TestWaterCutsChannelsOutOfTheTreads
//
//	tests: Laid.Topsoil
//	behaviour: a watered flight's topsoil has the channels cut from it
//	anti-test of: TestWaterKeepsTheTreadsLevelAndBalanced
//	added: 2026-12-10
func TestWaterCutsChannelsOutOfTheTreads(t *testing.T) {
	wet := wateredOn(t)
	dry := laidOn(t, plane(), slanted)
	wetSoil, _, err := wet.Topsoil(nil)
	if err != nil {
		t.Fatal(err)
	}
	drySoil, _, err := dry.Topsoil(nil)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(wetSoil.Faces(), drySoil.Faces()) {
		t.Error("the channels left the topsoil as it was")
	}
}

// TestTheWaterLiesInsideTheFlight
//
//	tests: Laid.Watered
//	behaviour: some of the lining stands inside the outline
//	anti-test of: TestWaterChangesNothingOutsideTheFlight
//	added: 2026-12-10
func TestTheWaterLiesInsideTheFlight(t *testing.T) {
	laid := wateredOn(t)
	lining, _ := watery(t, laid)
	inside := 0
	for _, point := range lining.Points() {
		if laid.Holds(point.X, point.Z) {
			inside++
		}
	}
	if inside == 0 {
		t.Error("no corner of the lining is inside the outline")
	}
}

// TestAnotherFallLaysAnotherWater
//
//	tests: Lay
//	behaviour: a flight with another fall lays other beds
//	anti-test of: TestWaterIsDeterministic
//	added: 2026-12-10
func TestAnotherFallLaysAnotherWater(t *testing.T) {
	one := wateredOn(t)
	flight := testFlight(slanted)
	flight.Water = testWater()
	flight.Water.Fall = finerFall
	other, err := Lay(flight, plane(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if reflect.DeepEqual(one.Runs, other.Runs) {
		t.Error("two falls laid the same runs")
	}
}

// TestAChannelLandedAtItsFarEndRunsBackTheWayItCame
//
//	tests: backFrom
//	behaviour: water landing at a channel's east end runs west along it
//	anti-test of: TestAChannelRunsBackUnderAShortOne
//	added: 2026-12-10
func TestAChannelLandedAtItsFarEndRunsBackTheWayItCame(t *testing.T) {
	east := [2]float64{1, 0}
	longer := [][2]float64{{30, 5}, {atTheEnd, 5}}
	landed := longer[1]
	back := backFrom(longer, landed, east, testWidth)
	if back[0] != landed || back[len(back)-1] != longer[0] {
		t.Errorf("landed at the east end, the channel runs %v", back)
	}
}

// TestWaterThatCanRunIsNotRefused
//
//	tests: Lay
//	behaviour: a narrow channel, a fall and a spout of nought are laid
//	anti-test of: TestWaterThatCannotRunIsRefused
//	added: 2026-12-10
func TestWaterThatCanRunIsNotRefused(t *testing.T) {
	for name, change := range map[string]func(*Water){
		"as given":  func(*Water) {},
		"no spout":  func(water *Water) { water.Spout = 0 },
		"near full": func(water *Water) { water.Flow = testDepth * 0.9 },
	} {
		flight := testFlight(slanted)
		flight.Water = testWater()
		change(flight.Water)
		if _, err := Lay(flight, plane(), 0); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
