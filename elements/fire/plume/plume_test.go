package plume_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/fire/plume"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/research"
)

// megawatt is a worked fire: a megawatt, seven tenths of it carried
// by the air, a base 1.13 m across, in air at 293 k; soot at nist's
// measured yield for douglas fir, 0.0024 (tn 2314), burning at 21 mj a
// kg, and 8.7 m2 a g. its numbers below were worked by hand from the
// correlations, apart from the code.
var megawatt = plume.Fire{Heat: 1000, Convective: 0.7, Base: 1.13,
	Yield: 0.0024, Combustion: 21, Extinction: 8.7, Air: 293,
	Density: 1.204, Top: 40}

// mustColumn is a fire's plume, or the test fails.
func mustColumn(t *testing.T, fire plume.Fire) *plume.Column {
	t.Helper()
	column, err := plume.New(fire)
	if err != nil {
		t.Fatal(err)
	}
	return column
}

// carriedAt is the soot, in grams a second, that passes through a
// height of a column: the mean soot times the speed, summed across.
func carriedAt(column *plume.Column, height float64) float64 {
	radius := column.Radius(height)
	step := radius / 200
	passed := 0.0
	for out := step / 2; out < 6*radius; out += step {
		soot := column.Mean(maths.V(out, height, 0)) / 8.7
		speed := column.Speed(height) * math.Exp2(-out*out/
			(radius*radius))
		passed += soot * speed * 2 * math.Pi * out * step
	}
	return passed
}

// TestThePlumeRisesAsMeasured
//
//	tests: Column.Speed, Column.Rise
//	behaviour: over a megawatt at 5 m the plume rises 6.55 m a second and its middle is about 143 k warmer
//	added: 2026-12-10
//
// at 5 m over a megawatt, mccaffrey's plume rises 1.12 times the heat
// to the third over the height to the third, 6.55 m a second; and
// heskestad's middle is about 143 k warmer than the air, as the
// research worked it by hand from tn 1984's equations.
func TestThePlumeRisesAsMeasured(t *testing.T) {
	column := mustColumn(t, megawatt)
	speed := research.Value("plume-speed") * math.Cbrt(1000.0/5)
	if got := column.Speed(5); !(math.Abs(got-speed) <= 1e-9*speed) ||
		!(math.Abs(got-6.55) <= 0.005) {
		t.Errorf("at 5 m the plume rises %g m/s, want %g", got, speed)
	}
	if got := column.Rise(5); !(math.Abs(got-143) <= 0.02*143) {
		t.Errorf("at 5 m the middle is %g k warmer, want about 143", got)
	}
}

// TestAWeakerFireRisesSlowerAndCooler
//
//	tests: Column.Speed, Column.Rise
//	behaviour: a tenth of the heat rises at the cube root of a tenth the speed and is cooler than the megawatt
//	anti-test of: TestThePlumeRisesAsMeasured
//	added: 2026-12-10
func TestAWeakerFireRisesSlowerAndCooler(t *testing.T) {
	weak := megawatt
	weak.Heat = 100
	column, strong := mustColumn(t, weak), mustColumn(t, megawatt)
	want := strong.Speed(5) * math.Cbrt(0.1)
	if got := column.Speed(5); !(math.Abs(got-want) <= 1e-9*want) {
		t.Errorf("a tenth of the heat rises %g m/s at 5 m, want %g", got,
			want)
	}
	if got := column.Rise(5); !(got < 0.5*strong.Rise(5)) {
		t.Errorf("a tenth of the heat is %g k warmer, the megawatt %g", got,
			strong.Rise(5))
	}
}

// TestTheSootIsCarriedUp
//
//	tests: Column.Mean
//	behaviour: through each height a second passes the soot the fire makes in a second, at 5, 10 and 25 m
//	added: 2026-12-10
//
// the soot is carried, not made or lost, as it rises: through any
// height a second passes the soot the fire makes in a second, the
// yield times what burns, at every height.
func TestTheSootIsCarriedUp(t *testing.T) {
	column := mustColumn(t, megawatt)
	made := 0.0024 * 1000 / 21 // g a second: yield, kg a second, grams
	for _, height := range []float64{5, 10, 25} {
		if passed := carriedAt(column, height); !(math.Abs(passed-made) <=
			0.01*made) {
			t.Errorf("at %g m %g g a second pass, the fire makes %g",
				height, passed, made)
		}
	}
}

// TestADoubledYieldCarriesTwiceTheSoot
//
//	tests: Column.Mean
//	behaviour: a fire that makes twice the soot passes twice the soot at a height, not the first fire's
//	anti-test of: TestTheSootIsCarriedUp
//	added: 2026-12-10
func TestADoubledYieldCarriesTwiceTheSoot(t *testing.T) {
	sooty := megawatt
	sooty.Yield *= 2
	made := 0.0024 * 1000 / 21
	passed := carriedAt(mustColumn(t, sooty), 10)
	if !(math.Abs(passed-2*made) <= 0.01*2*made) {
		t.Errorf("twice the yield passes %g g a second, want %g", passed,
			2*made)
	}
	if math.Abs(passed-made) <= 0.01*made {
		t.Errorf("twice the yield passes only what the first makes, %g",
			passed)
	}
}

// TestTheSmokeGrowsOutOfTheTongues
//
//	tests: Column.Mean, Column.Bounds
//	behaviour: no smoke below where the tongues begin, all of it where the plume starts, and no jump between
//	added: 2026-12-10
//
// the smoke grows out of the flame's tongues: none below mccaffrey's
// intermittent region, where his tongues begin over the heat to the two
// fifths, and all of it where his plume region starts; on the way, no
// edge, which jumps the whole: no two heights a centimetre apart differ
// by more than two percent of the soot where the plume starts.
func TestTheSmokeGrowsOutOfTheTongues(t *testing.T) {
	column := mustColumn(t, megawatt)
	fifths := math.Pow(1000, 0.4)
	tongues := research.Value("tongues-from") * fifths
	start := research.Value("plume-from") * fifths
	full := column.Mean(maths.V(0, start, 0))
	if below := column.Mean(maths.V(0, tongues-0.01, 0)); below != 0 ||
		column.Bounds().Min.Y != tongues {
		t.Errorf("below the tongues %g, the box from %g, want %g", below,
			column.Bounds().Min.Y, tongues)
	}
	before := column.Mean(maths.V(0, tongues-0.01, 0))
	for height := tongues; height <= start+1; height += 0.01 {
		now := column.Mean(maths.V(0, height, 0))
		if !(math.Abs(now-before) <= 0.02*full) {
			t.Fatalf("at %.2f m the soot jumps from %g to %g", height,
				before, now)
		}
		before = now
	}
}

// TestASmallerFiresSmokeStartsLower
//
//	tests: Column.Bounds, Column.Mean
//	behaviour: a tenth of the heat has its tongues begin at the heat to the two fifths, lower than the megawatt's
//	anti-test of: TestTheSmokeGrowsOutOfTheTongues
//	added: 2026-12-10
func TestASmallerFiresSmokeStartsLower(t *testing.T) {
	weak := megawatt
	weak.Heat = 100
	column, strong := mustColumn(t, weak), mustColumn(t, megawatt)
	want := research.Value("tongues-from") * math.Pow(100, 0.4)
	if got := column.Bounds().Min.Y; got != want || !(got <
		strong.Bounds().Min.Y) {
		t.Errorf("the box starts at %g, want %g, the megawatt's %g", got,
			want, strong.Bounds().Min.Y)
	}
}

// TestAPlumeRefusesWhatCannotBe
//
//	tests: New
//	behaviour: no heat, a convective share past one or at nought, no base, combustion, air or density is refused
//	anti-test of: TestThePlumeRisesAsMeasured
//	added: 2026-12-10
//
// A NaN or infinite number is refused too.
func TestAPlumeRefusesWhatCannotBe(t *testing.T) {
	for _, change := range []func(fire *plume.Fire){
		func(fire *plume.Fire) { fire.Heat = 0 },
		func(fire *plume.Fire) { fire.Convective = 1.5 },
		func(fire *plume.Fire) { fire.Yield = math.NaN() },
		func(fire *plume.Fire) { fire.Top = 1 },
		func(fire *plume.Fire) { fire.Extinction = -1 },
		func(fire *plume.Fire) { fire.Base = 0 },
		func(fire *plume.Fire) { fire.Combustion = 0 },
		func(fire *plume.Fire) { fire.Air = 0 },
		func(fire *plume.Fire) { fire.Density = math.Inf(1) },
		func(fire *plume.Fire) { fire.Convective = 0 },
		func(fire *plume.Fire) { fire.Heat = math.Inf(1) },
	} {
		fire := megawatt
		change(&fire)
		if _, err := plume.New(fire); err == nil {
			t.Errorf("a plume was made of %+v", fire)
		}
	}
}

// TestThePlumeWidensAsWorked
//
//	tests: Column.Radius
//	behaviour: over a megawatt the width to the half is 0.50, 0.71 and 1.27 m at 3, 5 and 10 m, within a centimetre
//	added: 2026-12-10
//
// heskestad's width over a megawatt, worked by hand from 0.12 times the
// root of how much warmer the middle is, times the height above the
// virtual origin: 0.50, 0.71 and 1.27 m at 3, 5 and 10 m, within a
// centimetre. the constant itself is recalled, not read.
func TestThePlumeWidensAsWorked(t *testing.T) {
	column := mustColumn(t, megawatt)
	for _, want := range [][2]float64{{3, 0.50}, {5, 0.71}, {10, 1.27}} {
		if got := column.Radius(want[0]); !(math.Abs(got-want[1]) <= 0.01) {
			t.Errorf("at %g m the plume is %g m to the half, worked %g",
				want[0], got, want[1])
		}
	}
}

// TestALessConvectiveFireNarrowsThePlume
//
//	tests: Column.Radius
//	behaviour: a fire that carries a fifth of its heat in the air is cooler and narrower than 0.71 m at 5 m
//	anti-test of: TestThePlumeWidensAsWorked
//	added: 2026-12-10
//
// The fifth is against seven tenths, and the width against the worked 0.71 m.
func TestALessConvectiveFireNarrowsThePlume(t *testing.T) {
	weak := megawatt
	weak.Convective = 0.2
	worked := mustColumn(t, megawatt).Radius(5)
	if got := mustColumn(t, weak).Radius(5); !(got < worked-0.03) {
		t.Errorf("with a fifth carried the plume is %g m, with seven tenths %g",
			got, worked)
	}
}
