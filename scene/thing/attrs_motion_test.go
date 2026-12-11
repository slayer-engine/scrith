package thing

import (
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// The table the attrs and motion tests read, beside numbers.yaml.
const attrsMotionPoints = "testdata/attrs-motion-points.csv"

// attrsMotionPoint is the point called name in the points table.
func attrsMotionPoint(t *testing.T, name string) maths.Vec {
	t.Helper()
	row := readSheet(t, attrsMotionPoints).row(t, attrsMotionPoints, name)
	return maths.V(cell(t, row, "x"), cell(t, row, "y"), cell(t, row, "z"))
}

// TestEachAttrIsItsOwn
//
//	tests: Attrs, Thing.Hidden, Thing.Clear, Volume.Hidden
//	behaviour: each Attrs switch answers alone; empty Attrs is visible
//	added: 2026-11-01
//
// each switch of Attrs is its own and answers for itself: with one on
// the others are off, and an empty Attrs is visible, solid and casts
// its shadow.
func TestEachAttrIsItsOwn(t *testing.T) {
	for _, row := range []struct {
		name                  string
		attrs                 Attrs
		hidden, ghost, clears bool
	}{
		{"empty", Attrs{}, false, false, false},
		{"hidden", Attrs{Hidden: true}, true, false, false},
		{"ghost", Attrs{Ghost: true}, false, true, false},
		{"clear", Attrs{Clear: true}, false, false, true},
		{"all", Attrs{Hidden: true, Ghost: true, Clear: true},
			true, true, true},
	} {
		held := &Thing{Attrs: row.attrs}
		if held.Hidden() != row.hidden || held.Attrs.Ghost != row.ghost ||
			held.Clear() != row.clears {
			t.Errorf("%s thing: hidden %v ghost %v clear %v, want %v %v %v",
				row.name, held.Hidden(), held.Attrs.Ghost, held.Clear(),
				row.hidden, row.ghost, row.clears)
		}
		// a volume has the one switch that means anything to it
		volume := &Volume{Attrs: row.attrs}
		if volume.Hidden() != row.hidden {
			t.Errorf("%s volume: hidden %v, want %v", row.name,
				volume.Hidden(), row.hidden)
		}
	}
}

// TestStillNeverMoves
//
//	tests: Still
//	behaviour: a still motion gives its own placement at every time
//	added: 2026-11-01
//
// still is where it is put, at any time.
func TestStillNeverMoves(t *testing.T) {
	origin := attrsMotionPoint(t, "place")
	turn := maths.Rotation(maths.Up, unity)
	scale := picked(t, "attrs-motion-still-scale")
	placed := maths.NewSubspace(origin, turn, scale)
	motion := Still(placed)
	hours := time.Duration(pickedCount(t, "attrs-motion-long-hours"))
	for _, at := range []time.Duration{nought, time.Second, -time.Hour,
		hours * time.Hour} {
		if got := motion.At(at); got != placed {
			t.Errorf("a still subspace at %v is %v, want %v", at, got, placed)
		}
	}
}

// TestMotionsPlaceWhatCarriesThem
//
//	tests: Thing.At, Volume.At, Field.At
//	behaviour: a carried thing is where its motion puts it, else at zero
//	added: 2026-11-01
//
// a thing, a volume and a field with no motion are at the world's zero,
// at any time; with one they are where it says, at the time asked: here
// an orbit of radius 2, once in 4 s from +x, so at 1 s it is at -z, 2
// out.
func TestMotionsPlaceWhatCarriesThem(t *testing.T) {
	radius := picked(t, "attrs-motion-orbit-radius")
	seconds := time.Duration(pickedCount(t, "attrs-motion-orbit-seconds"))
	orbit := Orbit{Radius: radius, Period: seconds * time.Second}
	attrsMotionAtZero(t)
	want := maths.V(nought, nought, -radius)
	got := (&Thing{Motion: orbit}).At(time.Second).Origin
	if !attrsMotionNear(t, got, want) {
		t.Errorf("a thing in orbit at 1 s is at %v, want %v", got, want)
	}
	got = (&Volume{Motion: orbit}).At(time.Second).Origin
	if !attrsMotionNear(t, got, want) {
		t.Errorf("a volume in orbit at 1 s is at %v, want %v", got, want)
	}
	got = (&Field{Motion: orbit}).At(time.Second).Origin
	if !attrsMotionNear(t, got, want) {
		t.Errorf("a field in orbit at 1 s is at %v, want %v", got, want)
	}
	attrsMotionStill(t)
}

// attrsMotionNear is whether got is within the picked tolerance of want.
func attrsMotionNear(t *testing.T, got, want maths.Vec) bool {
	t.Helper()
	return got.Near(want, picked(t, "attrs-motion-tolerance"))
}

// attrsMotionAtZero checks that a thing, a volume and a field with no motion
// are at the world's zero.
func attrsMotionAtZero(t *testing.T) {
	t.Helper()
	for _, at := range []time.Duration{nought, time.Second} {
		if (&Thing{}).At(at) != maths.Local() {
			t.Errorf("a thing with no motion is not at the zero at %v", at)
		}
		if (&Volume{}).At(at) != maths.Local() {
			t.Errorf("a volume with no motion is not at the zero at %v", at)
		}
		if (&Field{}).At(at) != maths.Local() {
			t.Errorf("a field with no motion is not at the zero at %v", at)
		}
	}
}

// attrsMotionStill checks that a thing, a volume and a field with a still
// motion are where it puts them.
func attrsMotionStill(t *testing.T) {
	t.Helper()
	origin := attrsMotionPoint(t, "still-origin")
	unturned := maths.Local().Orientation
	still := Still(maths.NewSubspace(origin, unturned, nought))
	if got := (&Thing{Motion: still}).At(time.Hour).Origin; got != origin {
		t.Errorf("a still thing is at %v", got)
	}
	if got := (&Volume{Motion: still}).At(time.Hour).Origin; got != origin {
		t.Errorf("a still volume is at %v", got)
	}
	if got := (&Field{Motion: still}).At(time.Hour).Origin; got != origin {
		t.Errorf("a still field is at %v", got)
	}
}

// TestMovingFramesComposeAtTheSameElapsedTime
//
//	tests: WithinMotion, FixedFrame
//	behaviour: a moving child in a moving parent is placed by both
//	added: 2026-12-03
//
// A translated local frame sits inside a translated, quarter-turned parent
// with independent scales.
func TestMovingFramesComposeAtTheSameElapsedTime(t *testing.T) {
	quarterTurn := maths.Orientation{
		X: maths.YAxis, Y: maths.XAxis.Neg(), Z: maths.ZAxis,
	}
	local := motionMock(t, func(at time.Duration) maths.Subspace {
		return maths.NewSubspace(maths.V(at.Seconds(), 0, 0), maths.Identity, 2)
	})
	parent := motionMock(t, func(at time.Duration) maths.Subspace {
		return maths.NewSubspace(maths.V(0, at.Seconds(), 0), quarterTurn, 3)
	})
	motion := WithinMotion(local, parent)
	for _, example := range []struct {
		at    time.Duration
		world maths.Vec
	}{
		{time.Second, maths.V(-6, 10, 6)},
		{2 * time.Second, maths.V(-6, 14, 6)},
	} {
		if got := motion.At(example.at).Out(maths.V(1, 1, 1)); got != example.world {
			t.Errorf("moving frame at %v places the point at %v, want %v", example.at, got, example.world)
		}
	}
	if _, fixed := FixedFrame(motion); fixed {
		t.Error("moving child and parent were reported as fixed")
	}
}

// TestFixedAndAbsentFramesPreserveTheirPlacement
//
//	tests: FixedFrame, WithinMotion, PlaceMotion
//	behaviour: no motion is the identity; two still frames compose
//	added: 2026-12-03
func TestFixedAndAbsentFramesPreserveTheirPlacement(t *testing.T) {
	world := maths.NewSubspace(maths.V(0, 3, 0), maths.Identity, 2)
	child := maths.NewSubspace(maths.XAxis, maths.Identity, 3)
	checks := []struct {
		motion Motion
		want   maths.Subspace
	}{
		{nil, maths.Local()},
		{WithinMotion(Still(child), nil), child},
		{PlaceMotion(nil, world), world},
		{PlaceMotion(Still(child), world), maths.NewSubspace(maths.V(2, 3, 0), maths.Identity, 6)},
	}
	for _, check := range checks {
		got, fixed := FixedFrame(check.motion)
		if !fixed || got != check.want {
			t.Errorf("fixed frame of %T = %v, %t, want %v", check.motion, got, fixed, check.want)
		}
	}
}

// What the attrs and motion anti-tests use, each defined here.
const (
	attrsMotionQuarter = 4 // defined: seconds an orbit of the tests takes
	attrsMotionSecond  = 1 // defined: the time the orbit is asked at
)

// TestAttrsSetOnOneThingDoNotReachAnother
//
//	tests: Thing.Hidden, Thing.Clear, Attrs
//	behaviour: a switch set on one thing leaves a second thing's switches off
//	anti-test of: TestEachAttrIsItsOwn
//	added: 2026-12-10
func TestAttrsSetOnOneThingDoNotReachAnother(t *testing.T) {
	marked := &Thing{Attrs: Attrs{Hidden: true, Ghost: true, Clear: true}}
	plain := &Thing{}
	if !marked.Hidden() || !marked.Clear() || !marked.Attrs.Ghost {
		t.Fatal("the marked thing did not keep its switches")
	}
	if plain.Hidden() || plain.Clear() || plain.Attrs.Ghost {
		t.Error("a switch set on one thing reached another")
	}
}

// TestAMovingMotionIsNotStill
//
//	tests: Orbit.At, Still
//	behaviour: an orbit is at two places at two times, a still one at one
//	anti-test of: TestStillNeverMoves
//	added: 2026-12-10
func TestAMovingMotionIsNotStill(t *testing.T) {
	orbit := Orbit{Radius: unity,
		Period: attrsMotionQuarter * time.Second}
	start := orbit.At(nought).Origin
	later := orbit.At(attrsMotionSecond * time.Second).Origin
	if start == later {
		t.Errorf("an orbit is at %v at both times", start)
	}
	placed := maths.NewSubspace(start, maths.Local().Orientation, unity)
	if Still(placed).At(nought) != Still(placed).At(time.Second) {
		t.Error("a still motion moved")
	}
}

// TestAnOrbitIsOffTheQuarterPointAtTheStart
//
//	tests: Thing.At
//	behaviour: at nought an orbiting thing is at +x, not a quarter on
//	anti-test of: TestMotionsPlaceWhatCarriesThem
//	added: 2026-12-10
func TestAnOrbitIsOffTheQuarterPointAtTheStart(t *testing.T) {
	radius := picked(t, "attrs-motion-orbit-radius")
	seconds := time.Duration(pickedCount(t, "attrs-motion-orbit-seconds"))
	carrier := &Thing{Motion: Orbit{Radius: radius,
		Period: seconds * time.Second}}
	at := carrier.At(nought).Origin
	if !attrsMotionNear(t, at, maths.V(radius, nought, nought)) {
		t.Errorf("at the start the thing is at %v, want +x %v", at, radius)
	}
	if attrsMotionNear(t, at, carrier.At(time.Second).Origin) {
		t.Error("the thing did not move in a second")
	}
}

// TestMovingFramesDoNotComposeInTheOtherOrder
//
//	tests: WithinMotion
//	behaviour: the child inside the parent is not the parent inside the child
//	anti-test of: TestMovingFramesComposeAtTheSameElapsedTime
//	added: 2026-12-10
func TestMovingFramesDoNotComposeInTheOtherOrder(t *testing.T) {
	child := Still(maths.NewSubspace(maths.XAxis, maths.Identity, pair))
	parent := Still(maths.NewSubspace(maths.V(nought, unity, nought),
		maths.Orientation{X: maths.YAxis, Y: maths.XAxis.Neg(),
			Z: maths.ZAxis}, unity+pair))
	inside := WithinMotion(child, parent).At(nought).Out(maths.XAxis)
	swapped := WithinMotion(parent, child).At(nought).Out(maths.XAxis)
	if inside == swapped {
		t.Errorf("both orders place the point at %v", inside)
	}
}

// TestAMovingFrameIsNotFixed
//
//	tests: FixedFrame, PlaceMotion
//	behaviour: an orbit, alone or placed in a world, has no fixed frame
//	anti-test of: TestFixedAndAbsentFramesPreserveTheirPlacement
//	added: 2026-12-10
func TestAMovingFrameIsNotFixed(t *testing.T) {
	orbit := Orbit{Radius: unity, Period: attrsMotionQuarter * time.Second}
	world := maths.NewSubspace(maths.XAxis, maths.Identity, pair)
	for _, motion := range []Motion{orbit, PlaceMotion(orbit, world),
		WithinMotion(orbit, Still(world))} {
		if _, fixed := FixedFrame(motion); fixed {
			t.Errorf("%T was reported as fixed", motion)
		}
	}
}
