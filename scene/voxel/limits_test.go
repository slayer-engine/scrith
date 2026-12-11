package voxel

import (
	"errors"
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel/voxelmock"
)

// sweepRadius is the radius of the sphere the sweeping field makes, in
// cubes, so that it crosses the grid's lattice and fills its middle.
const sweepRadius = 1.3

// sweepSamples is how many samples of a sweep are poisoned, spread over the
// whole build: enough that each phase of it is asked, few enough to be quick.
const sweepSamples = 120

// sweepGrid is the grid the sweeping field is contoured over.
func sweepGrid(t *testing.T) *Grid {
	t.Helper()
	g, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// sweepField is a sphere of two paints, split at x, that counts its samples
// in calls and answers the one numbered poisoned (from one; none for nought)
// with a distance that is no number.
func sweepField(poisoned int, calls *int) SurfaceField {
	return func(p maths.Vec) (float64, Voxel) {
		*calls++
		paint := Voxel(1)
		if p.X < 0 {
			paint = 2
		}
		if *calls == poisoned {
			return math.NaN(), paint
		}
		return p.Len() - sweepRadius, paint
	}
}

// TestAFieldNotFiniteBetweenItsSamplesIsRefused
//
//	tests: Grid.FieldSurface
//	behaviour: a field with no number for its distance at any one sample gives an error and no surface
//	added: 2026-12-10
//
// The sample may be any one of those of the build, the lattice, a crossing,
// a refinement or a paint.
func TestAFieldNotFiniteBetweenItsSamplesIsRefused(t *testing.T) {
	g := sweepGrid(t)
	var total int
	if _, err := g.FieldSurface(sweepField(0, &total), 0.05); err != nil {
		t.Fatalf("the field with no bad sample: %v", err)
	}
	for call := total; call > 0; call -= max(1, total/sweepSamples) {
		var calls int
		if skins, err := g.FieldSurface(sweepField(call, &calls), 0.05); err == nil {
			t.Fatalf("sample %d of %d was no number and %d surfaces were made",
				call, total, len(skins))
		}
	}
}

// TestAFieldFiniteAtEverySampleHasASurface
//
//	tests: Grid.FieldSurface
//	behaviour: a field with a bad sample past the last one asked, or none, is contoured, a surface a paint
//	anti-test of: TestAFieldNotFiniteBetweenItsSamplesIsRefused
//	added: 2026-12-10
func TestAFieldFiniteAtEverySampleHasASurface(t *testing.T) {
	g := sweepGrid(t)
	var total int
	skins, err := g.FieldSurface(sweepField(0, &total), 0.05)
	if err != nil || len(skins) != 2 {
		t.Fatalf("the field with no bad sample: %d surfaces, %v", len(skins), err)
	}
	var calls int
	if _, err := g.FieldSurface(sweepField(total+1, &calls), 0.05); err != nil {
		t.Errorf("a bad sample after the last one asked: %v", err)
	}
}

// insideX is a point of the sweep grid's lattice at world (1, 0, 0), inside
// the sphere, and the reach a half edge of the lattice allows a step.
var insideX = maths.V(2.5, 1.5, 1.5)

const halfEdge = 0.5

// TestAProjectionPastItsReachStaysWhereItStarted
//
//	tests: fittedSurface.project
//	behaviour: where a field's slope sends the step past the edge's reach, the point is left where it was
//	added: 2026-12-10
func TestAProjectionPastItsReachStaysWhereItStarted(t *testing.T) {
	// The ninth root keeps the sign of the distance and so the surface,
	// but a step by value over slope is nine times the distance.
	misleading := func(p maths.Vec) (float64, Voxel) {
		d := p.Len() - sweepRadius
		return math.Copysign(math.Pow(math.Abs(d), 1.0/9), d), 1
	}
	skin := newFieldSurface(sweepGrid(t), misleading, 0)
	if got := skin.project(insideX, halfEdge); got != insideX {
		t.Errorf("a step past the reach moved the point to %v", got)
	}
}

// TestAProjectionOfATrueFieldReachesTheSurface
//
//	tests: fittedSurface.project
//	behaviour: a distance field of the same sphere moves the point onto the surface, within the reach
//	anti-test of: TestAProjectionPastItsReachStaysWhereItStarted
//	added: 2026-12-10
func TestAProjectionOfATrueFieldReachesTheSurface(t *testing.T) {
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - sweepRadius, 1 }
	skin := newFieldSurface(sweepGrid(t), sphere, 0)
	got := skin.project(insideX, halfEdge)
	if got == insideX || got.Sub(insideX).Len() > halfEdge {
		t.Errorf("the point went from %v to %v", insideX, got)
	}
	if distance, _ := skin.fieldAt(got); math.Abs(distance) > 1e-6 {
		t.Errorf("the point is %g from the surface", distance)
	}
}

// TestARefinementPastTheTriangleLimitIsRefused
//
//	tests: fittedSurface.refine
//	behaviour: a surface whose refinement would hold more triangles than its limit is refused by name
//	added: 2026-12-10
func TestARefinementPastTheTriangleLimitIsRefused(t *testing.T) {
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - sweepRadius, 1 }
	skin := newFieldSurface(sweepGrid(t), sphere, 0)
	if err := skin.contourGrid(); err != nil {
		t.Fatal(err)
	}
	skin.limit = len(skin.faces)
	if err := skin.refine(0.001); err == nil {
		t.Error("a refinement past the limit was made")
	}
}

// TestARefinementUnderTheTriangleLimitIsMade
//
//	tests: fittedSurface.refine
//	behaviour: the same surface with room for its refinement is refined, and holds more triangles
//	anti-test of: TestARefinementPastTheTriangleLimitIsRefused
//	added: 2026-12-10
func TestARefinementUnderTheTriangleLimitIsMade(t *testing.T) {
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - sweepRadius, 1 }
	skin := newFieldSurface(sweepGrid(t), sphere, 0)
	if err := skin.contourGrid(); err != nil {
		t.Fatal(err)
	}
	before := len(skin.faces)
	if err := skin.refine(0.001); err != nil || len(skin.faces) <= before {
		t.Errorf("refined %d triangles to %d: %v", before, len(skin.faces), err)
	}
}

// TestAPaintDivisionPastTheTriangleLimitIsRefused
//
//	tests: fittedSurface.dividePaint
//	behaviour: a surface whose division by paint would hold more triangles than its limit is refused by name
//	added: 2026-12-10
func TestAPaintDivisionPastTheTriangleLimitIsRefused(t *testing.T) {
	var calls int
	skin := newFieldSurface(sweepGrid(t), sweepField(0, &calls), 0)
	if err := skin.contourGrid(); err != nil {
		t.Fatal(err)
	}
	skin.limit = len(skin.faces)
	if err := skin.dividePaint(); err == nil {
		t.Error("a division past the limit was made")
	}
}

// TestAPaintDivisionUnderTheTriangleLimitIsMade
//
//	tests: fittedSurface.dividePaint
//	behaviour: the same surface with room for its division is divided, and holds more triangles
//	anti-test of: TestAPaintDivisionPastTheTriangleLimitIsRefused
//	added: 2026-12-10
func TestAPaintDivisionUnderTheTriangleLimitIsMade(t *testing.T) {
	var calls int
	skin := newFieldSurface(sweepGrid(t), sweepField(0, &calls), 0)
	if err := skin.contourGrid(); err != nil {
		t.Fatal(err)
	}
	before := len(skin.faces)
	if err := skin.dividePaint(); err != nil || len(skin.faces) <= before {
		t.Errorf("divided %d triangles into %d: %v", before, len(skin.faces), err)
	}
}

// bigGrid is a grid of two cubes along x, each size on a side, with the
// first filled.
func bigGrid(t *testing.T, size float64) *Grid {
	t.Helper()
	g, err := New(maths.V(2, 1, 1), size)
	if err != nil {
		t.Fatal(err)
	}
	g.Set(0, 0, 0, 1)
	return g
}

// TestAGridTooBigForAMeshIsRefused
//
//	tests: Grid.Surface, Grid.FittedSurface, Grid.FieldSurface
//	behaviour: a grid of cubes so long that a corner lies past a mesh's reach has no flat, fitted or field surface
//	added: 2026-12-10
func TestAGridTooBigForAMeshIsRefused(t *testing.T) {
	const size = 1e155
	g := bigGrid(t, size)
	if _, err := g.Surface(); err == nil {
		t.Error("a flat surface past a mesh's reach was made")
	}
	if _, err := g.FittedSurface(0.5); err == nil {
		t.Error("a fitted surface past a mesh's reach was made")
	}
	ball := func(p maths.Vec) (float64, Voxel) { return p.Len() - size, 1 }
	if _, err := g.FieldSurface(ball, 0); err == nil {
		t.Error("a field surface past a mesh's reach was made")
	}
}

// TestAGridInsideAMeshsReachHasItsSurfaces
//
//	tests: Grid.Surface, Grid.FittedSurface, Grid.FieldSurface
//	behaviour: the same grid with cubes of 1e100 a side, inside a mesh's reach, has all three surfaces
//	anti-test of: TestAGridTooBigForAMeshIsRefused
//	added: 2026-12-10
func TestAGridInsideAMeshsReachHasItsSurfaces(t *testing.T) {
	const size = 1e100
	g := bigGrid(t, size)
	if _, err := g.Surface(); err != nil {
		t.Errorf("the flat surface: %v", err)
	}
	if _, err := g.FittedSurface(0.5); err != nil {
		t.Errorf("the fitted surface: %v", err)
	}
	ball := func(p maths.Vec) (float64, Voxel) { return p.Len() - size, 1 }
	if _, err := g.FieldSurface(ball, 0); err != nil {
		t.Errorf("the field surface: %v", err)
	}
}

// TestAGroupThatCannotBeMadeIsRefused
//
//	tests: Grid.surface
//	behaviour: a maker of groups that fails gives an error naming the paint and no surface
//	added: 2026-12-10
func TestAGroupThatCannotBeMadeIsRefused(t *testing.T) {
	groups := voxelmock.NewMockgroupMaker(gomock.NewController(t))
	groups.EXPECT().NewMeshGroup(gomock.Any()).Return(nil, errors.New("no group"))
	if _, err := bigGrid(t, 1).surface(mostSurfaceQuads, groups); err == nil {
		t.Error("a surface was made of a group that failed")
	}
}

// TestAGroupThatIsMadeIsTheSurfaceOfItsPaint
//
//	tests: Grid.surface
//	behaviour: the shape package's own maker gives one surface of the paint of the filled cube
//	anti-test of: TestAGroupThatCannotBeMadeIsRefused
//	added: 2026-12-10
func TestAGroupThatIsMadeIsTheSurfaceOfItsPaint(t *testing.T) {
	skins, err := bigGrid(t, 1).surface(mostSurfaceQuads, shapeGroups{})
	if err != nil || len(skins) != 1 || skins[0].Paint != 1 {
		t.Errorf("%d surfaces, %v; want one of paint 1", len(skins), err)
	}
}
