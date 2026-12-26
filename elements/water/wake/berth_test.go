package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// heldBy fails the test for each of some places, ahead, up and to starboard,
// that a berth does not hold as wanted.
func heldBy(t *testing.T, berth *Berth, want bool, places ...maths.Vec) {
	t.Helper()
	for _, place := range places {
		if got := berth.Holds(place); got != want {
			t.Errorf("%v: held %t", place, got)
		}
	}
}

// TestBerthIsWhatTheSkinShutsIn
//
//	tests: Body.Berth, Body.between, room, rises, ending, Berth.Holds
//	behaviour: an open hull holds its inside, from its bottom to its rail
//	anti-test of: TestBerthLetsWaterBetweenTwoHulls
//	added: 2026-12-23
func TestBerthIsWhatTheSkinShutsIn(t *testing.T) {
	berth := bodyOf(t, box(-2, 2, -0.5, 0.5, -0.5, 0.6)).Berth(1.5)
	heldBy(t, berth, true, maths.V(0, 0, 0), maths.V(1.9, 0.4, 0.45),
		maths.V(-1.95, -0.4, -0.4), maths.V(0.3, 0.5, 0))
	heldBy(t, berth, false, maths.V(0, -0.55, 0), maths.V(0, 0.65, 0),
		maths.V(0, 0, 0.51), maths.V(2.01, 0, 0), maths.V(40, 0, 0))
	if got := berth.Bounds(); math.Abs(got.Max.X-2) > 0.1 ||
		math.Abs(got.Min.Z+0.5) > 0.1 {
		t.Errorf("its squares run over %v", got)
	}
}

// TestBerthLetsWaterBetweenTwoHulls
//
//	tests: Body.Berth, plan.shrunk, Berth.Holds
//	behaviour: under a deck high over two hulls the water has its surface
//	anti-test of: TestBerthIsWhatTheSkinShutsIn
//	added: 2026-12-23
func TestBerthLetsWaterBetweenTwoHulls(t *testing.T) {
	faces := append(append(box(-2, 2, -1.2, -0.9, -0.4, 0.8),
		box(-2, 2, 0.9, 1.2, -0.4, 0.8)...), box(-2, 2, -1.2, 1.2, 0.8, 1)...)
	berth := bodyOf(t, faces).Berth(1.5)
	heldBy(t, berth, false, maths.V(0, 0, 0), maths.V(0, 0.5, 0.5))
	heldBy(t, berth, true, maths.V(0, 0, 1), maths.V(0, 0.9, 0))
}

// TestBerthOfATallBodyHasNoEnd
//
//	tests: ending, Body.Berth
//	behaviour: shut at the last level looked at, it is shut past there too
//	anti-test of: TestBodyOutOfTheWatersReachHasNoBerth
//	added: 2026-12-23
func TestBerthOfATallBodyHasNoEnd(t *testing.T) {
	body := bodyOf(t, box(-2, 2, -0.5, 0.5, -0.5, 0.6))
	shallow := body.Berth(0.1)
	room := shallow.Room()
	pose := maths.Local()
	if math.Abs(room.Min.Y+0.5) > 0.06 || math.Abs(room.Max.Y-0.6) > 0.06 ||
		math.Abs(shallow.Deep(maths.Vec{})-1.1) > 0.11 ||
		math.Abs(shallow.Swings(pose)-math.Sqrt(gravity/0.5)) > 0.3 ||
		math.Abs(shallow.Draught(pose)-0.5) > 0.06 ||
		len(shallow.Waterplane(maths.Subspace{Origin: maths.Up}, 10)) != 0 {
		t.Fatalf("room %v, draught %g, swing %g", room, shallow.Draught(pose), shallow.Swings(pose))
	}
	berth := bodyOf(t, box(-2, 2, -0.5, 0.5, -5, 5)).Berth(1)
	heldBy(t, berth, true, maths.V(0, 4, 0), maths.V(0, -4, 0))
}

// TestBodyOutOfTheWatersReachHasNoBerth
//
//	tests: Body.Berth, Body.between, Berth.Bounds, Berth.Waterplane
//	behaviour: two metres up, or two down, it keeps no water a metre high out
//	anti-test of: TestBerthOfATallBodyHasNoEnd
//	added: 2026-12-23
func TestBodyOutOfTheWatersReachHasNoBerth(t *testing.T) {
	for _, foot := range []float64{2, -4} {
		berth := bodyOf(t, box(-2, 2, -0.5, 0.5, foot, foot+2)).Berth(1)
		heldBy(t, berth, false, maths.V(0, foot+1, 0), maths.V(0, 0, 0))
		if berth.Bounds() != maths.EmptyBounds() ||
			len(berth.Waterplane(maths.Subspace{}, 9)) != 0 {
			t.Errorf("with its foot at %v its berth is %v", foot,
				berth.Bounds())
		}
	}
}

// TestOverhangKeepsWaterOutOverTheWaterItHangsOver
//
//	tests: room
//	behaviour: beyond the waterline, water under the overhang is let be
//	anti-test of: TestDeepKeelDoesNotKeepOutTheSurface
//	added: 2026-12-23
func TestOverhangKeepsWaterOutOverTheWaterItHangsOver(t *testing.T) {
	berth := bodyOf(t, append(box(-2, 2, -0.5, 0.5, -0.5, 0.3),
		box(-2, 4, -0.5, 0.5, 0.3, 1)...)).Berth(1.5)
	heldBy(t, berth, true, maths.V(3, 0.6, 0), maths.V(0, 0.6, 0))
	heldBy(t, berth, false, maths.V(3, 0.1, 0), maths.V(3, 1.1, 0))
}

// TestDeepKeelDoesNotKeepOutTheSurface
//
//	tests: room
//	behaviour: over a keel that runs out past the hull the surface is there
//	anti-test of: TestOverhangKeepsWaterOutOverTheWaterItHangsOver
//	added: 2026-12-23
func TestDeepKeelDoesNotKeepOutTheSurface(t *testing.T) {
	berth := bodyOf(t, append(box(-2, 2, -0.5, 0.5, -0.5, 0.6),
		box(-4, 2, -0.1, 0.1, -1.2, -0.8)...)).Berth(1.5)
	heldBy(t, berth, false, maths.V(-3, 0, 0), maths.V(-3, -0.5, 0),
		maths.V(0, -0.65, 0))
	heldBy(t, berth, true, maths.V(-3, -1, 0), maths.V(0, 0, 0))
}

// TestABerthIsAsDeepAsItsBody
//
//	tests: Berth.Deep, Berth.square
//	behaviour: depth follows the hull, deckhouse and fin within two sampled levels
//	anti-test of: TestABerthIsNotDeepWhereThereIsNoBody
//	added: 2026-12-24
func TestABerthIsAsDeepAsItsBody(t *testing.T) {
	berth := bodyOf(t, append(append(box(-2, 2, -0.5, 0.5, -0.5, 0.6),
		lidded(0, 1, -0.3, 0.3, 0.5, 1.8)...),
		lidded(-1, 0, 0.5, 1.5, -0.4, -0.1)...)).Berth(2.5)
	for at, want := range map[maths.Vec]float64{{X: -1.5, Y: 9}: 1.1,
		{X: 0.5}: 2.3, {X: -0.5, Z: 1}: 0.3} {
		if got := berth.Deep(at); got > want || got < want*0.8-0.1 {
			t.Errorf("at %v it is %.2f deep, not %.2f", at, got, want)
		}
	}
}

// TestABerthIsNotDeepWhereThereIsNoBody
//
//	tests: Berth.Deep, Berth.square
//	behaviour: beside the hull, over the water between two, and off the last of its squares
//	anti-test of: TestABerthIsAsDeepAsItsBody
//	added: 2026-12-24
func TestABerthIsNotDeepWhereThereIsNoBody(t *testing.T) {
	berth := bodyOf(t, append(box(-2, 2, -1.2, -0.9, -0.4, 0.8),
		box(-2, 2, 0.9, 1.2, -0.4, 0.8)...)).Berth(1.5)
	for _, at := range []maths.Vec{{}, {X: 1, Z: 0.5}, {X: 40}} {
		if got := berth.Deep(at); got != 0 {
			t.Errorf("at %v it is %.2f deep", at, got)
		}
	}
}

// TestABerthsRoomGoesRoundItsBody
//
//	tests: Berth.Room, Berth.Bounds
//	behaviour: from the bottom of its keel to the top of its house and from end to end, to a level or two
//	anti-test of: TestABerthOfNoBodyHasNoRoom
//	added: 2026-12-24
func TestABerthsRoomGoesRoundItsBody(t *testing.T) {
	room := bodyOf(t, append(append(box(-2, 2, -0.5, 0.5, -0.5, 0.6),
		lidded(0, 1, -0.3, 0.3, 0.5, 1.4)...),
		box(-1, 1, -0.1, 0.1, -1.2, -0.4)...)).Berth(2).Room()
	for name, each := range map[string][2]float64{
		"aft": {room.Min.X, -2}, "ahead": {room.Max.X, 2},
		"port": {room.Min.Z, -0.5}, "starboard": {room.Max.Z, 0.5},
		"down": {room.Min.Y, -1.2}, "up": {room.Max.Y, 1.4},
	} {
		if math.Abs(each[0]-each[1]) > 0.25 {
			t.Errorf("%s it goes to %.2f, not %.2f", name, each[0], each[1])
		}
	}
}

// TestABerthOfNoBodyHasNoRoom
//
//	tests: Berth.Room
//	behaviour: one of no squares, and one whose squares shut nothing off, have none
//	anti-test of: TestABerthsRoomGoesRoundItsBody
//	added: 2026-12-24
func TestABerthOfNoBodyHasNoRoom(t *testing.T) {
	for name, berth := range map[string]*Berth{
		"of no squares": bodyOf(t, box(-2, 2, -0.5, 0.5, 8, 9)).Berth(1.5),
		"that shuts nothing off": {Step: 1, Ahead: 1, Across: 1,
			Low: []float32{1}, High: []float32{-1}},
	} {
		if room := berth.Room(); room != maths.EmptyBounds() {
			t.Errorf("a berth %s has room %+v", name, room)
		}
	}
}

// TestWaterplaneIsSpreadOverWhatFloats
//
//	tests: Berth.Waterplane
//	behaviour: its places' middle and spread are the hull's at the waterline
//	anti-test of: TestWaterplaneOfASmallThingIsAllItHas
//	added: 2026-12-23
func TestWaterplaneIsSpreadOverWhatFloats(t *testing.T) {
	const count = 300
	places := bodyOf(t, box(1, 5, -0.5, 0.5, -0.5, 0.6)).Berth(1).
		Waterplane(maths.Subspace{}, count)
	if len(places) != count {
		t.Fatalf("%d places", len(places))
	}
	var middle, square maths.Vec
	for _, place := range places {
		middle = middle.Add(place.Scale(1.0 / count))
		square = square.Add(maths.V(math.Pow(place.X-3, 2), 0,
			math.Pow(place.Z, 2)).Scale(1.0 / count))
	}
	// evenly over a length the mean square is a twelfth of its own square
	if !middle.Near(maths.V(3, 0, 0), 0.05) ||
		math.Abs(square.X-16.0/12) > 0.1 || math.Abs(square.Z-1.0/12) > 0.01 {
		t.Errorf("about %v they spread by %v", middle, square)
	}
}

// TestWaterplaneOfASmallThingIsAllItHas
//
//	tests: Berth.Waterplane
//	behaviour: a float of fewer squares than are asked for gives every one
//	anti-test of: TestWaterplaneIsSpreadOverWhatFloats
//	added: 2026-12-23
func TestWaterplaneOfASmallThingIsAllItHas(t *testing.T) {
	berth := bodyOf(t, box(-0.1, 0.1, -0.05, 0.05, -0.1, 0.1)).Berth(0.5)
	places := berth.Waterplane(maths.Subspace{}, 1<<20)
	if len(places) < 100 || len(places) > 250 {
		t.Fatalf("%d places", len(places))
	}
	for _, place := range places {
		if !berth.Holds(place) {
			t.Errorf("%v is not in it", place)
		}
	}
}

// TestWaterplaneOfABodyThatLeansIsWhereTheWaterCutsItThen
//
//	tests: Berth.Waterplane
//	behaviour: bow down by a tenth, only what the water still reaches floats it
//	anti-test of: TestABodyWhollyUnderWaterHasNoWaterplane
//	added: 2026-12-23
func TestWaterplaneOfABodyThatLeansIsWhereTheWaterCutsItThen(t *testing.T) {
	berth := bodyOf(t, box(-4, 4, -0.5, 0.5, -0.2, 0.9)).Berth(1.5)
	down := maths.Subspace{Orientation: maths.Rotation(maths.ZAxis, -0.1)}
	aft, fore := math.Inf(1), math.Inf(-1)
	for _, place := range berth.Waterplane(down, 1<<20) {
		if math.Abs(place.Y) > 1e-9 || !berth.Holds(down.In(place)) {
			t.Fatalf("%v is not where the water cuts it", place)
		}
		aft, fore = math.Min(aft, place.X), math.Max(fore, place.X)
	}
	// its bottom, a fifth of a metre down, comes out two metres abaft
	if math.Abs(aft+2) > 0.15 || math.Abs(fore-4) > 0.1 {
		t.Errorf("it floats from %.2f to %.2f", aft, fore)
	}
}

// TestABodyWhollyUnderWaterHasNoWaterplane
//
//	tests: Berth.Waterplane
//	behaviour: gone down two metres, or turned over, nothing floats it
//	anti-test of: TestWaterplaneOfABodyThatLeansIsWhereTheWaterCutsItThen
//	added: 2026-12-23
func TestABodyWhollyUnderWaterHasNoWaterplane(t *testing.T) {
	berth := bodyOf(t, box(-2, 2, -0.5, 0.5, -0.5, 0.5)).Berth(3)
	for name, pose := range map[string]maths.Subspace{
		"down":        {Origin: maths.V(0, -2, 0)},
		"turned over": {Orientation: maths.Rotation(maths.XAxis, math.Pi)},
	} {
		if places := berth.Waterplane(pose, 9); len(places) != 0 {
			t.Errorf("%s: it floats by %d places", name, len(places))
		}
	}
}

// TestABodyDrawsAsMuchAsItsLowestPart
//
//	tests: Berth.Draught, Berth.over
//	behaviour: a hull with a fin under it draws as deep as that goes, less where it is lifted and more bow down
//	anti-test of: TestABodyClearOfTheWaterDrawsNothing
//	added: 2026-12-24
func TestABodyDrawsAsMuchAsItsLowestPart(t *testing.T) {
	single := Berth{Ahead: 1, Across: 1, Step: 1, Low: []float32{-1}, High: []float32{1}}
	tilted := maths.Subspace{Scale: 3, Orientation: maths.Rotation(maths.XAxis, math.Pi/3)}
	if got := single.Draught(tilted); math.Abs(got-1.5) > 1e-9 {
		t.Errorf("world draught %g", got)
	}
	berth := bodyOf(t, append(box(-2, 2, -0.5, 0.5, -0.3, 0.6),
		box(-1.8, -1.2, -0.1, 0.1, -1, -0.3)...)).Berth(2)
	for want, pose := range map[float64]maths.Subspace{
		1:   {},
		0.8: {Origin: maths.V(0, 0.2, 0)},
		// the fin, a metre and a half aft of the middle, goes up by that
		0.85: {Orientation: maths.Rotation(maths.ZAxis, -0.1)},
	} {
		if got := berth.Draught(pose); math.Abs(got-want) > 0.1 {
			t.Errorf("posed %v it draws %.2f metres, not %.2f", pose, got,
				want)
		}
	}
}

// TestABodyClearOfTheWaterDrawsNothing
//
//	tests: Berth.Draught
//	behaviour: lifted by more than it draws, or laid on its side, it has nothing under the water to be asked of
//	anti-test of: TestABodyDrawsAsMuchAsItsLowestPart
//	added: 2026-12-24
func TestABodyClearOfTheWaterDrawsNothing(t *testing.T) {
	berth := bodyOf(t, box(-2, 2, -0.5, 0.5, -0.5, 0.6)).Berth(2)
	for name, pose := range map[string]maths.Subspace{
		"lifted":      {Origin: maths.V(0, 0.7, 0)},
		"on its side": {Orientation: maths.Rotation(maths.XAxis, math.Pi/2)},
	} {
		if got := berth.Draught(pose); got != 0 {
			t.Errorf("%s it draws %.2f metres", name, got)
		}
	}
}

// swinging is how fast a body swings as it stands, and how fast one does that
// has its waterplane over so many metres of the water it takes the place of.
func swinging(t *testing.T, faces []Face, pose maths.Subspace,
	deep float64) (got, want float64) {
	t.Helper()
	return bodyOf(t, faces).Berth(2).Swings(pose), math.Sqrt(gravity / deep)
}

// TestABodySwingsByHowDeepItIs
//
//	tests: Berth.Swings, Berth.over
//	behaviour: a box swings by its draught, lifted by a part of that quicker, and one up on struts slowly
//	anti-test of: TestABodySwingsNeitherTooFastNorTooSlowly
//	added: 2026-12-24
func TestABodySwingsByHowDeepItIs(t *testing.T) {
	hull := box(-2, 2, -0.5, 0.5, -0.5, 0.6)
	raised := maths.Subspace{Origin: maths.V(0, 0.1, 0)}
	foiling := append(append(box(-3, 3, -1, 1, 1, 2),
		box(-2.2, -1.8, -0.1, 0.1, -1.2, 1)...),
		box(1.8, 2.2, -0.1, 0.1, -1.2, 1)...)
	for name, each := range map[string]struct {
		faces []Face
		pose  maths.Subspace
		deep  float64
	}{"deep": {hull, maths.Subspace{}, 0.5}, "lifted": {hull, raised, 0.4},
		"on struts": {foiling, maths.Subspace{}, 1.2}} {
		if got, want := swinging(t, each.faces, each.pose,
			each.deep); math.Abs(got/want-1) > 0.1 {
			t.Errorf("%s it swings by %.2f a second, not %.2f", name, got,
				want)
		}
	}
}

// TestABodySwingsNeitherTooFastNorTooSlowly
//
//	tests: Berth.Swings
//	behaviour: shallow draught reaches the upper frequency limit and deep immersion reaches the lower
//	anti-test of: TestABodySwingsByHowDeepItIs
//	added: 2026-12-24
func TestABodySwingsNeitherTooFastNorTooSlowly(t *testing.T) {
	flat := box(-2, 2, -0.5, 0.5, -0.05, 0.6)
	drowned := maths.Subspace{Origin: maths.V(0, -1, 0)}
	buoy := append(box(-2, 2, -0.5, 0.5, -1.9, -0.9),
		box(-0.1, 0.1, -0.1, 0.1, -0.9, 1)...)
	if got, _ := swinging(t, flat, maths.Subspace{}, 1); got != quickest {
		t.Errorf("a flat hull swings by %v a second", got)
	}
	if got, _ := swinging(t, flat, drowned, 1); got != slowest {
		t.Errorf("a drowned hull swings by %v a second", got)
	}
	if got, _ := swinging(t, buoy, maths.Subspace{}, 1); got != slowest {
		t.Errorf("a tank under a mast swings by %v a second", got)
	}
}
