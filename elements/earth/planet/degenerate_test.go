package planet

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/planet/mocks"
	"github.com/slayer-engine/scrith/maths"
)

// newStillFlow is a mock flow of no weather: its air came from where it
// is, with no spin and no age.
func newStillFlow(t *testing.T) Flow {
	t.Helper()
	flow := mocks.NewMockFlow(gomock.NewController(t))
	flow.EXPECT().At(gomock.Any(), gomock.Any()).DoAndReturn(
		func(latitude, _ float64) (origin, spin, age float64) {
			return latitude, nothing, nothing
		}).AnyTimes()
	return flow
}

// newGridStub is a mock grid flow that says it has across by rows cells
// and holds length numbers in each of its fields, with no weather and no
// wall.
func newGridStub(t *testing.T, across, rows, length int) GridFlow {
	t.Helper()
	grid := mocks.NewMockGridFlow(gomock.NewController(t))
	grid.EXPECT().At(gomock.Any(), gomock.Any()).Return(
		float64(nothing), float64(nothing), float64(nothing)).AnyTimes()
	grid.EXPECT().Cells().Return(across, rows).AnyTimes()
	grid.EXPECT().Wall().Return(float64(nothing)).AnyTimes()
	grid.EXPECT().Fields().DoAndReturn(
		func() (origin, spin, age []float64) {
			return make([]float64, length), make([]float64, length),
				make([]float64, length)
		}).AnyTimes()
	return grid
}

// degenerateRing is the ring the degenerate-input tests make.
func degenerateRing(t *testing.T) Ring {
	t.Helper()
	ring, err := NewRing(picked(t, "degenerate-ring-inner"),
		picked(t, "degenerate-ring-outer"), picked(t, "degenerate-ring-depth"),
		picked(t, "degenerate-ring-albedo"), picked(t, "degenerate-ring-lean"))
	if err != nil {
		t.Fatal(err)
	}
	return ring
}

// methaneRowText is a row of the methane table: a wavelength twice, a
// coefficient as written, and the wavelength again for the albedo.
func methaneRowText(vacuum float64, coefficient string) string {
	return fmt.Sprintf("%g %g %s %g\n", vacuum, vacuum, coefficient, vacuum)
}

// absorbingOf is the absorption MethaneAbsorbing makes of a table of the one
// row, or why it refuses it.
func absorbingOf(vacuum float64,
	coefficient string) (func(nm float64) float64, error) {
	row := methaneRowText(vacuum, coefficient)
	return MethaneAbsorbing(strings.NewReader(row))
}

// TestAMethaneRowThatMakesNoSenseIsRefusedByName
//
//	tests: MethaneAbsorbing
//	behaviour: a row of no number, endless or below zero is refused, by name
//	anti-test of: TestAMethaneRowOfSenseIsTaken
//	added: 2026-11-20
func TestAMethaneRowThatMakesNoSenseIsRefusedByName(t *testing.T) {
	vacuum := picked(t, "methane-test-vacuum")
	for _, bad := range []string{"NaN", "+Inf", "-Inf",
		fmt.Sprint(picked(t, "methane-test-negative"))} {
		_, err := absorbingOf(vacuum, bad)
		if err == nil {
			t.Fatalf("a coefficient of %s was taken", bad)
		}
		if !strings.Contains(err.Error(), fmt.Sprintf("%g", vacuum)) {
			t.Fatalf("the refusal %q does not name the row's wavelength",
				err)
		}
	}
}

// TestAMethaneRowOfSenseIsTaken
//
//	tests: MethaneAbsorbing
//	behaviour: a row of zero or more is taken, read back over the amagat
//	anti-test of: TestAMethaneRowThatMakesNoSenseIsRefusedByName
//	added: 2026-11-20
func TestAMethaneRowOfSenseIsTaken(t *testing.T) {
	vacuum := picked(t, "methane-test-vacuum")
	coefficient := picked(t, "methane-test-coefficient")
	absorbing, err := absorbingOf(vacuum, fmt.Sprint(coefficient))
	if err != nil {
		t.Fatal(err)
	}
	if got, want := absorbing(vacuum), coefficient/kilometreAmagat; got != want {
		t.Fatalf("absorption %g, want %g", got, want)
	}
	none, err := absorbingOf(vacuum, fmt.Sprint(nothing))
	if err != nil {
		t.Fatal(err)
	}
	if got := none(vacuum); got != nothing {
		t.Fatalf("a row of no coefficient absorbs %g", got)
	}
}

// TestAGasWithNoCrossSectionIsRefused
//
//	tests: NewGas
//	behaviour: a gas with no cross-section is refused when it is made
//	added: 2026-11-20
func TestAGasWithNoCrossSectionIsRefused(t *testing.T) {
	molar := picked(t, "degenerate-molar")
	if _, err := NewGas("bare", nil, molar); err == nil {
		t.Fatal("a gas with no cross-section was made")
	}
	if _, err := NewGas("flat", flatSection, molar); err != nil {
		t.Fatal(err)
	}
}

// flatSection is a cross-section of no size at every wavelength.
func flatSection(float64) float64 { return nothing }

// TestPhosphorsOfMoreThanTheWholeAreRefused
//
//	tests: Ring.Glowing
//	behaviour: phosphors above the ring's whole mass are refused
//	added: 2026-11-20
func TestPhosphorsOfMoreThanTheWholeAreRefused(t *testing.T) {
	ring := degenerateRing(t)
	large := picked(t, "glow-share-large")
	if _, err := ring.Glowing(map[string]float64{"zns-ag": large,
		"csi-tl": large}); err == nil {
		t.Fatal("phosphors by more than the whole of the mass were taken")
	}
	share := picked(t, "glow-share-half")
	glowing, err := ring.Glowing(map[string]float64{"zns-ag": share,
		"csi-tl": share})
	if err != nil {
		t.Fatal(err)
	}
	want := share*phosphors["zns-ag"].yield + share*phosphors["csi-tl"].yield
	if glowing.glow.yield != want {
		t.Fatalf("yield %g, want %g", glowing.glow.yield, want)
	}
}

// TestMoonletsBeyondTheMostOrEndlessAreRefused
//
//	tests: Ring.Cleared
//	behaviour: more moonlets than a ring may hold, or endless ones, are refused
//	added: 2026-11-20
func TestMoonletsBeyondTheMostOrEndlessAreRefused(t *testing.T) {
	ring := degenerateRing(t)
	seed := pickedSeed(t, "degenerate-seed")
	smallest := picked(t, "degenerate-moonlet-smallest")
	largest := picked(t, "degenerate-moonlet-largest")
	slope := picked(t, "degenerate-moonlet-slope")
	opens := picked(t, "degenerate-moonlet-opens")
	mass := picked(t, "degenerate-planet-mass")
	forever := math.Inf(whole)
	if _, err := ring.Cleared(seed, mostMoonlets+adjacent, smallest, largest,
		slope, opens, mass); err == nil {
		t.Fatal("more moonlets than a ring may hold were taken")
	}
	if _, err := ring.Cleared(seed, pickedInt(t, "degenerate-moonlet-count"),
		smallest, forever, slope, opens, mass); err == nil {
		t.Fatal("moonlets of an endless size were taken")
	}
	if _, err := ring.Cleared(seed, pickedInt(t, "degenerate-moonlet-count"),
		smallest, largest, forever, opens, mass); err == nil {
		t.Fatal("moonlets of an endless slope were taken")
	}
	if _, err := ring.Cleared(seed, pickedInt(t, "degenerate-moonlet-count"),
		smallest, largest, slope, opens, forever); err == nil {
		t.Fatal("moonlets about an endless mass were taken")
	}
	for _, count := range []int{mostMoonlets,
		pickedInt(t, "degenerate-moonlet-count")} {
		made, err := ring.Cleared(seed, count, smallest, largest, slope,
			opens, mass)
		if err != nil {
			t.Fatalf("%d moonlets: %v", count, err)
		}
		if len(made.moonlets) != count {
			t.Fatalf("%d moonlets made %d", count, len(made.moonlets))
		}
	}
}

// TestGrainsOfEndlessSizeAreRefused
//
//	tests: Ring.Grained
//	behaviour: grains of an endless size, slope or shear are refused
//	added: 2026-11-20
func TestGrainsOfEndlessSizeAreRefused(t *testing.T) {
	ring := degenerateRing(t)
	seed := pickedSeed(t, "degenerate-seed")
	smallest := picked(t, "degenerate-grain-smallest")
	largest := picked(t, "degenerate-grain-largest")
	slope := picked(t, "degenerate-grain-slope")
	shear := picked(t, "degenerate-grain-shear")
	clumping := picked(t, "degenerate-grain-clumping")
	forever := math.Inf(whole)
	if _, err := ring.Grained("smooth", seed, smallest, forever, slope, shear,
		clumping); err == nil {
		t.Fatal("grains of an endless size were taken")
	}
	if _, err := ring.Grained("smooth", seed, smallest, largest, forever,
		shear, clumping); err == nil {
		t.Fatal("grains of an endless slope were taken")
	}
	if _, err := ring.Grained("smooth", seed, smallest, largest, slope,
		forever, clumping); err == nil {
		t.Fatal("grains of an endless shear were taken")
	}
	if _, err := ring.Grained("smooth", seed, smallest, largest, slope, shear,
		clumping); err != nil {
		t.Fatal(err)
	}
}

// TestAirOfNoAgeIsFreshAndOfEndlessAgeIsFull
//
//	tests: Face.cookedBy
//	behaviour: air of no age is fresh, of endless age at the last rung
//	added: 2026-11-20
func TestAirOfNoAgeIsFreshAndOfEndlessAgeIsFull(t *testing.T) {
	face := &Face{cooking: picked(t, "degenerate-cooking")}
	for _, age := range []float64{math.NaN(), -picked(t, "degenerate-age"),
		nothing} {
		if rung, toward := face.cookedBy(age); rung != nothing ||
			toward != nothing {
			t.Fatalf("air of age %g is at rung %d, %g toward the next", age,
				rung, toward)
		}
	}
	rung, toward := face.cookedBy(math.Inf(whole))
	if rung != rungs-double || toward != whole {
		t.Fatalf("endless air is at rung %d, %g toward the next", rung,
			toward)
	}
	rung, toward = face.cookedBy(picked(t, "degenerate-age"))
	if rung < nothing || rung > rungs-double || !(toward >= nothing &&
		toward < whole) {
		t.Fatalf("air cooked part way is at rung %d, %g toward the next",
			rung, toward)
	}
}

// TestAChartOfNoGridIsNotMade
//
//	tests: NewChart
//	behaviour: no chart of a cell that is no number, endless or too fine
//	added: 2026-11-20
func TestAChartOfNoGridIsNotMade(t *testing.T) {
	face := &Face{flow: newStillFlow(t)}
	radius := picked(t, "degenerate-chart-radius")
	for name, cell := range map[string]float64{
		"not a number": math.NaN(), "endless": math.Inf(whole),
		"too fine": circle / float64(mostChartAcross+double*adjacent)} {
		if chart, ok := NewChart(face, radius, cell); ok || chart != nil {
			t.Fatalf("a chart of a cell that is %s was made", name)
		}
	}
	fine := circle / float64(mostChartAcross/double)
	for _, cell := range []float64{fine, picked(t, "degenerate-chart-cell")} {
		if chart, ok := NewChart(face, radius, cell); !ok || chart == nil {
			t.Fatalf("no chart of a cell of %g", cell)
		}
	}
}

// TestAChartAskedAtTheMiddleAsksTheFace
//
//	tests: Chart.Within
//	behaviour: at the middle of the body a chart asks the face and paints nothing
//	added: 2026-11-20
func TestAChartAskedAtTheMiddleAsksTheFace(t *testing.T) {
	face, radius := chartFace(t)
	chart, ok := NewChart(face, radius, picked(t, "degenerate-chart-cell"))
	if !ok {
		t.Fatal("no chart")
	}
	middle := maths.V(nothing, nothing, nothing)
	if got := chart.Within(middle, nothing); got != noLight {
		t.Fatalf("light %v at the middle of the body", got)
	}
	if painted, _ := chart.tilesPainted(); painted != nothing {
		t.Fatalf("the middle of the body painted %d tiles", painted)
	}
	point := face.ways.toward(picked(t, "chart-paint-down"),
		picked(t, "chart-paint-along")).Scale(radius)
	chart.Within(point, nothing)
	if painted, _ := chart.tilesPainted(); painted != single {
		t.Fatalf("a point of the surface painted %d tiles", painted)
	}
}

// TestAGridThatHoldsLessThanItSaysIsNotLaid
//
//	tests: gridHolds
//	behaviour: a grid short of its cells, or with none, cannot be laid out
//	added: 2026-11-20
func TestAGridThatHoldsLessThanItSaysIsNotLaid(t *testing.T) {
	cells := pickedInt(t, "degenerate-grid-cells")
	fair := newGridStub(t, cells, cells, cells*cells)
	if !gridHolds(fair) {
		t.Fatal("a grid of the size it says was refused")
	}
	short := newGridStub(t, cells, cells, cells*cells-1)
	if gridHolds(short) {
		t.Fatal("a grid with a field short of a number was laid")
	}
	if gridHolds(newGridStub(t, cells, nothing, nothing)) {
		t.Fatal("a grid of no rows was laid")
	}
	if gridHolds(newGridStub(t, nothing, cells, nothing)) {
		t.Fatal("a grid of no cells round was laid")
	}
	oneRow := newGridStub(t, cells, adjacent, cells)
	if !gridHolds(oneRow) {
		t.Fatal("a grid of one row was refused")
	}
}

// stormsOf is the storms the degenerate-input tests make, with so many
// eddies.
func stormsOf(t *testing.T, eddies float64) (Storms, error) {
	t.Helper()
	return NewStorms(pickedSeed(t, "degenerate-seed"),
		picked(t, "degenerate-storm-turbulence"), eddies,
		picked(t, "degenerate-storm-stretch"),
		picked(t, "degenerate-storm-edge"),
		pickedInt(t, "degenerate-storm-folds"), nil)
}

// TestStormsOfEndlessSizeAreRefused
//
//	tests: NewStorms
//	behaviour: storms of endless eddies, stretch or edge are refused
//	added: 2026-11-20
func TestStormsOfEndlessSizeAreRefused(t *testing.T) {
	seed := pickedSeed(t, "degenerate-seed")
	turbulence := picked(t, "degenerate-storm-turbulence")
	eddies := picked(t, "degenerate-storm-eddies")
	stretch := picked(t, "degenerate-storm-stretch")
	edge := picked(t, "degenerate-storm-edge")
	folds := pickedInt(t, "degenerate-storm-folds")
	forever := math.Inf(whole)
	if _, err := NewStorms(seed, turbulence, forever, stretch, edge, folds,
		nil); err == nil {
		t.Fatal("storms of endless eddies were made")
	}
	if _, err := NewStorms(seed, turbulence, eddies, forever, edge, folds,
		nil); err == nil {
		t.Fatal("storms of an endless stretch were made")
	}
	if _, err := NewStorms(seed, turbulence, eddies, stretch, forever, folds,
		nil); err == nil {
		t.Fatal("storms of an endless edge were made")
	}
	if _, err := stormsOf(t, eddies); err != nil {
		t.Fatal(err)
	}
}

// TestASpotAtAnEndlessPlaceOrTurnIsRefused
//
//	tests: NewSpot
//	behaviour: a spot at an endless longitude, or turning endlessly, is refused
//	added: 2026-11-20
func TestASpotAtAnEndlessPlaceOrTurnIsRefused(t *testing.T) {
	latitude := picked(t, "degenerate-spot-latitude")
	longitude := picked(t, "degenerate-spot-longitude")
	radius := picked(t, "degenerate-spot-radius")
	turn := picked(t, "degenerate-spot-turn")
	forever := math.Inf(whole)
	if _, err := NewSpot(latitude, forever, radius, turn); err == nil {
		t.Fatal("a spot at an endless longitude was made")
	}
	if _, err := NewSpot(latitude, longitude, radius, -forever); err == nil {
		t.Fatal("a spot turning an endless way was made")
	}
	if _, err := NewSpot(latitude, longitude, radius, turn); err != nil {
		t.Fatal(err)
	}
}

// TestASwarmOfEndlessSlopeIsRefused
//
//	tests: Storms.Swarmed
//	behaviour: a swarm whose radii go by an endless slope is refused
//	added: 2026-11-20
func TestASwarmOfEndlessSlopeIsRefused(t *testing.T) {
	storms, err := stormsOf(t, picked(t, "degenerate-storm-eddies"))
	if err != nil {
		t.Fatal(err)
	}
	seed := pickedSeed(t, "degenerate-seed")
	count := pickedInt(t, "degenerate-swarm-count")
	smallest := picked(t, "degenerate-swarm-smallest")
	largest := picked(t, "degenerate-swarm-largest")
	forever := math.Inf(whole)
	if _, err := storms.Swarmed(seed, count, smallest, largest,
		forever); err == nil {
		t.Fatal("a swarm of an endless slope was made")
	}
	slope := picked(t, "degenerate-swarm-slope")
	made, err := storms.Swarmed(seed, count, smallest, largest, slope)
	if err != nil {
		t.Fatal(err)
	}
	if len(made.spots) != count {
		t.Fatalf("a swarm of %d spots holds %d", count, len(made.spots))
	}
}
