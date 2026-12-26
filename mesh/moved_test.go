package mesh

import (
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// twiceLoose is a tree that is twice the work for a ray.
const twiceLoose = 2

// bent is points rolled up about an axis below them, so much to the metre: a
// sheet that is flat to one that is most of a tube.
func bent(points []maths.Vec, much float64) []maths.Vec {
	made := make([]maths.Vec, len(points))
	for i, p := range points {
		turn, out := p.X*much, 1/much+p.Y
		made[i] = maths.V(math.Sin(turn)*out, math.Cos(turn)*out-1/much, p.Z)
	}
	return made
}

// movedFrom is a grid, and the same grid bent.
func movedFrom(t *testing.T, much float64) (still, moved *Mesh) {
	t.Helper()
	still = keptGrid(t)
	moved, err := still.Moved(bent(still.points, much), nil)
	if err != nil {
		t.Fatal(err)
	}
	return still, moved
}

// raysAt is rays from all round a mesh toward places on it.
func raysAt(made *Mesh, many int) []maths.Ray {
	draw := rand.New(rand.NewPCG(7, 11))
	around := made.Bounds()
	middle := around.Min.Add(around.Max).Scale(.5)
	far := around.Max.Sub(around.Min).Len()
	rays := make([]maths.Ray, many)
	for i := range rays {
		way := maths.V(draw.NormFloat64(), draw.NormFloat64(),
			draw.NormFloat64()).Unit()
		from := middle.Add(way.Scale(far))
		to := made.points[draw.IntN(len(made.points))]
		rays[i] = maths.NewRay(from, to.Sub(from).Unit())
	}
	return rays
}

// TestAMovedMeshIsMetAsOneMadeThere
//
//	tests: Mesh.Moved, tree.refitted, Mesh.Meet
//	behaviour: refitted and rebuilt meshes return the same face and distance for each ray
//	added: 2026-12-23
func TestAMovedMeshIsMetAsOneMadeThere(t *testing.T) {
	still, moved := movedFrom(t, 3)
	fresh, err := New(moved.points, gridFaces(gridCells), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	met := 0
	for i, ray := range raysAt(moved, 4000) {
		one, hit := moved.Meet(ray, 0, math.Inf(1))
		other, want := fresh.Meet(ray, 0, math.Inf(1))
		if hit != want || one != other {
			t.Fatalf("ray %d meets %v %v, and a new mesh %v %v", i, hit, one,
				want, other)
		}
		if hit {
			met++
		}
	}
	if met < 1000 {
		t.Errorf("only %d rays met anything", met)
	}
	if moved.Bounds() != fresh.Bounds() || moved.Closed() != still.Closed() {
		t.Error("its bounds, or whether it is closed, are not a new mesh's")
	}
}

// TestAMovedMeshKeepsTheOrderOfItsFaces
//
//	tests: Mesh.Moved, Mesh.SharesOrder, Mesh.TreeFace
//	behaviour: successive moves preserve face order and a return to rest restores the tree
//	added: 2026-12-23
func TestAMovedMeshKeepsTheOrderOfItsFaces(t *testing.T) {
	still, moved := movedFrom(t, 3)
	again, err := moved.Moved(bent(still.points, 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	if !still.SharesOrder(moved) || !again.SharesOrder(moved) {
		t.Error("a moved mesh does not say it shares its order")
	}
	still.ensureTree()
	for _, each := range []*Mesh{moved, again} {
		each.ensureTree()
		if !slices.Equal(each.tree.order, still.tree.order) {
			t.Error("the faces are in another order")
		}
		if err := each.tree.sound(each.points, each.faces); err != nil {
			t.Error(err)
		}
	}
	nowhere, err := moved.Moved(still.points, nil)
	if err != nil {
		t.Fatal(err)
	}
	nowhere.ensureTree()
	sameTrees(t, "moved nowhere", still.tree, nowhere.tree)
}

// TestAMovedTreeIsNotShelved
//
//	tests: Mesh.Moved, KeepTreesOn
//	behaviour: with keeping on, the first mesh's tree is looked for and stored once, and no moved one ever is
//	added: 2026-12-23
func TestAMovedTreeIsNotShelved(t *testing.T) {
	still := keptGrid(t)
	shelf := shelving(t)
	key := treeKey(still.points, still.faces)
	shelf.EXPECT().Look(key).Return(nil, nil).Times(1)
	shelf.EXPECT().Store(key, packTree(grown(still.points, still.faces))).
		Return(nil).Times(1)
	for much := 1.; much < 5; much++ {
		moved, err := still.Moved(bent(still.points, much), nil)
		if err != nil {
			t.Fatal(err)
		}
		GrowAll([]*Mesh{moved}, 4)
	}
}

// TestATreeGrowsLooseAsItsFacesPart
//
//	tests: Mesh.Loose
//	behaviour: rest has unit cost, gentle bends stay below double and shuffled corners exceed it
//	added: 2026-12-23
func TestATreeGrowsLooseAsItsFacesPart(t *testing.T) {
	// the grid is as many units across as it has cells: a tenth of a turn
	still, moved := movedFrom(t, math.Pi/5/gridCells)
	nowhere, err := still.Moved(still.points, nil)
	if err != nil {
		t.Fatal(err)
	}
	if still.Loose() != 1 || nowhere.Loose() != 1 {
		t.Errorf("standing still it is %v and %v loose", still.Loose(),
			nowhere.Loose())
	}
	if loose := moved.Loose(); !(loose > 0 && loose < twiceLoose) {
		t.Errorf("bent a little it is %v loose", loose)
	}
	draw := rand.New(rand.NewPCG(3, 5))
	strewn := slices.Clone(still.points)
	draw.Shuffle(len(strewn), func(i, j int) {
		strewn[i], strewn[j] = strewn[j], strewn[i]
	})
	thrown, err := still.Moved(strewn, nil)
	if err != nil {
		t.Fatal(err)
	}
	if loose := thrown.Loose(); loose < 2*twiceLoose {
		t.Errorf("with its corners strewn it is only %v loose", loose)
	}
}

// TestAMovedTreeDoesNotRememberTheMovesBefore
//
//	tests: Mesh.Moved, tree.refitted
//	behaviour: direct and indirect moves to the same pose produce identical tree bounds
//	added: 2026-12-24
func TestAMovedTreeDoesNotRememberTheMovesBefore(t *testing.T) {
	still, straight := movedFrom(t, 3)
	round, err := still.Moved(bent(still.points, 9), nil)
	if err != nil {
		t.Fatal(err)
	}
	round.ensureTree()
	if round, err = round.Moved(straight.points, nil); err != nil {
		t.Fatal(err)
	}
	straight.ensureTree()
	round.ensureTree()
	sameTrees(t, "moved by way of another pose", straight.tree, round.tree)
}

// TestAMoveThatCannotBeMadeIsRefused
//
//	tests: Mesh.Moved
//	behaviour: invalid counts, nonfinite corners, collapsed faces and fibres prevent movement
//	anti-test of: TestAMovedMeshIsMetAsOneMadeThere
//	added: 2026-12-23
func TestAMoveThatCannotBeMadeIsRefused(t *testing.T) {
	still := keptGrid(t)
	if _, err := still.Moved(still.points[1:], nil); !errors.Is(err, ErrMesh) {
		t.Errorf("a corner short: %v", err)
	}
	if _, err := still.Moved(still.points, still.points); !errors.Is(err, errNormalCount) {
		t.Errorf("normals it has none of: %v", err)
	}
	nowhere := slices.Clone(still.points)
	nowhere[still.faces[5][1]].Y = math.NaN()
	if _, err := still.Moved(nowhere, nil); !errors.Is(err, errNotPoint) {
		t.Errorf("a corner that is nowhere: %v", err)
	}
	drawn := slices.Clone(still.points)
	drawn[still.faces[5][1]] = drawn[still.faces[5][0]]
	if _, err := still.Moved(drawn, nil); !errors.Is(err, errNoArea) {
		t.Errorf("a face drawn to a line: %v", err)
	}
	hairs := fibreCube(t)
	if _, err := hairs.Moved(hairs.points, hairs.normals); !errors.Is(err, ErrMesh) {
		t.Errorf("fibres: %v", err)
	}
	if still.SharesOrder(keptGrid(t)) {
		t.Error("two meshes made apart say they share an order")
	}
}

// BenchmarkMoved is a mesh moved and its tree refitted, against one made new.
func BenchmarkMoved(b *testing.B) {
	points, faces := gridPoints(700), gridFaces(700)
	still, err := New(points, faces, nil, false)
	if err != nil {
		b.Fatal(err)
	}
	still.ensureTree()
	there := bent(points, 1)
	b.Run("moved", func(b *testing.B) {
		for b.Loop() {
			made, err := still.Moved(there, nil)
			if err != nil {
				b.Fatal(err)
			}
			made.ensureTree()
		}
	})
	b.Run("new", func(b *testing.B) {
		for b.Loop() {
			made, err := New(there, faces, nil, false)
			if err != nil {
				b.Fatal(err)
			}
			GrowAll([]*Mesh{made}, 8)
		}
	})
}

// TestMovingWeldedCornersTogether
//
//	tests: Mesh.Moved
//	behaviour: duplicate corners moving together keep the tetrahedron closed
//	anti-test of: TestMovingWeldedCornersApart
//	added: 2026-12-25
func TestMovingWeldedCornersTogether(t *testing.T) {
	shape := splitTetrahedron()
	made, err := New(shape.corners, shape.faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for i := range shape.corners {
		shape.corners[i] = shape.corners[i].Add(maths.Up)
	}
	moved, err := made.Moved(shape.corners, nil)
	if err != nil || !moved.Closed() {
		t.Fatalf("lost weld: %v", err)
	}
}

// TestMovingWeldedCornersApart
//
//	tests: Mesh.Moved, Mesh.WithColours
//	behaviour: a second move cannot split a seam even when the faces retain area
//	anti-test of: TestMovingWeldedCornersTogether
//	added: 2026-12-25
func TestMovingWeldedCornersApart(t *testing.T) {
	shape := splitTetrahedron()
	made, err := New(shape.corners, shape.faces, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	moved, err := made.Moved(shape.corners, nil)
	if err != nil {
		t.Fatal(err)
	}
	colours, err := NewVertexColour(ColourSRGB, ColourAuthoredAlbedo, make([][3]float32, len(shape.corners)))
	if err != nil {
		t.Fatal(err)
	}
	coloured, err := moved.WithColours(colours)
	if err != nil {
		t.Fatal(err)
	}
	shape.corners[4].X += 0.1
	if _, err = coloured.Moved(shape.corners, nil); !errors.Is(err, ErrMesh) {
		t.Fatalf("split coloured seam: %v", err)
	}
	if _, err = moved.Moved(shape.corners, nil); !errors.Is(err, ErrMesh) {
		t.Fatalf("split seam: %v", err)
	}
}

// TestIndependentMeshesDoNotShareOrder
//
//	tests: Mesh.SharesOrder
//	behaviour: two independent constructions have distinct tree origins
//	anti-test of: TestAMovedMeshKeepsTheOrderOfItsFaces
//	added: 2026-12-25
func TestIndependentMeshesDoNotShareOrder(t *testing.T) {
	if keptGrid(t).SharesOrder(keptGrid(t)) {
		t.Fatal("independent meshes share an origin")
	}
}

// TestRebuiltPosesAreShelved
//
//	tests: Mesh.Moved, KeepTreesOn
//	behaviour: rebuilding the moved geometry stores a tree under the new positions
//	anti-test of: TestAMovedTreeIsNotShelved
//	added: 2026-12-25
func TestRebuiltPosesAreShelved(t *testing.T) {
	_, moved := movedFrom(t, 3)
	rebuilt, err := New(moved.points, gridFaces(gridCells), nil, false)
	if err != nil {
		t.Fatal(err)
	}
	shelf := shelving(t)
	key := treeKey(rebuilt.points, rebuilt.faces)
	shelf.EXPECT().Look(key).Return(nil, nil)
	shelf.EXPECT().Store(key, packTree(grown(rebuilt.points, rebuilt.faces))).Return(nil)
	rebuilt.ensureTree()
}

// TestTranslationPreservesTreeCost
//
//	tests: Mesh.Loose
//	behaviour: moving all corners equally keeps the tree tight
//	anti-test of: TestATreeGrowsLooseAsItsFacesPart
//	added: 2026-12-25
func TestTranslationPreservesTreeCost(t *testing.T) {
	still := keptGrid(t)
	points := slices.Clone(still.points)
	for i := range points {
		points[i] = points[i].Add(maths.Up)
	}
	moved, err := still.Moved(points, nil)
	if err != nil {
		t.Fatal(err)
	}
	if got := moved.Loose(); math.Abs(got-1) > 1e-6 {
		t.Errorf("translation cost %g", got)
	}
}

// TestDifferentFinalPosesHaveDifferentBounds
//
//	tests: Mesh.Moved, tree.refitted
//	behaviour: changing the final pose changes the refitted bounds
//	anti-test of: TestAMovedTreeDoesNotRememberTheMovesBefore
//	added: 2026-12-25
func TestDifferentFinalPosesHaveDifferentBounds(t *testing.T) {
	still, moved := movedFrom(t, 3)
	other, err := moved.Moved(bent(still.points, 9), nil)
	if err != nil {
		t.Fatal(err)
	}
	moved.ensureTree()
	other.ensureTree()
	if moved.tree.nodes[0].bounds == other.tree.nodes[0].bounds {
		t.Fatal("stale root bounds")
	}
}
