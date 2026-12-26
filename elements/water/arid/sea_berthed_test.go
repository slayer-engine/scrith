package arid

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// barge is a passage of an open box so long and so broad, its bottom under
// the mean level by deep and its rail over it by high, lying still.
func barge(t *testing.T, long, broad, deep, high float64) Passage {
	t.Helper()
	corner := func(ahead, across, up float64) maths.Vec {
		return maths.V(ahead*long/2, up, across*broad/2)
	}
	var faces []wake.Face
	round := [][2]float64{{-1, -1}, {1, -1}, {1, 1}, {-1, 1}}
	for index, one := range round {
		other := round[(index+1)%len(round)]
		faces = append(faces, wake.Face{corner(one[0], one[1], -deep),
			corner(other[0], other[1], -deep), corner(other[0], other[1],
				high)}, wake.Face{corner(one[0], one[1], -deep),
			corner(other[0], other[1], high), corner(one[0], one[1], high)},
			wake.Face{corner(-1, -1, -deep), corner(one[0], one[1], -deep),
				corner(other[0], other[1], -deep)})
	}
	body, err := wake.NewBody(faces)
	if err != nil {
		t.Fatal(err)
	}
	raised, err := body.Raise(0, wake.Water{})
	if err != nil {
		t.Fatal(err)
	}
	return Passage{Raised: raised, Berth: body.Berth(3)}
}

// billow is a sea of one wave running east, so long and so high from its
// mean to its crest, on a tile a whole number of waves a side.
func billow(t *testing.T, length, high float64) *Sea {
	t.Helper()
	const count = 128
	side := length * math.Ceil(64/length)
	field := &oceantex.Field{N: count, Extent: side}
	turn := 2 * math.Pi / length
	for index := range count * count {
		east := side * float64(index%count) / count
		field.Height = append(field.Height, high*math.Sin(turn*east))
		field.SlopeX = append(field.SlopeX, high*turn*math.Cos(turn*east))
		field.SlopeY = append(field.SlopeY, 0)
	}
	sea, err := seaOf([]oceantex.WaveCascade{{Field: field, Reach: 1}})
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// downOn is a look straight down at a place on the sea from ten metres up.
func downOn(east, south float64) maths.Ray {
	return maths.Ray{At: maths.V(east, 10, south), Dir: maths.V(0, -1, 0)}
}

// TestSeaHasNoSurfaceInsideABody
//
//	tests: Sea.wetAt, Sea.berthed, Passage.Holds, Sea.wetAlong, Sea.Meets
//	behaviour: down into an open barge no water is met, and beside it is
//	anti-test of: TestSeaHasItsSurfaceOverABodyWashedOver
//	added: 2026-12-23
func TestSeaHasNoSurfaceInsideABody(t *testing.T) {
	going := barge(t, 6, 2, 0.5, 0.8)
	going.East, going.South, going.Heading = 30, -12, math.Pi/2
	sea := crossedBy(t, stillSea(t), going)
	for name, each := range map[string]struct {
		east, south float64
		water       bool
	}{"middle": {30, -12, false}, "ahead in her": {32.8, -12, false},
		"ahead of her": {33.2, -12, true}, "abeam in her": {30, -12.9, false},
		"abeam of her": {30, -13.1, true}} {
		ray := downOn(each.east, each.south)
		along, met := sea.Hit(ray, 0, 100)
		if met != each.water || met && math.Abs(along-10) > 1e-3 {
			t.Errorf("%s: met %t at %v", name, met, along)
		}
		if sea.Meets(ray, 0, 100) != met {
			t.Errorf("%s: Meets says other than Hit", name)
		}
	}
}

// TestSeaHasItsSurfaceOverABodyWashedOver
//
//	tests: Passage.Holds, Sea.berthed, Sea.mayBeBerthed
//	behaviour: over a barge whose rail is under water the sea is met
//	anti-test of: TestSeaHasNoSurfaceInsideABody
//	added: 2026-12-23
func TestSeaHasItsSurfaceOverABodyWashedOver(t *testing.T) {
	sea := crossedBy(t, stillSea(t), barge(t, 6, 2, 1.5, -0.2))
	if along, met := sea.Hit(downOn(0, 0), 0, 100); !met ||
		math.Abs(along-10) > 1e-3 {
		t.Fatalf("over it the sea is met %t at %v", met, along)
	}
	bare := crossedBy(t, stillSea(t), Passage{Raised: plank(t)})
	if bare.berthed(maths.V(0, 0, 0)) ||
		bare.mayBeBerthed(maths.V(-1, 0, 0), maths.V(1, 0, 0)) {
		t.Error("a passage with no berth keeps water out")
	}
}

// TestLongWaveCarriesABody
//
//	tests: Sea.Ridden, planeOver, Passage.Moved, Passage.Level
//	behaviour: a small boat lies on a long wave as a leaf does, any way on
//	anti-test of: TestShortWavesHardlyMoveALongBody
//	added: 2026-12-23
func TestLongWaveCarriesABody(t *testing.T) {
	sea := billow(t, 64, 1.2)
	for _, heading := range []float64{0, 1, math.Pi / 2, 4} {
		for east := 0.0; east < 64; east += 7 {
			flat := barge(t, 3, 1, 0.3, 0.5)
			flat.East, flat.South, flat.Heading = east, 5, heading
			going := sea.Ridden(flat, Swing{})
			at := maths.V(east, 0, 5)
			middle := going.Moved(flat, at)
			if want := sea.height(east, 5); math.Abs(middle.Y-want) > 0.01 {
				t.Errorf("at %v she is %.3f up, the sea %.3f", east,
					middle.Y, want)
			}
			up := going.Moved(flat, at.Add(maths.Up)).Sub(middle)
			if !up.Near(sea.Normal(at), 0.01) {
				t.Errorf("at %v heading %v her mast points %v, the sea "+
					"faces %v", east, heading, up, sea.Normal(at))
			}
		}
	}
}

// TestABodyGoesOnAndTurnsWithAllThatIsOnIt
//
//	tests: Passage.Moved, Passage.Out, Sea.Ridden
//	behaviour: from north here to east there, what was ahead is still ahead
//	anti-test of: TestABodyWhereItWasIsNotMoved
//	added: 2026-12-23
func TestABodyGoesOnAndTurnsWithAllThatIsOnIt(t *testing.T) {
	rest := Passage{East: 10, South: 4}
	now := Passage{East: 100, South: -50, Heading: math.Pi / 2,
		Pose: maths.Subspace{Origin: maths.V(0, 0.5, 0)}}
	// two metres ahead of her, one up and three to starboard
	got, want := now.Moved(rest, maths.V(13, 1, 2)), maths.V(102, 1.5, -47)
	if !got.Near(want, 1e-9) {
		t.Fatalf("it is at %v, not %v", got, want)
	}
	// on flat water one lifted already is left there, and out on the sea a
	// place in her frame is where it was asked in from
	lifted := barge(t, 3, 1, 0.3, 0.5)
	lifted.Pose = maths.Subspace{Origin: maths.V(0, 0.2, 0)}
	if up := stillSea(t).Ridden(lifted, Swing{}).Pose.Out(
		maths.Vec{}); !up.Near(maths.V(0, 0.2, 0), 1e-9) {
		t.Fatalf("flat water moved her to %v", up)
	}
	if out := now.Out(now.In(want)); !out.Near(want, 1e-9) {
		t.Errorf("in her frame and out again it is at %v", out)
	}
}

// TestABodyWhereItWasIsNotMoved
//
//	tests: Passage.Moved
//	behaviour: from where it is to there, leaning or not, no point moves
//	anti-test of: TestABodyGoesOnAndTurnsWithAllThatIsOnIt
//	added: 2026-12-23
func TestABodyWhereItWasIsNotMoved(t *testing.T) {
	point := maths.V(13, 1, 2)
	for _, pose := range []maths.Subspace{{}, {Origin: maths.V(1, 2, 3),
		Orientation: maths.Rotation(maths.XAxis, 0.3)}} {
		rest := Passage{East: 10, South: 4, Heading: 0.7, Pose: pose}
		if got := rest.Moved(rest, point); !got.Near(point, 1e-9) {
			t.Fatalf("it is at %v", got)
		}
	}
}

// TestShortWavesHardlyMoveALongBody
//
//	tests: Sea.Ridden, planeOver
//	behaviour: forty metres long over waves of eight she keeps nearly level
//	anti-test of: TestLongWaveCarriesABody
//	added: 2026-12-23
func TestShortWavesHardlyMoveALongBody(t *testing.T) {
	sea := billow(t, 8, 0.3)
	going := barge(t, 40, 6, 2, 1.5)
	going.Heading = math.Pi / 2
	for east := 0.0; east < 8; east++ {
		going.East = east
		moved := sea.Ridden(going, Swing{})
		bow := moved.Moved(going, maths.V(east+20, 0, 0))
		if math.Abs(bow.Y) > 0.06 {
			t.Errorf("at %v her bow is %.3f up on waves of 0.3", east, bow.Y)
		}
	}
	dry := barge(t, 4, 1, -5, 6)
	if got := sea.Ridden(dry, Swing{}); got.Pose != dry.Pose {
		t.Errorf("a body that floats by nothing was moved by %v", got.Pose)
	}
	bare := Passage{Raised: plank(t)}
	if got := sea.Ridden(bare, Swing{}); got.Pose != bare.Pose {
		t.Errorf("a body with no berth was moved by %v", got.Pose)
	}
}

// TestBerthGoesWithTheBodyTheSeaCarries
//
//	tests: Passage.Holds, Sea.Ridden, Sea.mayBeBerthed
//	behaviour: lifted by a crest she still keeps the crest out of her
//	anti-test of: TestBodyLeftAsItSatLetsTheCrestIn
//	added: 2026-12-23
func TestBerthGoesWithTheBodyTheSeaCarries(t *testing.T) {
	sea := billow(t, 64, 1.2)
	going := barge(t, 3, 1, 0.3, 0.5)
	going.East = 16
	carried := crossedBy(t, sea, sea.Ridden(going, Swing{}))
	ray := downOn(16, 0)
	if along, met := carried.Hit(ray, 0, 100); met {
		t.Errorf("a crest is met in her at %.3f", along)
	}
	if carried.Meets(ray, 0, 100) {
		t.Error("Meets finds water in her")
	}
}

// TestBodyLeftAsItSatLetsTheCrestIn
//
//	tests: Passage.Holds
//	behaviour: the same crest runs over a body that does not rise to it
//	anti-test of: TestBerthGoesWithTheBodyTheSeaCarries
//	added: 2026-12-23
func TestBodyLeftAsItSatLetsTheCrestIn(t *testing.T) {
	sea := billow(t, 64, 1.2)
	going := barge(t, 3, 1, 0.3, 0.5)
	going.East = 16
	left := crossedBy(t, sea, going)
	if _, met := left.Hit(downOn(16, 0), 0, 100); !met {
		t.Error("the crest does not run over her")
	}
}
