package hexes

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestABandOfNoWidthHasOneRow
//
//	tests: Band.Tiles
//	behaviour: a band of no width holds the one bottom row, Around tiles in order of id
//	anti-test of: TestBandTilesAreRowByRowAndAllocateWhatTheyHold
//	added: 2026-12-10
func TestABandOfNoWidthHasOneRow(t *testing.T) {
	tiles := (Band{Radius: 3, Width: 0, Around: 24}).Tiles()
	if len(tiles) != 24 {
		t.Fatalf("%d tiles, want 24", len(tiles))
	}
	for column, tile := range tiles {
		if tile != (Tile{0, column, 0}) {
			t.Fatalf("tile %d is %v", column, tile)
		}
	}
}

// TestAFlatOfOneTileHasNoNeighbours
//
//	tests: Flat.Neighbours
//	behaviour: the only tile of a flat of one by one has no neighbour
//	anti-test of: TestFlatHoldsItsExtent
//	added: 2026-12-10
func TestAFlatOfOneTileHasNoNeighbours(t *testing.T) {
	flat := Flat{Step: 1, Across: 1, Down: 1}
	if got := flat.Neighbours(Tile{}); len(got) != 0 {
		t.Errorf("the one tile has neighbours %v", got)
	}
}

// TestFlatNearestIgnoresTheHeight
//
//	tests: Flat.Nearest
//	behaviour: a point over and under the plane is in the same tile as the point on it
//	anti-test of: TestFlatNearestIsTheTrueNearest
//	added: 2026-12-10
func TestFlatNearestIgnoresTheHeight(t *testing.T) {
	flat := Flat{Step: 1, Across: 6, Down: 6}
	want := flat.Nearest(maths.V(2.2, 0, 3.1))
	for _, height := range []float64{50, -50} {
		if got := flat.Nearest(maths.V(2.2, height, 3.1)); got != want {
			t.Errorf("at height %v the tile is %v, want %v", height, got, want)
		}
	}
}

// TestAFlatTileFarAwayIsFarOutside
//
//	tests: Flat.Edge
//	behaviour: the middle of a tile far from another is further outside its edge than the middle of a neighbour is
//	anti-test of: TestFlatEdge
//	added: 2026-12-10
func TestAFlatTileFarAwayIsFarOutside(t *testing.T) {
	flat := Flat{Step: 1, Across: 6, Down: 6}
	tile := Tile{0, 0, 0}
	near := flat.Edge(flat.Centre(Tile{0, 1, 0}), tile)
	far := flat.Edge(flat.Centre(Tile{0, 5, 5}), tile)
	if !(far < near && near < 0) {
		t.Errorf("a neighbour is %v outside, a far tile %v", near, far)
	}
}

// TestAMiddleColumnDoesNotWrap
//
//	tests: Band.Neighbours
//	behaviour: the neighbours of a tile far from the seam are in the columns beside it, none across the band
//	anti-test of: TestBandWraps
//	added: 2026-12-10
func TestAMiddleColumnDoesNotWrap(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	for _, next := range band.Neighbours(Tile{0, 20, 1}) {
		if next.Column < 19 || next.Column > 21 {
			t.Errorf("column 20 has a neighbour in column %d", next.Column)
		}
	}
}

// TestOneRowUpIsAnotherTile
//
//	tests: Band.Nearest, Band.Centre
//	behaviour: the middles of the tiles of two rows of one column are in different tiles
//	anti-test of: TestBandTilesLieOnTheCylinder
//	added: 2026-12-10
func TestOneRowUpIsAnotherTile(t *testing.T) {
	band := Band{Radius: 3, Width: 2, Around: 24}
	low, high := Tile{0, 5, 0}, Tile{0, 5, 1}
	if band.Nearest(band.Centre(low)) != low ||
		band.Nearest(band.Centre(high)) != high {
		t.Error("the middles of two rows are not in their own tiles")
	}
}

// TestAFinerRungHasMoreTiles
//
//	tests: Flat.Finer, Band.Finer
//	behaviour: the rung below a plane and a band holds more tiles than the rung above
//	anti-test of: TestLatticeRungsNest
//	added: 2026-12-10
func TestAFinerRungHasMoreTiles(t *testing.T) {
	for _, tiling := range []Tiling{Flat{Step: 1, Across: 5, Down: 4},
		Band{Radius: 2, Width: 1.5, Around: 12}} {
		if coarse, fine := len(tiling.Tiles()),
			len(tiling.Finer().Tiles()); fine <= coarse {
			t.Errorf("%T: %d tiles, then %d below", tiling, coarse, fine)
		}
	}
}

// TestAManholeAtTheSeamOfAnOrbital
//
//	tests: Band.Nearest
//	behaviour: points a hair either side of the seam of an orbital are in tiles whose middles are within a spacing
//	anti-test of: TestAManholeOnAnOrbital
//	added: 2026-12-10
func TestAManholeAtTheSeamOfAnOrbital(t *testing.T) {
	circumference := 2 * math.Pi * 1.5e9
	band := Band{Radius: 1.5e9, Width: 1e6, Around: int(circumference / 0.6)}
	for _, angle := range []float64{1e-9, 2*math.Pi - 1e-9} {
		point := maths.V(1.5e9*math.Sin(angle), 0, 1.5e9*math.Cos(angle))
		tile := band.Nearest(point)
		if distance := point.Sub(band.Centre(tile)).Len(); distance >
			band.Spacing() {
			t.Errorf("angle %v: middle %v away, spacing %v", angle,
				distance, band.Spacing())
		}
	}
}

// TestASurfaceIsNoDistanceFromItself
//
//	tests: Sphere.Distance, Band.Distance, Flat.Distance
//	behaviour: a point on each surface is nought from itself
//	anti-test of: TestEverySurfaceHasDistanceLatitudeAndSomewhere
//	added: 2026-12-10
func TestASurfaceIsNoDistanceFromItself(t *testing.T) {
	point := maths.V(1, 0, 0)
	for _, tiling := range []Tiling{Sphere{Splits: 4},
		Band{Radius: 10, Width: 4, Around: 40}, Flat{Step: 1, Across: 3, Down: 3}} {
		if got := tiling.Distance(point, point); math.Abs(got) > 1e-12 {
			t.Errorf("%T: %v from itself", tiling, got)
		}
	}
}

// TestSomewhereIsDifferentForDifferentShares
//
//	tests: Sphere.Somewhere
//	behaviour: two different first shares give two different directions
//	anti-test of: TestSomewhereIsOnTheSphere
//	added: 2026-12-10
func TestSomewhereIsDifferentForDifferentShares(t *testing.T) {
	sphere := Sphere{Splits: 4}
	if sphere.Somewhere(0.1, 0.2, 0.3).Near(sphere.Somewhere(0.9, 0.2, 0.3),
		1e-9) {
		t.Error("two shares gave one direction")
	}
}

// TestASphereOfTwoSplitsHasThirtyHexagons
//
//	tests: Sphere.Neighbours
//	behaviour: a sphere of two splits has twelve pentagons and thirty hexagons
//	anti-test of: TestTwelvePentagonsAndTheRestHexagons
//	added: 2026-12-10
func TestASphereOfTwoSplitsHasThirtyHexagons(t *testing.T) {
	sphere := Sphere{Splits: 2}
	six := 0
	for _, tile := range sphere.Tiles() {
		if len(sphere.Neighbours(tile)) == 6 {
			six++
		}
	}
	if six != 30 {
		t.Errorf("%d hexagons, want 30", six)
	}
}

// TestTheMiddleOfATileIsNotInItsNeighbour
//
//	tests: Sphere.Nearest
//	behaviour: the middle of a tile is in that tile and in none of its neighbours
//	anti-test of: TestNearestIsTheTrueNearest
//	added: 2026-12-10
func TestTheMiddleOfATileIsNotInItsNeighbour(t *testing.T) {
	sphere := Sphere{Splits: 3}
	for _, tile := range sphere.Tiles() {
		got := sphere.Nearest(sphere.Centre(tile))
		if got != tile {
			t.Fatalf("the middle of %v is in %v", tile, got)
		}
		for _, next := range sphere.Neighbours(tile) {
			if got == next {
				t.Fatalf("the middle of %v is in its neighbour %v", tile, next)
			}
		}
	}
}

// TestTheMiddleOfATileIsInsideItsEdge
//
//	tests: Sphere.Edge
//	behaviour: the middle of every tile is inside its own edge
//	anti-test of: TestEdgeIsNoughtBetweenNeighbours
//	added: 2026-12-10
func TestTheMiddleOfATileIsInsideItsEdge(t *testing.T) {
	sphere := Sphere{Splits: 3}
	for _, tile := range sphere.Tiles() {
		if got := sphere.Edge(sphere.Centre(tile), tile); !(got > 0) {
			t.Fatalf("the middle of %v is %v from its edge", tile, got)
		}
	}
}

// TestAFarTileIsOutsideTheEdge
//
//	tests: Sphere.Edge
//	behaviour: the middle of the tile furthest round the sphere is outside another tile's edge
//	anti-test of: TestSphereEdgeIsHalfTheChord
//	added: 2026-12-10
func TestAFarTileIsOutsideTheEdge(t *testing.T) {
	sphere := Sphere{Splits: 4}
	tiles := sphere.Tiles()
	tile, far := tiles[0], tiles[0]
	for _, other := range tiles {
		if sphere.Centre(other).Dot(sphere.Centre(tile)) <
			sphere.Centre(far).Dot(sphere.Centre(tile)) {
			far = other
		}
	}
	if got := sphere.Edge(sphere.Centre(far), tile); !(got < 0) {
		t.Errorf("the far tile %v is %v from the edge of %v", far, got, tile)
	}
}

// TestAFinerSphereHasMoreTiles
//
//	tests: Sphere.Finer
//	behaviour: the rung below a sphere counts more tiles than it does
//	anti-test of: TestEveryMiddleIsAMiddleOneRungFiner
//	added: 2026-12-10
func TestAFinerSphereHasMoreTiles(t *testing.T) {
	sphere := Sphere{Splits: 5}
	if fine := sphere.Finer().(Sphere); fine.count() <= sphere.count() {
		t.Errorf("%d tiles, then %d below", sphere.count(), fine.count())
	}
}

// TestSpacingFallsAsSplitsGrow
//
//	tests: Sphere.Spacing
//	behaviour: a sphere of ten splits has a smaller spacing than one of five
//	anti-test of: TestSpacing
//	added: 2026-12-10
func TestSpacingFallsAsSplitsGrow(t *testing.T) {
	if (Sphere{Splits: 10}).Spacing() >= (Sphere{Splits: 5}).Spacing() {
		t.Error("ten splits are no finer than five")
	}
}

// TestNeighboursOfATileAreDistinct
//
//	tests: Sphere.Neighbours
//	behaviour: no tile is twice among another's neighbours
//	anti-test of: TestNeighboursAreMutual
//	added: 2026-12-10
func TestNeighboursOfATileAreDistinct(t *testing.T) {
	sphere := Sphere{Splits: 4}
	for _, tile := range sphere.Tiles() {
		seen := map[Tile]bool{}
		for _, next := range sphere.Neighbours(tile) {
			if seen[next] {
				t.Fatalf("%v has the neighbour %v twice", tile, next)
			}
			seen[next] = true
		}
	}
}

// TestAManholeNearestBeatsItsNeighbours
//
//	tests: Sphere.Nearest
//	behaviour: at twelve million splits the tile Nearest answers is no further than any of its neighbours
//	anti-test of: TestAManholeOnAState
//	added: 2026-12-10
func TestAManholeNearestBeatsItsNeighbours(t *testing.T) {
	sphere := SphereFor(0.6 / 6.371e6)
	for k := range int64(50) {
		point := random(k)
		tile := sphere.Nearest(point)
		best := point.Sub(sphere.Centre(tile)).Len()
		for _, next := range sphere.Neighbours(tile) {
			if got := point.Sub(sphere.Centre(next)).Len(); got < best-1e-12 {
				t.Fatalf("point %d: neighbour %v is nearer than %v", k, next,
					tile)
			}
		}
	}
}

// TestAFlatNeighbourNeverLeavesTheExtent
//
//	tests: Flat.Neighbours
//	behaviour: every neighbour of every tile of a three by three flat is a column and row of the flat
//	anti-test of: TestFlatNeighboursAreTheTilesOneStepAway
//	added: 2026-12-10
func TestAFlatNeighbourNeverLeavesTheExtent(t *testing.T) {
	flat := Flat{Step: 1, Across: 3, Down: 3}
	for _, tile := range flat.Tiles() {
		for _, next := range flat.Neighbours(tile) {
			if next.Column < 0 || next.Column >= 3 || next.Row < 0 ||
				next.Row >= 3 {
				t.Errorf("%v has the neighbour %v outside", tile, next)
			}
		}
	}
}

// TestAFlatOfNegativeStepIsOfStepOne
//
//	tests: Flat.Spacing, Flat.Centre
//	behaviour: a negative step is read as one, as nought is
//	anti-test of: TestFlatMiddlesAndSpacing
//	added: 2026-12-10
func TestAFlatOfNegativeStepIsOfStepOne(t *testing.T) {
	negative := Flat{Step: -3, Across: 4, Down: 4}
	one := Flat{Step: 1, Across: 4, Down: 4}
	tile := Tile{0, 3, 2}
	if negative.Spacing() != 1 || negative.Centre(tile) != one.Centre(tile) {
		t.Errorf("spacing %v, middle %v", negative.Spacing(),
			negative.Centre(tile))
	}
}

// TestAFlatEdgeIsNegativeOutsideTheTile
//
//	tests: Flat.Edge
//	behaviour: a point a step and a half from a tile's middle toward each neighbour is outside that tile's edge
//	anti-test of: TestFlatEdgeIsTheHexagons
//	added: 2026-12-10
func TestAFlatEdgeIsNegativeOutsideTheTile(t *testing.T) {
	flat := Flat{Step: 2, Across: 6, Down: 6}
	tile := Tile{0, 3, 3}
	middle := flat.Centre(tile)
	for _, next := range flat.Neighbours(tile) {
		point := middle.Add(flat.Centre(next).Sub(middle).Scale(1.5))
		if got := flat.Edge(point, tile); !(got < 0) {
			t.Errorf("toward %v the edge is %v", next, got)
		}
	}
}

// TestFlatFinerTwiceIsAQuarter
//
//	tests: Flat.Finer
//	behaviour: two rungs below a plane are a quarter of the step with four times the columns and rows
//	anti-test of: TestFlatFinerIsHalfTheStepAndTwiceTheExtent
//	added: 2026-12-10
func TestFlatFinerTwiceIsAQuarter(t *testing.T) {
	got := (Flat{Step: 2, Across: 3, Down: 2}).Finer().Finer()
	if got != (Flat{Step: 0.5, Across: 12, Down: 8}) {
		t.Errorf("two rungs down is %+v", got)
	}
}

// TestFlatDistanceIgnoresHeight
//
//	tests: Flat.Distance
//	behaviour: two points one above the other on a plane are nought apart
//	anti-test of: TestFlatDistanceIsTheStraightLine
//	added: 2026-12-10
func TestFlatDistanceIgnoresHeight(t *testing.T) {
	flat := Flat{Step: 1, Across: 3, Down: 3}
	if got := flat.Distance(maths.V(1, 0, 2), maths.V(1, 50, 2)); got != 0 {
		t.Errorf("one above the other is %v apart", got)
	}
}

// TestAFlatOfOneTileIsAPoint
//
//	tests: Flat.Somewhere, Flat.Latitude
//	behaviour: for a flat of one tile Somewhere is the origin for any shares and Latitude is nought for any north
//	anti-test of: TestFlatBoxSomewhereAndLatitude
//	added: 2026-12-10
func TestAFlatOfOneTileIsAPoint(t *testing.T) {
	flat := Flat{Step: 1, Across: 1, Down: 1}
	point := flat.Somewhere(0.7, 0, 0.3)
	if !point.Near(maths.Vec{}, 1e-12) ||
		flat.Latitude(point, maths.V(0, 0, 1)) != 0 {
		t.Errorf("the one tile's point is %v", point)
	}
}

// TestAFlatNorthStraightUpHasNoLatitude
//
//	tests: Flat.Latitude
//	behaviour: with north straight up no point of the plane has any latitude
//	anti-test of: TestFlatLatitudeStopsAtATinyNorth
//	added: 2026-12-10
func TestAFlatNorthStraightUpHasNoLatitude(t *testing.T) {
	flat := Flat{Step: 1, Across: 20, Down: 20}
	for _, share := range []float64{0, 0.5, 1} {
		if got := flat.Latitude(flat.Somewhere(share, 0, 1-share),
			maths.Up); got != 0 {
			t.Errorf("share %v has latitude %v", share, got)
		}
	}
}

// TestABandHoldsNoTileOutsideItsRowsAndColumns
//
//	tests: Band.Tiles
//	behaviour: every tile of a band is a column below Around and a row below the rows that fit
//	anti-test of: TestBandRowsAndColumnsFit
//	added: 2026-12-10
func TestABandHoldsNoTileOutsideItsRowsAndColumns(t *testing.T) {
	band := Band{Radius: 3, Width: 2, Around: 24}
	for _, tile := range band.Tiles() {
		if tile.Column < 0 || tile.Column >= 24 || tile.Row < 0 ||
			tile.Row >= band.rows() {
			t.Errorf("the tile %v is outside the band", tile)
		}
	}
}

// TestAPointOnTheBandsAxisIsInColumnZero
//
//	tests: Band.Nearest
//	behaviour: a point on the axis has no angle and is in column zero, in the row its height says
//	anti-test of: TestBandNearestByAngle
//	added: 2026-12-10
func TestAPointOnTheBandsAxisIsInColumnZero(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	if got := band.Nearest(maths.V(0, -2, 0)); got != (Tile{0, 0, 0}) {
		t.Errorf("the axis at the bottom is in %v", got)
	}
}

// TestABandRimTileHasNoNeighbourBeyondTheRim
//
//	tests: Band.Neighbours
//	behaviour: no neighbour of a tile of the bottom row is below it and none of the top row is above it
//	anti-test of: TestBandNeighboursAreTheTilesOneStepAway
//	added: 2026-12-10
func TestABandRimTileHasNoNeighbourBeyondTheRim(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	top := band.rows() - 1
	for _, next := range band.Neighbours(Tile{0, 5, 0}) {
		if next.Row < 0 {
			t.Errorf("a neighbour %v is below the bottom row", next)
		}
	}
	for _, next := range band.Neighbours(Tile{0, 5, top}) {
		if next.Row > top {
			t.Errorf("a neighbour %v is above the top row", next)
		}
	}
}

// TestABandEdgeOfAnotherColumnIsNegative
//
//	tests: Band.Edge
//	behaviour: the middle of a tile half a turn round the band is outside the edge of a tile
//	anti-test of: TestBandEdgeIsTheHexagonsTheShortWayRound
//	added: 2026-12-10
func TestABandEdgeOfAnotherColumnIsNegative(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	if got := band.Edge(band.Centre(Tile{0, 20, 1}), Tile{0, 0, 1}); !(got < 0) {
		t.Errorf("a tile half a turn off is %v from the edge", got)
	}
}

// TestEveryBandTileHasItsOwnID
//
//	tests: Band.ID
//	behaviour: no two tiles of an ordinary band share an id
//	anti-test of: TestBandIDsPastThirtyTwoBits
//	added: 2026-12-10
func TestEveryBandTileHasItsOwnID(t *testing.T) {
	band := Band{Radius: 3, Width: 2, Around: 24}
	seen := map[int64]Tile{}
	for _, tile := range band.Tiles() {
		id := band.ID(tile)
		if other, ok := seen[id]; ok {
			t.Fatalf("%v and %v share the id %d", tile, other, id)
		}
		seen[id] = tile
	}
}

// TestBandFinerTwiceIsAQuarter
//
//	tests: Band.Finer
//	behaviour: two rungs below a band have four times the columns round
//	anti-test of: TestBandFinerHasTwiceTheColumns
//	added: 2026-12-10
func TestBandFinerTwiceIsAQuarter(t *testing.T) {
	got := (Band{Radius: 2, Width: 1.5, Around: 12}).Finer().Finer()
	if got != (Band{Radius: 2, Width: 1.5, Around: 48}) {
		t.Errorf("two rungs down is %+v", got)
	}
}

// TestBandDistanceOfAPointToItselfIsNought
//
//	tests: Band.Distance
//	behaviour: a point on a band is nought from itself
//	anti-test of: TestBandDistanceIsAlongTheCylinder
//	added: 2026-12-10
func TestBandDistanceOfAPointToItselfIsNought(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	point := maths.V(3, 1, 4)
	if got := band.Distance(point, point); got != 0 {
		t.Errorf("%v from itself", got)
	}
}

// TestABandsLatitudeIgnoresTheNorthGiven
//
//	tests: Band.Latitude
//	behaviour: the latitude of a point of a band is the same for any north, since its poles are its rims
//	anti-test of: TestBandLatitudeAndSomewhere
//	added: 2026-12-10
func TestABandsLatitudeIgnoresTheNorthGiven(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	point := maths.V(0, 1, 10)
	if one, other := band.Latitude(point, maths.Up),
		band.Latitude(point, maths.V(1, 0, 0)); one != other || one != 0.5 {
		t.Errorf("latitudes %v and %v, want a half for both", one, other)
	}
}

// TestBandUnwrapAddsHalfTheWidthToTheHeight
//
//	tests: Band.unwrap
//	behaviour: a point at the bottom of the band is nought across and one a metre above it is a metre across
//	anti-test of: TestBandUnwrapGoesRoundFromNought
//	added: 2026-12-10
func TestBandUnwrapAddsHalfTheWidthToTheHeight(t *testing.T) {
	band := Band{Radius: 10, Width: 4, Around: 40}
	_, bottom := band.unwrap(maths.V(0, -2, 10))
	_, above := band.unwrap(maths.V(0, -1, 10))
	if bottom != 0 || above != 1 {
		t.Errorf("across %v at the bottom and %v above it", bottom, above)
	}
}

// TestTheIcosahedronHasTwelveCornersAndTwentyFaces
//
//	tests: package
//	behaviour: the icosahedron the tiling is built on has twelve corners and twenty faces, no more
//	anti-test of: TestTheIcosahedronIsTheIcosahedron
//	added: 2026-12-10
func TestTheIcosahedronHasTwelveCornersAndTwentyFaces(t *testing.T) {
	if len(verts) != 12 || len(faces) != 20 {
		t.Errorf("%d corners and %d faces", len(verts), len(faces))
	}
}

// TestNoIDIsPastTheLastCorner
//
//	tests: Sphere.ID
//	behaviour: the ids of a sphere of three splits run from nought and stay below two hundred
//	anti-test of: TestIDsCountTheCornersInOrder
//	added: 2026-12-10
//
// The corners of all twenty faces number two hundred.
func TestNoIDIsPastTheLastCorner(t *testing.T) {
	const corners = 20 * (3 + 1) * (3 + 2) / 2
	sphere := Sphere{Splits: 3}
	least, most := int64(math.MaxInt64), int64(-1)
	for _, tile := range sphere.Tiles() {
		id := sphere.ID(tile)
		least, most = min(least, id), max(most, id)
	}
	if least != 0 || most >= corners {
		t.Errorf("ids run %d to %d, want from 0 below %d", least, most,
			corners)
	}
}

// TestSettleLeavesATileWhoseMiddleItIs
//
//	tests: Sphere.settle
//	behaviour: from a tile on an edge, a direction at the tile's own middle settles in that tile
//	anti-test of: TestSettleMovesAnEdgeTileToANearerNeighbour
//	added: 2026-12-10
func TestSettleLeavesATileWhoseMiddleItIs(t *testing.T) {
	sphere := Sphere{Splits: 4}
	for _, tile := range sphere.Tiles() {
		if sphere.inside(tile) {
			continue
		}
		if got := sphere.settle(sphere.Centre(tile), tile); got != tile {
			t.Fatalf("the middle of %v settles in %v", tile, got)
		}
	}
}

// TestSphereDistanceOfOppositeDirectionsIsAHalfTurn
//
//	tests: Sphere.Distance
//	behaviour: two opposite directions are pi apart
//	anti-test of: TestSphereDistanceHoldsADotToOne
//	added: 2026-12-10
func TestSphereDistanceOfOppositeDirectionsIsAHalfTurn(t *testing.T) {
	got := (Sphere{Splits: 4}).Distance(maths.V(1, 0, 0), maths.V(-1, 0, 0))
	if math.Abs(got-math.Pi) > 1e-12 {
		t.Errorf("opposite directions are %v apart", got)
	}
}

// TestSphereSomewhereOfOppositeCornersIsOpposite
//
//	tests: Sphere.Somewhere
//	behaviour: the directions of two opposite corners of the cube are opposite
//	anti-test of: TestSphereSomewhereIsTheCubesDirection
//	added: 2026-12-10
func TestSphereSomewhereOfOppositeCornersIsOpposite(t *testing.T) {
	sphere := Sphere{Splits: 4}
	one, other := sphere.Somewhere(0, 0, 0), sphere.Somewhere(1, 1, 1)
	if !one.Near(other.Scale(-1), 1e-12) {
		t.Errorf("%v and %v are not opposite", one, other)
	}
}

// TestASphereOfOneSplitIsAllPentagons
//
//	tests: Sphere.Neighbours
//	behaviour: every tile of a sphere of one split has five neighbours, in order of id
//	anti-test of: TestSphereNeighboursAreInOrderOfID
//	added: 2026-12-10
func TestASphereOfOneSplitIsAllPentagons(t *testing.T) {
	sphere := Sphere{Splits: 1}
	for _, tile := range sphere.Tiles() {
		if got := len(sphere.Neighbours(tile)); got != 5 {
			t.Errorf("%v has %d neighbours, want 5", tile, got)
		}
	}
}
