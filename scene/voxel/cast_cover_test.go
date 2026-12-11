package voxel

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/shapemock"
	"github.com/slayer-engine/scrith/scene/texture/mocks"
)

// shapeOf is a mock shape with the given box and a distance of the given
// value everywhere, for as many calls as are made.
func shapeOf(t *testing.T, box maths.Box, distance float64) shape.Shape {
	t.Helper()
	made := shapemock.NewMockShape(gomock.NewController(t))
	made.EXPECT().Bounds().Return(box).AnyTimes()
	made.EXPECT().Distance(gomock.Any()).Return(distance).AnyTimes()
	return made
}

// unitBox is the box from minus one to one on each side.
func unitBox() maths.Box {
	return maths.Box{Min: maths.V(-1, -1, -1), Max: maths.V(1, 1, 1)}
}

// cutKinds counts the voxels of a grid that are not cubes.
func cutKinds(g *Grid) int {
	count := 0
	for z := range g.nz {
		for y := range g.ny {
			for x := range g.nx {
				if g.At(x, y, z) != Empty && g.KindAt(x, y, z) != Cube {
					count++
				}
			}
		}
	}
	return count
}

// TestACutCastOfASphereCutsItsSurfaceVoxels
//
//	tests: Casting.Cast
//	behaviour: a sphere cast with Cut has surface voxels of other kinds than the cube
//	added: 2026-12-10
//
// A voxel held inside another part's faces is left to that part.
func TestACutCastOfASphereCutsItsSurfaceVoxels(t *testing.T) {
	parts := []Part{{Shape: shape.Sphere{Radius: 1}, At: maths.Local(), Colour: maths.Grey(1)}}
	g, _, err := Casting{Across: 8, Cut: true}.Cast(parts)
	if err != nil {
		t.Fatal(err)
	}
	if cutKinds(g) == 0 {
		t.Error("no surface voxel of a cut sphere was cut")
	}
	inner := boxMesh(t, maths.V(-.4, -.4, -.4), maths.V(.4, .4, .4), boxFaces)
	both := append(parts, Part{Shape: inner, At: maths.Local(), Colour: maths.Grey(.5)})
	if _, _, err := (Casting{Across: 8}).Cast(both); err != nil {
		t.Errorf("a box inside a sphere was refused: %v", err)
	}
}

// TestAnUncutCastOfASphereKeepsEveryVoxelACube
//
//	tests: Casting.Cast
//	behaviour: the same sphere cast without Cut has only cubes
//	anti-test of: TestACutCastOfASphereCutsItsSurfaceVoxels
//	added: 2026-12-10
func TestAnUncutCastOfASphereKeepsEveryVoxelACube(t *testing.T) {
	parts := []Part{{Shape: shape.Sphere{Radius: 1}, At: maths.Local(), Colour: maths.Grey(1)}}
	g, _, err := Casting{Across: 8}.Cast(parts)
	if err != nil {
		t.Fatal(err)
	}
	if cutKinds(g) != 0 {
		t.Error("an uncut cast has voxels that are not cubes")
	}
}

// TestACastRefusesPartsThatCannotBeCast
//
//	tests: Casting.Cast
//	behaviour: a part with no edge, size or inside, a distance that is no number, or a grid past the cap is refused
//	anti-test of: TestAnUncutCastOfASphereKeepsEveryVoxelACube
//	added: 2026-12-10
func TestACastRefusesPartsThatCannotBeCast(t *testing.T) {
	nan := math.NaN()
	rows := map[string]struct {
		part   Part
		across int
	}{
		"a box with no edge":     {Part{Shape: shapeOf(t, maths.Box{Min: maths.V(nan, 0, 0), Max: maths.V(1, 1, 1)}, -1), At: maths.Local()}, 4},
		"a part of no size":      {Part{Shape: shape.Sphere{Radius: 0}, At: maths.Local()}, 4},
		"a part with no inside":  {Part{Shape: shapeOf(t, unitBox(), 1), At: maths.Local()}, 4},
		"a distance not number":  {Part{Shape: shapeOf(t, unitBox(), nan), At: maths.Local()}, 4},
		"a grid past the cap":    {Part{Shape: shape.Sphere{Radius: 1}, At: maths.Local()}, 1 << 30},
		"a grid of no voxels":    {Part{Shape: shape.Sphere{Radius: 1}, At: maths.Local()}, 0},
		"a box of infinite size": {Part{Shape: shapeOf(t, maths.Box{Min: maths.V(0, 0, 0), Max: maths.V(math.Inf(1), 1, 1)}, -1), At: maths.Local()}, 4},
	}
	for name, row := range rows {
		if _, _, err := (Casting{Across: row.across}).Cast([]Part{row.part}); err == nil {
			t.Errorf("%s: the cast was made", name)
		}
	}
	if _, _, err := (Casting{Across: 4}).Cast(nil); err == nil {
		t.Error("a cast of no parts was made")
	}
}

// TestACutCastOfATiltedBoxCutsWhereItsFacesAgree
//
//	tests: Casting.Cast
//	behaviour: a box tilted off the grid, cast with Cut, has voxels cut to the plane of the one face through them
//	added: 2026-12-10
func TestACutCastOfATiltedBoxCutsWhereItsFacesAgree(t *testing.T) {
	box := boxMesh(t, maths.V(-1, -1, -1), maths.V(1, 1, 1), boxFaces)
	tilt := maths.NewSubspace(maths.Vec{}, maths.Rotation(maths.XAxis, math.Pi/5), 1)
	g, _, err := Casting{Across: 10, Cut: true}.Cast([]Part{{Shape: box, At: tilt, Colour: maths.Grey(1)}})
	if err != nil {
		t.Fatal(err)
	}
	if cutKinds(g) == 0 {
		t.Error("no voxel on a tilted face was cut")
	}
}

// TestACutCastRefusesADistanceThatBreaksPartWay
//
//	tests: Casting.Cast
//	behaviour: a part whose distance is a number at a voxel's middle and none within it is refused
//	anti-test of: TestACutCastOfATiltedBoxCutsWhereItsFacesAgree
//	added: 2026-12-10
func TestACutCastRefusesADistanceThatBreaksPartWay(t *testing.T) {
	made := shapemock.NewMockShape(gomock.NewController(t))
	made.EXPECT().Bounds().Return(unitBox()).AnyTimes()
	gomock.InOrder(
		made.EXPECT().Distance(gomock.Any()).Return(-.01),
		made.EXPECT().Distance(gomock.Any()).Return(math.NaN()).AnyTimes(),
	)
	_, _, err := Casting{Across: 4, Cut: true}.Cast([]Part{{Shape: made, At: maths.Local()}})
	if err == nil {
		t.Error("a distance that breaks inside a voxel was taken")
	}
}

// TestACastWithMoreColoursThanPaintsTakesTheNearestPaint
//
//	tests: Casting.Cast
//	behaviour: a part with nearly every voxel a different colour is given 255 paints, the most, then the nearest
//	added: 2026-12-10
func TestACastWithMoreColoursThanPaintsTakesTheNearestPaint(t *testing.T) {
	wear := mocks.NewMockFootprinted(gomock.NewController(t))
	wear.EXPECT().At(gomock.Any()).DoAndReturn(func(point maths.Vec) maths.Light {
		return maths.RGB(math.Abs(math.Sin(point.X*37)), math.Abs(math.Sin(point.Y*29)), math.Abs(math.Sin(point.Z*23)))
	}).AnyTimes()
	g, _, err := Casting{Across: 24}.Cast([]Part{{Shape: shape.Sphere{Radius: 1}, At: maths.Local(), Texture: wear}})
	if err != nil {
		t.Fatal(err)
	}
	used := map[Voxel]bool{}
	for z := range g.nz {
		for y := range g.ny {
			for x := range g.nx {
				used[g.At(x, y, z)] = true
			}
		}
	}
	delete(used, Empty)
	if len(used) != 255 {
		t.Errorf("%d paints in use; a part of many more colours than the 255 paints uses all 255", len(used))
	}
}

// TestACastOfOneColourMakesOnePaint
//
//	tests: Casting.Cast
//	behaviour: a part of one colour is painted with exactly one paint, however many voxels it fills
//	anti-test of: TestACastWithMoreColoursThanPaintsTakesTheNearestPaint
//	added: 2026-12-10
func TestACastOfOneColourMakesOnePaint(t *testing.T) {
	wear := mocks.NewMockFootprinted(gomock.NewController(t))
	wear.EXPECT().At(gomock.Any()).Return(maths.Grey(.5)).AnyTimes()
	g, _, err := Casting{Across: 24}.Cast([]Part{{Shape: shape.Sphere{Radius: 1}, At: maths.Local(), Texture: wear}})
	if err != nil {
		t.Fatal(err)
	}
	used := map[Voxel]bool{}
	for z := range g.nz {
		for y := range g.ny {
			for x := range g.nx {
				used[g.At(x, y, z)] = true
			}
		}
	}
	delete(used, Empty)
	if len(used) != 1 {
		t.Errorf("%d paints in use for one colour; want 1", len(used))
	}
}
