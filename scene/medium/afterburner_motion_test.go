package medium_test

// These tests are written against the definition in the doc comment of
// medium.Afterburner alone, before the body that moves the plume. Where
// that comment leaves a number, the number is the plume work's, and the
// test names it. Each test has an anti-test that shows the same thing
// from the other side.

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
)

// The plume the motion tests look at, and the numbers they are worked from.
const (
	// burnLength is the plume's length in metres. Picked by the plume
	// work, 2026-12-16: six, so that six cells are a metre each and the
	// three layers of puffs fall at nought, two and four metres.
	burnLength = 6.0
	// burnRadius is the plume's radius at both axes, in metres. Picked
	// by the plume work, 2026-12-16: half a metre, so the plume's size,
	// the root of the radii's product, is .5 and the puffs' steps are
	// .125, .25, .5 and one metre, all exact in a float.
	burnRadius = .5
	// burnCells is the number of cells. Picked by the plume work,
	// 2026-12-16: six, a cell a metre long over six metres.
	burnCells = 6
	// burnSpeed is the speed of the gas, in metres a second. Picked by
	// the plume work, 2026-12-16: eight, so half of it is four, which a
	// float holds exactly.
	burnSpeed = 8.0
	// burnCarried is how fast the puffs are carried, in metres a second.
	// Defined by the comment of Afterburner: about half of Speed.
	burnCarried = burnSpeed / 2
	// burnSeed and burnOtherSeed are two seeds. Picked by the plume
	// work, 2026-12-16: seven and eleven, two small primes.
	burnSeed, burnOtherSeed = 7, 11
	// burnPhase is the plume's phase. Picked by the plume work,
	// 2026-12-16: 1.3, the phase the A-12's plume has on one side.
	burnPhase = 1.3
	// burnTurbulence is a turbulence that cuts the skirt to half in a
	// trough at the deepest. Picked by the plume work, 2026-12-16:
	// a half, deep enough to see and never to nought.
	burnTurbulence = .5
	// burnWhole is a turbulence of one, which cuts the skirt to nought
	// in a puff's trough. Defined by the comment of Afterburner.
	burnWhole = 1.0
	// burnPeriod is the sway's period in seconds. Picked by the plume
	// work, 2026-12-16: 1.2, slow as a flag and short enough that a
	// film of a second shows most of a swing.
	burnPeriod = 1.2
	// burnSwayShare is the most the end's centre line sways, as a share
	// of the radius. Defined by the comment of Afterburner: a quarter.
	burnSwayShare = .25
	// burnSlide is the most a cell slides, as a share of a cell length,
	// at the plume's far end. Picked by the plume work, 2026-12-16: a
	// fifth, small beside a cell and under the third where the cells
	// would begin to fold over one another.
	burnSlide = .2
	// burnCellLength is a cell's length in metres: the plume's length
	// over its cells. Defined by the plume's numbers.
	burnCellLength = burnLength / burnCells
	// burnNear is how near two values must be to count as equal. Picked
	// by the plume work, 2026-12-16: a billionth, past the rounding of
	// a few dozen operations and far below any real difference.
	burnNear = 1e-9
	// burnFinder is how near the finder of a cell's middle must be to a
	// rest place when the cell does not slide. Picked by the plume work,
	// 2026-12-16: a millionth of a cell, past the finder's halving and
	// the lean the width's growth gives a cell's tent.
	burnFinder = 1e-6
	// burnOldNear is how near a density must be to a recorded one.
	// Picked by the plume work, 2026-12-16: a trillionth, since an arm64
	// build may fuse a multiply and an add that an amd64 build does not,
	// which moves the last bit or two and no more.
	burnOldNear = 1e-12
	// burnCarry is the share of the pattern a puff may change by in the
	// time it is carried from a place to its next, which is the growth
	// of the puffs along the way. Picked by the plume work, 2026-12-16:
	// .06 of the pattern on the mean and .2 at worst, over the .2 metre
	// and .05 second the test carries it, where the layers' weights move
	// by a tenth.
	burnCarryMean, burnCarryWorst = .06, .2
	// burnApart is how far a pattern is from itself when it is not
	// carried right, on the mean. Picked by the plume work, 2026-12-16:
	// .12, twice what a right carry gives on the mean and under what
	// two unrelated values of the pattern differ by.
	burnApart = .12
)

// burnPlume is the plume the tests look at: a skirt unless core is
// set, with a Speed and a Seed and so a plume that moves.
func burnPlume(core bool) medium.Afterburner {
	return medium.Afterburner{Length: burnLength, RadiusX: burnRadius,
		RadiusZ: burnRadius, Cells: burnCells, Core: core,
		Phase: burnPhase, Speed: burnSpeed, Seed: burnSeed}
}

// burnAt is the plume as it is at a time in seconds.
func burnAt(plume medium.Afterburner, seconds float64) medium.Medium {
	return plume.Tick(time.Duration(seconds * float64(time.Second)))
}

// burnDensity is the plume's density at a point and a time in seconds.
func burnDensity(plume medium.Afterburner, seconds float64,
	point maths.Vec) float64 {
	return burnAt(plume, seconds).Density(point)
}

// burnPattern is how much the puffs cut the plume at a place and time:
// its density with the plume's turbulence over its density with none.
func burnPattern(plume medium.Afterburner, seconds float64,
	point maths.Vec) float64 {
	calm := plume
	calm.Turbulence = 0
	return burnDensity(plume, seconds, point) / burnDensity(calm, seconds, point)
}

// burnSpread is n places spread without a pattern through the first
// half of the plume, off its axis by under half a radius, for tests
// that ask the same of many places. The shares are the golden ratio's
// fractions, picked by the plume work, 2026-12-16, because their
// multiples never repeat.
func burnSpread(n int) []maths.Vec {
	const golden, plastic = .6180339887498949, .7548776662466927
	places := make([]maths.Vec, n)
	for index := range places {
		first := math.Mod(float64(index+1)*golden, 1)
		second := math.Mod(float64(index+1)*plastic, 1)
		third := math.Mod(float64(index+1)*golden*plastic, 1)
		places[index] = maths.V((first-.5)*burnRadius*.8,
			burnLength*(.05+.4*second), (third-.5)*burnRadius*.8)
	}
	return places
}

// burnEdge is how far out from the axis, along a direction in the
// plane at height y, the plume has any density at a time: found by
// halving between a point inside, the axis, and one outside the widest
// the plume ever is.
func burnEdge(plume medium.Afterburner, seconds, y float64,
	direction maths.Vec) float64 {
	in, out := 0.0, 3*burnRadius
	moment := burnAt(plume, seconds)
	for range 40 {
		middle := (in + out) / 2
		if moment.Density(direction.Scale(middle).Add(maths.V(0, y, 0))) > 0 {
			in = middle
		} else {
			out = middle
		}
	}
	return in
}

// burnReach is burnEdge along +X.
func burnReach(plume medium.Afterburner, seconds, y float64) float64 {
	return burnEdge(plume, seconds, y, maths.V(1, 0, 0))
}

// burnApex is where along y, within the cell that starts at start, the
// plume's reach is greatest at a time: the cell's bright middle, found
// by narrowing a range on the side where the reach is the greater. A
// cell's reach is a tent, wide in the middle and narrow at its ends.
func burnApex(plume medium.Afterburner, seconds, start float64) float64 {
	low, high := start, start+burnCellLength
	for range 40 {
		third := (high - low) / 3
		first, second := low+third, high-third
		if burnReach(plume, seconds, first) < burnReach(plume, seconds, second) {
			low = first
		} else {
			high = second
		}
	}
	return (low + high) / 2
}

// burnSlideOf is how far cell k's middle is from its rest place, in
// cell lengths, at a time; the plume's turbulence is nought.
func burnSlideOf(plume medium.Afterburner, seconds float64, k int) float64 {
	plume.Turbulence = 0
	rest := (float64(k) + .5) * burnCellLength
	return (burnApex(plume, seconds, float64(k)*burnCellLength) - rest) /
		burnCellLength
}

// burnCentre is where the plume's centre line is, at a height and a
// time, in radii: the middle of the plume's chord across the axis X at
// Z of nought, and across the axis Z at X of nought.
func burnCentre(plume medium.Afterburner, seconds, y float64) (x, z float64) {
	plume.Turbulence = 0
	x = (burnEdge(plume, seconds, y, maths.V(1, 0, 0)) -
		burnEdge(plume, seconds, y, maths.V(-1, 0, 0))) / 2
	z = (burnEdge(plume, seconds, y, maths.V(0, 0, 1)) -
		burnEdge(plume, seconds, y, maths.V(0, 0, -1))) / 2
	return x / burnRadius, z / burnRadius
}

// burnTimes is n times from nought, step seconds apart.
func burnTimes(n int, step float64) []float64 {
	times := make([]float64, n)
	for index := range times {
		times[index] = float64(index) * step
	}
	return times
}

// burnOld is a density the plume had before it had a Speed, recorded
// from the old body at a point and a time: a plume of eight metres,
// radii .5 and .4, five cells, phase 1.3.
type burnOld struct {
	core    bool
	seconds float64
	point   maths.Vec
	density float64
}

// burnRecorded is the old body's densities, recorded before the new
// body was written, as printed to seventeen figures: skirt then core,
// at four times and six points each.
var burnRecorded = []burnOld{
	{false, 0, maths.V(0, 0.5, 0), 1.6163565237012407},
	{false, 0, maths.V(0.1, 1.3, -0.05), 0.86189709531878467},
	{false, 0, maths.V(0.2, 2.9, 0.1), 0.22354558986661596},
	{false, 0, maths.V(-0.15, 4.4, 0.12), 0.098998928071260636},
	{false, 0, maths.V(0.3, 5.7, -0.2), 0.011506103407572587},
	{false, 0, maths.V(0, 7.1, 0.05), 0.0051918647212381317},
	{false, 0.125, maths.V(0, 0.5, 0), 1.6184526281874168},
	{false, 0.125, maths.V(0.1, 1.3, -0.05), 0.87594566137567431},
	{false, 0.125, maths.V(0.2, 2.9, 0.1), 0.21587811988773689},
	{false, 0.125, maths.V(-0.15, 4.4, 0.12), 0.10259882874675162},
	{false, 0.125, maths.V(0.3, 5.7, -0.2), 0.011607313060042158},
	{false, 0.125, maths.V(0, 7.1, 0.05), 0.0048930240914566879},
	{false, 0.3, maths.V(0, 0.5, 0), 1.6093515227275159},
	{false, 0.3, maths.V(0.1, 1.3, -0.05), 0.88785219015765249},
	{false, 0.3, maths.V(0.2, 2.9, 0.1), 0.21235282175814019},
	{false, 0.3, maths.V(-0.15, 4.4, 0.12), 0.10124777599575256},
	{false, 0.3, maths.V(0.3, 5.7, -0.2), 0.012671267260031774},
	{false, 0.3, maths.V(0, 7.1, 0.05), 0.0043357047977087056},
	{false, 1.07, maths.V(0, 0.5, 0), 1.6184903398897224},
	{false, 1.07, maths.V(0.1, 1.3, -0.05), 0.86972995333307779},
	{false, 1.07, maths.V(0.2, 2.9, 0.1), 0.21900675996897556},
	{false, 1.07, maths.V(-0.15, 4.4, 0.12), 0.10139664840389881},
	{false, 1.07, maths.V(0.3, 5.7, -0.2), 0.011475744248865593},
	{false, 1.07, maths.V(0, 7.1, 0.05), 0.0050522208798623389},
	{true, 0, maths.V(0, 0.5, 0), 2.9413978916132062},
	{true, 0, maths.V(0.1, 1.3, -0.05), 0.30898832991073749},
	{true, 0, maths.V(0.2, 2.9, 0.1), 0.0061549734392070182},
	{true, 0, maths.V(-0.15, 4.4, 0.12), 0.035966078463656528},
	{true, 0, maths.V(0.3, 5.7, -0.2), 0.010379229626240206},
	{true, 0, maths.V(0, 7.1, 0.05), 0.011490883612259025},
	{true, 0.125, maths.V(0, 0.5, 0), 2.9968990930080421},
	{true, 0.125, maths.V(0.1, 1.3, -0.05), 0.34148040751000541},
	{true, 0.125, maths.V(0.2, 2.9, 0.1), 0.0055769695689178046},
	{true, 0.125, maths.V(-0.15, 4.4, 0.12), 0.038289548134745201},
	{true, 0.125, maths.V(0.3, 5.7, -0.2), 0.010512627169898849},
	{true, 0.125, maths.V(0, 7.1, 0.05), 0.010754558308613679},
	{true, 0.3, maths.V(0, 0.5, 0), 2.7559176484393628},
	{true, 0.3, maths.V(0.1, 1.3, -0.05), 0.3690182968259213},
	{true, 0.3, maths.V(0.2, 2.9, 0.1), 0.0053112188103960059},
	{true, 0.3, maths.V(-0.15, 4.4, 0.12), 0.037417543495184107},
	{true, 0.3, maths.V(0.3, 5.7, -0.2), 0.011914952673255199},
	{true, 0.3, maths.V(0, 7.1, 0.05), 0.0093813571528788726},
	{true, 1.07, maths.V(0, 0.5, 0), 2.9978976332995297},
	{true, 1.07, maths.V(0.1, 1.3, -0.05), 0.32710447282481414},
	{true, 1.07, maths.V(0.2, 2.9, 0.1), 0.0058128186926417009},
	{true, 1.07, maths.V(-0.15, 4.4, 0.12), 0.037513629625433413},
	{true, 1.07, maths.V(0.3, 5.7, -0.2), 0.010339215288672222},
	{true, 1.07, maths.V(0, 7.1, 0.05), 0.011146809602046854},
}

// The old plume's recorded numbers: the shape the recording was made
// of. Each is defined by the recording, which was made before the body
// moved the plume.
const (
	burnOldLength = 8.0 // Defined by the recording: eight metres long.
	burnOldX      = .5  // Defined by the recording: radius .5 across X.
	burnOldZ      = .4  // Defined by the recording: radius .4 across Z.
	burnOldCells  = 5   // Defined by the recording: five cells.
	// burnChanged is how far, as a share of its old value, a density
	// must be moved for the plume to count as changed. Picked by the
	// plume work, 2026-12-16: a thousandth, far over rounding.
	burnChanged = 1e-3
)

// TestASpeedOfNoughtGivesTheOldPlumeValueForValue
//
//	tests: Afterburner.Density, Afterburner.Bounds
//	behaviour: with Speed nought or less the plume is the old plume, value for value, at every time
//	added: 2026-12-16
func TestASpeedOfNoughtGivesTheOldPlumeValueForValue(t *testing.T) {
	// A Speed that is not above nought, or is not a number or is
	// infinite, is no Speed: the plume stands as it always did.
	for _, speed := range []float64{0, -burnSpeed, math.NaN(),
		math.Inf(1)} {
		for _, rec := range burnRecorded {
			plume := medium.Afterburner{Length: burnOldLength,
				RadiusX: burnOldX, RadiusZ: burnOldZ, Cells: burnOldCells,
				Core: rec.core, Phase: burnPhase, Speed: speed,
				Turbulence: burnWhole, Seed: burnOtherSeed}
			got := burnDensity(plume, rec.seconds, rec.point)
			if !(math.Abs(got-rec.density) <= burnOldNear) {
				t.Errorf("speed %v core %v at %vs %v: %v, was %v",
					speed, rec.core, rec.seconds, rec.point, got, rec.density)
			}
		}
	}
	plume := medium.Afterburner{Length: burnOldLength, RadiusX: burnOldX,
		RadiusZ: burnOldZ, Turbulence: burnWhole, Seed: burnSeed}
	// The old box is 2.08 radii out each way across and the length along:
	// 2.08 times .5 is 1.04 and 2.08 times .4 is .832.
	want := maths.Box{Min: maths.V(-1.04, 0, -.832), Max: maths.V(1.04, 8, .832)}
	got := plume.Bounds()
	for _, pair := range [][2]float64{{got.Min.X, want.Min.X},
		{got.Min.Y, want.Min.Y}, {got.Min.Z, want.Min.Z},
		{got.Max.X, want.Max.X}, {got.Max.Y, want.Max.Y},
		{got.Max.Z, want.Max.Z}} {
		if math.Abs(pair[0]-pair[1]) > burnNear {
			t.Errorf("bounds %v, were %v", got, want)
		}
	}
}

// TestASpeedOfEightIsNotTheOldPlume
//
//	tests: Afterburner.Density
//	behaviour: with a Speed the plume's densities move from the old ones at most places and times
//	anti-test of: TestASpeedOfNoughtGivesTheOldPlumeValueForValue
//	added: 2026-12-16
func TestASpeedOfEightIsNotTheOldPlume(t *testing.T) {
	moved := 0
	for _, rec := range burnRecorded {
		plume := medium.Afterburner{Length: burnOldLength,
			RadiusX: burnOldX, RadiusZ: burnOldZ, Cells: burnOldCells,
			Core: rec.core, Phase: burnPhase, Speed: burnSpeed}
		got := burnDensity(plume, rec.seconds, rec.point)
		if math.Abs(got-rec.density) > burnChanged*rec.density {
			moved++
		}
	}
	// Three quarters of the recorded places: some stand where the
	// plume's moving parts do not reach, such as the nozzle's skirt.
	if moved < len(burnRecorded)*3/4 {
		t.Errorf("only %d of %d recorded densities moved with a Speed",
			moved, len(burnRecorded))
	}
}

// TestTheBoundsGrowToHoldTheSway
//
//	tests: Afterburner.Bounds, Afterburner.Density
//	behaviour: a plume with a Speed has no density past its bounds at the far end at any time
//	added: 2026-12-16
func TestTheBoundsGrowToHoldTheSway(t *testing.T) {
	plume := burnPlume(false)
	bounds := plume.Bounds()
	if bounds.Min.Y != 0 || bounds.Max.Y != burnLength {
		t.Errorf("bounds %v are not nought to the length along Y", bounds)
	}
	if past := burnPastOld(plume, bounds); past != 0 {
		t.Errorf("%d places have density past the bounds %v", past, bounds)
	}
}

// burnSweep is how many places across the far end the sway tests look
// at, a side. Picked by the plume work, 2026-12-16: 113, a place every
// .025 of a metre over two and eight tenths, fine against the quarter
// radius the sway moves the end by.
const burnSweep = 56

// burnSweepStep is the distance between those places in metres. Picked
// by the plume work, 2026-12-16: a fortieth of a metre.
const burnSweepStep = .025

// burnPastOld is how many places across the plume's far end, over
// forty-eight times a twentieth of a second apart, have density and
// are outside the box given.
func burnPastOld(plume medium.Afterburner, box maths.Box) int {
	past := 0
	for _, seconds := range burnTimes(48, .05) {
		moment := burnAt(plume, seconds)
		for ix := -burnSweep; ix <= burnSweep; ix++ {
			for iz := -burnSweep; iz <= burnSweep; iz++ {
				point := maths.V(float64(ix)*burnSweepStep, .97*burnLength,
					float64(iz)*burnSweepStep)
				outside := point.X > box.Max.X || point.X < box.Min.X ||
					point.Z > box.Max.Z || point.Z < box.Min.Z
				if outside && moment.Density(point) > 0 {
					past++
				}
			}
		}
	}
	return past
}

// TestTheOldBoundsAreTooSmallForTheSway
//
//	tests: Afterburner.Bounds, Afterburner.Density
//	behaviour: the bounds a plume with no Speed has would cut off its sway, and it has grown past them
//	anti-test of: TestTheBoundsGrowToHoldTheSway
//	added: 2026-12-16
func TestTheOldBoundsAreTooSmallForTheSway(t *testing.T) {
	plume := burnPlume(false)
	still := plume
	still.Speed = 0
	if burnPastOld(plume, still.Bounds()) == 0 {
		t.Error("the sway never leaves the old bounds, which then hold it")
	}
	grown := plume.Bounds().Max.X - still.Bounds().Max.X
	if grown < burnSwayShare*burnRadius-burnNear {
		t.Errorf("the bounds grew %v, under a quarter of a radius", grown)
	}
}

// TestCellsStayWithinTheirSlideOfTheirRestPlaces
//
//	tests: Afterburner.Density
//	behaviour: every cell's middle stays within the slide's bound of its rest place at all times
//	added: 2026-12-16
func TestCellsStayWithinTheirSlideOfTheirRestPlaces(t *testing.T) {
	plume := burnPlume(true)
	// Each cell's middle is its rest place, a half cell past its start,
	// and the bound is a fifth of a cell, the picked slide at the end.
	for k := range burnCells {
		for _, seconds := range burnTimes(60, .05) {
			slide := burnSlideOf(plume, seconds, k)
			if math.Abs(slide) > burnSlide+burnNear {
				t.Fatalf("cell %d at %vs slid %v of a cell", k, seconds, slide)
			}
		}
	}
}

// TestFarCellsDoSlideFromTheirRestPlaces
//
//	tests: Afterburner.Density
//	behaviour: the far cells' middles move off their rest places by a good part of the slide's bound
//	anti-test of: TestCellsStayWithinTheirSlideOfTheirRestPlaces
//	added: 2026-12-16
func TestFarCellsDoSlideFromTheirRestPlaces(t *testing.T) {
	plume := burnPlume(true)
	// Half the bound: the far cell's own share of the slide is .9 of
	// it, and a sampled maximum of a sine reaches nearly all of that.
	least := burnSlide / 2
	for _, k := range []int{burnCells - 2, burnCells - 1} {
		most := 0.0
		for _, seconds := range burnTimes(60, .05) {
			most = math.Max(most, math.Abs(burnSlideOf(plume, seconds, k)))
		}
		if most < least {
			t.Errorf("cell %d slid at most %v of a cell", k, most)
		}
	}
	still := plume
	still.Speed = 0
	if got := burnSlideOf(still, .3, burnCells-1); math.Abs(got) > burnFinder {
		t.Errorf("a cell of a plume with no Speed slid %v", got)
	}
}

// burnGaps is the densities on the axis, at times, at the places given.
func burnGaps(plume medium.Afterburner, ys []float64,
	times []float64) [][]float64 {
	values := make([][]float64, len(ys))
	for index, y := range ys {
		for _, seconds := range times {
			values[index] = append(values[index],
				burnDensity(plume, seconds, maths.V(0, y, 0)))
		}
	}
	return values
}

// TestCellsStandWhereTheyAreAlongThePlume
//
//	tests: Afterburner.Density
//	behaviour: the dark places between cells stand still, with the density there the same at all times
//	added: 2026-12-16
func TestCellsStandWhereTheyAreAlongThePlume(t *testing.T) {
	plume := burnPlume(true)
	// The first half's cell ends, at one, two and three metres: past
	// that the sway would move the axis off the centre line.
	ends := []float64{1, 2, 3}
	for index, series := range burnGaps(plume, ends, burnTimes(40, .03)) {
		for step, got := range series {
			if math.Abs(got-series[0]) > burnNear {
				t.Fatalf("at %vm the density moved to %v from %v at step %d",
					ends[index], got, series[0], step)
			}
		}
	}
}

// TestTheMiddleOfACellIsNotFixedInDensity
//
//	tests: Afterburner.Density
//	behaviour: the density at a cell's rest middle changes with time while the ends stand still
//	anti-test of: TestCellsStandWhereTheyAreAlongThePlume
//	added: 2026-12-16
func TestTheMiddleOfACellIsNotFixedInDensity(t *testing.T) {
	plume := burnPlume(true)
	middles := []float64{1.5, 2.5}
	// A twentieth of the largest: the cells breathe by a good share and
	// slide, so the middle's density moves by more than rounding.
	const share = .05
	for index, series := range burnGaps(plume, middles, burnTimes(40, .03)) {
		low, high := series[0], series[0]
		for _, got := range series {
			low, high = math.Min(low, got), math.Max(high, got)
		}
		if high-low < share*high {
			t.Errorf("the middle at %vm only moved from %v to %v",
				middles[index], low, high)
		}
	}
}

// burnPeak is the density at a cell's middle at a time, found where
// the cell reaches furthest out: the cell's brightest place on the axis.
func burnPeak(plume medium.Afterburner, seconds float64, k int) float64 {
	plume.Turbulence = 0
	apex := burnApex(plume, seconds, float64(k)*burnCellLength)
	return burnDensity(plume, seconds, maths.V(0, apex, 0))
}

// TestTheCellsBreatheInBrightness
//
//	tests: Afterburner.Density
//	behaviour: a cell's brightest density changes by a quarter or more between its dimmest and brightest
//	added: 2026-12-16
func TestTheCellsBreatheInBrightness(t *testing.T) {
	plume := burnPlume(true)
	// A quarter: the picked depth of the breathing is .3 of the cell's
	// brightness each way, which is more than that between the extremes.
	const least = 1.25
	for _, k := range []int{1, 2} {
		low, high := math.Inf(1), 0.0
		for _, seconds := range burnTimes(80, .0125) {
			peak := burnPeak(plume, seconds, k)
			low, high = math.Min(low, peak), math.Max(high, peak)
		}
		if high < least*low {
			t.Errorf("cell %d breathed from %v to %v", k, low, high)
		}
	}
}

// TestASkirtDoesNotBreatheBeforeHalfItsLength
//
//	tests: Afterburner.Density
//	behaviour: a skirt with no turbulence has the same density on its axis at every time in its first half
//	anti-test of: TestTheCellsBreatheInBrightness
//	added: 2026-12-16
func TestASkirtDoesNotBreatheBeforeHalfItsLength(t *testing.T) {
	plume := burnPlume(false)
	places := []float64{.5, 1.5, 2.5}
	for index, series := range burnGaps(plume, places, burnTimes(40, .03)) {
		for _, got := range series {
			if math.Abs(got-series[0]) > burnNear {
				t.Fatalf("at %vm the skirt went from %v to %v", places[index],
					series[0], got)
			}
		}
	}
}

// burnMost is the largest the slide of cell k is, in cell lengths, over
// the times given, and burnTurns how many times it changes sign.
func burnMost(plume medium.Afterburner, k int, times []float64) (float64, int) {
	most, turns, last := 0.0, 0, 0.0
	for _, seconds := range times {
		slide := burnSlideOf(plume, seconds, k)
		most = math.Max(most, math.Abs(slide))
		if last*slide < 0 {
			turns++
		}
		last = slide
	}
	return most, turns
}

// TestCellsSlideFurtherTheFurtherFromTheNozzle
//
//	tests: Afterburner.Density
//	behaviour: the farthest cell slides at least twice as far as the cell nearest the nozzle
//	added: 2026-12-16
func TestCellsSlideFurtherTheFurtherFromTheNozzle(t *testing.T) {
	plume := burnPlume(true)
	near, _ := burnMost(plume, 0, burnTimes(100, .02))
	far, _ := burnMost(plume, burnCells-1, burnTimes(100, .02))
	// Twice: the picked slide grows with the cell's place along the
	// plume, which is eleven twelfths at the far cell and one twelfth at
	// the first, eleven times as much, and sampled sines lose little.
	if far < 2*near {
		t.Errorf("the far cell slid %v of a cell, the near cell %v", far, near)
	}
}

// TestTheNearestCellHardlySlides
//
//	tests: Afterburner.Density
//	behaviour: the cell nearest the nozzle slides by under a quarter of the slide's bound
//	anti-test of: TestCellsSlideFurtherTheFurtherFromTheNozzle
//	added: 2026-12-16
func TestTheNearestCellHardlySlides(t *testing.T) {
	plume := burnPlume(true)
	near, _ := burnMost(plume, 0, burnTimes(100, .02))
	// A quarter of the bound: the first cell's share of the slide is
	// a twelfth, a little over a twentieth of the bound's whole.
	if near > burnSlide/4 {
		t.Errorf("the near cell slid %v of a cell", near)
	}
}

// TestCellsSlideFasterTheFurtherFromTheNozzle
//
//	tests: Afterburner.Density
//	behaviour: the farthest cell turns about in its slide more often than the nearest does
//	added: 2026-12-16
func TestCellsSlideFasterTheFurtherFromTheNozzle(t *testing.T) {
	plume := burnPlume(true)
	_, near := burnMost(plume, 0, burnTimes(150, .02))
	_, far := burnMost(plume, burnCells-1, burnTimes(150, .02))
	if far <= near {
		t.Errorf("the far cell turned %d times in three seconds, the near %d",
			far, near)
	}
}

// TestTheNearestCellStillSlidesAtItsOwnPace
//
//	tests: Afterburner.Density
//	behaviour: the nearest cell does turn about in three seconds, so it moves and does not stand fixed
//	anti-test of: TestCellsSlideFasterTheFurtherFromTheNozzle
//	added: 2026-12-16
func TestTheNearestCellStillSlidesAtItsOwnPace(t *testing.T) {
	plume := burnPlume(true)
	_, near := burnMost(plume, 0, burnTimes(150, .02))
	if near < 1 {
		t.Errorf("the near cell never turned about in three seconds")
	}
}

// TestNeighbouringCellsAreOutOfStep
//
//	tests: Afterburner.Density
//	behaviour: two neighbouring cells do not slide together, differing by a share of the bound at most times
//	added: 2026-12-16
func TestNeighbouringCellsAreOutOfStep(t *testing.T) {
	plume := burnPlume(true)
	apart, total := 0, 0
	for _, seconds := range burnTimes(60, .05) {
		gap := burnSlideOf(plume, seconds, 3) - burnSlideOf(plume, seconds, 4)
		total++
		if math.Abs(gap) > burnSlide/10 {
			apart++
		}
	}
	// Three quarters of the times: two sines of different rate and
	// phase are together at the odd moment they cross.
	if apart < total*3/4 {
		t.Errorf("neighbours were apart at %d of %d times", apart, total)
	}
}

// TestACellIsInStepWithItselfAtOneTime
//
//	tests: Afterburner.Density
//	behaviour: one cell asked twice at one time slides the same both times, as a function of time alone
//	anti-test of: TestNeighbouringCellsAreOutOfStep
//	added: 2026-12-16
func TestACellIsInStepWithItselfAtOneTime(t *testing.T) {
	plume := burnPlume(true)
	for _, seconds := range burnTimes(10, .07) {
		if burnSlideOf(plume, seconds, 4) != burnSlideOf(plume, seconds, 4) {
			t.Fatalf("a cell slid two ways at %vs", seconds)
		}
	}
}

// burnCarriedBy gives how far apart, on the mean and at worst, a puff's
// pattern is at a place and time and at the place and time it is said
// to be carried to, over the places given: metres a second times
// seconds along Y, and that many seconds later.
func burnCarriedBy(plume medium.Afterburner, places []maths.Vec,
	seconds, speed, later float64) (mean, worst float64) {
	for _, place := range places {
		moved := place.Add(maths.V(0, speed*later, 0))
		gap := math.Abs(burnPattern(plume, seconds, place) -
			burnPattern(plume, seconds+later, moved))
		mean += gap / float64(len(places))
		worst = math.Max(worst, gap)
	}
	return mean, worst
}

// burnLater is the time a puff is carried over in the transport
// tests, in seconds. Picked by the plume work, 2026-12-16: .15, so
// that half of Speed carries a knot .6 of a metre, half a sheath knot,
// and Speed itself twice that, a whole one and more.
const burnLater = .15

// TestAPuffIsCarriedDownstreamAtHalfOfSpeed
//
//	tests: Afterburner.Density
//	behaviour: the puffs' pattern at place y and time t is the pattern at y plus half Speed times dt at t+dt
//	added: 2026-12-16
func TestAPuffIsCarriedDownstreamAtHalfOfSpeed(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	places := burnSpread(200)
	for _, seconds := range []float64{0, .31} {
		mean, worst := burnCarriedBy(plume, places, seconds, burnCarried, burnLater)
		if mean > burnCarryMean || worst > burnCarryWorst {
			t.Errorf("at %vs carried puffs differ by %v on the mean, %v at worst",
				seconds, mean, worst)
		}
	}
}

// TestAPuffIsNotLeftWhereItWasNorCarriedAtFullSpeed
//
//	tests: Afterburner.Density
//	behaviour: the pattern is not the same at the same place later, nor carried at Speed or against it
//	anti-test of: TestAPuffIsCarriedDownstreamAtHalfOfSpeed
//	added: 2026-12-16
func TestAPuffIsNotLeftWhereItWasNorCarriedAtFullSpeed(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	places := burnSpread(200)
	for name, speed := range map[string]float64{"still": 0,
		"full": burnSpeed, "back": -burnCarried} {
		mean, _ := burnCarriedBy(plume, places, 0, speed, burnLater)
		if mean < burnApart {
			t.Errorf("carried %s the pattern still differs by only %v", name, mean)
		}
	}
}

// burnProfile is the pattern at a few places along Y just past the
// nozzle, off the axis, at a time.
func burnProfile(plume medium.Afterburner, seconds float64) []float64 {
	const near, places, gap = .02, 8, .2
	profile := make([]float64, places)
	for index := range profile {
		profile[index] = burnPattern(plume, seconds,
			maths.V(near, float64(index)*gap, near*1.5))
	}
	return profile
}

// burnNozzleTimes is how many times the nozzle tests look at, and the
// step between them. Picked by the plume work, 2026-12-16: forty, a
// hundredth of a second apart, so Speed carries the pattern past the
// nozzle by .04 of a metre a step, a third of the nozzle's puffs.
const (
	burnNozzleTimes = 40
	burnNozzleStep  = .01
)

// TestNoPuffIsSeenTwiceAtTheNozzle
//
//	tests: Afterburner.Density
//	behaviour: the pattern just past the nozzle is a new one at every one of forty times
//	added: 2026-12-16
func TestNoPuffIsSeenTwiceAtTheNozzle(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	var seen [][]float64
	for _, seconds := range burnTimes(burnNozzleTimes, burnNozzleStep) {
		seen = append(seen, burnProfile(plume, seconds))
	}
	// A thousandth: past anything the rounding of the sums makes.
	const apart = 1e-3
	for first := range seen {
		for second := first + 1; second < len(seen); second++ {
			gap := 0.0
			for index := range seen[first] {
				gap = math.Max(gap, math.Abs(seen[first][index]-seen[second][index]))
			}
			if gap < apart {
				t.Fatalf("the nozzle looked the same at steps %d and %d", first, second)
			}
		}
	}
}

// TestWithNoTurbulenceTheNozzleLooksTheSameAtEveryTime
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence nought no pattern is carried, and the nozzle's pattern is one at all times
//	anti-test of: TestNoPuffIsSeenTwiceAtTheNozzle
//	added: 2026-12-16
func TestWithNoTurbulenceTheNozzleLooksTheSameAtEveryTime(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = 0
	for _, seconds := range burnTimes(burnNozzleTimes, burnNozzleStep) {
		for _, got := range burnProfile(plume, seconds) {
			if math.Abs(got-1) > burnNear {
				t.Fatalf("at %vs a plume with no turbulence was cut to %v", seconds, got)
			}
		}
	}
}

// burnLattice is the time at which the lattice tests look: Speed
// carries the pattern, at half of it, 2.625 metres, which is whole
// numbers of steps along the axis of the core's knots, .875 of a metre,
// and of the sheath's, 1.3125. Picked by the plume work, 2026-12-16:
// 21 over 32 of a second, which a float holds exactly.
const burnLattice = 21.0 / 32

// burnKnotPoints and burnSheathPoints are places where the noise is
// nought: at a time of burnLattice, whole steps along the axis from the
// carried origin and a half step off a lattice plane across it, the
// plume's size being .5, its core's step across .25 and its sheath's
// .375. Worked by hand.
var (
	burnKnotPoints = []maths.Vec{maths.V(.125, .875, .125),
		maths.V(-.125, 1.75, .125), maths.V(.125, 3.5, -.125)}
	burnSheathPoints = []maths.Vec{maths.V(.1875, 1.3125, .1875),
		maths.V(-.1875, 3.9375, .1875), maths.V(.1875, 0, -.1875)}
)

// TestKnotsAreSmallAcrossAndStretchedAlongTheGas
//
//	tests: Afterburner.Density
//	behaviour: the core's knots step .25 across and .875 along, the sheath's .375 and 1.3125
//	added: 2026-12-16
func TestKnotsAreSmallAcrossAndStretchedAlongTheGas(t *testing.T) {
	core, sheath := burnPlume(true), burnPlume(false)
	core.Turbulence, sheath.Turbulence = burnWhole, burnWhole
	for _, place := range burnKnotPoints {
		if got := burnPattern(core, burnLattice, place); !(math.Abs(got-1) <= burnNear) {
			t.Errorf("the core's pattern at %v is %v, not 1 on a lattice point", place, got)
		}
	}
	for _, place := range burnSheathPoints {
		if got := burnPattern(sheath, burnLattice, place); !(math.Abs(got-1) <= burnNear) {
			t.Errorf("the sheath's pattern at %v is %v, not 1 on a lattice point", place, got)
		}
	}
}

// TestAKnotIsNotAsShortAlongTheGasAsAcrossIt
//
//	tests: Afterburner.Density
//	behaviour: a step of the across size along the axis, or a sheath step of the core's, is no lattice point
//	anti-test of: TestKnotsAreSmallAcrossAndStretchedAlongTheGas
//	added: 2026-12-16
func TestAKnotIsNotAsShortAlongTheGasAsAcrossIt(t *testing.T) {
	core, sheath := burnPlume(true), burnPlume(false)
	core.Turbulence, sheath.Turbulence = burnWhole, burnWhole
	// Along the axis a step of .25, the core's across, from the carried
	// origin, is not a whole step of its .875; the sheath's step across
	// is not the core's, so the core's lattice places are not its own.
	const least = .02
	for _, place := range []maths.Vec{maths.V(.125, 2.125, .125),
		maths.V(.125, 3.125, .125), maths.V(-.125, 1.625, .125)} {
		if got := burnPattern(core, burnLattice, place); math.Abs(got-1) < least {
			t.Errorf("the core's pattern at %v is %v: no cut on a short step", place, got)
		}
	}
	for _, place := range burnKnotPoints {
		if got := burnPattern(sheath, burnLattice, place); math.Abs(got-1) < least {
			t.Errorf("the sheath's pattern at %v is %v: no cut off its lattice", place, got)
		}
	}
}

// burnCutLeast is the least the pattern falls to over a band of the
// plume's length, between two shares of it, for a plume, over four
// times and many places near the axis.
func burnCutLeast(plume medium.Afterburner, from, to float64) float64 {
	least := math.Inf(1)
	for _, seconds := range []float64{0, .13, .29, .47} {
		for index := range 3000 {
			share := float64(index) / 3000
			y := burnLength * (from + (to-from)*share)
			place := maths.V(.02*float64(index%3-1), y, .02*float64(index%5-2))
			least = math.Min(least, burnPattern(plume, seconds, place))
		}
	}
	return least
}

// TestTheCoreKnotsDeepenFromAFifthToNearlyAll
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence one the core keeps over .7 of itself at its first tenth and under .25 at its last
//	added: 2026-12-16
func TestTheCoreKnotsDeepenFromAFifthToNearlyAll(t *testing.T) {
	core := burnPlume(true)
	core.Turbulence = burnWhole
	// The depth is .2 at the nozzle and .95 at the last cell, and over
	// the first tenth it is at most .275: so the pattern is never below
	// .725 there. At the last tenth it falls to .05 at the deepest, and
	// under a quarter on the places sampled.
	if near := burnCutLeast(core, 0, .1); near < .725-burnNear {
		t.Errorf("the first cells were cut to %v", near)
	}
	if far := burnCutLeast(core, .9, .999); far > .25 {
		t.Errorf("the last cells were only cut to %v", far)
	}
}

// TestAHalfTurbulenceCutsTheCoreHalfAsDeep
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence a half the core's last cells are cut to over a half, and less than with one
//	anti-test of: TestTheCoreKnotsDeepenFromAFifthToNearlyAll
//	added: 2026-12-16
func TestAHalfTurbulenceCutsTheCoreHalfAsDeep(t *testing.T) {
	half, whole := burnPlume(true), burnPlume(true)
	half.Turbulence, whole.Turbulence = burnTurbulence, burnWhole
	// One less half of .95 is .525.
	got := burnCutLeast(half, .9, .999)
	if got < .525-burnNear || got <= burnCutLeast(whole, .9, .999) {
		t.Errorf("a half Turbulence cut the last cells to %v", got)
	}
}

// burnTailPlume is a plume forty metres long, so that its tail is eight
// metres and holds several puffs, with Turbulence one.
func burnTailPlume() medium.Afterburner {
	plume := burnPlume(false)
	plume.Length, plume.Turbulence = 40, burnWhole
	return plume
}

// burnPuffs is, over the share of the length from to to at the times
// given, the share of the places along the axis that are gaps, how many
// separate puffs between gaps there are in a scan on the mean, and
// the mean length of a puff in metres. A gap is a place the pattern is
// nought at.
func burnPuffs(plume medium.Afterburner, times []float64, from,
	to float64) (gaps, puffs, length float64) {
	const scan = 4000
	span := plume.Length * (to - from)
	places, whole, runs := 0, 0, 0
	for _, seconds := range times {
		inside := false
		for index := range scan {
			y := plume.Length * (from + (to-from)*float64(index)/scan)
			places++
			if burnPattern(plume, seconds, maths.V(0, y, 0)) < burnNear {
				inside = false
				continue
			}
			whole++
			if !inside {
				runs++
			}
			inside = true
		}
	}
	return 1 - float64(whole)/float64(places), float64(runs) / float64(len(times)),
		float64(whole) / float64(runs) * span / scan
}

// TestTheTailEndsInSeparatePuffs
//
//	tests: Afterburner.Density
//	behaviour: the end of a long plume is over a third gap, in two or more separate puffs a scan
//	added: 2026-12-16
func TestTheTailEndsInSeparatePuffs(t *testing.T) {
	times := []float64{0, .21, .5}
	gaps, puffs, _ := burnPuffs(burnTailPlume(), times, .86, .999)
	if gaps < .3 || puffs < 2 {
		t.Errorf("the tail is %v gap in %v puffs a scan", gaps, puffs)
	}
}

// TestTheBodyBeforeTheTailIsMostlyWhole
//
//	tests: Afterburner.Density
//	behaviour: before the tail the sheath is under a fifth gap, and the tail has over twice as much
//	anti-test of: TestTheTailEndsInSeparatePuffs
//	added: 2026-12-16
func TestTheBodyBeforeTheTailIsMostlyWhole(t *testing.T) {
	times := []float64{0, .21, .5}
	body, _, _ := burnPuffs(burnTailPlume(), times, .3, .6)
	tail, _, _ := burnPuffs(burnTailPlume(), times, .86, .999)
	if body > .2 || tail < 2*body {
		t.Errorf("the body is %v gap and the tail %v", body, tail)
	}
}

// TestTailPuffsAreCarriedAft
//
//	tests: Afterburner.Density
//	behaviour: the tail's pattern at place y and time t is its pattern at y plus half Speed times dt at t+dt
//	added: 2026-12-16
func TestTailPuffsAreCarriedAft(t *testing.T) {
	plume := burnTailPlume()
	places := make([]maths.Vec, 200)
	for index := range places {
		share := float64(index) / float64(len(places))
		places[index] = maths.V(.05*math.Sin(float64(index)), plume.Length*(.9+.06*share), .05*math.Cos(float64(index)))
	}
	mean, _ := burnCarriedBy(plume, places, 0, burnCarried, burnLater)
	if mean > burnCarryTail {
		t.Errorf("tail puffs carried differ by %v on the mean", mean)
	}
}

// TestTailPuffsAreNotLeftWhereTheyWere
//
//	tests: Afterburner.Density
//	behaviour: the tail's pattern is not the same at the same place later, nor carried at Speed
//	anti-test of: TestTailPuffsAreCarriedAft
//	added: 2026-12-16
func TestTailPuffsAreNotLeftWhereTheyWere(t *testing.T) {
	plume := burnTailPlume()
	places := make([]maths.Vec, 200)
	for index := range places {
		share := float64(index) / float64(len(places))
		places[index] = maths.V(.05*math.Sin(float64(index)), plume.Length*(.9+.06*share), .05*math.Cos(float64(index)))
	}
	for name, speed := range map[string]float64{"still": 0, "full": burnSpeed} {
		if mean, _ := burnCarriedBy(plume, places, 0, speed, burnLater); mean < burnApart {
			t.Errorf("carried %s the tail differs by only %v", name, mean)
		}
	}
}

// TestTailPuffsAreFewerAndLargerAsTheyGoAft
//
//	tests: Afterburner.Density
//	behaviour: a scan of the last of the tail meets a fifth fewer puffs than one just after the tail begins
//	added: 2026-12-16
func TestTailPuffsAreFewerAndLargerAsTheyGoAft(t *testing.T) {
	times := burnTimes(12, .17)
	_, near, _ := burnPuffs(burnTailPlume(), times, .86, .92)
	_, far, _ := burnPuffs(burnTailPlume(), times, .94, .999)
	// Over bands as long, a fifth fewer: their steps grow from one to
	// two metres over the tail's eight, so a puff is larger.
	if far > .8*near {
		t.Errorf("a scan meets %v puffs near and %v far", near, far)
	}
}

// TestTailPuffsAreARadiusOrTwoLong
//
//	tests: Afterburner.Density
//	behaviour: the puffs just after the tail begins are under two radii long, and over a half of one
//	anti-test of: TestTailPuffsAreFewerAndLargerAsTheyGoAft
//	added: 2026-12-16
func TestTailPuffsAreARadiusOrTwoLong(t *testing.T) {
	times := burnTimes(12, .17)
	_, _, near := burnPuffs(burnTailPlume(), times, .86, .92)
	if near > 2*burnRadius*2 || near < burnRadius/2 {
		t.Errorf("tail puffs are %v long", near)
	}
}

// TestFinestIsHalfTheCoresKnotStepAcross
//
//	tests: Afterburner.Finest
//	behaviour: a plume with a Speed and a Turbulence says its finest detail is half a core knot step across
//	added: 2026-12-16
func TestFinestIsHalfTheCoresKnotStepAcross(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	// The core's knot step across is half the plume's size, .5, so
	// .25, and the smallest thing drawn is half of that.
	const want = .125
	if got := plume.Finest(); math.Abs(got-want) > burnNear {
		t.Errorf("the finest detail is %v, not %v", got, want)
	}
}

// TestAKnotIsThreeAndAHalfTimesItsStepAcrossLong
//
//	tests: Afterburner.Knot
//	behaviour: a knot of the core is 3.5 times half the plume's size long, and scales with the size
//	added: 2026-12-16
func TestAKnotIsThreeAndAHalfTimesItsStepAcrossLong(t *testing.T) {
	plume := burnPlume(true)
	if got := plume.Knot(); math.Abs(got-.875) > burnNear {
		t.Errorf("a knot is %v long, want .875 (3.5 times .25)", got)
	}
	plume.RadiusX, plume.RadiusZ = 2*burnRadius, 2*burnRadius
	if got := plume.Knot(); math.Abs(got-1.75) > burnNear {
		t.Errorf("a plume twice as wide has a knot %v long, want 1.75", got)
	}
}

// TestAKnotIsNotAsLongAsTheCell
//
//	tests: Afterburner.Knot
//	behaviour: a knot of the core is shorter than a cell of the plume, so the cells stay standing across knots
//	anti-test of: TestAKnotIsThreeAndAHalfTimesItsStepAcrossLong
//	added: 2026-12-16
func TestAKnotIsNotAsLongAsTheCell(t *testing.T) {
	plume := burnPlume(true)
	if plume.Knot() >= burnCellLength {
		t.Errorf("a knot, %v, is as long as a cell, %v", plume.Knot(), burnCellLength)
	}
}

// burnExtremes is the least and greatest the pattern is over the
// places and times given.
func burnExtremes(plume medium.Afterburner) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, seconds := range burnTimes(50, .037) {
		for _, place := range burnSpread(400) {
			got := burnPattern(plume, seconds, place)
			low, high = math.Min(low, got), math.Max(high, got)
		}
	}
	return low, high
}

// TestATurbulenceOfOneCutsTheSkirtToNoughtInATrough
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence one the skirt's density falls to nought in a trough and never below
//	added: 2026-12-16
func TestATurbulenceOfOneCutsTheSkirtToNoughtInATrough(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnWhole
	low, high := burnExtremes(plume)
	if low != 0 {
		t.Errorf("the least the pattern fell to was %v, not nought", low)
	}
	// Twice: one more than the deepest a trough takes from it.
	if high > 2+burnNear {
		t.Errorf("the pattern rose to %v", high)
	}
}

// TestAHalfTurbulenceNeverCutsTheSkirtToNought
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence a half the skirt's pattern stays between a half and one and a half
//	anti-test of: TestATurbulenceOfOneCutsTheSkirtToNoughtInATrough
//	added: 2026-12-16
func TestAHalfTurbulenceNeverCutsTheSkirtToNought(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	low, high := burnExtremes(plume)
	if low < 1-burnTurbulence-burnNear || high > 1+burnTurbulence+burnNear {
		t.Errorf("the pattern ran from %v to %v", low, high)
	}
	if low > 1-burnTurbulence/2 {
		t.Errorf("the pattern's trough was only %v: the puffs did not cut", low)
	}
}

// burnFirstHalf is how many of the places in burnSpread the tests of
// the skirt's change in time take: all of them lie in the first half.
const burnFirstHalf = 200

// burnChangedAt is how many of the places have a different density at
// two times, by more than a thousandth of the larger.
func burnChangedAt(plume medium.Afterburner, first, second float64) int {
	changed := 0
	for _, place := range burnSpread(burnFirstHalf) {
		was := burnDensity(plume, first, place)
		now := burnDensity(plume, second, place)
		if math.Abs(was-now) > burnChanged*math.Max(was, now) {
			changed++
		}
	}
	return changed
}

// TestTwoTimesGiveDifferentSkirtDensitiesWithSpeedAndTurbulence
//
//	tests: Afterburner.Density
//	behaviour: with a Speed and a Turbulence the skirt differs between two times at nearly every place
//	added: 2026-12-16
func TestTwoTimesGiveDifferentSkirtDensitiesWithSpeedAndTurbulence(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = burnTurbulence
	if got := burnChangedAt(plume, 0, .1); got < burnFirstHalf*3/4 {
		t.Errorf("only %d of %d places changed between two times", got, burnFirstHalf)
	}
}

// TestWithNoTurbulenceTheSkirtStandsStillInItsFirstHalf
//
//	tests: Afterburner.Density
//	behaviour: with Turbulence nought the skirt's density is the same at two times, before its sway
//	anti-test of: TestTwoTimesGiveDifferentSkirtDensitiesWithSpeedAndTurbulence
//	added: 2026-12-16
func TestWithNoTurbulenceTheSkirtStandsStillInItsFirstHalf(t *testing.T) {
	plume := burnPlume(false)
	plume.Turbulence = 0
	if got := burnChangedAt(plume, 0, .1); got != 0 {
		t.Errorf("%d places changed between two times with no turbulence", got)
	}
	// Past half its length the same plume does move, by its sway.
	if got := burnDensity(plume, 0, maths.V(.2, .95*burnLength, 0)); got ==
		burnDensity(plume, burnPeriod/4, maths.V(.2, .95*burnLength, 0)) {
		t.Error("the plume's far end did not sway with no turbulence")
	}
}

// TestTheSameSeedGivesTheSamePatternEveryTime
//
//	tests: Afterburner.Density
//	behaviour: one Seed gives one pattern: two plumes of the same Seed agree to the bit at any place and time
//	added: 2026-12-16
func TestTheSameSeedGivesTheSamePatternEveryTime(t *testing.T) {
	first, second := burnPlume(true), burnPlume(true)
	first.Turbulence, second.Turbulence = burnTurbulence, burnTurbulence
	for _, seconds := range burnTimes(12, .17) {
		for _, place := range burnSpread(40) {
			if burnDensity(first, seconds, place) != burnDensity(second, seconds, place) {
				t.Fatalf("the same seed gave two densities at %vs %v", seconds, place)
			}
		}
	}
}

// TestAnotherSeedGivesAnotherPattern
//
//	tests: Afterburner.Density
//	behaviour: a plume of another Seed has another pattern at most places and times
//	anti-test of: TestTheSameSeedGivesTheSamePatternEveryTime
//	added: 2026-12-16
func TestAnotherSeedGivesAnotherPattern(t *testing.T) {
	first, second := burnPlume(false), burnPlume(false)
	first.Turbulence, second.Turbulence = burnTurbulence, burnTurbulence
	second.Seed = burnOtherSeed
	differ, total := 0, 0
	for _, seconds := range burnTimes(6, .17) {
		for _, place := range burnSpread(40) {
			total++
			if math.Abs(burnPattern(first, seconds, place)-
				burnPattern(second, seconds, place)) > burnChanged {
				differ++
			}
		}
	}
	if differ < total*3/4 {
		t.Errorf("only %d of %d places differed between two seeds", differ, total)
	}
}

// burnSwayAt is the plume's centre line at three heights past half the
// length, in radii, over times: the vectors across and the times.
func burnSwayAt(plume medium.Afterburner, y float64, times []float64) [][2]float64 {
	swing := make([][2]float64, len(times))
	for index, seconds := range times {
		swing[index][0], swing[index][1] = burnCentre(plume, seconds, y)
	}
	return swing
}

// TestDifferentSeedsSwayOutOfStep
//
//	tests: Afterburner.Density
//	behaviour: plumes of two Seeds have their far ends at different places at most times
//	added: 2026-12-16
func TestDifferentSeedsSwayOutOfStep(t *testing.T) {
	first, second := burnPlume(false), burnPlume(false)
	second.Seed = burnOtherSeed
	times := burnTimes(24, .05)
	one := burnSwayAt(first, .95*burnLength, times)
	other := burnSwayAt(second, .95*burnLength, times)
	apart := 0
	for index := range times {
		if math.Hypot(one[index][0]-other[index][0], one[index][1]-other[index][1]) > .05 {
			apart++
		}
	}
	// Three quarters: two swings cross where they are the same.
	if apart < len(times)*3/4 {
		t.Errorf("the two seeds' ends were apart at only %d of %d times", apart, len(times))
	}
}

// TestTheSameSeedSwaysInStep
//
//	tests: Afterburner.Density
//	behaviour: two plumes of one Seed have their far ends at the same place at every time
//	anti-test of: TestDifferentSeedsSwayOutOfStep
//	added: 2026-12-16
func TestTheSameSeedSwaysInStep(t *testing.T) {
	first, second := burnPlume(false), burnPlume(false)
	times := burnTimes(24, .05)
	one := burnSwayAt(first, .95*burnLength, times)
	other := burnSwayAt(second, .95*burnLength, times)
	for index := range times {
		if one[index] != other[index] {
			t.Fatalf("one seed swayed two ways at %vs", times[index])
		}
	}
}

// TestThePlumeDoesNotSwayInItsFirstHalf
//
//	tests: Afterburner.Density
//	behaviour: up to half its length the plume's centre line stays on its axis at every time
//	added: 2026-12-16
func TestThePlumeDoesNotSwayInItsFirstHalf(t *testing.T) {
	plume := burnPlume(false)
	for _, y := range []float64{.1 * burnLength, .3 * burnLength, .5 * burnLength} {
		for _, swing := range burnSwayAt(plume, y, burnTimes(24, .05)) {
			if math.Abs(swing[0]) > burnNear || math.Abs(swing[1]) > burnNear {
				t.Fatalf("at %vm the centre line was at %v radii", y, swing)
			}
		}
	}
}

// TestThePlumeSwaysPastHalfItsLength
//
//	tests: Afterburner.Density
//	behaviour: past half its length the plume's centre line leaves its axis at some time
//	anti-test of: TestThePlumeDoesNotSwayInItsFirstHalf
//	added: 2026-12-16
func TestThePlumeSwaysPastHalfItsLength(t *testing.T) {
	plume := burnPlume(false)
	for _, y := range []float64{.75 * burnLength, .95 * burnLength} {
		most := 0.0
		for _, swing := range burnSwayAt(plume, y, burnTimes(24, .05)) {
			most = math.Max(most, math.Hypot(swing[0], swing[1]))
		}
		if most < .01 {
			t.Errorf("at %vm the centre line never left the axis", y)
		}
	}
}

// TestTheSwayNeverPassesAQuarterOfTheRadius
//
//	tests: Afterburner.Density
//	behaviour: the centre line is never more than a quarter of a radius off its axis, across either axis
//	added: 2026-12-16
func TestTheSwayNeverPassesAQuarterOfTheRadius(t *testing.T) {
	plume := burnPlume(false)
	for _, y := range []float64{.6, .8, .9, .99} {
		for _, swing := range burnSwayAt(plume, y*burnLength, burnTimes(60, .04)) {
			if math.Abs(swing[0]) > burnSwayShare+burnNear ||
				math.Abs(swing[1]) > burnSwayShare+burnNear {
				t.Fatalf("at %v of the length the centre line was %v radii off", y, swing)
			}
		}
	}
}

// TestTheSwayAtTheEndReachesNearAQuarterOfTheRadius
//
//	tests: Afterburner.Density
//	behaviour: at the very end the centre line gets to at least a fifth of a radius off its axis
//	anti-test of: TestTheSwayNeverPassesAQuarterOfTheRadius
//	added: 2026-12-16
func TestTheSwayAtTheEndReachesNearAQuarterOfTheRadius(t *testing.T) {
	plume := burnPlume(false)
	most := 0.0
	for _, swing := range burnSwayAt(plume, .99*burnLength, burnTimes(60, .02)) {
		most = math.Max(most, math.Hypot(swing[0], swing[1]))
	}
	// A fifth: the sway is a quarter at the end, and ninety-nine
	// hundredths of the way along is nearly there.
	if most < .2 {
		t.Errorf("the end's centre line was never past %v of a radius", most)
	}
}

// TestTheSwayRepeatsEveryPeriod
//
//	tests: Afterburner.Density
//	behaviour: the centre line is where it was one period before, a period being 1.2 seconds
//	added: 2026-12-16
func TestTheSwayRepeatsEveryPeriod(t *testing.T) {
	plume := burnPlume(false)
	y := .9 * burnLength
	for _, seconds := range []float64{.1, .35, .6, .9} {
		now, then := burnSwayAt(plume, y, []float64{seconds, seconds + burnPeriod}), [2]float64{}
		then = now[1]
		if math.Abs(now[0][0]-then[0]) > 1e-6 || math.Abs(now[0][1]-then[1]) > 1e-6 {
			t.Errorf("at %vs the centre was %v, a period on %v", seconds, now[0], then)
		}
	}
}

// TestTheSwayIsOppositeHalfAPeriodOn
//
//	tests: Afterburner.Density
//	behaviour: half a period on, the centre line is on the other side of the axis, not where it was
//	anti-test of: TestTheSwayRepeatsEveryPeriod
//	added: 2026-12-16
func TestTheSwayIsOppositeHalfAPeriodOn(t *testing.T) {
	plume := burnPlume(false)
	y := .9 * burnLength
	for _, seconds := range []float64{.1, .35, .6, .9} {
		swing := burnSwayAt(plume, y, []float64{seconds, seconds + burnPeriod/2})
		// A sine and its half period on are opposite, as a swing's two
		// ends are; the sum is nought to what the finder can say.
		sum := math.Hypot(swing[0][0]+swing[1][0], swing[0][1]+swing[1][1])
		size := math.Hypot(swing[0][0], swing[0][1])
		if sum > 1e-6 || size < .01 {
			t.Errorf("at %vs the centre %v, half a period on %v", seconds, swing[0], swing[1])
		}
	}
}

// burnBox is the plume's box and the density past it, over a grid of
// places, at four times: how many places are past the box with density,
// how many have a negative or NaN density, and how many are inside it
// with some.
func burnBox(plume medium.Afterburner) (past, bad, lit int) {
	box := plume.Bounds()
	const side, step = 16, .1
	for _, seconds := range []float64{0, .13, .4, .77} {
		moment := burnAt(plume, seconds)
		for ix := -side; ix <= side; ix++ {
			for iy := -2; iy <= int(burnLength/.25)+2; iy++ {
				for iz := -side; iz <= side; iz++ {
					point := maths.V(float64(ix)*step, float64(iy)*.25, float64(iz)*step)
					got := moment.Density(point)
					inside := point.X >= box.Min.X && point.X <= box.Max.X &&
						point.Y >= box.Min.Y && point.Y <= box.Max.Y &&
						point.Z >= box.Min.Z && point.Z <= box.Max.Z
					if got < 0 || math.IsNaN(got) {
						bad++
					}
					if got > 0 && !inside {
						past++
					}
					if got > 0 && inside {
						lit++
					}
				}
			}
		}
	}
	return past, bad, lit
}

// TestDensityIsNeverNegativeNorNonZeroOutsideTheBounds
//
//	tests: Afterburner.Density, Afterburner.Bounds
//	behaviour: over a grid of places and times, skirt and core, density is never negative or outside bounds
//	added: 2026-12-16
func TestDensityIsNeverNegativeNorNonZeroOutsideTheBounds(t *testing.T) {
	for _, core := range []bool{false, true} {
		for _, turbulence := range []float64{0, burnTurbulence, burnWhole, 3} {
			plume := burnPlume(core)
			plume.Turbulence = turbulence
			if past, bad, _ := burnBox(plume); past != 0 || bad != 0 {
				t.Errorf("core %v turbulence %v: %d places past the box, %d bad",
					core, turbulence, past, bad)
			}
		}
	}
}

// TestSomeDensityLiesInsideTheBounds
//
//	tests: Afterburner.Density, Afterburner.Bounds
//	behaviour: the same grid has places with density inside the bounds, for skirt and core alike
//	anti-test of: TestDensityIsNeverNegativeNorNonZeroOutsideTheBounds
//	added: 2026-12-16
func TestSomeDensityLiesInsideTheBounds(t *testing.T) {
	for _, core := range []bool{false, true} {
		plume := burnPlume(core)
		plume.Turbulence = burnTurbulence
		// A thousand places: the plume is thin and the grid coarse, but
		// it is far from empty.
		if _, _, lit := burnBox(plume); lit < 1000 {
			t.Errorf("core %v: only %d places inside the box have density", core, lit)
		}
	}
}

// TestAPlumeWithNoSpeedOrNoTurbulenceHasNoFinestDetail
//
//	tests: Afterburner.Finest
//	behaviour: a plume with Speed nought, or with Turbulence nought, says nothing about a finest detail
//	anti-test of: TestFinestIsHalfTheCoresKnotStepAcross
//	added: 2026-12-16
func TestAPlumeWithNoSpeedOrNoTurbulenceHasNoFinestDetail(t *testing.T) {
	still := burnPlume(false)
	still.Speed, still.Turbulence = 0, burnTurbulence
	calm := burnPlume(false)
	calm.Turbulence = 0
	if still.Finest() != 0 || calm.Finest() != 0 {
		t.Errorf("finest %v with no Speed, %v with no Turbulence", still.Finest(), calm.Finest())
	}
}

// TestATickedPlumeIsAFunctionOfTimeAlone
//
//	tests: Afterburner.Tick, Afterburner.Density
//	behaviour: ticking a ticked plume gives the plume at the last time, whatever the first time was
//	added: 2026-12-16
func TestATickedPlumeIsAFunctionOfTimeAlone(t *testing.T) {
	plume := burnPlume(true)
	plume.Turbulence = burnTurbulence
	first := burnAt(plume, .8).(medium.Timed)
	second := first.Tick(time.Duration(.3 * float64(time.Second)))
	direct := burnAt(plume, .3)
	for _, place := range burnSpread(50) {
		if second.Density(place) != direct.Density(place) {
			t.Fatalf("a plume ticked twice disagreed at %v", place)
		}
	}
}

// TestTwoTickedTimesGiveTwoPlumes
//
//	tests: Afterburner.Tick, Afterburner.Density
//	behaviour: a plume ticked to two times differs between them at nearly every place
//	anti-test of: TestATickedPlumeIsAFunctionOfTimeAlone
//	added: 2026-12-16
func TestTwoTickedTimesGiveTwoPlumes(t *testing.T) {
	plume := burnPlume(true)
	plume.Turbulence = burnTurbulence
	if got := burnChangedAt(plume, .8, .3); got < burnFirstHalf*3/4 {
		t.Errorf("only %d of %d places differ between two ticks", got, burnFirstHalf)
	}
}

// burnStep is the largest change of density between two places a
// small step apart along Y, as a share of the largest density seen,
// over a line near the axis, for skirt and core.
func burnStep(plume medium.Afterburner, step float64) float64 {
	moment := burnAt(plume, .3)
	line := maths.V(.03, 0, .02)
	most, biggest := 0.0, 0.0
	last := moment.Density(line.Add(maths.V(0, .3, 0)))
	for y := .3 + step; y < .99*burnLength; y += step {
		now := moment.Density(line.Add(maths.V(0, y, 0)))
		most = math.Max(most, math.Abs(now-last))
		biggest = math.Max(biggest, now)
		last = now
	}
	return most / biggest
}

// TestTheMovingPlumeIsContinuousAlongItsLength
//
//	tests: Afterburner.Density
//	behaviour: a step of a ten-thousandth of a metre along the plume changes the density by under a half percent
//	added: 2026-12-16
func TestTheMovingPlumeIsContinuousAlongItsLength(t *testing.T) {
	for _, core := range []bool{false, true} {
		plume := burnPlume(core)
		plume.Turbulence = burnTurbulence
		// A half percent: the steepest of the cells' sides climbs the
		// largest density in about a third of a metre, so a ten
		// thousandth of a metre moves it by far less than that.
		if got := burnStep(plume, 1e-4); got > .005 {
			t.Errorf("core %v: a small step moved the density by %v of its largest", core, got)
		}
	}
}

// TestACoarseStepAlongThePlumeDoesChangeTheDensity
//
//	tests: Afterburner.Density
//	behaviour: a step of a fifth of a metre along the plume changes the density by over a tenth
//	anti-test of: TestTheMovingPlumeIsContinuousAlongItsLength
//	added: 2026-12-16
func TestACoarseStepAlongThePlumeDoesChangeTheDensity(t *testing.T) {
	for _, core := range []bool{false, true} {
		plume := burnPlume(core)
		plume.Turbulence = burnTurbulence
		if got := burnStep(plume, .2); got < .1 {
			t.Errorf("core %v: a coarse step moved the density by only %v", core, got)
		}
	}
}

// TestAnotherPhaseMovesTheCellsOutOfStepWithTheFirst
//
//	tests: Afterburner.Density
//	behaviour: a plume of another Phase has its far cell slid to another place at most times
//	added: 2026-12-16
func TestAnotherPhaseMovesTheCellsOutOfStepWithTheFirst(t *testing.T) {
	first, second := burnPlume(true), burnPlume(true)
	second.Phase = burnPhase + 2
	apart, total := 0, 0
	for _, seconds := range burnTimes(40, .05) {
		total++
		gap := burnSlideOf(first, seconds, burnCells-1) -
			burnSlideOf(second, seconds, burnCells-1)
		if math.Abs(gap) > burnSlide/10 {
			apart++
		}
	}
	// Three quarters: two sines of one rate and two radians apart in
	// phase cross twice a cycle, at which moments they are together.
	if apart < total*3/4 {
		t.Errorf("only %d of %d times had the cells apart", apart, total)
	}
}

// TestTheSamePhaseMovesTheCellsInStep
//
//	tests: Afterburner.Density
//	behaviour: two plumes of one Phase have their far cells slid to the same place at every time
//	anti-test of: TestAnotherPhaseMovesTheCellsOutOfStepWithTheFirst
//	added: 2026-12-16
func TestTheSamePhaseMovesTheCellsInStep(t *testing.T) {
	first, second := burnPlume(true), burnPlume(true)
	for _, seconds := range burnTimes(40, .05) {
		if burnSlideOf(first, seconds, burnCells-1) !=
			burnSlideOf(second, seconds, burnCells-1) {
			t.Fatalf("one Phase slid a cell two ways at %vs", seconds)
		}
	}
}

// burnCarryTail is the share the tail's pattern may change by in the
// time it is carried from a place to its next, on the mean: the tail's
// puffs grow as they go, so more than the body's burnCarryMean. Picked
// by the plume work, 2026-12-16: a tenth.
const burnCarryTail = .1
