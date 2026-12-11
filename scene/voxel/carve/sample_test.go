package carve

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel/vox"
)

// TestVoxelResolutionMatchesTheAuthoredGrid
//
//	tests: Spec.Sample, Spec.Carve
//	behaviour: sampling at the authored pitch gives the vox grid, in its dimensions, size, paints and cubes
//	added: 2026-12-03
func TestVoxelResolutionMatchesTheAuthoredGrid(t *testing.T) {
	spec, err := Read([]byte(`
dims: [6, 5, 3]
palette: {1: [255, 10, 20], 2: [10, 90, 210]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [5, 4, 3]}, paint: 1}
  - carve: {box: {min: [2, 0, 1], max: [3, 5, 3]}}
bands: [{below: 1, paint: 2}]
keep: grounded
`))
	if err != nil {
		t.Fatal(err)
	}
	fixed := spec.Carve()
	want, err := vox.ToGrid(fixed.Models[0], fixed.Palette, 0.025)
	if err != nil {
		t.Fatal(err)
	}
	got, err := spec.Sample(1, 0.025)
	if err != nil {
		t.Fatal(err)
	}
	if got.Dims() != want.Dims() || got.Size() != want.Size() || got.Palette != want.Palette {
		t.Fatal("sampling at the authored pitch changed dimensions, size or paints")
	}
	for z := range 5 {
		for y := range 3 {
			for x := range 6 {
				if got.At(x, y, z) != want.At(x, y, z) {
					t.Fatalf("sample differs from VOX at %d, %d, %d", x, y, z)
				}
			}
		}
	}
}

// TestAFinerPitchIsNotTheAuthoredGrid
//
//	tests: Spec.Sample
//	behaviour: sampling at half the authored pitch gives a grid twice as long on each side, not the vox grid
//	anti-test of: TestVoxelResolutionMatchesTheAuthoredGrid
//	added: 2026-12-10
func TestAFinerPitchIsNotTheAuthoredGrid(t *testing.T) {
	spec, err := Read([]byte(`dims: [6, 5, 3]
palette: {1: [255, 10, 20]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [5, 4, 3]}, paint: 1}
`))
	if err != nil {
		t.Fatal(err)
	}
	whole, err := spec.Sample(1, 0.025)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := spec.Sample(0.5, 0.0125)
	if err != nil {
		t.Fatal(err)
	}
	if whole.Dims() != maths.V(6, 3, 5) || fine.Dims() != maths.V(12, 6, 10) {
		t.Errorf("dims %v and %v, wanted 6x3x5 and 12x6x10", whole.Dims(), fine.Dims())
	}
}

// TestVoxelResolutionSamplesPastTheVOXAxis
//
//	tests: Spec.Sample, Spec.GridSize
//	behaviour: a fine pitch keeps its cell pitch, a narrow cut and the far edge of a long model
//	added: 2026-12-03
func TestVoxelResolutionSamplesPastTheVOXAxis(t *testing.T) {
	spec, err := Read([]byte(`
dims: [102, 2, 2]
palette: {1: [255, 0, 0]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [102, 2, 2]}, paint: 1}
  - carve: {box: {min: [10, 0, 0], max: [10.3, 2, 2]}}
`))
	if err != nil {
		t.Fatal(err)
	}
	grid, err := spec.Sample(0.2, 0.005)
	if err != nil {
		t.Fatal(err)
	}
	if grid.Dims() != maths.V(510, 10, 10) || grid.At(50, 0, 0) != 0 ||
		grid.At(49, 0, 0) != 1 || grid.At(509, 0, 0) != 1 {
		t.Fatal("the fine grid lost its cell pitch, narrow cut, or far edge")
	}
}

// TestAPitchOverTheCellCapIsRefused
//
//	tests: Spec.GridSize, Spec.Sample
//	behaviour: a pitch that asks for more cells than the cap is refused, where a fine pitch under it is sampled
//	anti-test of: TestVoxelResolutionSamplesPastTheVOXAxis
//	added: 2026-12-10
func TestAPitchOverTheCellCapIsRefused(t *testing.T) {
	spec, err := Read([]byte(`dims: [102, 2, 2]
palette: {1: [255, 0, 0]}
ops:
  - fill: {box: {min: [0, 0, 0], max: [102, 2, 2]}, paint: 1}
`))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := spec.GridSize(0.0001); err == nil {
		t.Error("accepted an unbounded dense scratch grid")
	}
	if _, err := spec.Sample(0.0001, 0.005); err == nil {
		t.Error("sampled an unbounded dense scratch grid")
	}
}
