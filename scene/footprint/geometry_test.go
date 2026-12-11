package footprint_test

import (
	"math"
	"os"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/footprint"
)

// These fields belong to the independent authored YAML fixture.
type pinholeBook struct {
	Width, Height int
	Field         float64               `yaml:"field-deg"`
	PixelAspect   float64               `yaml:"pixel-aspect"`
	Near          float64               `yaml:"near-m"`
	Cases         map[string]pinholeRow `yaml:"cases"`
}

type pinholeRow struct {
	Point        [3]float64
	Displacement float64 `yaml:"displacement-m"`
	PixelAspect  float64 `yaml:"pixel-aspect"`
	Visible      bool
	Limited      bool
	Numerator    int64 `yaml:"squared-bound-numerator"`
	Denominator  int64 `yaml:"squared-bound-denominator"`
}

func readPinhole(t *testing.T) pinholeBook {
	t.Helper()
	const path = "testdata/pinhole-contract.yaml"
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var book pinholeBook
	if err := yamlfile.Read(path, raw, &book); err != nil {
		t.Fatal(err)
	}
	if len(book.Cases) != 7 {
		t.Fatal("the seven independent cases must all be present")
	}
	return book
}

func checkedView(t *testing.T, book pinholeBook,
	pixelAspect float64, eye maths.Subspace,
) footprint.Perspective {
	t.Helper()
	view, err := footprint.New(eye, measure.Radians(book.Field*math.Pi/180),
		book.Width, book.Height, pixelAspect, measure.Metres(book.Near))
	if err != nil {
		t.Fatal(err)
	}
	return view
}

func pointBox(point maths.Vec) maths.Box {
	return maths.Box{Min: point, Max: point}
}

func checkAssessment(t *testing.T, got footprint.Assessment, row pinholeRow) {
	t.Helper()
	if got.Visible != row.Visible || got.Limited != row.Limited {
		t.Fatalf("visibility/near limit %v, want %v/%v",
			got, row.Visible, row.Limited)
	}
	if row.Limited {
		if got.Pixels != math.MaxFloat64 {
			t.Fatal("the near-limited error was not retained", got)
		}
		return
	}
	checkPixelBound(t, got.Pixels, row)
}

func checkPixelBound(t *testing.T, pixels float64, row pinholeRow) {
	t.Helper()
	if row.Numerator == 0 {
		if pixels != 0 {
			t.Fatal("zero displacement or invisible geometry has an error", pixels)
		}
		return
	}
	// The YAML supplies rational arithmetic, not a production result.
	// One ULP below sqrt permits its conversion rounding; the upper
	// allowance detects a gross bound while admitting outward arithmetic.
	want := math.Sqrt(float64(row.Numerator) / float64(row.Denominator))
	if !(pixels >= math.Nextafter(want, 0) && pixels <= want*(1+1e-10)) {
		t.Fatalf("pixel bound %.17g, independent rational bound %.17g", pixels, want)
	}
}

// TestPinholeBoundsMatchIndependentRationalFixtures
//
//	tests: Perspective.Assess
//	behaviour: each of seven authored point cases has the visibility and pixel bound its rational arithmetic gives
//	added: 2026-11-09
func TestPinholeBoundsMatchIndependentRationalFixtures(t *testing.T) {
	book := readPinhole(t)
	for name, row := range book.Cases {
		t.Run(name, func(t *testing.T) {
			aspect := row.PixelAspect
			if aspect == 0 {
				aspect = book.PixelAspect
			}
			view := checkedView(t, book, aspect, maths.Local())
			point := maths.V(row.Point[0], row.Point[1], row.Point[2])
			got, err := view.Assess(pointBox(point),
				measure.Metres(row.Displacement))
			if err != nil {
				t.Fatal(err)
			}
			checkAssessment(t, got, row)
		})
	}
}

type planeCase struct {
	name         string
	point        maths.Vec
	displacement float64
	visible      bool
}

// The horizontal plane is x=+/-100 and vertical y=+/-50 at depth 100.
var planes = []planeCase{
	{"left", maths.V(-100, 0, -100), 0, true},
	{"right", maths.V(100, 0, -100), 0, true},
	{"top", maths.V(0, 50, -100), 0, true},
	{"bottom", maths.V(0, -50, -100), 0, true},
	{"near", maths.V(0, 0, -1), 0, true},
	{"past left", maths.V(-101, 0, -100), 0, false},
	{"past right", maths.V(101, 0, -100), 0, false},
	{"past top", maths.V(0, 51, -100), 0, false},
	{"past bottom", maths.V(0, -51, -100), 0, false},
	{"past near", maths.V(0, 0, -0.5), 0, false},
	{"behind", maths.V(0, 0, 100), 0, false},
	{"displacement reaches side", maths.V(101, 0, -100), 1, true},
}

// TestAllFiveFrustumPlanesRetainTheirBoundary
//
//	tests: Perspective.Assess
//	behaviour: a point on each of the five frustum planes is kept and a point just past it is culled
//	added: 2026-11-09
func TestAllFiveFrustumPlanesRetainTheirBoundary(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	for _, row := range planes {
		t.Run(row.name, func(t *testing.T) {
			got, err := view.Assess(pointBox(row.point),
				measure.Metres(row.displacement))
			if err != nil || got.Visible != row.visible {
				t.Fatalf("wrong plane decision: %v, %v", got, err)
			}
		})
	}
}

// TestAChangedPoseKeepsTheIndependentCentreBound
//
//	tests: Perspective.Assess
//	behaviour: a camera moved and turned east bounds a point 100 metres east as the centre case does
//	added: 2026-11-09
func TestAChangedPoseKeepsTheIndependentCentreBound(t *testing.T) {
	book := readPinhole(t)
	eye := maths.Subspace{Origin: maths.V(10, 20, 30), Scale: 1,
		Orientation: maths.Orientation{X: maths.V(0, 0, 1),
			Y: maths.V(0, 1, 0), Z: maths.V(-1, 0, 0)}}
	view := checkedView(t, book, 1, eye)
	east := pointBox(maths.V(110, 20, 30))
	// This camera looks east. The point is 100 metres east of its eye.
	got, err := view.Assess(east, measure.Metres(1))
	if err != nil {
		t.Fatal(err)
	}
	checkAssessment(t, got, book.Cases["centre"])
	west := pointBox(maths.V(-90, 20, 30))
	hidden, err := view.Assess(west, measure.Metres(0))
	if err != nil || hidden.Visible {
		t.Fatal("the same camera retained a point behind it", hidden, err)
	}
}

// TestInvalidFieldsAndPosesAreRefused
//
//	tests: New
//	behaviour: a field of nothing, a half turn or no number, and a bad scale or mirrored pose are refused
//	added: 2026-11-09
//
// Held in full: a field of nothing, a half turn or no number, and a pose
// scaled, not a number or mirrored, are refused.
func TestInvalidFieldsAndPosesAreRefused(t *testing.T) {
	for _, field := range []float64{0, math.Pi, math.NaN()} {
		if _, err := footprint.New(maths.Local(), measure.Radians(field),
			1000, 500, 1, measure.Metres(1)); err == nil {
			t.Fatal("accepted invalid field", field)
		}
	}
	for _, eye := range []maths.Subspace{{Scale: 2},
		{Origin: maths.V(math.NaN(), 0, 0)},
		{Orientation: maths.Orientation{X: maths.V(1, 0, 0),
			Y: maths.V(0, 1, 0), Z: maths.V(0, 0, -1)}}} {
		if _, err := footprint.New(eye, measure.Radians(math.Pi/2),
			1000, 500, 1, measure.Metres(1)); err == nil {
			t.Fatal("accepted invalid camera pose", eye)
		}
	}
}

// TestRasterAspectAndNearDistanceMustBeUsable
//
//	tests: New
//	behaviour: a raster with no size, or an aspect or near distance of nothing, no number or too large, is refused
//	added: 2026-11-09
//
// Held in full: a raster with no width or height, a pixel aspect or near
// distance of nothing or no number, or an aspect past a float is refused.
func TestRasterAspectAndNearDistanceMustBeUsable(t *testing.T) {
	for _, row := range []struct {
		width, height int
		aspect, near  float64
	}{{0, 500, 1, 1}, {1000, 0, 1, 1}, {1000, 500, 0, 1},
		{1000, 500, 1, 0}, {1000, 500, 1, math.NaN()},
		{1000, 500, math.MaxFloat64, 1}} {
		if _, err := footprint.New(maths.Local(),
			measure.Radians(math.Pi/2), row.width, row.height,
			row.aspect, measure.Metres(row.near)); err == nil {
			t.Fatal("accepted invalid raster or near distance", row)
		}
	}
}

// TestAPixelBoundBeyondAFloatIsLimitedNotLost
//
//	tests: Perspective.Assess
//	behaviour: a pixel bound too large for a float is visible and limited
//	added: 2026-12-10
func TestAPixelBoundBeyondAFloatIsLimitedNotLost(t *testing.T) {
	narrow, err := footprint.New(maths.Local(), measure.Radians(1e-295),
		1000, 500, 1, measure.Metres(1e-300))
	if err != nil {
		t.Fatal(err)
	}
	got, err := narrow.Assess(pointBox(maths.V(0, 0, -1)),
		measure.Metres(1-1e-14))
	if err != nil || !got.Visible || !got.Limited ||
		got.Pixels != math.MaxFloat64 {
		t.Errorf("got %v, %v, want visible and limited", got, err)
	}
}

// TestAModestDisplacementIsNotLimited
//
//	tests: Perspective.Assess
//	behaviour: a metre of displacement at 100 metres is not limited
//	anti-test of: TestAPixelBoundBeyondAFloatIsLimitedNotLost
//	added: 2026-12-10
func TestAModestDisplacementIsNotLimited(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	got, err := view.Assess(pointBox(maths.V(0, 0, -100)), measure.Metres(1))
	if err != nil || !got.Visible || got.Limited ||
		got.Pixels == math.MaxFloat64 {
		t.Errorf("a metre of displacement at 100 metres gave %v, %v", got, err)
	}
}

// TestUncheckedViewsAndInvalidBoundsCannotCull
//
//	tests: Perspective.Assess
//	behaviour: an unchecked view, a bad box and a negative or infinite displacement are refused, never culled
//	added: 2026-11-09
//
// Held in full: an unchecked view, an unordered or not-a-number box and a
// negative or infinite displacement are refused, never culled.
func TestUncheckedViewsAndInvalidBoundsCannotCull(t *testing.T) {
	box := pointBox(maths.V(0, 0, -100))
	unchecked := footprint.Perspective{}
	if _, err := unchecked.Assess(box, measure.Metres(0)); err == nil {
		t.Fatal("an unchecked view assessed geometry")
	}
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	for _, bad := range []maths.Box{{Min: maths.V(1, 0, 0)},
		{Max: maths.V(0, math.NaN(), 0)}} {
		if _, err := view.Assess(bad, measure.Metres(0)); err == nil {
			t.Fatal("accepted invalid bounds", bad)
		}
	}
	for _, bad := range []float64{-1, math.NaN(), math.Inf(1)} {
		if _, err := view.Assess(box, measure.Metres(bad)); err == nil {
			t.Fatal("accepted invalid displacement", bad)
		}
	}
}
