package cast

import (
	"fmt"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	hexmocks "github.com/slayer-engine/scrith/maths/hexes/mocks"
	"go.uber.org/mock/gomock"
)

// TestABandCastsTwoTrianglesATile
//
//	tests: Mesh
//	behaviour: a band round a ring casts two triangles a tile, less its two edge rows
//	added: 2026-12-09
//
// A band has no seam and no pentagons, so every tile sits in six triangles,
// each shared by three; the two edge rows touch fewer.
func TestABandCastsTwoTrianglesATile(t *testing.T) {
	b := hexes.Band{Radius: 10, Width: 4, Around: 120}
	inward := func(p maths.Vec) maths.Vec { return maths.V(-p.X, 0, -p.Z) }
	_, n, err := Mesh(b, inward, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	tiles := len(b.Tiles())
	rows := tiles / b.Around
	want := 2 * b.Around * (rows - 1)
	if n != want {
		t.Errorf("%d tiles in %d rows cast %d triangles, want %d", tiles, rows, n, want)
	}
}

// TestASphereCastsClosed
//
//	tests: Mesh
//	behaviour: a sphere's tiling casts a closed mesh, every triangle turned outward
//	added: 2026-12-09
//
// Pentagons and all; mesh.New would have refused it otherwise.
func TestASphereCastsClosed(t *testing.T) {
	s := hexes.Sphere{Splits: 8}
	outward := func(p maths.Vec) maths.Vec { return p }
	if _, n, err := Mesh(s, outward, nil, true); err != nil || n == 0 {
		t.Fatalf("cast %d triangles: %v", n, err)
	}
}

// TestALiftRaisesTheCentres
//
//	tests: Mesh
//	behaviour: a lift moves each centre along the way out, by as much as it says
//	added: 2026-12-09
func TestALiftRaisesTheCentres(t *testing.T) {
	b := hexes.Band{Radius: 10, Width: 4, Around: 60}
	inward := func(p maths.Vec) maths.Vec { return maths.V(-p.X, 0, -p.Z) }
	up := func(hexes.Tile, maths.Vec) float64 { return 0.5 }
	m, _, err := Mesh(b, inward, up, false)
	if err != nil {
		t.Fatal(err)
	}
	box := m.Bounds()
	if r := box.Max.X; r > 9.5+1e-9 {
		t.Errorf("a floor lifted half a unit toward the axis reaches out to %g, want at most 9.5", r)
	}
}

// loneTiles is a generated mock of a tiling whose tiles are a sphere's but
// none of which says it has a neighbour, so no tile is in the wrong place to
// touch by accident. It is asked for the tiles and their centres only.
func loneTiles(t *testing.T, sphere hexes.Sphere) *hexmocks.MockTiling {
	t.Helper()
	tiling := hexmocks.NewMockTiling(gomock.NewController(t))
	tiling.EXPECT().Tiles().Return(sphere.Tiles()).AnyTimes()
	tiling.EXPECT().Centre(gomock.Any()).DoAndReturn(sphere.Centre).AnyTimes()
	tiling.EXPECT().Neighbours(gomock.Any()).Return(nil).AnyTimes()
	return tiling
}

// TestTilesThatTouchNothingCastNothing
//
//	tests: Mesh
//	behaviour: tiles that touch no other close no triangle, and the cast says so and how many tiles it was given
//	anti-test of: TestABandCastsTwoTrianglesATile
//	added: 2026-12-09
func TestTilesThatTouchNothingCastNothing(t *testing.T) {
	sphere := hexes.Sphere{Splits: 1}
	m, n, err := Mesh(loneTiles(t, sphere), func(p maths.Vec) maths.Vec { return p }, nil, false)
	if err == nil || m != nil || n != 0 {
		t.Fatalf("cast %v with %d triangles: %v", m, n, err)
	}
	tiles := len(sphere.Tiles())
	want := fmt.Sprintf("the tiling's %d tiles close no triangles", tiles)
	if !strings.Contains(err.Error(), want) {
		t.Errorf("error %q lacks %q", err, want)
	}
}

// TestASphereCastToFaceInwardIsRefused
//
//	tests: Mesh
//	behaviour: a sphere's tiling cast with the way out pointing inward is refused as inside out
//	anti-test of: TestASphereCastsClosed
//	added: 2026-12-10
func TestASphereCastToFaceInwardIsRefused(t *testing.T) {
	s := hexes.Sphere{Splits: 8}
	inward := func(p maths.Vec) maths.Vec { return p.Neg() }
	if _, _, err := Mesh(s, inward, nil, true); err == nil {
		t.Error("a sphere turned in was cast")
	}
}

// TestAnUnliftedBandReachesItsRadius
//
//	tests: Mesh
//	behaviour: the same band cast with no lift reaches out past nine and a half, where the lifted one does not
//	anti-test of: TestALiftRaisesTheCentres
//	added: 2026-12-10
func TestAnUnliftedBandReachesItsRadius(t *testing.T) {
	b := hexes.Band{Radius: 10, Width: 4, Around: 60}
	inward := func(p maths.Vec) maths.Vec { return maths.V(-p.X, 0, -p.Z) }
	m, _, err := Mesh(b, inward, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if r := m.Bounds().Max.X; r <= 9.5+1e-9 {
		t.Errorf("a floor with no lift reaches out only to %g", r)
	}
}
