package mesh

import (
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
)

// The names of the rows these tests ask for in the sights file, and the
// numbers they use that the numbers files do not pick.
const (
	// antiAlongName is the row of the sights file for a ray along z.
	antiAlongName = "along z"
	// antiBackName is the row of the sights file for a ray back along z.
	antiBackName = "back along z"
	// antiTolerance is how close two sums of parts may be and be one.
	antiTolerance = 1e-12 // chosen: far below any step these tests take
	// antiScanSteps is how many steps along a face's side a scan takes.
	antiScanSteps = 20 // chosen: a grid of two hundred weights
	// antiReach is how far apart the cube and the rays that miss it stand.
	antiReach = 3 // chosen: well outside the unit cube
	// antiPast is how far to the side of the cube a ray that misses it is.
	antiPast = 2 // chosen: past the half of the cube
	// antiBesideBall is how far to the side of the ball a ray is.
	antiBesideBall = 1.5 // chosen: past the ball's unit radius
)

// TestWideningASpanOnOneAxisMovesOnlyThatMiddle
//
//	tests: span.middle
//	behaviour: raising a box's high end on one axis moves its middle along that axis only, by half the rise
//	anti-test of: TestASpansMiddleIsHalfwayOnEachAxis
//	added: 2026-12-10
func TestWideningASpanOnOneAxisMovesOnlyThatMiddle(t *testing.T) {
	box := boxSpanNamed(t, "middle-box")
	base := box.middle()
	for axis := range axes {
		wider := box
		wider.high[axis] += pair
		moved := wider.middle()
		for other := range axes {
			want := base[other]
			if other == axis {
				want += unity
			}
			if !(math.Abs(moved[other]-want) <= antiTolerance) {
				t.Errorf("raised on %d, the middle on %d is %v, not %v",
					axis, other, moved[other], want)
			}
		}
	}
}

// TestDifferentPartsAreDifferentPoints
//
//	tests: parts, vectorOf
//	behaviour: a part moved to another place gives another vector, and another box end another point
//	anti-test of: TestPartsAndVectorsKeepEachPartInItsPlace
//	added: 2026-12-10
//
// The round trip keeps each part in its place; here two parts that swap
// places make a different vector, so the place is part of the answer.
func TestDifferentPartsAreDifferentPoints(t *testing.T) {
	ascending := boxSpanNamed(t, "ascending")
	if parts(vectorOf(ascending.low)) == parts(vectorOf(ascending.high)) {
		t.Error("different points gave the same parts")
	}
	if vectorOf(ascending.low) == vectorOf(ascending.high) {
		t.Error("different parts gave the same vector")
	}
	swapped := ascending.low
	swapped[alongX], swapped[alongZ] = swapped[alongZ], swapped[alongX]
	if swapped == ascending.low {
		t.Fatal("the low end has equal first and last parts, so a swap shows nothing")
	}
	if vectorOf(swapped) == vectorOf(ascending.low) {
		t.Error("parts in other places gave the same vector")
	}
	if parts(vectorOf(swapped)) != swapped {
		t.Errorf("the swapped parts came back as %v", parts(vectorOf(swapped)))
	}
}

// TestRaysOfOppositeWaysCrossOppositeBounds
//
//	tests: aimed
//	behaviour: a ray along z and the same ray back along z cross different bounds of a box first on z
//	anti-test of: TestARayIsMadeReadyAxisByAxis
//	added: 2026-12-10
func TestRaysOfOppositeWaysCrossOppositeBounds(t *testing.T) {
	along := aimed(boxRayIn(t, boxRowNamed(t, boxSightsFile, antiAlongName)))
	back := aimed(boxRayIn(t, boxRowNamed(t, boxSightsFile, antiBackName)))
	if along.entry[alongZ] == back.entry[alongZ] {
		t.Errorf("both cross bound %d first", along.entry[alongZ])
	}
}

// TestNoPointOfAFaceIsNearerThanItsNearest
//
//	tests: Mesh.closest, Mesh.pointAt
//	behaviour: no point of the right triangle found by scanning its weights is nearer than the mesh's
//	anti-test of: TestTheNearestPointOfAFaceIsInTheRegionItIsOver
//	added: 2026-12-10
func TestNoPointOfAFaceIsNearerThanItsNearest(t *testing.T) {
	made := mustMesh(t, vectorsIn(t, closestCornersFile), theOneFace(), nil,
		false)
	agreement := picked(t, closestAgreement)
	for _, row := range read(t, closestRegionsFile) {
		over := closestRowPoint(t, row)
		best := made.pointAt(nought, made.closest(nought, over)).Sub(over).Len()
		for one := range antiScanSteps + unity {
			for other := range antiScanSteps + unity - one {
				share := weights{float64(one) / antiScanSteps,
					float64(other) / antiScanSteps}
				share[third] = unity - share[first] - share[second]
				gap := made.pointAt(nought, share).Sub(over).Len()
				if gap < best-agreement {
					t.Fatalf("over %v the weights %v are nearer, %v, than %v",
						over, share, gap, best)
				}
			}
		}
	}
}

// TestWeightsThatDoNotSumToOneGiveAPointOffTheFace
//
//	tests: Mesh.pointAt
//	behaviour: weights of one each give the sum of the corners, not the middle that a third each give
//	anti-test of: TestThePointAtAFacesWeightsIsTheirSumOfCorners
//	added: 2026-12-10
func TestWeightsThatDoNotSumToOneGiveAPointOffTheFace(t *testing.T) {
	corners := vectorsIn(t, closestSumCornersFile)
	made := mustMesh(t, corners, theOneFace(), nil, false)
	sum := corners[first].Add(corners[second]).Add(corners[third])
	got := made.pointAt(nought, weights{unity, unity, unity})
	middle := made.pointAt(nought, weights{meshThird, meshThird, meshThird})
	if got.Sub(sum).Len() > antiTolerance || got.Sub(middle).Len() <
		antiTolerance {
		t.Errorf("weights of one each give %v, the sum %v, the middle %v",
			got, sum, middle)
	}
}

// TestTheNearestPointOfAFaceIsNotTheNearestOfItsNeighbour
//
//	tests: Mesh.closest, Mesh.pointAt
//	behaviour: over one face of a square of two, the nearest point is on that face, not the other's edge
//	anti-test of: TestTheNearestPointOfAFaceIsTheNearestInItsPlane
//	added: 2026-12-10
func TestTheNearestPointOfAFaceIsNotTheNearestOfItsNeighbour(t *testing.T) {
	faces := [][triangleCorners]int{{0, 1, 2}, {0, 2, 3}}
	made := mustMesh(t, aSquare(nought), faces, nil, false)
	over := maths.V(boxHalf/pair, unity-boxHalf/pair, unity)
	here := made.pointAt(unity, made.closest(unity, over))
	there := made.pointAt(nought, made.closest(nought, over))
	want := maths.V(over.X, over.Y, nought)
	if here.Sub(want).Len() > antiTolerance ||
		there.Sub(want).Len() < antiTolerance {
		t.Errorf("over %v the faces' nearest are %v and %v", over, here,
			there)
	}
}

// TestARunOfTwoIsNotCutWhereverItStands
//
//	tests: growing.cut
//	behaviour: faces 3 and 4 of a row of six, cut where the run of three is, are kept as one leaf
//	anti-test of: TestARunIsCutByItsFacesAndNotItsPlaceInTheOrder
//	added: 2026-12-10
func TestARunOfTwoIsNotCutWhereverItStands(t *testing.T) {
	row := cutRow(pickedCount(t, "cut-row-length"))
	corners, faces := strips(alongX, picked(t, "cut-narrow"), row...)
	grow, _ := growth(corners, faces)
	grow.tree.nodes = make([]node, unity, pickedCount(t, "cut-node-room"))
	from := pickedCount(t, "cut-run-from")
	grow.cut(nought, from, from+pair, pickedCount(t, "cut-run-depth"))
	want := fmt.Sprint(grow.tree.order[from : from+pair])
	if got := shape(*grow.tree, nought); got != want {
		t.Errorf("two faces are cut %s, not kept %s", got, want)
	}
}

// TestAMeshHasNoTreeUntilItIsAskedForOne
//
//	tests: New, Mesh.Points, Mesh.Faces, Mesh.Corners, Mesh.Bounds
//	behaviour: a mesh made, and asked its points, faces, corners and bounds, has no tree
//	anti-test of: TestTheTreeAccessorsGiveTheTreeRaysAreMetBy
//	added: 2026-12-10
func TestAMeshHasNoTreeUntilItIsAskedForOne(t *testing.T) {
	made, err := New(cubeCorners(), cubeFaces(), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = made.Points(), made.Faces()
	_, _, _ = made.Corners(nought)
	_ = made.Bounds()
	if len(made.tree.nodes) != nought {
		t.Errorf("a tree of %d nodes was grown", len(made.tree.nodes))
	}
}

// TestTreesOfDifferentMeshesAreNotTheSame
//
//	tests: grown
//	behaviour: the trees of two grids a cell apart in size differ in their nodes or their order
//	anti-test of: TestATreeGrownByManyIsTheTreeGrownByOne
//	added: 2026-12-10
func TestTreesOfDifferentMeshesAreNotTheSame(t *testing.T) {
	large := grown(gridPoints(gridCells), spansFaces(gridFaces(gridCells)))
	smallPoints := gridPoints(gridCells - unity)
	smallFaces := spansFaces(gridFaces(gridCells - unity))
	small := grown(smallPoints, smallFaces)
	if slices.Equal(large.nodes, small.nodes) &&
		slices.Equal(large.order, small.order) {
		t.Error("two grids of different sizes have the same tree")
	}
	spare := make(chan struct{}, gridSpare)
	byMany := grownBy(smallPoints, smallFaces, spare)
	if slices.Equal(large.nodes, byMany.nodes) &&
		slices.Equal(large.order, byMany.order) {
		t.Error("the large grid's tree is the small grid's grown by many")
	}
	if !slices.Equal(small.nodes, byMany.nodes) ||
		!slices.Equal(small.order, byMany.order) {
		t.Error("the small grid grown by many is not the small grid grown by one")
	}
}

// gridSpare is the places to spare when a grid's tree is grown by many.
const gridSpare = 8

// TestTheNearestFaceIsNotTheFaceWhoseBoxHoldsThePoint
//
//	tests: Mesh.nearest
//	behaviour: a point in a large triangle's box but just over a small one has the small one nearest
//	anti-test of: TestTheTreeFindsTheNearestFaceAskingEveryFace
//	added: 2026-12-10
func TestTheNearestFaceIsNotTheFaceWhoseBoxHoldsThePoint(t *testing.T) {
	corners := []maths.Vec{maths.V(0, 0, 0), maths.V(10, 0, 0),
		maths.V(0, 10, 0), maths.V(8, 8, 0), maths.V(9, 8, 0),
		maths.V(8, 9, 0)}
	faces := [][triangleCorners]int{{0, 1, 2}, {3, 4, 5}}
	made := mustMesh(t, corners, faces, nil, false)
	face, _, squared := made.nearest(maths.V(8.2, 8.2, 0.1))
	if face != unity || !(math.Abs(squared-0.01) <= antiTolerance) {
		t.Errorf("the nearest is face %d at %v, not face 1 at 0.01", face,
			squared)
	}
}

// TestOfTwoNotAsNearTheTreeFindsTheNearerFace
//
//	tests: Mesh.nearest
//	behaviour: a point a quarter unit off the middle toward the left face has the left face nearest
//	anti-test of: TestOfTwoAsNearTheTreeFindsTheFirstFace
//	added: 2026-12-10
func TestOfTwoNotAsNearTheTreeFindsTheNearerFace(t *testing.T) {
	made := mustMesh(t, vectorsIn(t, walkTwoNearCornersFile),
		facesInFile(t, walkTwoNearFacesFile), nil, false)
	face, _, squared := made.nearest(maths.V(-0.25, 0.25, 0.25))
	want := 0.75 * 0.75
	if face != unity || !(math.Abs(squared-want) <= antiTolerance) {
		t.Errorf("the nearest is face %d at %v, not face 1 at %v", face,
			squared, want)
	}
}

// TestANearerLaterFaceIsMetBeforeAnEarlierOne
//
//	tests: Mesh.Meet
//	behaviour: a ray up from below two squares meets the lower, though it is the later face
//	anti-test of: TestOfTwoAsNearTheFirstIsMet
//	added: 2026-12-10
func TestANearerLaterFaceIsMetBeforeAnEarlierOne(t *testing.T) {
	corners := append(aSquare(pair), aSquare(unity)...)
	faces := [][triangleCorners]int{{0, 1, 2}, {0, 2, 3}, {4, 5, 6},
		{4, 6, 7}}
	made := mustMesh(t, corners, faces, nil, false)
	ray := maths.NewRay(maths.V(0.75, 0.25, nought), maths.V(nought, nought,
		unity))
	met, ok := made.Meet(ray, nought, math.Inf(plusInfinity))
	if !ok || met.Face() != pair {
		t.Errorf("met %v face %d, not face 2", ok, met.Face())
	}
}

// TestFlatNormalsFaceTheSameWayWhereverTheFaceIsMet
//
//	tests: Mesh.facing
//	behaviour: a mesh given normals but not asked to blend them faces the face's own way everywhere
//	anti-test of: TestSmoothNormalsBlendWhereMet
//	added: 2026-12-10
func TestFlatNormalsFaceTheSameWayWhereverTheFaceIsMet(t *testing.T) {
	normals := vectorsIn(t, nearNormalsFile)
	made := mustMesh(t, aSquare(nought), theOneFace(), normals, false)
	up := maths.V(nought, nought, unity)
	for _, name := range []string{"corner", "middle"} {
		if got := made.facing(nought, nearWeights(t, name)); got != up {
			t.Errorf("at the %s it faces %v", name, got)
		}
	}
}

// TestARayAimedPastTheCubeMeetsNothing
//
//	tests: Mesh.Meet
//	behaviour: rays that run beside the cube on y or on z, or away from it, meet nothing
//	anti-test of: TestARayMeetsTheCubeWhereItIs
//	added: 2026-12-10
func TestARayAimedPastTheCubeMeetsNothing(t *testing.T) {
	made := cube(t)
	across := maths.V(-unity, nought, nought)
	rays := map[string]maths.Ray{
		"beside on y": maths.NewRay(maths.V(antiReach, antiPast, nought),
			across),
		"beside on z": maths.NewRay(maths.V(antiReach, nought, antiPast),
			across),
		"away": maths.NewRay(maths.V(antiReach, nought, nought),
			across.Neg()),
	}
	for name, ray := range rays {
		if _, ok := made.Meet(ray, nought, math.Inf(plusInfinity)); ok {
			t.Errorf("a ray %s met the cube", name)
		}
	}
}

// TestARayAimedThroughAMissingFaceSlipsOut
//
//	tests: Mesh.Hit
//	behaviour: a ray out through one face leaves the ball by it, and with that face missing has no hit
//	anti-test of: TestNoRaySlipsBetweenFaces
//	added: 2026-12-10
func TestARayAimedThroughAMissingFaceSlipsOut(t *testing.T) {
	halvings := pickedCount(t, "mesh-slip-halvings")
	made, corners, faces := ball(t, halvings)
	open := mustMesh(t, corners, faces[unity:], nil, false)
	one := faces[nought]
	middle := corners[one[first]].Add(corners[one[second]]).
		Add(corners[one[third]]).Scale(meshThird)
	ray := maths.NewRay(maths.V(nought, nought, nought), middle.Unit())
	reach := math.Inf(plusInfinity)
	if _, ok := made.Hit(ray, nought, reach); !ok {
		t.Error("the whole ball let the ray out")
	}
	if _, ok := open.Hit(ray, nought, reach); ok {
		t.Error("the ball with a face missing held the ray")
	}
}

// TestARayBesideABallOfFacesMissesIt
//
//	tests: Mesh.Hit
//	behaviour: a ray that runs a half unit past the unit ball's side meets nothing
//	anti-test of: TestABallOfFacesIsMetAtTheSphere
//	added: 2026-12-10
func TestARayBesideABallOfFacesMissesIt(t *testing.T) {
	made, _, _ := ball(t, pickedCount(t, "mesh-sphere-halvings"))
	start := picked(t, "mesh-sphere-start-radius")
	ray := maths.NewRay(maths.V(start, antiBesideBall, nought),
		maths.V(-unity, nought, nought))
	if _, ok := made.Hit(ray, nought, math.Inf(plusInfinity)); ok {
		t.Error("a ray beside the ball met it")
	}
}

// TestTheBoundsLeaveOutACornerNoFaceNames
//
//	tests: Mesh.Bounds
//	behaviour: a corner far from the cube that no face names is left out of its bounds
//	anti-test of: TestTheBoundsAreTheBoxRoundTheCorners
//	added: 2026-12-10
func TestTheBoundsLeaveOutACornerNoFaceNames(t *testing.T) {
	far := picked(t, "mesh-far-reach")
	corners := append(cubeCorners(), maths.V(far, far, far))
	made := mustMesh(t, corners, cubeFaces(), nil, false)
	if made.Bounds() != cube(t).Bounds() {
		t.Errorf("the bounds are %v", made.Bounds())
	}
}

// TestNearestAfterARayIsTheSameAsBeforeAnyRay
//
//	tests: Mesh.Distance
//	behaviour: a mesh a ray has met gives the same distance to a corner as one none has met, nought
//	anti-test of: TestNearestIsSafeBeforeAnyRay
//	added: 2026-12-10
func TestNearestAfterARayIsTheSameAsBeforeAnyRay(t *testing.T) {
	met := cube(t)
	down := maths.NewRay(maths.V(nought, nought, antiReach),
		maths.V(nought, nought, -unity))
	if _, ok := met.Hit(down, nought, math.Inf(plusInfinity)); !ok {
		t.Fatal("the ray missed the cube")
	}
	corner := cubeCorners()[first]
	if after, before := met.Distance(corner), cube(t).Distance(corner); after !=
		before || after != nought {
		t.Errorf("distance %v after a ray, %v before", after, before)
	}
}

// TestAPickerBuildsNoRenderTree
//
//	tests: Mesh.NewPicker, Picker.Hit
//	behaviour: working picks through a picker build no render tree on the mesh, where the mesh's own Hit does
//	anti-test of: TestPickerMatchesProducerHitAcrossFaceBlocks
//	added: 2026-11-27
func TestAPickerBuildsNoRenderTree(t *testing.T) {
	made := pickerGrid(t)
	picker := made.NewPicker()
	ray := maths.NewRay(maths.V(nought, nought, pair), maths.ZAxis.Neg())
	picker.Hit(ray, nought, math.Inf(plusInfinity))
	if len(made.tree.nodes) != nought {
		t.Fatal("working picks built the producer's render tree")
	}
	made.Hit(ray, nought, math.Inf(plusInfinity))
	if len(made.tree.nodes) == nought {
		t.Error("the mesh's own Hit built no tree")
	}
}

// TestASoundMeshIsNotRefused
//
//	tests: New
//	behaviour: a cube, two cubes apart, a tetrahedron and one named by two sets of places are made
//	anti-test of: TestEachRefusalIsToldApartByItsOwnReason
//	added: 2026-12-10
func TestASoundMeshIsNotRefused(t *testing.T) {
	apart := cubeAt(maths.V(antiReach, nought, nought))
	for name, each := range map[string]body{
		"a cube":              unitCube(),
		"two cubes apart":     together(unitCube(), apart),
		"a tetrahedron":       plainTetrahedron(),
		"a split tetrahedron": splitTetrahedron(),
	} {
		if _, err := each.made(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAnErrorOfAnotherKindIsNotAMeshRefusal
//
//	tests: package
//	behaviour: an error that is not one of the mesh's reasons, bare or wrapped, is not a refusal of a mesh
//	anti-test of: TestEveryReasonWrapsErrMesh
//	added: 2026-12-10
func TestAnErrorOfAnotherKindIsNotAMeshRefusal(t *testing.T) {
	other := errors.New("not a mesh")
	for name, each := range map[string]error{
		"bare":    other,
		"wrapped": fmt.Errorf("read: %w", io.EOF),
	} {
		if errors.Is(each, ErrMesh) {
			t.Errorf("%s: %v is a refusal of a mesh", name, each)
		}
	}
}

// TestFacesOfASkewSolidFillUnequalSharesFromItsMiddle
//
//	tests: Mesh.solidAngle
//	behaviour: seen from the mean of its corners, a skew tetrahedron's faces fill unequal shares
//	anti-test of: TestRegularFacesFillEqualSharesFromTheMiddle
//	added: 2026-12-10
func TestFacesOfASkewSolidFillUnequalSharesFromItsMiddle(t *testing.T) {
	skew := solidMesh(t, solidSkew)
	var sum maths.Vec
	corners := solidCorners(t, solidSkew)
	for _, corner := range corners {
		sum = sum.Add(corner)
	}
	middle := sum.Scale(unity / float64(len(corners)))
	least, most := math.Inf(plusInfinity), math.Inf(-plusInfinity)
	for i := range skew.faces {
		angle := skew.solidAngle(i, middle)
		least, most = math.Min(least, angle), math.Max(most, angle)
	}
	if !(most-least > picked(t, "solid-tolerance")) {
		t.Errorf("every face fills about %v", least)
	}
}

// TestGrowersGrowAndStoreWhenTheShelfHoldsNothing
//
//	tests: Growers.Grow, KeepTreesOn, TreesKept
//	behaviour: growers over a shelf holding nothing grow the tree, store it under its key, count one
//	anti-test of: TestGrowersTakeTheTreeFromTheShelfToo
//	added: 2026-12-10
func TestGrowersGrowAndStoreWhenTheShelfHoldsNothing(t *testing.T) {
	made := keptGrid(t)
	want := grown(made.points, made.faces)
	shelf := shelving(t)
	shelf.EXPECT().Look(gomock.Any()).Return(nil, nil)
	shelf.EXPECT().Store(gomock.Any(), packTree(want)).Return(nil)
	NewGrowers(pair).Grow(made)
	sameTrees(t, "growers", want, made.tree)
	if tally := TreesKept(); tally != (KeptTally{Grown: unity}) {
		t.Fatalf("tally %+v, not one grown", tally)
	}
}

// TestAPieceTurnedInsideOutHoldsMinusItsVolume
//
//	tests: volume
//	behaviour: the unit cube with every face turned in holds minus what it held turned out
//	anti-test of: TestAClosedPiecesVolumeIsSixTimesTheSpaceItHolds
//	added: 2026-12-10
func TestAPieceTurnedInsideOutHoldsMinusItsVolume(t *testing.T) {
	turned := turnedIn(unitCube())
	faces := narrowed(turned)
	got := volume(turned.corners, faces, everyFace(len(faces)))
	want := -picked(t, "wind-cube-volume")
	if !(math.Abs(got-want) <= picked(t, "slack")) {
		t.Errorf("the cube turned in holds %v, not %v", got, want)
	}
}

// TestAFaceNamingAPointNowhereIsRefusedNotPlaced
//
//	tests: New
//	behaviour: a face naming a corner that is not a number is refused; one no face names is not
//	anti-test of: TestAPointNoFaceNamesTakesNoPlace
//	added: 2026-12-10
func TestAFaceNamingAPointNowhereIsRefusedNotPlaced(t *testing.T) {
	corners := []maths.Vec{maths.V(math.NaN(), nought, nought),
		maths.V(nought, nought, nought), maths.V(unity, nought, nought)}
	_, err := New(corners, theOneFace(), nil, false)
	if !errors.Is(err, errNotPoint) {
		t.Errorf("a face naming a corner nowhere: %v", err)
	}
}
