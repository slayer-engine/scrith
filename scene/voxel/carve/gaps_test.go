package carve

import (
	"bytes"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// plainSpec is a spec of one filled box, in a block four cubes each way.
const plainSpec = `dims: [4, 4, 4]
palette: {1: [120, 40, 20], 2: [20, 140, 80]}
ops:
  - fill: {box: {min: [1, 1, 1], max: [3, 3, 3]}, paint: 1}
`

// readSpec is the spec a document says, failing the test where it is
// refused.
func readSpec(t *testing.T, document string) Spec {
	t.Helper()
	spec, err := Read([]byte(document))
	if err != nil {
		t.Fatal(err)
	}
	return spec
}

// goodLoft is a loft of two sections along y that checks.
func goodLoft() Loft {
	return Loft{Axis: "y", Sections: [][]float64{
		{0, 0, 0, 2, 2, 1, 1},
		{2, 0, 0, 3, 3, 1, 1},
	}}
}

// boundedLoft is a loft of three sections along an axis, whose widths,
// rises and falls are at most 5, 5 and 2.
func boundedLoft(axis string) Loft {
	return Loft{Axis: axis, Sections: [][]float64{
		{0, 0, 0, 2, 2, 1, 1},
		{2, 0, 0, 3, 3, 1, 1},
		{7, 0, 0, 5, 5, 2, 1},
	}}
}

// TestBytesCarvesAndEncodesASpec
//
//	tests: Bytes
//	behaviour: a spec's bytes are a vox file that begins with its magic and holds the carved cubes
//	added: 2026-12-10
func TestBytesCarvesAndEncodesASpec(t *testing.T) {
	data, file, err := Bytes([]byte(plainSpec))
	if err != nil || !bytes.HasPrefix(data, []byte("VOX ")) ||
		len(file.Models) != 1 || len(file.Models[0].Voxels) != 8 {
		t.Errorf("bytes gave %d bytes, %d models, %v; want a vox file of 8 cubes",
			len(data), len(file.Models), err)
	}
}

// TestBytesRefusesAThingThatIsNotASpec
//
//	tests: Bytes
//	behaviour: a document that is not a spec gives no bytes and an error
//	anti-test of: TestBytesCarvesAndEncodesASpec
//	added: 2026-12-10
func TestBytesRefusesAThingThatIsNotASpec(t *testing.T) {
	data, _, err := Bytes([]byte("dims: nope\n"))
	if err == nil || data != nil {
		t.Errorf("a bad document gave %d bytes and %v", len(data), err)
	}
}

// TestAGridIsSizedByItsPitch
//
//	tests: Spec.GridSize, Spec.Sample
//	behaviour: the grid has the block's dimensions over the pitch, and the sample fills the cubes the block holds
//	added: 2026-12-10
func TestAGridIsSizedByItsPitch(t *testing.T) {
	spec := readSpec(t, plainSpec)
	for pitch, want := range map[float64][3]int{1: {4, 4, 4}, 0.5: {8, 8, 8}} {
		if got, err := spec.GridSize(pitch); err != nil || got != want {
			t.Errorf("pitch %g gave %v, %v; want %v", pitch, got, err, want)
		}
	}
	grid, err := spec.Sample(1, 0.1)
	if err != nil || grid.At(1, 1, 1) == 0 || grid.At(0, 0, 0) != 0 {
		t.Errorf("the sample missed the filled cube or filled the empty: %v", err)
	}
}

// TestAGridIsRefusedForTheWrongDimsPitchOrSize
//
//	tests: Spec.GridSize, Spec.Sample
//	behaviour: a spec of two dims, a pitch that is not positive and finite, or a size of nought makes no grid
//	anti-test of: TestAGridIsSizedByItsPitch
//	added: 2026-12-10
func TestAGridIsRefusedForTheWrongDimsPitchOrSize(t *testing.T) {
	if _, err := (Spec{Dims: []Whole{4, 4}}).GridSize(1); err == nil {
		t.Error("a spec of two dims made a grid")
	}
	spec := readSpec(t, plainSpec)
	for _, pitch := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := spec.GridSize(pitch); err == nil {
			t.Errorf("pitch %g made a grid size", pitch)
		}
		if _, err := spec.Sample(pitch, 0.1); err == nil {
			t.Errorf("pitch %g made a sample", pitch)
		}
	}
	if _, err := spec.Sample(1, 0); err == nil {
		t.Error("a size of nought made a sample")
	}
}

// TestASurfaceIsRefusedForABadSpecPitchOrSize
//
//	tests: Spec.Surface
//	behaviour: a spec that does not check, a pitch of nought or a cell size of nought makes no surface
//	anti-test of: TestRecipeSurfacesCombineCurvedAndConvexGeometry
//	added: 2026-12-10
func TestASurfaceIsRefusedForABadSpecPitchOrSize(t *testing.T) {
	if _, _, err := (Spec{}).Surface(1, 1, 0); err == nil {
		t.Error("a spec of nothing made a surface")
	}
	spec := readSpec(t, plainSpec)
	if _, _, err := spec.Surface(0, 1, 0); err == nil {
		t.Error("a pitch of nought made a surface")
	}
	if _, _, err := spec.Surface(1, 0, 0); err == nil {
		t.Error("a cell size of nought made a surface")
	}
}

// bandedNoisySpec is a box with noise on its surface and a band of a
// second paint under the height of two cubes.
const bandedNoisySpec = `dims: [10, 10, 10]
palette: {1: [120, 40, 20], 2: [20, 140, 80]}
ops:
  - fill:
      box: {min: [1, 1, 1], max: [9, 9, 9]}
      noise: {seed: 1, scale: 3, amount: 0.3, octaves: 1}
      paint: 1
bands: [{below: 2, paint: 2}]
`

// TestABandPaintsTheLowSurfaceOfARecipeField
//
//	tests: Spec.Surface
//	behaviour: a noisy fill with a band under two cubes gives a surface of its own paint and one of the band's
//	added: 2026-12-10
func TestABandPaintsTheLowSurfaceOfARecipeField(t *testing.T) {
	_, parts, err := readSpec(t, bandedNoisySpec).Surface(1, 1, 0.2)
	if err != nil || len(parts) != 2 || parts[0].Paint != 1 || parts[1].Paint != 2 {
		t.Errorf("surface gave %d parts, %v; want paints 1 and 2", len(parts), err)
	}
}

// TestARecipeFieldWithNoBandsKeepsItsOwnPaint
//
//	tests: Spec.Surface
//	behaviour: the same noisy fill with no band is of its own paint alone
//	anti-test of: TestABandPaintsTheLowSurfaceOfARecipeField
//	added: 2026-12-10
func TestARecipeFieldWithNoBandsKeepsItsOwnPaint(t *testing.T) {
	unbanded := bytes.Replace([]byte(bandedNoisySpec),
		[]byte("bands: [{below: 2, paint: 2}]\n"), nil, 1)
	_, parts, err := readSpec(t, string(unbanded)).Surface(1, 1, 0.2)
	if err != nil || len(parts) != 1 || parts[0].Paint != 1 {
		t.Errorf("surface gave %d parts, %v; want one of paint 1", len(parts), err)
	}
}

// TestALevelSetIsNegativeInsideAndPositiveOutside
//
//	tests: Spec.LevelSet
//	behaviour: the level set of a filled box is below nought inside, above outside, bounded by the block
//	added: 2026-12-10
func TestALevelSetIsNegativeInsideAndPositiveOutside(t *testing.T) {
	const size = 0.5
	field, bounds, err := readSpec(t, plainSpec).LevelSet(size)
	if err != nil {
		t.Fatal(err)
	}
	if bounds.Min != maths.V(-1, -1, -1) || bounds.Max != maths.V(1, 1, 1) {
		t.Errorf("bounds %v to %v; want a metre either way", bounds.Min, bounds.Max)
	}
	inside, paint := field(maths.V(0, 0, 0))
	outside, _ := field(maths.V(1, 0, 0))
	if math.Abs(inside+0.5) > 1e-9 || paint != 1 || math.Abs(outside-0.5) > 1e-9 {
		t.Errorf("inside %g paint %d, outside %g; want -0.5, 1 and 0.5", inside,
			paint, outside)
	}
}

// TestALevelSetIsRefusedForASpecThatCannotMakeOne
//
//	tests: Spec.LevelSet
//	behaviour: a spec with keep, a size not positive and finite, or a spec that fails its check gives none
//	anti-test of: TestALevelSetIsNegativeInsideAndPositiveOutside
//	added: 2026-12-10
func TestALevelSetIsRefusedForASpecThatCannotMakeOne(t *testing.T) {
	kept := readSpec(t, plainSpec+"keep: grounded\n")
	if _, _, err := kept.LevelSet(0.5); err == nil {
		t.Error("a spec with keep made a level set")
	}
	plain := readSpec(t, plainSpec)
	for _, size := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, _, err := plain.LevelSet(size); err == nil {
			t.Errorf("size %g made a level set", size)
		}
	}
	if _, _, err := (Spec{}).LevelSet(0.5); err == nil {
		t.Error("a spec of nothing made a level set")
	}
}

// TestALoftOfTheWrongShapeIsRefused
//
//	tests: Loft.check
//	behaviour: a loft with a bad axis, wrong section count, short row, or an out of range value is refused
//	anti-test of: TestLoftKeepsStationsAndContinuousTangent
//	added: 2026-12-10
func TestALoftOfTheWrongShapeIsRefused(t *testing.T) {
	if err := goodLoft().check(); err != nil {
		t.Fatalf("the good loft: %v", err)
	}
	many := goodLoft()
	many.Sections = nil
	for station := range mostLoftStations + 1 {
		many.Sections = append(many.Sections,
			[]float64{float64(station), 0, 0, 2, 2, 1, 1})
	}
	for name, change := range map[string]func(*Loft){
		"an axis of w":                func(l *Loft) { l.Axis = "w" },
		"one section":                 func(l *Loft) { l.Sections = l.Sections[:1] },
		"a row of six":                func(l *Loft) { l.Sections[1] = l.Sections[1][:6] },
		"a coordinate past a million": func(l *Loft) { l.Sections[1][1] = 2e6 },
		"a width of nought":           func(l *Loft) { l.Sections[1][3] = 0 },
		"a shoulder of nought":        func(l *Loft) { l.Sections[1][6] = 0 },
		"a shoulder past one":         func(l *Loft) { l.Sections[1][6] = 1.5 },
	} {
		loft := goodLoft()
		change(&loft)
		if loft.check() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if many.check() == nil {
		t.Error("sixty-five sections were accepted")
	}
}

// TestALoftsBoundsFollowItsAxis
//
//	tests: loftSolid.bounds
//	behaviour: a loft's bounds run along its axis over its stations, and across it by the widest centre and size
//	added: 2026-12-10
func TestALoftsBoundsFollowItsAxis(t *testing.T) {
	for axis, want := range map[string][2]maths.Vec{
		"x": {maths.V(0, -5, -2), maths.V(7, 5, 5)},
		"y": {maths.V(-5, 0, -2), maths.V(5, 7, 5)},
		"z": {maths.V(-5, -2, 0), maths.V(5, 5, 7)},
	} {
		low, high := boundedLoft(axis).solid().bounds()
		if low != want[0] || high != want[1] {
			t.Errorf("along %s: %v to %v; want %v to %v", axis, low, high,
				want[0], want[1])
		}
	}
}

// TestAPointJustOutsideALoftsBoundsIsOutsideTheLoft
//
//	tests: loftSolid.bounds, loftSolid.distance
//	behaviour: a point half a cube past any face of the bounds is outside the loft
//	anti-test of: TestALoftsBoundsFollowItsAxis
//	added: 2026-12-10
func TestAPointJustOutsideALoftsBoundsIsOutsideTheLoft(t *testing.T) {
	solid := boundedLoft("y").solid()
	low, high := solid.bounds()
	centre := low.Add(high).Scale(0.5)
	for axis := range 3 {
		for _, edge := range []struct {
			name  string
			value float64
		}{{"low", -0.5}, {"high", 0.5}} {
			point := [3]float64{centre.X, centre.Y, centre.Z}
			limit := [3]float64{low.X, low.Y, low.Z}
			if edge.name == "high" {
				limit = [3]float64{high.X, high.Y, high.Z}
			}
			point[axis] = limit[axis] + edge.value
			if got := solid.distance(maths.V(point[0], point[1], point[2])); !(got > 0) {
				t.Errorf("a point past the %s face of axis %d is %g from the loft",
					edge.name, axis, got)
			}
		}
	}
}
