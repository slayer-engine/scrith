package spray

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// ago is a skiff's while at five metres a second that began so many seconds
// before nought, and the area its drops have between them: it goes too slowly
// for the air to tear any mist off.
func ago(t *testing.T, seconds float64) (While, float64) {
	t.Helper()
	one := While{Jets: goingOn(skinOf(t, skiff()), maths.V(5, 0, 0)),
		Began: -seconds, Ended: -seconds + 1.0/24}
	faces, _, _ := thrownBy(one.Jets)
	return one, faces * (1 - sizes[veil].share)
}

// open is what is round a spray that nothing stops, at nought: the water far
// under it, no body and no wind.
func open() Round {
	return Round{Stands: flat(-100), Amount: 1,
		Holds: func(maths.Vec) bool { return false }}
}

// grain is how far apart a skin's patches are, for a cloud of a test's own.
const grain = 0.1

// TestACloudHasAllTheDropsInTheAir
//
//	tests: NewCloud, While.flecks, Jet.thread, flight.fleck, Cloud.Faces, Cloud.lay, Cloud.stroke
//	behaviour: a quarter second on it has all a while threw, twice that where twice is asked, half of half a while
//	anti-test of: TestDropsThatAreDownOrNotUpYetAreInNoCloud
//	added: 2026-12-24
func TestACloudHasAllTheDropsInTheAir(t *testing.T) {
	one, thrown := ago(t, 0.25)
	cloud := NewCloud([]While{one}, open(), grain)
	near(t, "its drops", cloud.Faces(), thrown, 0.1)
	twice := open()
	twice.Amount = 2
	near(t, "twice asked", NewCloud([]While{one}, twice, grain).Faces(),
		2*cloud.Faces(), 1e-3)
	both := NewCloud([]While{one, one}, open(), grain)
	near(t, "thrown twice", both.Faces(), 2*cloud.Faces(), 1e-3)
	half := one
	half.Began, half.Ended = -1.0/48, 1.0/48
	near(t, "half thrown", NewCloud([]While{half}, open(), grain).Faces(),
		thrown/2, 0.1)
}

// TestDropsThatAreDownOrNotUpYetAreInNoCloud
//
//	tests: NewCloud, While.flecks, flight.fleck, Cloud.cut, over
//	behaviour: under water, in the body, too old or still to be thrown there are none, and no cells
//	anti-test of: TestACloudHasAllTheDropsInTheAir
//	added: 2026-12-24
func TestDropsThatAreDownOrNotUpYetAreInNoCloud(t *testing.T) {
	one, thrown := ago(t, 0.25)
	drowned, inside := open(), open()
	drowned.Stands = flat(50)
	inside.Holds = func(maths.Vec) bool { return true }
	old, _ := ago(t, Lives+0.1)
	next, _ := ago(t, -0.1)
	for name, cloud := range map[string]*Cloud{
		"under water":  NewCloud([]While{one}, drowned, grain),
		"in the body":  NewCloud([]While{one}, inside, grain),
		"long ago":     NewCloud([]While{old}, open(), grain),
		"yet to come":  NewCloud([]While{next}, open(), grain),
		"never thrown": NewCloud(nil, open(), grain),
	} {
		if len(cloud.bricks) > 0 || cloud.Faces() != 0 {
			t.Errorf("%s: %d bricks, and %.3g square metres of drops", name,
				len(cloud.bricks), cloud.Faces())
		}
	}
	// with the water at the height of half of them, half are gone
	middle := NewCloud([]While{one}, open(), grain)
	var high float64
	middle.each(func(x, y, z int, thick float64) {
		high += thick * middle.middle(x, y, z).Y * middle.room() /
			middle.Faces()
	})
	awash := open()
	awash.Stands = flat(high)
	left := NewCloud([]While{one}, awash, grain)
	if share := left.Faces() / thrown; share < 0.3 || share > 0.7 {
		t.Errorf("%.2f of them are over the water at their middle", share)
	}
	left.each(func(x, y, z int, thick float64) {
		if at := left.middle(x, y, z).Y; thick > 0 &&
			at < high-left.step {
			t.Fatalf("there is some at %.2f, under water at %.2f", at, high)
		}
	})
}

// room is how much room one of a cloud's cells has, in cubic metres.
func (cloud *Cloud) room() float64 {
	return cloud.step * cloud.step * cloud.step
}

// each gives take every cell of a cloud that is there, and how thick it is.
func (cloud *Cloud) each(take func(x, y, z int, thick float64)) {
	for z := range cloud.size[2] * brickSide {
		for y := range cloud.size[1] * brickSide {
			for x := range cloud.size[0] * brickSide {
				if thick := cloud.at(x, y, z); thick != 0 {
					take(x, y, z, thick)
				}
			}
		}
	}
}

// TestAFleckLiesRoundItsThread
//
//	tests: Cloud.stroke, Cloud.covered, fleck.bounds, lower, higher, Cloud.put, Cloud.at
//	behaviour: it is thickest along the thread, nought past its rim, and holds its drops
//	anti-test of: TestABroadFleckIsLaidOnLongerCells
//	added: 2026-12-24
func TestAFleckLiesRoundItsThread(t *testing.T) {
	one := fleck{one: maths.V(0.2, 0.3, 0.1), other: maths.V(1.1, 0.9, -0.4),
		wide: 0.2, faces: 3}
	cloud := over([]fleck{one}, 0.05)
	cloud.lay([]fleck{one})
	near(t, "its drops", cloud.Faces(), 3, 0.02)
	long := one.other.Sub(one.one).Len()
	heart := 3 / (0.2 * 0.2 * (ball*0.2 + rod*long))
	for _, along := range []float64{0, 0.5, 1} {
		// read between cells a quarter as long as it is wide, a heart is
		// blunted by some tenth
		on := one.one.Add(one.other.Sub(one.one).Scale(along))
		near(t, "its heart", cloud.between(on), heart, 0.15)
	}
	aside := one.other.Sub(one.one).Cross(maths.Up).Unit().Scale(0.29)
	middle := one.one.Add(one.other).Scale(half)
	if past := cloud.between(middle.Add(aside)); past != 0 {
		t.Errorf("past its rim it is %.3g thick", past)
	}
	// one of no length is a ball
	dot := fleck{one: one.one, other: one.one, wide: 0.2, faces: 1}
	round := over([]fleck{dot}, 0.05)
	round.lay([]fleck{dot})
	near(t, "a ball's drops", round.Faces(), 1, 0.02)
	if off := round.at(-1, 0, 0) + round.at(0, 0, 9999); off != 0 {
		t.Errorf("off the grid it is %.3g thick", off)
	}
}

// TestABroadFleckIsLaidOnLongerCells
//
//	tests: Cloud.lay, Cloud.add, Cloud.any, Cloud.between, shared, over
//	behaviour: a mist many cells wide holds its drops, off by a sixth of its heart at the worst
//	anti-test of: TestAFleckLiesRoundItsThread
//	added: 2026-12-24
func TestABroadFleckIsLaidOnLongerCells(t *testing.T) {
	const step = 0.05
	mist := fleck{one: maths.V(0.2, 0.3, 0.1), other: maths.V(0.8, 0.5, 0),
		wide: 15 * step, faces: 3}
	// a small fleck a long way off leaves bricks between them with nothing
	dot := fleck{one: maths.V(9, 0, 0), other: maths.V(9, 0, 0),
		wide: 2 * step, faces: 1e-6}
	both := []fleck{mist, dot}
	laid, whole := over(both, step), over(both, step)
	laid.lay(both)
	for slab := range whole.size[2] {
		whole.stroke(mist, slab)
	}
	near(t, "its drops", laid.Faces(), 3, 0.02)
	heart := whole.between(mist.one.Add(mist.other).Scale(half))
	var worst, mean, count float64
	whole.each(func(x, y, z int, thick float64) {
		off := math.Abs(laid.at(x, y, z)-thick) / heart
		worst, mean, count = max(worst, off), mean+off, count+1
	})
	if worst > 1.0/6 || mean/count > 1.0/30 {
		t.Errorf("it is off by %.4f of its heart at the worst, and %.4f on "+
			"the mean", worst, mean/count)
	}
	missing := 0
	for _, each := range laid.bricks {
		if each == nil {
			missing++
		}
	}
	if missing == 0 {
		t.Error("every brick between two flecks is there")
	}
}
