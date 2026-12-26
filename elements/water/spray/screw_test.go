package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/maths"
)

// racer is a punt on flat water, and its screws: so many, as wide across as
// said or as such a boat's are.
func racer(t *testing.T, count int, across float64) (*wake.Body, []Screw) {
	t.Helper()
	body, err := wake.NewBody(punt())
	if err != nil {
		t.Fatal(err)
	}
	return body, Screws(body, count, across)
}

// screwed is what a screw throws in a twenty-fourth of a second on a body that
// goes so fast ahead and stands so high over flat water.
func screwed(one Screw, speed, over float64) []Jet {
	at := func(when float64) Moment {
		return Moment{When: when, Stands: flat(0), Comes: flat(0),
			Body: maths.Subspace{Origin: maths.V(speed*when, over, 0)}}
	}
	return one.Throws(at(-1.0/24), at(0))
}

// TestScrewsStandBehindTheStern
//
//	tests: Screws
//	behaviour: two on a boat are a quarter of its breadth from each side, right behind it, and as wide as said
//	anti-test of: TestABoatClearOfTheWaterHasNoScrews
//	added: 2026-12-24
func TestScrewsStandBehindTheStern(t *testing.T) {
	_, two := racer(t, 2, 0)
	if len(two) != 2 {
		t.Fatalf("there are %d of them", len(two))
	}
	for index, one := range two {
		near(t, "how wide it is", one.Across, 2*sized, 0.03)
		near(t, "how far aft", one.At.X, -2-one.Across, 1e-9)
		near(t, "how far aside", one.At.Z, float64(index)-0.5, 0.05)
		near(t, "how deep the stern is", one.Deep, 0.5, 1e-9)
	}
	if _, said := racer(t, 1, 0.7); said[0].Across != 0.7 ||
		math.Abs(said[0].At.Z) > 0.03 {
		t.Errorf("one of 0.7 metres is %+v", said[0])
	}
}

// TestABoatClearOfTheWaterHasNoScrews
//
//	tests: Screws
//	behaviour: a body that touches no water has none, and one that is asked for none has none
//	anti-test of: TestScrewsStandBehindTheStern
//	added: 2026-12-24
func TestABoatClearOfTheWaterHasNoScrews(t *testing.T) {
	faces := punt()
	for index := range faces {
		for corner := range faces[index] {
			faces[index][corner].Y += 3
		}
	}
	dry, err := wake.NewBody(faces)
	if err != nil {
		t.Fatal(err)
	}
	if held := Screws(dry, 2, 0); len(held) > 0 {
		t.Errorf("a boat in the air has %+v", held)
	}
	if _, none := racer(t, 0, 0); len(none) > 0 {
		t.Errorf("a boat with no screws has %+v", none)
	}
}

// TestAFastScrewThrowsAPlume
//
//	tests: Screw.Throws, Screw.bites
//	behaviour: its water goes up, the highest a quarter as fast as the boat, a little astern and to both sides
//	anti-test of: TestAScrewThatIsSlowOrOutOfTheWaterThrowsNone
//	added: 2026-12-24
func TestAFastScrewThrowsAPlume(t *testing.T) {
	const speed = 30.0
	_, screws := racer(t, 1, 0.4)
	jets := screwed(screws[0], speed, 0)
	faces, from, way := thrownBy(jets)
	near(t, "its drops", faces, scoops*math.Pi/4*0.16*speed/24, 1e-9)
	near(t, "where they leave", from.X, -2.4-speed/24, 1e-9)
	near(t, "how fast they go astern", -way.X, slips*speed, 1e-9)
	near(t, "how fast they go up", way.Y, lifts*speed*(1+lowest)/2, 1e-9)
	port, starboard := 0, 0
	for index, one := range jets {
		if index > 0 && one.way.Y <= jets[index-1].way.Y {
			t.Errorf("jet %d goes up at %.2f", index, one.way.Y)
		}
		if one.way.Z < 0 {
			port++
		} else {
			starboard++
		}
	}
	if port < fan/3 || starboard < fan/3 {
		t.Errorf("%d go to port and %d to starboard", port, starboard)
	}
	// a wave under the stern makes no difference until it is clear of it
	if held, _, _ := thrownBy(screwed(screws[0], speed, 0.2)); held != faces {
		t.Errorf("lifted a little it throws %.2f of its water", held/faces)
	}
}

// TestAScrewThatIsSlowOrOutOfTheWaterThrowsNone
//
//	tests: Screw.Throws, Screw.bites
//	behaviour: at a walk, with the boat in the air, and with the sea closed over it there is none
//	anti-test of: TestAFastScrewThrowsAPlume
//	added: 2026-12-24
func TestAScrewThatIsSlowOrOutOfTheWaterThrowsNone(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	for name, jets := range map[string][]Jet{
		"at a walk":  screwed(screws[0], 2, 0),
		"at rest":    screwed(screws[0], 0, 0),
		"in the air": screwed(screws[0], 30, 0.8),
		"under":      screwed(screws[0], 30, -1.3)} {
		if len(jets) > 0 {
			t.Errorf("%s it throws %d jets", name, len(jets))
		}
	}
}

// plumeAt is a plume so many seconds after a while a twenty-fourth of a second
// long began, with nothing in its way.
func plumeAt(t *testing.T, jets []Jet, seconds float64) *Cloud {
	t.Helper()
	return NewCloud([]While{{Jets: jets, Began: -seconds,
		Ended: -seconds + 1.0/24}}, open(), grain)
}

// TestAPlumeStaysUpLongerBehindAFasterBoat
//
//	tests: Screw.Lives, aloft, While.flecks, airs
//	behaviour: at forty metres a second its water is in the air when a sheet's is gone, and at ten it is not
//	anti-test of: TestNoWaterIsFollowedForGood
//	added: 2026-12-24
func TestAPlumeStaysUpLongerBehindAFasterBoat(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	one := screws[0]
	if slow, fast := one.Lives(10), one.Lives(40); !(slow < Lives &&
		fast > Lives+0.5 && fast < lasting) {
		t.Fatalf("it is followed for %.2f seconds, and %.2f", slow, fast)
	}
	const later = Lives + 0.2
	if left := plumeAt(t, screwed(one, 40, 0), later).Faces(); left < 1 {
		t.Errorf("behind a fast boat %.2f square metres are left", left)
	}
	if left := plumeAt(t, screwed(one, 10, 0), later).Faces(); left != 0 {
		t.Errorf("behind a slow one %.2f square metres are left", left)
	}
}

// TestNoWaterIsFollowedForGood
//
//	tests: aloft, Screw.Lives, While.flecks
//	behaviour: however fast a boat goes its water is let go in five seconds, and none is in the cloud after
//	anti-test of: TestAPlumeStaysUpLongerBehindAFasterBoat
//	added: 2026-12-24
func TestNoWaterIsFollowedForGood(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	if held := screws[0].Lives(150); held != lasting {
		t.Errorf("it is followed for %.2f seconds", held)
	}
	if left := plumeAt(t, screwed(screws[0], 150, 0),
		lasting+0.01).Faces(); left != 0 {
		t.Errorf("%.2f square metres are left", left)
	}
}

// TestAScrewsStringsAreDrawnOut
//
//	tests: flight.fleck, Jet.thread, airs
//	behaviour: a second on a string of its is longer than it would be with both ends going alike
//	anti-test of: TestASheetsWaterLeavesMoreUnevenly
//	added: 2026-12-24
func TestAScrewsStringsAreDrawnOut(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	jets := screwed(screws[0], 30, 0)
	alike := append([]Jet{}, jets...)
	for index := range alike {
		alike[index].air.draws = 0
	}
	if long, short := stringsOf(jets), stringsOf(alike); long < 3*short ||
		short == 0 {
		t.Errorf("they are %.2f metres long, and else %.2f", long, short)
	}
}

// stringsOf is how long the strings are of the largest drops of some jets on
// the mean, a second after they were thrown: from the front of the first piece
// of each to the back of its last.
func stringsOf(jets []Jet) (long float64) {
	const strings = 20
	flies := flight{Round: open(), water: sheetOf(flat(-100)), least: grain,
		oldest: 1, newest: 1 - 1.0/24, share: 1}
	for _, jet := range jets {
		for number := range uint64(strings) {
			one := jet.thread(number, -1, flies.oldest)
			first, _ := flies.fleck(one, 0, 0, sizes[0], number)
			last, _ := flies.fleck(one, 0, sizes[0].pieces-1, sizes[0], number)
			long += last.other.Sub(first.one).Len() /
				float64(strings*len(jets))
		}
	}
	return long
}

// TestASheetsWaterLeavesMoreUnevenly
//
//	tests: Jet.thread, airs
//	behaviour: the threads of a jet off a skin differ more in how fast they go than those of a screw's
//	anti-test of: TestAScrewsStringsAreDrawnOut
//	added: 2026-12-24
func TestASheetsWaterLeavesMoreUnevenly(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	jet := screwed(screws[0], 30, 0)[fan/2]
	spread := func(air airs) (sum float64) {
		jet.air = air
		for number := range uint64(200) {
			sum += math.Abs(jet.thread(number, float64(number), 0).way.Len()/
				jet.way.Len()-1) / 200
		}
		return sum
	}
	if off, on := spread(thin), spread(plumed); !(on > 0 && on < 0.7*off) {
		t.Errorf("a sheet's differ by %.3f, and a plume's by %.3f", off, on)
	}
}

// TestAScrewWhitensItsWashAndTheLaneUnderItsPlume
//
//	tests: Screw.Churned
//	behaviour: its wash begins at the screw, and the lane goes back as far as the plume comes down
//	anti-test of: TestASlowScrewWhitensItsWashAlone
//	added: 2026-12-24
func TestAScrewWhitensItsWashAndTheLaneUnderItsPlume(t *testing.T) {
	const speed = 30.0
	_, screws := racer(t, 1, 0.4)
	churns := screws[0].Churned(speed)
	wash, lane := churns[0], churns[1]
	near(t, "where the wash begins", wash.At.X+wash.Long/2, -2.4, 1e-9)
	near(t, "where the lane begins", lane.At.X+lane.Long/2, -2.4, 1e-9)
	near(t, "how far the plume goes", lane.Long,
		speed*2*lifts*speed/gravity, 1e-9)
	near(t, "how thick the wash is", wash.Gives/(wash.Wide*speed), churned,
		1e-9)
	near(t, "how much the lane takes", lane.Gives, rained*wash.Gives, 1e-9)
	if lane.Wide < 2*wash.Wide {
		t.Errorf("the lane is %.2f metres wide, and the wash %.2f", lane.Wide,
			wash.Wide)
	}
}

// TestASlowScrewWhitensItsWashAlone
//
//	tests: Screw.Churned
//	behaviour: a boat too slow to throw a plume has a wash and nothing comes down behind it
//	anti-test of: TestAScrewWhitensItsWashAndTheLaneUnderItsPlume
//	added: 2026-12-24
func TestASlowScrewWhitensItsWashAlone(t *testing.T) {
	_, screws := racer(t, 1, 0.4)
	churns := screws[0].Churned(runs)
	if churns[0].Gives <= 0 || churns[1].Gives != 0 {
		t.Errorf("at %.0f metres a second it whitens %+v", runs, churns)
	}
}

// TestALongWayMakesACoarserCloud
//
//	tests: Skin.Grained
//	behaviour: over a hundred metres of water in the air the cells grow, and there are no more than so many
//	anti-test of: TestAShortWayKeepsTheSkinsOwnGrain
//	added: 2026-12-24
func TestALongWayMakesACoarserCloud(t *testing.T) {
	skin := skinOf(t, punt())
	const far = 120.0
	near(t, "its grain", skin.Grained(far)*finer, far/longways, 1e-9)
}

// TestAShortWayKeepsTheSkinsOwnGrain
//
//	tests: Skin.Grained
//	behaviour: a boat at a yacht's pace has a cloud as fine as its skin, and so has one that lies still
//	anti-test of: TestALongWayMakesACoarserCloud
//	added: 2026-12-24
func TestAShortWayKeepsTheSkinsOwnGrain(t *testing.T) {
	skin := skinOf(t, punt())
	for _, goes := range []float64{0, 9 * Lives} {
		if got := skin.Grained(goes); got != skin.Grain() {
			t.Errorf("over %.0f metres it is %.3f, not %.3f", goes, got,
				skin.Grain())
		}
	}
}
