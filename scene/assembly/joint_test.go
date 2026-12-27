// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package assembly

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// near reports whether two places are the same to a millionth of a micrometre.
func near(a, b maths.Vec) bool { return a.Sub(b).Len() < 1e-12 }

// facing checks a joint's frame: where it is, which way its Z goes, and rigid.
func facing(t *testing.T, got maths.Subspace, origin, along maths.Vec) {
	t.Helper()
	if got.Scale != 1 || !Rigid(got) || !near(got.Origin, origin) || !near(got.Orientation.Z, along) || !near(got.Orientation.X, maths.ZAxis) {
		t.Fatalf("got %+v, want a rigid frame at %v along %v", got, origin, along)
	}
}

// TestDriveValidateHoldsEachLimit
//
//	tests: Drive.Validate
//	behaviour: a drive is taken at each limit and refused just past it
//	ft:id=scene.assembly.joint.drive_limits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestDriveValidateHoldsEachLimit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		drive Drive
		ok    bool
	}{
		{"fastest", Drive{Hertz: 100_000}, true},
		{"fastest backwards", Drive{Hertz: -100_000}, true},
		{"too fast", Drive{Hertz: 100_001}, false},
		{"stopped", Drive{}, false},
		{"no number", Drive{Hertz: math.NaN()}, false},
		{"phase at its most", Drive{Hertz: 1, PhaseDeg: -1_000_000}, true},
		{"phase past it", Drive{Hertz: 1, PhaseDeg: -1_000_001}, false},
		{"phase no number", Drive{Hertz: 1, PhaseDeg: math.NaN()}, false},
		{"earliest", Drive{Hertz: 1, EpochMS: -1_000_000_000}, true},
		{"too early", Drive{Hertz: 1, EpochMS: -1_000_000_001}, false},
		{"latest", Drive{Hertz: 1, EpochMS: 1_000_000_000}, true},
		{"too late", Drive{Hertz: 1, EpochMS: 1_000_000_001}, false},
	} {
		if err := tc.drive.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// TestSliderCrankValidateWantsARodLongerThanItsThrow
//
//	tests: SliderCrank.Validate
//	behaviour: a rod no longer than the throw, or an angle that is no number, is refused
//	ft:id=scene.assembly.joint.slider_crank_limits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestSliderCrankValidateWantsARodLongerThanItsThrow(t *testing.T) {
	good := SliderCrank{Drive: Drive{Hertz: 1}, ThrowM: 1, LengthM: 2}
	for name, spoil := range map[string]func(*SliderCrank){
		"drive":           func(j *SliderCrank) { j.Drive.Hertz = 0 },
		"no throw":        func(j *SliderCrank) { j.ThrowM = 0 },
		"endless throw":   func(j *SliderCrank) { j.ThrowM = math.Inf(1) },
		"throw no number": func(j *SliderCrank) { j.ThrowM = math.NaN() },
		"rod as throw":    func(j *SliderCrank) { j.LengthM = 1 },
		"endless rod":     func(j *SliderCrank) { j.LengthM = math.Inf(1) },
		"phase":           func(j *SliderCrank) { j.PhaseDeg = math.NaN() },
		"bore":            func(j *SliderCrank) { j.BoreDeg = math.NaN() },
	} {
		joint := good
		spoil(&joint)
		if joint.Validate() == nil {
			t.Errorf("%s was taken", name)
		}
	}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
}

// TestSliderCrankPlacesRodAndPiston
//
//	tests: SliderCrank.At
//	behaviour: a quarter turn on, a 3 throw and 5 rod put the piston at 4, by hand
//	ft:id=scene.assembly.joint.slider_crank_places
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestSliderCrankPlacesRodAndPiston(t *testing.T) {
	joint := SliderCrank{Drive: Drive{Hertz: 1}, ThrowM: 3, LengthM: 5}
	at := 250 * time.Millisecond
	facing(t, joint.At(at), maths.V(0, 4, 0), maths.V(0, 1, 0))
	joint.Rod = true
	facing(t, joint.At(at), maths.V(-3, 0, 0), maths.V(.6, .8, 0))
}

// TestPulseOpensAndReturns
//
//	tests: Pulse.At
//	behaviour: a pulse is whole at its middle, half at half way, and shut outside its width
//	ft:id=scene.assembly.joint.pulse_lift
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestPulseOpensAndReturns(t *testing.T) {
	joint := Pulse{Drive: Drive{Hertz: 1, EpochMS: 1000}, Ratio: .5, TravelM: -.02, WidthDeg: 90}
	for _, tc := range []struct {
		ms   int
		lift float64
	}{
		{1000, -.02}, {1125, -.01}, {875, -.01}, {1250, 0}, {750, 0}, {2000, 0}, {3000, -.02},
	} {
		got := joint.At(time.Duration(tc.ms) * time.Millisecond)
		if !near(got.Origin, maths.V(0, 0, tc.lift)) || got.Orientation != maths.Identity || got.Scale != 1 {
			t.Errorf("at %d ms: %+v, want a lift of %g", tc.ms, got, tc.lift)
		}
	}
}

// TestPulseValidateHoldsEachLimit
//
//	tests: Pulse.Validate
//	behaviour: a pulse is taken at each limit and refused past it
//	ft:id=scene.assembly.joint.pulse_limits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestPulseValidateHoldsEachLimit(t *testing.T) {
	good := Pulse{Drive: Drive{Hertz: 1}, Ratio: 1, TravelM: 1, WidthDeg: 90}
	for _, tc := range []struct {
		name string
		set  func(*Pulse)
		ok   bool
	}{
		{"as it is", func(*Pulse) {}, true},
		{"drive", func(j *Pulse) { j.Drive.Hertz = 0 }, false},
		{"no ratio", func(j *Pulse) { j.Ratio = 0 }, false},
		{"ratio no number", func(j *Pulse) { j.Ratio = math.NaN() }, false},
		{"most ratio", func(j *Pulse) { j.Ratio = -100_000 }, true},
		{"past ratio", func(j *Pulse) { j.Ratio = -100_001 }, false},
		{"most phase", func(j *Pulse) { j.PhaseDeg = 1_000_000 }, true},
		{"past phase", func(j *Pulse) { j.PhaseDeg = 1_000_001 }, false},
		{"phase no number", func(j *Pulse) { j.PhaseDeg = math.NaN() }, false},
		{"no travel", func(j *Pulse) { j.TravelM = 0 }, false},
		{"travel no number", func(j *Pulse) { j.TravelM = math.NaN() }, false},
		{"most travel", func(j *Pulse) { j.TravelM = -1000 }, true},
		{"past travel", func(j *Pulse) { j.TravelM = -1001 }, false},
		{"no width", func(j *Pulse) { j.WidthDeg = 0 }, false},
		{"a hair wide", func(j *Pulse) { j.WidthDeg = .5 }, true},
		{"whole turn", func(j *Pulse) { j.WidthDeg = 360 }, true},
		{"past a turn", func(j *Pulse) { j.WidthDeg = 361 }, false},
	} {
		joint := good
		tc.set(&joint)
		if err := joint.Validate(); (err == nil) != tc.ok {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
}

// TestRadialLinkageClosesForEveryCylinder
//
//	tests: RadialLinkage.Pins, RadialLinkage.At
//	behaviour: each link rod keeps its length, its pivot on the master head, and its piston in its bore
//	ft:id=scene.assembly.joint.radial_closes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestRadialLinkageClosesForEveryCylinder(t *testing.T) {
	master := SliderCrank{Drive: Drive{Hertz: 2}, ThrowM: .07, LengthM: .3, BoreDeg: 20}
	for cylinder := range 9 {
		joint := RadialLinkage{Master: master, BoreDeg: 20 + 40*float64(cylinder), RodM: .24, ArticulationM: .06}
		if cylinder == 0 {
			joint.RodM, joint.ArticulationM = .3, 0
		}
		if err := joint.Validate(); err != nil {
			t.Fatal(err)
		}
		bore := maths.Rotation(maths.ZAxis, joint.BoreDeg*maths.Degree).Out(maths.YAxis)
		for step := range 40 {
			at := time.Duration(step) * 13 * time.Millisecond
			crank, wrist := master.Pins(at)
			big, small := joint.Pins(at)
			head := maths.Rotation(maths.ZAxis, 40*float64(cylinder)*maths.Degree).Out(wrist.Sub(crank).Unit())
			if !near(big, crank.Add(head.Scale(joint.ArticulationM))) ||
				math.Abs(small.Sub(big).Len()-joint.RodM) > 1e-12 || !near(small, bore.Scale(small.Len())) {
				t.Fatalf("cylinder %d at %v is open: %v, %v", cylinder, at, big, small)
			}
			joint.Rod = false
			facing(t, joint.At(at), small, bore)
			joint.Rod = true
			facing(t, joint.At(at), big, small.Sub(big).Unit())
		}
	}
}

// TestRadialLinkageValidateRefusesWhatCannotTurn
//
//	tests: RadialLinkage.Validate
//	behaviour: a short rod, or a master that differs from its own crank, is refused
//	ft:id=scene.assembly.joint.radial_limits
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestRadialLinkageValidateRefusesWhatCannotTurn(t *testing.T) {
	good := RadialLinkage{Master: SliderCrank{Drive: Drive{Hertz: 1}, ThrowM: 1, LengthM: 4}, BoreDeg: 40, RodM: 3, ArticulationM: 1}
	for name, spoil := range map[string]func(*RadialLinkage){
		"master":        func(j *RadialLinkage) { j.Master.ThrowM = 0 },
		"bore":          func(j *RadialLinkage) { j.BoreDeg = math.NaN() },
		"endless rod":   func(j *RadialLinkage) { j.RodM = math.Inf(1) },
		"rod too short": func(j *RadialLinkage) { j.RodM = 2 },
		"head":          func(j *RadialLinkage) { j.ArticulationM = math.NaN() },
		"head inside":   func(j *RadialLinkage) { j.ArticulationM = -.1 },
		"master's bore": func(j *RadialLinkage) { j.ArticulationM, j.RodM = 0, 4 },
		"master's rod":  func(j *RadialLinkage) { j.ArticulationM, j.BoreDeg = 0, 0 },
	} {
		joint := good
		spoil(&joint)
		if joint.Validate() == nil {
			t.Errorf("%s was taken", name)
		}
	}
	if err := good.Validate(); err != nil {
		t.Fatal(err)
	}
}

// TestFixedRingPlanetaryRollsOnBothGears
//
//	tests: FixedRingPlanetary
//	behaviour: the planet rolls on a held ring and a turning sun without slipping
//	ft:id=scene.assembly.joint.planetary_rolls
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestFixedRingPlanetaryRollsOnBothGears(t *testing.T) {
	for _, teeth := range [][3]int{{24, 12, 48}, {6, 6, 18}, {40, 60, 160}} {
		sun, planet, ring := float64(teeth[0]), float64(teeth[1]), float64(teeth[2])
		carrier, local, err := FixedRingPlanetary(teeth[0], teeth[1], teeth[2])
		if err != nil {
			t.Fatal(err)
		}
		// Seen from the carrier the ring turns back by it, and the sun by the rest.
		if math.Abs(-carrier*ring-local*planet) > 1e-12 || math.Abs((1-carrier)*sun+local*planet) > 1e-12 {
			t.Errorf("%v slips: carrier %g, planet %g", teeth, carrier, local)
		}
	}
	for _, teeth := range [][3]int{{5, 6, 17}, {6, 5, 16}, {41, 60, 161}, {24, 12, 47}} {
		if carrier, local, err := FixedRingPlanetary(teeth[0], teeth[1], teeth[2]); err == nil || carrier != 0 || local != 0 {
			t.Errorf("%v gave %g, %g, %v", teeth, carrier, local, err)
		}
	}
}

// TestSpinStartsAtItsPhase
//
//	tests: Spin.At
//	behaviour: a drive's phase goes through the ratio and the joint's own is added, both forwards
//	ft:id=scene.assembly.joint.spin_phase
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestSpinStartsAtItsPhase(t *testing.T) {
	joint := Spin{Drive: Drive{Hertz: 1, PhaseDeg: 20}, Ratio: 3, PhaseDeg: 30}
	want := maths.NewSubspace(maths.Vec{}, maths.Orientation{X: maths.YAxis, Y: maths.XAxis.Scale(-1), Z: maths.ZAxis}, 1)
	got := joint.At(0)
	if got.Scale != 1 || got.Origin != want.Origin || !near(got.Orientation.X, want.Orientation.X) ||
		!near(got.Orientation.Y, want.Orientation.Y) || !near(got.Orientation.Z, want.Orientation.Z) {
		t.Fatalf("got %+v, want a quarter turn, %+v", got, want)
	}
}
