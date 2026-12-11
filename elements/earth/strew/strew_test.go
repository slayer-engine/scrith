package strew

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/strew/mocks"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// the numbers the strew tests are drawn with
const (
	// gentleRise is how far the test's slope rises a metre east: under
	// the test strew's steep from. steepRise is past its until. Picked.
	gentleRise = 0.25
	steepRise  = 1.2
	// eyeHeight is how high over the ground the eye stands, metres.
	eyeHeight = 1.6 // picked: a person's eye
	// testShapes is how many shapes the test lays. Picked: few, so the
	// tests are quick.
	testShapes = 3
	// stoneLong, stoneWide and stoneHigh are a test stone's length, width
	// and height, metres, and stoneLower the share each next kind is
	// lower. Picked: a set's stone of shares 0.8 and 0.7, a metre long.
	stoneLong, stoneWide, stoneHigh, stoneLower = 1, 0.8, 0.56, 0.1
	// steepFactor is how many times the flat ground's stones the steep
	// ground must hold. Picked: well under the test strew's tenfold.
	steepFactor = 3
	// depthSlack is how far past its stated depth a stone may lie under
	// the ground, metres: a rounding.
	depthSlack = 1e-9
	// otherSeed is a seed the test strew does not use.
	otherSeed = 8
	// taperLength, taperHeight, taperStone and taperCope are the tapering
	// wall's length and height at its start, metres, and its stones' and
	// cope's lengths. Picked, as a terrace's riser.
	taperLength, taperHeight, taperStone, taperCope = 10, 2, 0.4, 0.6
	// taperTail is how many tails short of its end the tapering wall may
	// stop: its last stones are a step apart. Picked.
	taperTail = 3
)

// testStrew is a small strew on ground of any slope, every number picked.
func testStrew() Strew {
	return Strew{Density: 40, Smallest: 0.05, Largest: 0.8, Power: 2.5,
		Flat: 0.1, SteepFrom: 0.4, SteepUntil: 0.8, Uphill: 2, Reach: 20,
		SinkLeast: 0.1, SinkMost: 0.4, Colours: 2, Seed: 7}
}

// stoneShapes is the test's stones: boxes of a set's stone's size, each
// kind a little lower. The kernel makes them, so strew's tests take
// nothing from the manufactory above it.
func stoneShapes(t *testing.T) []*mesh.Mesh {
	t.Helper()
	made := make([]*mesh.Mesh, 0, testShapes)
	for kind := range testShapes {
		stone, err := boxStone(stoneHigh * (1 - stoneLower*float64(kind)))
		if err != nil {
			t.Fatalf("stone %d: %v", kind, err)
		}
		made = append(made, stone)
	}
	return made
}

// boxStone is a box stoneLong along x and stoneWide along z, so high, its
// foot at y nought over the origin, each face wound outward.
func boxStone(high float64) (*mesh.Mesh, error) {
	long, wide := half*stoneLong, half*stoneWide
	var corners []maths.Vec
	for _, x := range []float64{-long, long} {
		for _, y := range []float64{0, high} {
			for _, z := range []float64{-wide, wide} {
				corners = append(corners, maths.V(x, y, z))
			}
		}
	}
	faces := [][3]int{{0, 1, 3}, {0, 3, 2}, {4, 7, 5}, {4, 6, 7},
		{0, 4, 5}, {0, 5, 1}, {2, 7, 6}, {2, 3, 7},
		{0, 2, 6}, {0, 6, 4}, {1, 7, 3}, {1, 5, 7}}
	return mesh.New(corners, faces, nil, false)
}

// plane is ground rising so far a metre east, everywhere seen.
func plane(t *testing.T, rise float64) *mocks.MockGround {
	t.Helper()
	ground := mocks.NewMockGround(gomock.NewController(t))
	ground.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	normal := maths.V(-rise, 1, 0).Unit()
	ground.EXPECT().Under(gomock.Any(), gomock.Any()).DoAndReturn(
		func(x, z float64) (maths.Vec, maths.Vec, bool) {
			return maths.V(x, rise*x, z), normal, true
		}).AnyTimes()
	return ground
}

// layOn lays a strew on a plane about an eye over its origin.
func layOn(t *testing.T, made Strew, rise float64) Laid {
	t.Helper()
	laid, err := Lay(made, stoneShapes(t), plane(t, rise),
		maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatalf("lay: %v", err)
	}
	if laid.Count() == 0 {
		t.Fatal("the strew laid no stone")
	}
	return laid
}

// TestStrewIsTheSameBySeed
//
//	tests: Lay
//	behaviour: the same strew on the same ground about the same eye lays the same stones
//	added: 2026-12-03
func TestStrewIsTheSameBySeed(t *testing.T) {
	first := layOn(t, testStrew(), gentleRise)
	again := layOn(t, testStrew(), gentleRise)
	if !slices.Equal(first.placed, again.placed) {
		t.Fatalf("one strew laid %d stones, then %d, not the same",
			first.Count(), again.Count())
	}
}

// TestAnotherSeedLaysOtherStones
//
//	tests: Lay
//	behaviour: a strew of another seed lays other stones on the same ground
//	anti-test of: TestStrewIsTheSameBySeed
//	added: 2026-12-03
func TestAnotherSeedLaysOtherStones(t *testing.T) {
	first := layOn(t, testStrew(), gentleRise)
	other := testStrew()
	other.Seed = otherSeed
	if slices.Equal(first.placed, layOn(t, other, gentleRise).placed) {
		t.Fatal("another seed laid the same stones")
	}
}

// wholeStrew is a strew with ground of one share of stones and a wall
// of its own, for the cap's tests.
func wholeStrew() Strew {
	whole := testStrew()
	whole.Flat = 1
	whole.Walls = []Wall{{Line: [][2]float64{{-5, 1}, {5, 1}, {5, 6}},
		Height: 0.6, Stone: 0.3}}
	return whole
}

// TestStrewHoldsItsCap
//
//	tests: Lay, Strew.Stones
//	behaviour: a strew lays no more stones than Stones, which is no more than MostStones
//	added: 2026-12-03
func TestStrewHoldsItsCap(t *testing.T) {
	whole := wholeStrew()
	laid := layOn(t, whole, gentleRise)
	if float64(laid.Count()) > whole.Stones() ||
		whole.Stones() > MostStones {
		t.Fatalf("laid %d stones, bounded by %.0f, capped at %d",
			laid.Count(), whole.Stones(), MostStones)
	}
}

// TestAStrewPastTheCapIsRefused
//
//	tests: Lay, Strew.Stones
//	behaviour: a strew whose density would lay past MostStones is refused
//	anti-test of: TestStrewHoldsItsCap
//	added: 2026-12-03
func TestAStrewPastTheCapIsRefused(t *testing.T) {
	over := wholeStrew()
	over.Density = MostStones
	_, err := Lay(over, stoneShapes(t), plane(t, gentleRise), maths.Vec{})
	if !errors.Is(err, ErrStrew) {
		t.Fatalf("a strew of %.0f stones was not refused: %v",
			over.Stones(), err)
	}
}

// clearingOutline is the clearing the clearing tests lay about.
var clearingOutline = [][2]float64{{-3, -3}, {4, -2}, {3, 3}, {-2, 4}}

// clearedStrew is a strew of ground of one share of stones with a wall
// said through the middle, and clearing as its clearing if it is given.
func clearedStrew(clearing [][2]float64) Strew {
	made := testStrew()
	made.Flat = 1
	if clearing != nil {
		made.Clear = [][][2]float64{clearing}
	}
	made.Walls = []Wall{{Line: [][2]float64{{-8, 0}, {8, 0}}, Height: 0.6,
		Stone: 0.3}}
	return made
}

// strewnWithin is how many strewn stones, not wall stones, of a laid
// strew lie in an outline.
func strewnWithin(laid Laid, outline [][2]float64) int {
	strewn, within := laid.Count()-laid.Walled(), 0
	for at, spot := range laid.placed {
		place := spot.space.Origin
		if at < strewn && inside(outline, place.X, place.Z) {
			within++
		}
	}
	return within
}

// TestAClearingKeepsStrewnStonesOffAndAWallStands
//
//	tests: Lay
//	behaviour: no strewn stone is laid in a clearing, though a wall said through it stands there whole
//	added: 2026-12-03
func TestAClearingKeepsStrewnStonesOffAndAWallStands(t *testing.T) {
	laid := layOn(t, clearedStrew(clearingOutline), 0)
	if got := strewnWithin(laid, clearingOutline); got != 0 {
		t.Fatalf("%d strewn stones lie in the clearing", got)
	}
	walledInside := 0
	for _, spot := range laid.placed[laid.Count()-laid.Walled():] {
		place := spot.space.Origin
		if inside(clearingOutline, place.X, place.Z) {
			walledInside++
		}
	}
	if walledInside == 0 {
		t.Fatal("the wall through the clearing laid no stone in it")
	}
}

// TestWithNoClearingStonesLieWhereItWas
//
//	tests: Lay
//	behaviour: the same strew with no clearing strews stones over the ground the clearing kept bare
//	anti-test of: TestAClearingKeepsStrewnStonesOffAndAWallStands
//	added: 2026-12-10
func TestWithNoClearingStonesLieWhereItWas(t *testing.T) {
	laid := layOn(t, clearedStrew(nil), 0)
	if got := strewnWithin(laid, clearingOutline); got == 0 {
		t.Fatal("no strewn stone lies where the clearing was")
	}
}

// TestARefusedWallSaysWhichAndWhy
//
//	tests: Lay, Wall.fault, Strew.refusal
//	behaviour: a refused wall is named, by its name or its number, and says what is wrong with it
//	added: 2026-12-03
func TestARefusedWallSaysWhichAndWhy(t *testing.T) {
	low := testStrew()
	low.Walls = []Wall{{Line: [][2]float64{{0, 0}, {1, 0}}, Height: 1,
		Stone: 0.3}, {Name: "the low wall", Line: [][2]float64{{0, 0},
		{1, 0}}, Stone: 0.3}}
	unnamed := low
	unnamed.Walls = []Wall{{Line: [][2]float64{{0, 0}}, Height: 1,
		Stone: 0.3}}
	over := testStrew()
	over.Density = MostStones
	line := [][2]float64{{0, 0}, {1, 0}}
	faulty := func(wall Wall) Strew {
		made := testStrew()
		wall.Height, wall.Stone = 1, 0.3
		made.Walls = []Wall{wall}
		return made
	}
	for name, refused := range map[string]struct {
		made Strew
		says string
	}{"a low wall": {low, `the wall "the low wall" stands 0 m high`},
		"a lone corner": {unnamed, "wall 1 has 1 corners"},
		"too many":      {over, "0 of them in walls, past the most"},
		"no place": {faulty(Wall{Line: [][2]float64{{0, 0},
			{math.NaN(), 0}}}), "has a corner that is no place"},
		"a negative batter": {faulty(Wall{Line: line, Batter: -1}),
			"has a batter of -1"},
		"a negative cope": {faulty(Wall{Line: line, Cope: -1}),
			"a cope of -1 m"},
		"heights for too few corners": {faulty(Wall{Line: line,
			Heights: []float64{1}}), "says 1 heights for 2 corners"},
		"a height past the wall": {faulty(Wall{Line: line,
			Heights: []float64{1, 2}}), "stands 2 m high at corner 2"}} {
		_, err := Lay(refused.made, stoneShapes(t), plane(t, 0), maths.Vec{})
		if !errors.Is(err, ErrStrew) ||
			!strings.Contains(err.Error(), refused.says) {
			t.Errorf("%s: refused as %v, not saying %q", name, err,
				refused.says)
		}
	}
}

// TestAWallAtTheEdgesOfWhatIsAllowedIsLaid
//
//	tests: Lay, Wall.fault
//	behaviour: a wall with a batter and a cope of nought and heights from nought to its own height is laid
//	anti-test of: TestARefusedWallSaysWhichAndWhy
//	added: 2026-12-10
func TestAWallAtTheEdgesOfWhatIsAllowedIsLaid(t *testing.T) {
	made := testStrew()
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {4, 0}}, Height: 1,
		Heights: []float64{0, 1}, Stone: 0.3}}
	_, err := Lay(made, stoneShapes(t), plane(t, 0), maths.Vec{})
	if err != nil {
		t.Fatalf("a wall at the edges of what is allowed: %v", err)
	}
}

// TestStrewRestsOnTheGround
//
//	tests: Lay
//	behaviour: no stone's foot lies under the ground by more than the most sink's share of its height
//	added: 2026-12-03
//
// no stone sinks whole.
func TestStrewRestsOnTheGround(t *testing.T) {
	made := testStrew()
	laid := layOn(t, made, steepRise)
	heights := heightsOf(stoneShapes(t))
	normal := maths.V(-steepRise, 1, 0).Unit()
	for _, spot := range laid.placed {
		foot, tall := spot.space.Origin, heights[spot.shape]*spot.space.Scale
		under := steepRise*foot.X - foot.Y
		most := made.SinkMost * tall / normal.Y
		if under <= 0 || under > most+depthSlack || spot.depth >= tall {
			t.Fatalf("a stone %g m tall lies %g m under the ground, "+
				"sunk %g m along its normal; at most %g m", tall, under,
				spot.depth, most)
		}
	}
}

// TestAStrewThatSinksNothingLiesOnTheGround
//
//	tests: Lay, Strew.sink
//	behaviour: with no least and no most sink, every stone lies on the ground, sunk by nothing
//	anti-test of: TestStrewRestsOnTheGround
//	added: 2026-12-10
func TestAStrewThatSinksNothingLiesOnTheGround(t *testing.T) {
	made := testStrew()
	made.SinkLeast, made.SinkMost = 0, 0
	for _, spot := range layOn(t, made, steepRise).placed {
		if spot.depth != 0 {
			t.Fatalf("a stone sunk %g m with no sink to give", spot.depth)
		}
	}
}

// TestATaperingWallFollowsItsHeights
//
//	tests: Lay, Wall.heightsFault
//	behaviour: a wall falling to nothing lays each course under the height there and runs to its tail
//	added: 2026-12-03
//
// no course lies below the wall's tail.
func TestATaperingWallFollowsItsHeights(t *testing.T) {
	made := testStrew()
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {taperLength, 0}},
		Height: taperHeight, Heights: []float64{taperHeight, 0},
		Stone: taperStone, Cope: taperCope}}
	laid := layOn(t, made, 0)
	if laid.Walled() == 0 {
		t.Fatal("the tapering wall laid no stone")
	}
	tail := tailShare * taperStone * courseShare
	farthest := 0.0
	for _, spot := range laid.placed[laid.Count()-laid.Walled():] {
		foot := spot.space.Origin
		there := taperHeight * (1 - foot.X/taperLength)
		lift := foot.Y + spot.depth
		if there < tail || lift >= there {
			t.Fatalf("a stone at %g m lifted %g m where the wall is %g m",
				foot.X, lift, there)
		}
		farthest = max(farthest, foot.X)
	}
	if reach := taperLength * (1 - taperTail*tail/taperHeight); farthest <
		reach {
		t.Fatalf("the wall ends at %g m, before %g m", farthest, reach)
	}
}

// TestAWallOfEvenHeightStandsToItsEnd
//
//	tests: Lay, Wall.heightsFault
//	behaviour: a wall that does not taper lays courses past the height a tapering one has there
//	anti-test of: TestATaperingWallFollowsItsHeights
//	added: 2026-12-10
func TestAWallOfEvenHeightStandsToItsEnd(t *testing.T) {
	made := testStrew()
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {taperLength, 0}},
		Height: taperHeight, Stone: taperStone, Cope: taperCope}}
	laid := layOn(t, made, 0)
	past := 0
	for _, spot := range laid.placed[laid.Count()-laid.Walled():] {
		foot := spot.space.Origin
		taper := taperHeight * (1 - foot.X/taperLength)
		if foot.X > taperLength*0.9 && foot.Y+spot.depth >= taper {
			past++
		}
	}
	if past == 0 {
		t.Fatal("no course of the even wall stands past a taper's height")
	}
}

// TestStrewGathersOnSteepGround
//
//	tests: Lay, Strew.weight
//	behaviour: steep ground holds many times the stones level ground does
//	added: 2026-12-03
func TestStrewGathersOnSteepGround(t *testing.T) {
	flat := layOn(t, testStrew(), 0).Count()
	steep := layOn(t, testStrew(), steepRise).Count()
	if steep < steepFactor*flat {
		t.Fatalf("steep ground holds %d stones and level ground %d: "+
			"fewer than %d times", steep, flat, steepFactor)
	}
}

// TestGentleGroundHoldsNoMoreThanLevelGround
//
//	tests: Lay, Strew.weight
//	behaviour: ground under the steep from holds fewer than the steep factor times level ground's stones
//	anti-test of: TestStrewGathersOnSteepGround
//	added: 2026-12-10
func TestGentleGroundHoldsNoMoreThanLevelGround(t *testing.T) {
	flat := layOn(t, testStrew(), 0).Count()
	gentle := layOn(t, testStrew(), gentleRise).Count()
	if gentle >= steepFactor*flat {
		t.Fatalf("gentle ground holds %d stones and level ground %d: "+
			"%d times or more", gentle, flat, steepFactor)
	}
}

// TestStrewRefusesWhatCannotBeLaid
//
//	tests: Lay, Strew.refusal
//	behaviour: a strew with no density, a largest stone no longer than its smallest, or no shapes is refused
//	added: 2026-12-03
func TestStrewRefusesWhatCannotBeLaid(t *testing.T) {
	shapes := stoneShapes(t)
	none := testStrew()
	none.Density = 0
	inverted := testStrew()
	inverted.Largest = inverted.Smallest
	for name, refused := range map[string]struct {
		made   Strew
		shapes []*mesh.Mesh
	}{"no density": {none, shapes}, "inverted sizes": {inverted, shapes},
		"no shapes": {testStrew(), nil}} {
		_, err := Lay(refused.made, refused.shapes, plane(t, 0),
			maths.Vec{})
		if !errors.Is(err, ErrStrew) {
			t.Errorf("%s: not refused: %v", name, err)
		}
	}
}

// TestAStrewJustWithinItsBoundsIsLaid
//
//	tests: Lay, Strew.refusal
//	behaviour: a largest stone barely longer than its smallest, and shares of nought and one, are not refused
//	anti-test of: TestStrewRefusesWhatCannotBeLaid
//	added: 2026-12-10
func TestAStrewJustWithinItsBoundsIsLaid(t *testing.T) {
	made := testStrew()
	made.Largest = made.Smallest * 1.001
	made.Flat, made.SinkLeast, made.SinkMost = 0, 0, 1
	_, err := Lay(made, stoneShapes(t), plane(t, 0), maths.Vec{})
	if err != nil {
		t.Fatalf("a strew within its bounds was refused: %v", err)
	}
}
