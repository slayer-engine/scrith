package embers

import (
	"math"
	"reflect"
	"testing"
	"testing/quick"
	"time"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

func fixture() Spec {
	return Spec{Rate: 100, Life: 3 * time.Second, Drag: 700 * time.Millisecond,
		Radius: measure.Metres(.02), Disk: measure.Metres(2), Height: measure.Metres(1),
		Velocity: maths.V(0, 9, 0), Jitter: maths.V(2, 2, 2), Air: maths.V(2, 6, 0),
		Gravity: 9.80665, Hot: measure.Kelvin(1400), Cool: measure.Kelvin(700), Seed: 31}
}

// TestFirebrandsHaveBoundedDeterministicBirths
//
//	tests: New, emitter.At
//	behaviour: a second source of one seed replays the same 300 births in five seconds, none before the start
//	anti-test of: TestFirebrandSeedsChangePathsButNotCountOrThermalLaw
//	added: 2026-11-09
//
// Each firebrand is living and of its radius.
func TestFirebrandsHaveBoundedDeterministicBirths(t *testing.T) {
	source, err := New(fixture())
	if err != nil {
		t.Fatal(err)
	}
	a, b := source.At(5*time.Second), source.At(5*time.Second)
	if len(a) < 299 || len(a) > 301 || !reflect.DeepEqual(a, b) {
		t.Fatal("birth count or replay changed")
	}
	if source.At(-time.Nanosecond) != nil {
		t.Fatal("particles appeared before emission")
	}
	ids := map[int64]bool{}
	for _, p := range a {
		if ids[p.ID()] || p.Age() < 0 || p.Age() >= fixture().Life || p.Radius() != fixture().Radius {
			t.Fatal("invalid living particle")
		}
		ids[p.ID()] = true
	}
}

// TestFirebrandIDsPersistAndMoveWithoutStepping
//
//	tests: emitter.At
//	behaviour: a firebrand keeps its ID between two nearby times, has moved and cooled, in any sampling order
//	added: 2026-11-09
func TestFirebrandIDsPersistAndMoveWithoutStepping(t *testing.T) {
	source, _ := New(fixture())
	before := source.At(5 * time.Second)
	after := source.At(5040 * time.Millisecond)
	byID := map[int64]Particle{}
	for _, p := range before {
		byID[p.ID()] = p
	}
	shared, moved := 0, 0
	for _, p := range after {
		if old, ok := byID[p.ID()]; ok {
			shared++
			if p.Position() != old.Position() {
				moved++
			}
			if !(p.Heat().InKelvin() < old.Heat().InKelvin()) {
				t.Fatal("particle did not cool")
			}
		}
	}
	if shared < 290 || shared != moved {
		t.Fatal("stable IDs were redrawn or frozen")
	}
	source.At(time.Hour)
	if !reflect.DeepEqual(before, source.At(5*time.Second)) {
		t.Fatal("sampling order changed the source")
	}
}

// TestFirebrandIDsDoNotPersistPastTheirLife
//
//	tests: emitter.At
//	behaviour: two times a whole life apart share no firebrand, each having expired and been replaced
//	anti-test of: TestFirebrandIDsPersistAndMoveWithoutStepping
//	added: 2026-12-10
func TestFirebrandIDsDoNotPersistPastTheirLife(t *testing.T) {
	source, _ := New(fixture())
	earlier := map[int64]bool{}
	for _, p := range source.At(5 * time.Second) {
		earlier[p.ID()] = true
	}
	later := source.At(5*time.Second + fixture().Life)
	if len(later) == 0 {
		t.Fatal("nothing was born in the next life")
	}
	for _, p := range later {
		if earlier[p.ID()] {
			t.Fatalf("firebrand %d outlived its life", p.ID())
		}
	}
}

// TestFirebrandDragHasAnalyticSpecialCases
//
//	tests: position
//	behaviour: a particle moving with the air stays put against it, gravity under drag has its closed form
//	added: 2026-11-09
//
// Gravity is constant, and age nought is the birth.
func TestFirebrandDragHasAnalyticSpecialCases(t *testing.T) {
	at := maths.V(1, 2, 3)
	air := maths.V(2, 3, 4)
	if got := position(at, air, air, maths.Vec{}, 2*time.Second, time.Second); got != at.Add(air.Scale(2)) {
		t.Fatal("comoving particle moved relative to air")
	}
	got := position(maths.Vec{}, maths.Vec{}, maths.Vec{}, maths.V(0, -2, 0), time.Second, time.Second)
	if !(math.Abs(got.Y+2/math.E) <= 1e-12) {
		t.Fatal("constant-gravity drag integral changed")
	}
	if position(at, air, maths.Vec{}, maths.YAxis, 0, time.Second) != at {
		t.Fatal("birth position moved")
	}
}

// TestFirebrandDragLeavesAParticleThatIsNotWithTheAirBehind
//
//	tests: position
//	behaviour: a particle launched against still air has not moved as far as it would with no air, so drag acts
//	anti-test of: TestFirebrandDragHasAnalyticSpecialCases
//	added: 2026-12-10
func TestFirebrandDragLeavesAParticleThatIsNotWithTheAirBehind(t *testing.T) {
	velocity := maths.V(4, 0, 0)
	got := position(maths.Vec{}, velocity, maths.Vec{}, maths.Vec{}, time.Second, time.Second)
	if free := velocity.Scale(1); !(got.X > 0 && got.X < free.X-0.5) {
		t.Fatalf("a dragged particle is %v m along, a free one %v", got.X, free.X)
	}
}

// TestFirebrandInputsRejectInvalidOrUnboundedWork
//
//	tests: New
//	behaviour: a rate, life, drag, radius, disk, height, velocity, jitter, gravity or heat that cannot be
//	anti-test of: TestFirebrandsHaveBoundedDeterministicBirths
//	added: 2026-11-09
//
// Each is refused, and so is a rate that overfills the budget.
func TestFirebrandInputsRejectInvalidOrUnboundedWork(t *testing.T) {
	for _, alter := range []func(*Spec){
		func(s *Spec) { s.Rate = 0 }, func(s *Spec) { s.Rate = math.NaN() },
		func(s *Spec) { s.Life = 0 }, func(s *Spec) { s.Drag = 0 },
		func(s *Spec) { s.Radius = measure.Metres(-1) }, func(s *Spec) { s.Disk = measure.Metres(-1) },
		func(s *Spec) { s.Height = measure.Metres(-1) }, func(s *Spec) { s.Velocity = maths.V(math.Inf(1), 0, 0) },
		func(s *Spec) { s.Jitter = maths.V(-1, 0, 0) }, func(s *Spec) { s.Gravity = math.NaN() },
		func(s *Spec) { s.Cool = measure.Kelvin(1800) }, func(s *Spec) { s.Rate = 1e9 },
	} {
		spec := fixture()
		alter(&spec)
		if _, err := New(spec); err == nil {
			t.Fatal("invalid particle source accepted")
		}
	}
}

// TestFirebrandSeedsChangePathsButNotCountOrThermalLaw
//
//	tests: New, emitter.At
//	behaviour: another seed moves the firebrands but keeps their count and their cooling line
//	anti-test of: TestFirebrandsHaveBoundedDeterministicBirths
//	added: 2026-11-09
func TestFirebrandSeedsChangePathsButNotCountOrThermalLaw(t *testing.T) {
	property := func(seed uint16) bool {
		spec := fixture()
		spec.Seed = uint64(seed)
		one, _ := New(spec)
		spec.Seed++
		other, _ := New(spec)
		a, b := one.At(5*time.Second), other.At(5*time.Second)
		if len(a) < 299 || len(a) > 301 || len(b) < 299 || len(b) > 301 {
			return false
		}
		different := false
		for i, p := range a {
			q := (p.Heat().InKelvin() - spec.Cool.InKelvin()) / (spec.Hot.InKelvin() - spec.Cool.InKelvin())
			if !(math.Abs(q-(1-p.Age().Seconds()/spec.Life.Seconds())) <= 1e-12) {
				return false
			}
			different = different || (i < len(b) && p.Position() != b[i].Position())
		}
		return different
	}
	if err := quick.Check(property, &quick.Config{MaxCount: 30}); err != nil {
		t.Fatal(err)
	}
}
