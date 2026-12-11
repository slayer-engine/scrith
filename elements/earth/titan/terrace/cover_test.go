package terrace

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// the numbers the coverage tests use
const (
	// nearEdge is how far, metres, east of the slanted outline's first
	// corner a place in its margin is put. Picked: under the margin.
	nearEdge = 2.0
	// westSideZ is the north-south place the west side is probed at.
	// Picked: the middle of the slanted outline's west side.
	westSideZ = 37.0
	// deepPlace is a place well inside the slanted outline. Picked.
	deepPlace = 40.0
	// wideShare is how many times the least margin a wide margin is.
	// Picked: twice.
	wideShare = 2.0
	// askedTread is the tread length asked for in place of a rise,
	// metres. Picked: a field's width.
	askedTread = 4.0
	// slopeTolerance is how near a tread's rise stands to the tread over
	// the ground's slope. Picked: the rounding of the survey's sums.
	slopeTolerance = 1e-6
	// tilledLow and tilledHigh bound the tilled square, metres. Picked:
	// well inside the slanted outline.
	tilledLow, tilledHigh = 30.0, 50.0
	// faraway is a place well off the map, metres. Picked.
	faraway = -400.0
	// downhillWay is how far, metres, a place is put down the hill from a
	// channel's end to lead water to. Picked: past a tread's width.
	downhillWay = 30.0
	// shortLead is a short way across a tread to lead water, metres.
	// Picked: under a tread's width.
	shortLead = 1.0
)

// downhill is the unit way down the test plane's slope, [x, z].
func downhill() [2]float64 {
	length := math.Hypot(riseEast, riseSouth)
	return [2]float64{-riseEast / length, -riseSouth / length}
}

// lowestRun is the run of the lowest tread, the one that is not spouted,
// or the test stops.
func lowestRun(t *testing.T, laid Laid) Run {
	t.Helper()
	for _, each := range laid.Runs {
		if !each.Spouted {
			return each
		}
	}
	t.Fatal("no run ends off its tread")
	return Run{}
}

// TestLevelIsHeldOnlyPastTheMargin
//
//	tests: Laid.Level
//	behaviour: a place deep in the outline has the tread's level
//	added: 2026-12-10
func TestLevelIsHeldOnlyPastTheMargin(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	if _, held := laid.Level(deepPlace, deepPlace); !held {
		t.Error("a place deep in the outline has no tread level")
	}
}

// TestLevelIsNotHeldInTheMarginOrOutside
//
//	tests: Laid.Level
//	behaviour: a place in the margin, or outside the outline, has no level
//	anti-test of: TestLevelIsHeldOnlyPastTheMargin
//	added: 2026-12-10
func TestLevelIsNotHeldInTheMarginOrOutside(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	if _, held := laid.Level(0, 0); held {
		t.Error("a place outside the outline has a tread level")
	}
	if _, held := laid.Level(slanted[0][0]+nearEdge, westSideZ); held {
		t.Error("a place in the margin has a tread level")
	}
}

// TestAWiderMarginThanTheLeastIsKept
//
//	tests: Flight.marginFor
//	behaviour: a margin wider than the least is the one the flight keeps
//	added: 2026-12-10
func TestAWiderMarginThanTheLeastIsKept(t *testing.T) {
	flight := testFlight(slanted)
	least := testRise / testGrade
	flight.Margin = wideShare * least
	got, err := flight.marginFor(testRise)
	if err != nil || got != flight.Margin {
		t.Errorf("a margin of %g m was %g, %v", flight.Margin, got, err)
	}
}

// TestNoMarginTakesTheLeast
//
//	tests: Flight.marginFor
//	behaviour: a flight that says no margin takes the rise over its grade
//	anti-test of: TestAWiderMarginThanTheLeastIsKept
//	added: 2026-12-10
func TestNoMarginTakesTheLeast(t *testing.T) {
	got, err := testFlight(slanted).marginFor(testRise)
	if err != nil || got != testRise/testGrade {
		t.Errorf("no margin was %g, %v", got, err)
	}
}

// TestATreadAskedForTakesTheGroundsSlope
//
//	tests: Flight.riseOver
//	behaviour: a tread asked for rises that times the ground's slope
//	added: 2026-12-10
func TestATreadAskedForTakesTheGroundsSlope(t *testing.T) {
	rises := make([]float64, 0, 2)
	for _, tread := range []float64{askedTread, 2 * askedTread} {
		asked := Flight{Outline: slanted, Tread: tread, Stone: testStone,
			Batter: testBatter, Cope: testCope, Grade: testGrade}
		laid, err := Lay(asked, plane(), 0)
		if err != nil {
			t.Fatal(err)
		}
		rises = append(rises, math.Abs(laid.Treads[1].Level-
			laid.Treads[0].Level))
	}
	if math.Abs(rises[1]-2*rises[0]) > slopeTolerance {
		t.Errorf("treads of %g and %g m rose %v: not in proportion",
			askedTread, 2*askedTread, rises)
	}
}

// TestASaidRiseWinsOverATread
//
//	tests: Flight.riseOver
//	behaviour: a flight that says a rise keeps it though it asks a tread
//	anti-test of: TestATreadAskedForTakesTheGroundsSlope
//	added: 2026-12-10
func TestASaidRiseWinsOverATread(t *testing.T) {
	both := testFlight(slanted)
	both.Tread = askedTread
	got, err := both.riseOver(nil)
	if err != nil || got != testRise {
		t.Errorf("a said rise of %g was %g, %v", testRise, got, err)
	}
}

// TestAConvexOutlineNeedsThreeCorners
//
//	tests: Convex
//	behaviour: an outline of two corners is not convex
//	added: 2026-12-10
func TestAConvexOutlineNeedsThreeCorners(t *testing.T) {
	if Convex([][2]float64{{0, 0}, {10, 0}}) {
		t.Error("a line of two corners is taken as convex")
	}
}

// TestAWholeTurnOutlineOfThreeCornersIsConvex
//
//	tests: Convex
//	behaviour: a triangle is convex
//	anti-test of: TestAConvexOutlineNeedsThreeCorners
//	added: 2026-12-10
func TestAWholeTurnOutlineOfThreeCornersIsConvex(t *testing.T) {
	if !Convex([][2]float64{{0, 0}, {10, 0}, {0, 10}}) {
		t.Error("a triangle is not taken as convex")
	}
}

// TestAChannelBentOverAShortPartIsCutInTwoStrips
//
//	tests: Laid.strips
//	behaviour: a short part at a turn is cut as convex halves
//	added: 2026-12-10
func TestAChannelBentOverAShortPartIsCutInTwoStrips(t *testing.T) {
	laid := wateredOn(t)
	bent := Run{Line: [][2]float64{{0, 0}, {5, 0}, {5, testWidth / 3}}}
	for _, strip := range laid.strips(bent) {
		if !Convex(strip) {
			t.Errorf("a strip %v is not convex", strip)
		}
	}
	if got := len(laid.strips(bent)); got < 2 {
		t.Errorf("a bent channel is %d strips", got)
	}
}

// TestAStraightChannelIsOneStripAPart
//
//	tests: Laid.strips
//	behaviour: a straight channel is one strip a part of its line
//	anti-test of: TestAChannelBentOverAShortPartIsCutInTwoStrips
//	added: 2026-12-10
func TestAStraightChannelIsOneStripAPart(t *testing.T) {
	laid := wateredOn(t)
	straight := Run{Line: [][2]float64{{0, 0}, {5, 0}, {10, 0}}}
	if got := len(laid.strips(straight)); got != 2 {
		t.Errorf("a straight channel of two parts is %d strips", got)
	}
}

// TestAnUprightOverALevelIsSplitWhereItCrossesIt
//
//	tests: builder.upright
//	behaviour: an upright whose run crosses the level has no face across it
//	added: 2026-12-10
func TestAnUprightOverALevelIsSplitWhereItCrossesIt(t *testing.T) {
	var made builder
	level := 1.0
	made.upright(corner{x: 0, y: 2}, corner{x: 1, y: 0}, level, maths.YAxis)
	if len(made.faces) < 2 {
		t.Fatalf("a crossing upright is %d faces", len(made.faces))
	}
	for _, face := range made.faces {
		over, under := false, false
		for _, at := range face {
			over = over || made.points[at].Y > level
			under = under || made.points[at].Y < level
		}
		if over && under {
			t.Errorf("face %v lies across the level", face)
		}
	}
}

// TestAnUprightWhollyOverALevelIsNotSplit
//
//	tests: builder.upright
//	behaviour: an upright wholly over the level is two faces
//	anti-test of: TestAnUprightOverALevelIsSplitWhereItCrossesIt
//	added: 2026-12-10
func TestAnUprightWhollyOverALevelIsNotSplit(t *testing.T) {
	var made builder
	made.upright(corner{x: 0, y: 2}, corner{x: 1, y: 3}, 1, maths.YAxis)
	if len(made.faces) != 2 {
		t.Errorf("an upright over the level is %d faces", len(made.faces))
	}
}

// TestAFacedUprightFacesTheLowerGround
//
//	tests: builder.faced
//	behaviour: split at a level it crosses, each part faces the lower ground
//	added: 2026-12-10
func TestAFacedUprightFacesTheLowerGround(t *testing.T) {
	var made builder
	way := maths.V(0, 0, 1)
	made.faced(corner{x: 0, y: 2}, corner{x: 1, y: 0}, 1, way)
	over, under := false, false
	for _, normal := range made.normals {
		over = over || normal == way
		under = under || normal == way.Scale(-1)
	}
	if !over || !under {
		t.Errorf("the parts over and under the level face one way: "+
			"over %t, under %t", over, under)
	}
}

// TestAFacedUprightOverTheLevelKeepsItsWay
//
//	tests: builder.faced
//	behaviour: an upright standing over the level faces the way given
//	anti-test of: TestAFacedUprightFacesTheLowerGround
//	added: 2026-12-10
func TestAFacedUprightOverTheLevelKeepsItsWay(t *testing.T) {
	var made builder
	way := maths.V(0, 0, 1)
	made.faced(corner{x: 0, y: 2}, corner{x: 1, y: 3}, 1, way)
	for _, normal := range made.normals {
		if normal != way {
			t.Fatalf("an upright over the level faces %v, want %v", normal,
				way)
		}
	}
}

// TestTilledGroundIsLaidApartFromTheTopsoil
//
//	tests: Laid.Topsoil, builder.till
//	behaviour: ground under a tilled outline is the worked mesh, inside it
//	added: 2026-12-10
func TestTilledGroundIsLaidApartFromTheTopsoil(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	square := [][2]float64{{tilledLow, tilledLow}, {tilledHigh, tilledLow},
		{tilledHigh, tilledHigh}, {tilledLow, tilledHigh}}
	soil, worked, err := laid.Topsoil([][][2]float64{square})
	if err != nil || soil == nil || worked == nil {
		t.Fatalf("soil %v, worked %v, %v", soil, worked, err)
	}
	for _, point := range worked.Points() {
		if point.X < tilledLow-clearOfOutline ||
			point.X > tilledHigh+clearOfOutline ||
			point.Z < tilledLow-clearOfOutline ||
			point.Z > tilledHigh+clearOfOutline {
			t.Fatalf("worked ground at %v is outside the tilled outline",
				point)
		}
	}
}

// TestAnOutlineOffTheFlightTillsNothing
//
//	tests: Laid.Topsoil, builder.till
//	behaviour: a tilled outline off the flight leaves no worked ground
//	anti-test of: TestTilledGroundIsLaidApartFromTheTopsoil
//	added: 2026-12-10
func TestAnOutlineOffTheFlightTillsNothing(t *testing.T) {
	laid := laidOn(t, plane(), slanted)
	away := [][2]float64{{faraway, faraway}, {faraway + tilledHigh, faraway},
		{faraway, faraway + tilledHigh}}
	soil, worked, err := laid.Topsoil([][][2]float64{away})
	if err != nil || soil == nil || worked != nil {
		t.Errorf("soil %v, worked %v, %v", soil, worked, err)
	}
}

// smoothTriangle is one smooth face of three corners, all facing up.
func smoothTriangle(t *testing.T) *mesh.Mesh {
	t.Helper()
	made, err := mesh.New([]maths.Vec{maths.V(0, 0, 0), maths.V(0, 0, 1),
		maths.V(1, 0, 0)}, [][3]int{{0, 1, 2}},
		[]maths.Vec{maths.YAxis, maths.YAxis, maths.YAxis}, true)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestNormalsOfASmoothMeshAreItsOwn
//
//	tests: normalsOf
//	behaviour: a smooth mesh's normals are the ones it carries
//	added: 2026-12-10
func TestNormalsOfASmoothMeshAreItsOwn(t *testing.T) {
	drawn := smoothTriangle(t)
	got := normalsOf(drawn)
	if len(got) != len(drawn.Points()) {
		t.Fatalf("%d normals for %d corners", len(got), len(drawn.Points()))
	}
	for at, normal := range got {
		if normal != drawn.VertexNormals()[at] {
			t.Errorf("normal %d is %v", at, normal)
		}
	}
}

// TestNormalsOfAFlatMeshAreStraightUp
//
//	tests: normalsOf
//	behaviour: a flat mesh has a normal straight up at each corner
//	anti-test of: TestNormalsOfASmoothMeshAreItsOwn
//	added: 2026-12-10
func TestNormalsOfAFlatMeshAreStraightUp(t *testing.T) {
	flat, err := mesh.New([]maths.Vec{maths.V(0, 0, 0), maths.V(0, 0, 1),
		maths.V(1, 0, 0)}, [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for at, normal := range normalsOf(flat) {
		if normal != maths.YAxis {
			t.Errorf("normal %d is %v", at, normal)
		}
	}
}

// TestFromNearestTurnsALineToStartAtItsNearerEnd
//
//	tests: fromNearest
//	behaviour: a line nearer its last corner is run from that end
//	added: 2026-12-10
func TestFromNearestTurnsALineToStartAtItsNearerEnd(t *testing.T) {
	line := [][2]float64{{0, 0}, {10, 0}}
	got := fromNearest(line, [2]float64{9, 0})
	if got[0] != line[1] || got[1] != line[0] {
		t.Errorf("a line near its end runs %v", got)
	}
	if line[0] != ([2]float64{0, 0}) {
		t.Error("the line given was turned")
	}
}

// TestFromNearestKeepsALineNearItsStart
//
//	tests: fromNearest
//	behaviour: a line nearer its first corner is run as it was
//	anti-test of: TestFromNearestTurnsALineToStartAtItsNearerEnd
//	added: 2026-12-10
func TestFromNearestKeepsALineNearItsStart(t *testing.T) {
	line := [][2]float64{{0, 0}, {10, 0}}
	got := fromNearest(line, [2]float64{1, 0})
	if got[0] != line[0] || got[1] != line[1] {
		t.Errorf("a line near its start runs %v", got)
	}
}

// TestWaterLedDownAWideTreadRunsOffIt
//
//	tests: Laid.channelRun
//	behaviour: an outfall down the hill leads the lowest run off its channel
//	added: 2026-12-10
func TestWaterLedDownAWideTreadRunsOffIt(t *testing.T) {
	laid := wateredOn(t)
	run, channel := middleChannel(laid)
	led := laid.channelRun(run.Tread, channel, nil)
	if led.Spouted || len(led.Line) != len(channel)+1 {
		t.Fatalf("the run is %d corners for a channel of %d, spouted %t",
			len(led.Line), len(channel), led.Spouted)
	}
	if between(led.Line[len(channel)], channel[len(channel)-1]) <
		testWidth {
		t.Errorf("the water leaves the channel by less than its width")
	}
}

// TestWaterLedToAnOutfallOffTheTreadStaysInItsChannel
//
//	tests: Laid.channelRun
//	behaviour: the lowest run is its channel alone where no width is left
//	anti-test of: TestWaterLedDownAWideTreadRunsOffIt
//	added: 2026-12-10
func TestWaterLedToAnOutfallOffTheTreadStaysInItsChannel(t *testing.T) {
	run := lowestRun(t, wateredOn(t))
	if len(run.Line) != run.Channel {
		t.Errorf("the run is %d corners for a channel of %d",
			len(run.Line), run.Channel)
	}
}

// middleChannel is a run of a tread in the middle of the flight, and a
// channel of two corners along it from its downstream end to its middle.
func middleChannel(laid Laid) (Run, [][2]float64) {
	run := laid.Runs[len(laid.Runs)/2]
	end, start := run.Line[run.Channel-1], run.Line[0]
	middle := [2]float64{(end[0] + start[0]) / 2, (end[1] + start[1]) / 2}
	return run, [][2]float64{end, middle}
}

// TestWaterIsLedAsFarAsAShortWayAcrossTheTread
//
//	tests: Laid.reached
//	behaviour: a short way inside the tread is led the whole of it
//	added: 2026-12-10
func TestWaterIsLedAsFarAsAShortWayAcrossTheTread(t *testing.T) {
	laid := wateredOn(t)
	run, channel := middleChannel(laid)
	from := channel[1]
	toward := [2]float64{from[0] + shortLead*(channel[0][0]-from[0])/
		between(channel[0], from), from[1] + shortLead*(channel[0][1]-
		from[1])/between(channel[0], from)}
	got := laid.reached(from, toward, run.Tread)
	if between(got, toward) > bedTolerance {
		t.Errorf("water led from %v to %v got only to %v", from, toward,
			got)
	}
}

// TestWaterIsNotLedPastTheTreadsEdge
//
//	tests: Laid.reached
//	behaviour: a way across more than the tread stops short of its end
//	anti-test of: TestWaterIsLedAsFarAsAShortWayAcrossTheTread
//	added: 2026-12-10
func TestWaterIsNotLedPastTheTreadsEdge(t *testing.T) {
	laid := wateredOn(t)
	run := lowestRun(t, laid)
	from := run.Line[run.Channel-1]
	way := downhill()
	toward := [2]float64{from[0] + downhillWay*way[0],
		from[1] + downhillWay*way[1]}
	got := laid.reached(from, toward, run.Tread)
	if between(got, toward) < downhillWay/2 {
		t.Errorf("water led to %v, nearly all the way to %v", got, toward)
	}
}
