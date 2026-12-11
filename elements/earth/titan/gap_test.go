package titan

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/janearc/celestial/grissom/mesh"
	"github.com/slayer-engine/scrith/elements/earth/titan/mocks"
)

// The places and sizes the gap tests use.
const (
	// gapLon and gapLat are the place the gap tests ask about, in
	// degrees. picked: no corner of the mesh, and on land in the chart.
	gapLon, gapLat = 12.3, 4.5
	// gapDetail is detail no finer than the chart's samples, in metres.
	// picked: ten samples, so the whole walk is measured.
	gapDetail = 1000.0
	// gapFine is detail finer than the chart's samples, in metres.
	// picked: a hundred times finer, so the last depths are made.
	gapFine = 1.0
	// gapHole is how far round a centre the map has no height, in
	// metres. picked: smaller than the last triangle's edges at gapDetail.
	gapHole = 1.0
	// gapWide is a hole round the place asked, in metres. picked: wider
	// than the last triangle at gapDetail, which is under a kilometre.
	gapWide = 2000.0
	// gapAbsurd is a height no chart makes, in metres. picked.
	gapAbsurd = 1e6
)

// gaps is where a chart has holes in it: places within a radius of a centre
// where the map has no height, or has the height nought, or fails. It is
// only the data: provider makes the mocked map that answers by it.
type gaps struct {
	chart  *chart
	holes  []vector // centres of the holes
	radius float64  // metres round each centre
	zero   bool     // whether the holes answer nought instead of unknown
	absurd bool     // whether the holes answer gapAbsurd
	broken []vector // centres of places where Height fails
	fails  error    // what Height fails with there

	tally  sync.Mutex
	inside int // how many times Height was asked inside a hole
}

// provider is the chart with these holes in it, as a mocked map.
func (from *gaps) provider(t *testing.T) *mocks.MockProvider {
	t.Helper()
	return provide(t, from.chart.Source(), from.chart.Finest, from.height)
}

// near is whether a direction is within the radius of any centre.
func (from *gaps) near(at vector, centres []vector) bool {
	for _, centre := range centres {
		away := at.minus(centre)
		if away.dot(away) < from.radius*from.radius/(earth*earth) {
			return true
		}
	}
	return false
}

// height is what the map answers at a place: the chart's, but in a hole.
func (from *gaps) height(at mesh.Point) (float64, bool, error) {
	way := vectorOf(at)
	if from.near(way, from.broken) {
		return 0, false, from.fails
	}
	if from.near(way, from.holes) {
		from.tally.Lock()
		from.inside++
		from.tally.Unlock()
		return gapHeight(from)
	}
	return from.chart.Height(at)
}

// gapHeight is what a hole answers.
func gapHeight(from *gaps) (float64, bool, error) {
	switch {
	case from.zero:
		return 0, true, nil
	case from.absurd:
		return gapAbsurd, true, nil
	}
	return 0, false, nil
}

// asked is how many times the map was asked inside its holes.
func (from *gaps) asked() int {
	from.tally.Lock()
	defer from.tally.Unlock()
	return from.inside
}

// gapChart is the chart the gap tests lay holes in.
func gapChart() *chart { return &chart{finest: 100, relief: 300, share: 0.6} }

// lastTriangle is the three corners the walk to a place ends on, as At
// walks it: the last measured triangle at gapDetail.
func lastTriangle(t *testing.T, world *Ground, at *mesh.Point,
	detail float64) [corners]corner {
	t.Helper()
	toward := vectorOf(*at)
	cell, err := mesh.Locate(at, none)
	if err != nil {
		t.Fatal(err)
	}
	first, second, third := cell.Corners()
	nameA, nameB, nameC := cell.CornerNames()
	var shape [corners]corner
	for i, each := range []mesh.Point{first, second, third} {
		shape[i], err = world.read(vectorOf(each),
			[]uint64{nameA, nameB, nameC}[i])
		if err != nil {
			t.Fatal(err)
		}
	}
	for depth := range world.depth(detail) {
		shape, err = world.step(shape, toward, depth+1)
		if err != nil {
			t.Fatal(err)
		}
	}
	return shape
}

// faceCorners is the directions to the corners of the face a place is in.
func faceCorners(t *testing.T, at *mesh.Point) []vector {
	t.Helper()
	var ways []vector
	for _, each := range cellCorners(t, at) {
		ways = append(ways, vectorOf(each))
	}
	return ways
}

// TestAHoleFarFromThePlaceChangesNothing
//
//	tests: Ground.At
//	behaviour: a hole at a far corner of the walk leaves the sample as it was
//	added: 2026-11-18
func TestAHoleFarFromThePlaceChangesNothing(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	for _, detail := range []float64{gapDetail, gapFine} {
		whole := ground(t, gapChart(), 1)
		from := &gaps{chart: gapChart(), holes: faceCorners(t, at),
			radius: gapHole}
		holed := ground(t, from.provider(t), 1)
		want, err := whole.At(at, detail)
		if err != nil {
			t.Fatal(err)
		}
		got, err := holed.At(at, detail)
		if err != nil {
			t.Fatalf("at %v m of detail: %v", detail, err)
		}
		if from.asked() == 0 {
			t.Fatalf("the walk never reached the hole")
		}
		if *got != *want {
			t.Errorf("at %v m of detail the holed map gives %+v, the "+
				"whole one %+v", detail, *got, *want)
		}
	}
}

// TestAFarHoleIsNeverCountedOrFilled
//
//	tests: Ground.At
//	behaviour: a far hole's would-be height moves nothing and is not measured
//	anti-test of: TestAHoleFarFromThePlaceChangesNothing
//	added: 2026-11-18
func TestAFarHoleIsNeverCountedOrFilled(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	for _, detail := range []float64{gapDetail, gapFine} {
		whole := ground(t, gapChart(), 1)
		from := &gaps{chart: gapChart(), holes: faceCorners(t, at),
			radius: gapHole, absurd: true}
		want, _ := whole.At(at, detail)
		got, err := ground(t, from.provider(t), 1).At(at, detail)
		if err != nil {
			t.Fatal(err)
		}
		if got.Height() != want.Height() || got.Made() != want.Made() ||
			got.Kind() != want.Kind() {
			t.Errorf("at %v m a far corner's height of %v m moved the "+
				"ground", detail, gapAbsurd)
		}
		if (detail == gapDetail) != (got.Kind() == measured) {
			t.Errorf("at %v m of detail the ground is %v", detail,
				got.Kind())
		}
	}
}

// TestAHoleBesideThePlaceRefuses
//
//	tests: Ground.At
//	behaviour: a hole at a corner of the last triangle refuses, naming it
//	added: 2026-11-18
func TestAHoleBesideThePlaceRefuses(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	chartGround := ground(t, gapChart(), 1)
	last := lastTriangle(t, chartGround, at, gapDetail)
	for i, each := range last {
		from := &gaps{chart: gapChart(), holes: []vector{each.at},
			radius: gapHole}
		_, err := ground(t, from.provider(t), 1).At(at, gapDetail)
		if !errors.Is(err, errRefused) {
			t.Fatalf("corner %d unknown: %v", i, err)
		}
		here := each.at.point()
		named := fmt.Sprintf("%.6f, %.6f", here.Lon(), here.Lat())
		if !strings.Contains(err.Error(), named) ||
			!strings.Contains(err.Error(), "beside the place") {
			t.Errorf("corner %d: %q does not name %s", i, err, named)
		}
	}
}

// TestAKnownNoughtBesideThePlaceIsNotAHole
//
//	tests: Ground.At
//	behaviour: a corner of height nought is a height, and the place is taken
//	anti-test of: TestAHoleBesideThePlaceRefuses
//	added: 2026-11-18
func TestAKnownNoughtBesideThePlaceIsNotAHole(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	chartGround := ground(t, gapChart(), 1)
	last := lastTriangle(t, chartGround, at, gapDetail)
	from := &gaps{chart: gapChart(), holes: []vector{last[0].at},
		radius: gapHole, zero: true}
	got, err := ground(t, from.provider(t), 1).At(at, gapDetail)
	if err != nil {
		t.Fatalf("a corner of nought was refused: %v", err)
	}
	if from.asked() == 0 || got.Kind() != measured {
		t.Errorf("the nought corner was not read, or not measured")
	}
}

// TestAHoleAtThePlaceRefuses
//
//	tests: Ground.At
//	behaviour: a hole at the place asked, at the map's detail, is refused
//	added: 2026-11-18
func TestAHoleAtThePlaceRefuses(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	from := &gaps{chart: gapChart(), holes: []vector{vectorOf(*at)},
		radius: gapWide}
	_, err := ground(t, from.provider(t), 1).At(at, gapDetail)
	if !errors.Is(err, errRefused) {
		t.Errorf("a place the map has no height for: %v", err)
	}
}

// TestThePlaceWithoutItsHoleIsNotRefused
//
//	tests: Ground.At
//	behaviour: the same place with no hole in the map is not refused
//	anti-test of: TestAHoleAtThePlaceRefuses
//	added: 2026-11-18
func TestThePlaceWithoutItsHoleIsNotRefused(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	if _, err := ground(t, gapChart(), 1).At(at, gapDetail); err != nil {
		t.Errorf("a place the map has a height for: %v", err)
	}
}

// TestAnUnknownCornerIsKeptAsUnknown
//
//	tests: Ground.read
//	behaviour: a second walk through a hole does not ask the map again
//	added: 2026-11-18
func TestAnUnknownCornerIsKeptAsUnknown(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	chartGround := ground(t, gapChart(), 1)
	last := lastTriangle(t, chartGround, at, gapDetail)
	from := &gaps{chart: gapChart(), holes: []vector{last[1].at},
		radius: gapHole}
	world := ground(t, from.provider(t), 1)
	if _, err := world.At(at, gapDetail); !errors.Is(err, errRefused) {
		t.Fatalf("the first walk: %v", err)
	}
	first := from.asked()
	if first == 0 {
		t.Fatalf("the map was never asked about the hole")
	}
	if _, err := world.At(at, gapDetail); !errors.Is(err, errRefused) {
		t.Fatalf("the second walk: %v", err)
	}
	if from.asked() != first {
		t.Errorf("the map was asked about the hole %d more times",
			from.asked()-first)
	}
}

// TestAnUnknownCornerIsNotNought
//
//	tests: Ground.read
//	behaviour: a kept unknown corner stays unknown, a known one is not
//	anti-test of: TestAnUnknownCornerIsKeptAsUnknown
//	added: 2026-11-18
func TestAnUnknownCornerIsNotNought(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	chartGround := ground(t, gapChart(), 1)
	last := lastTriangle(t, chartGround, at, gapDetail)
	holed := &gaps{chart: gapChart(), holes: []vector{last[1].at},
		radius: gapHole}
	world := ground(t, holed.provider(t), 1)
	kept, err := world.read(last[1].at, last[1].name)
	if err != nil {
		t.Fatal(err)
	}
	if !kept.unknown || kept.missing() == nil {
		t.Errorf("a kept corner the map has no height at is %+v", kept)
	}
	known, err := ground(t, gapChart(), 1).read(last[1].at, last[1].name)
	if err != nil || known.unknown || known.missing() != nil {
		t.Errorf("a corner the map has a height at is unknown: %v", err)
	}
}

// TestAnErrorFromTheMapPassesThrough
//
//	tests: Ground.At
//	behaviour: a map's error passes through unchanged and is no refusal
//	added: 2026-11-18
func TestAnErrorFromTheMapPassesThrough(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	broken := errors.New("the map's file is gone")
	from := &gaps{chart: gapChart(), broken: faceCorners(t, at)[:1],
		radius: gapHole, fails: broken}
	_, err := ground(t, from.provider(t), 1).At(at, gapDetail)
	if err != broken {
		t.Errorf("an error from the map came back as %v", err)
	}
	if errors.Is(err, errRefused) {
		t.Errorf("an error from the map was called a refusal")
	}
}

// TestAMapWithNothingBrokenGivesNoError
//
//	tests: Ground.At
//	behaviour: a map with nothing broken gives no error at all
//	anti-test of: TestAnErrorFromTheMapPassesThrough
//	added: 2026-11-18
func TestAMapWithNothingBrokenGivesNoError(t *testing.T) {
	at := spot(t, gapLon, gapLat)
	from := &gaps{chart: gapChart(), radius: gapHole,
		fails: errors.New("never asked")}
	if _, err := ground(t, from.provider(t), 1).At(at, gapDetail); err != nil {
		t.Errorf("a map with nothing broken: %v", err)
	}
}
