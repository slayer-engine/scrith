package repair

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/printcheck"
	"github.com/slayer-engine/scrith/scene/voxel"
)

func failRaw([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error) {
	return nil, errors.New("raw build failed")
}

func failGrid(maths.Vec, float64) (*voxel.Grid, error) {
	return nil, errors.New("grid build failed")
}

// boxRaw builds a closed box [origin, origin+size].
func boxRaw(origin, size maths.Vec, flip bool) ([]maths.Vec, [][3]uint32) {
	x0, y0, z0 := origin.X, origin.Y, origin.Z
	x1, y1, z1 := x0+size.X, y0+size.Y, z0+size.Z
	pts := []maths.Vec{
		maths.V(x0, y0, z0), maths.V(x1, y0, z0),
		maths.V(x1, y1, z0), maths.V(x0, y1, z0),
		maths.V(x0, y0, z1), maths.V(x1, y0, z1),
		maths.V(x1, y1, z1), maths.V(x0, y1, z1),
	}
	tris := [][3]uint32{
		{0, 2, 1}, {0, 3, 2}, // -Z (indices 0,1)
		{4, 5, 6}, {4, 6, 7}, // +Z
		{0, 1, 5}, {0, 5, 4}, // -Y
		{3, 7, 6}, {3, 6, 2}, // +Y
		{0, 4, 7}, {0, 7, 3}, // -X
		{1, 2, 6}, {1, 6, 5}, // +X
	}
	if flip {
		for i := range tris {
			tris[i][1], tris[i][2] = tris[i][2], tris[i][1]
		}
	}
	return pts, tris
}

// sphereCloud builds a Fibonacci-lattice point cloud on a sphere of radius r.
func sphereCloud(t *testing.T, n int, r float64, withNormals, withAttrs bool) *mesh.PointCloud {
	t.Helper()
	pts := make([]maths.Vec, n)
	var norms []maths.Vec
	if withNormals {
		norms = make([]maths.Vec, n)
	}
	var rgb [][3]float32
	var conf []float32
	if withAttrs {
		rgb = make([][3]float32, n)
		conf = make([]float32, n)
	}
	golden := math.Pi * (3 - math.Sqrt(5))
	for i := range n {
		y := 1 - (float64(i)+0.5)*2/float64(n)
		rad := math.Sqrt(max(0, 1-y*y))
		theta := golden * float64(i)
		dir := maths.V(math.Cos(theta)*rad, y, math.Sin(theta)*rad)
		pts[i] = dir.Scale(r)
		if withNormals {
			norms[i] = dir
		}
		if withAttrs {
			rgb[i] = [3]float32{0.3, 0.6, 0.9}
			conf[i] = 0.95
		}
	}
	var vc *mesh.VertexColour
	if withAttrs {
		var err error
		vc, err = mesh.NewVertexColour(mesh.ColourSRGB, mesh.ColourObservedRadiance, rgb)
		if err != nil {
			t.Fatal(err)
		}
	}
	pc, err := mesh.NewPointCloud(pts, mesh.PointCloudOptions{
		Normals:    norms,
		Colours:    vc,
		Confidence: conf,
	})
	if err != nil {
		t.Fatal(err)
	}
	return pc
}

// TestBudgetChecksGridDimensionsAndMemoryBeforeAllocation
//
//	tests: DefaultBudget, Budget
//	behaviour: valid grid dimensions pass budget checks and report exact sample and byte counts
//	added: 2026-12-11
func TestBudgetChecksGridDimensionsAndMemoryBeforeAllocation(t *testing.T) {
	b, err := Budget{}.resolved()
	if err != nil || b != DefaultBudget() {
		t.Fatalf("resolved default budget mismatch: %+v, %v", b, err)
	}
	samples, bytes, err := checkGridBudget([3]int{10, 20, 30}, 16, b)
	if err != nil || samples != 6000 || bytes != 96000 {
		t.Fatalf("checkGridBudget = (%d, %d, %v)", samples, bytes, err)
	}
}

// TestBudgetRefusesNegativeOverSampleOverMemoryAndOverflowingGrids
//
//	tests: DefaultBudget, Budget
//	behaviour: negative limits, invalid dimensions, sample/byte overages, and int64 overflows fail
//	anti-test of: TestBudgetChecksGridDimensionsAndMemoryBeforeAllocation
//	added: 2026-12-11
func TestBudgetRefusesNegativeOverSampleOverMemoryAndOverflowingGrids(t *testing.T) {
	if _, err := (Budget{MaxFieldSamples: -1}).resolved(); err == nil {
		t.Fatal("negative budget accepted")
	}
	def := DefaultBudget()
	if _, _, err := checkGridBudget([3]int{0, 10, 10}, 16, def); err == nil {
		t.Fatal("zero grid dimension accepted")
	}
	if _, _, err := checkGridBudget([3]int{10, 10, 10}, 0, def); err == nil {
		t.Fatal("zero bytesPerSample accepted")
	}
	if _, _, err := checkGridBudget([3]int{1 << 25, 1 << 25, 1 << 25}, 16, def); err == nil {
		t.Fatal("overflowing sample count accepted")
	}
	if _, _, err := checkGridBudget([3]int{1000, 1000, 1000}, 16, def); err == nil {
		t.Fatal("over-sample grid accepted")
	}
	if _, _, err := checkGridBudget([3]int{100, 100, 100}, math.MaxInt64/10, Budget{MaxFieldSamples: 10_000_000, MaxWorkingBytes: math.MaxInt64}); err == nil {
		t.Fatal("overflowing working bytes accepted")
	}
	if _, _, err := checkGridBudget([3]int{10, 10, 10}, 16, Budget{MaxFieldSamples: 10_000, MaxWorkingBytes: 100}); err == nil {
		t.Fatal("over-memory grid accepted")
	}
}

// TestWeldMergesExactAndToleranceVerticesAndBlendsColours
//
//	tests: Weld
//	behaviour: exact and tolerance welding merge vertices, blend sRGB colours, and drop degenerates
//	added: 2026-12-11
func TestWeldMergesExactAndToleranceVerticesAndBlendsColours(t *testing.T) {
	// Duplicate vertex soup: two triangles sharing an edge with duplicated vertices + a sliver triangle.
	pts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(0, 2, 0),
		maths.V(2, 0, 0), maths.V(2, 2, 0), maths.V(0, 2, 0), // exact duplicates of (2,0,0) & (0,2,0)
		maths.V(0, 0, 0.005), // near duplicate of (0,0,0)
	}
	tris := [][3]uint32{{0, 1, 2}, {3, 4, 5}, {0, 6, 1}}
	norms := make([]maths.Vec, len(pts))
	for i := range norms {
		norms[i] = maths.V(0, 0, 1)
	}
	rgb := [][3]float32{
		{0.02, 0.02, 0.02}, {0.8, 0.2, 0.1}, {0.1, 0.8, 0.2},
		{0.2, 0.8, 0.1}, {0.5, 0.5, 0.5}, {0.1, 0.8, 0.2},
		{1.0, 1.0, 1.0},
	}
	vc, err := mesh.NewVertexColour(mesh.ColourSRGB, mesh.ColourObservedRadiance, rgb)
	if err != nil {
		t.Fatal(err)
	}
	conf := []float32{1, 1, 1, 0, 1, 1, 0.5}
	inf := []uint8{0, 1, 0}
	raw, err := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{
		Normals: norms, Colours: vc, Confidence: conf, Inferred: inf,
	})
	if err != nil {
		t.Fatal(err)
	}
	// Exact weld merges 2 exact duplicate pairs (7 -> 5 vertices).
	exact, eRep, err := Weld(raw, 0)
	if err != nil || eRep.OutputVertices != 5 || exact.TriangleCount() != 3 {
		t.Fatalf("exact weld failed: rep=%+v err=%v", eRep, err)
	}
	// Tolerance weld (0.01) merges vertex 6 into vertex 0 and drops collapsed triangle (0,6,1).
	tolOut, tRep, err := Weld(raw, 0.01)
	if err != nil || tRep.OutputVertices != 4 || tRep.DroppedDegenerate != 1 || tolOut.TriangleCount() != 2 {
		t.Fatalf("tolerance weld failed: rep=%+v err=%v", tRep, err)
	}
	if tolOut.Colours() == nil || tolOut.Colours().Space() != mesh.ColourSRGB || tolOut.Inferred()[1] != 1 {
		t.Fatal("tolerance weld lost colour or inferred attributes")
	}
	// Also cover collinear zero-area drop (distinct indices that become collinear) and clamp01 edge values.
	collinear, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0), maths.V(0, 1, 0)},
		[][3]uint32{{0, 1, 2}, {0, 1, 3}},
		mesh.RawSurfaceOptions{},
	)
	if _, cRep, err := Weld(collinear, 0); err != nil || cRep.DroppedDegenerate != 1 {
		t.Fatalf("collinear degenerate was not dropped: %+v, %v", cRep, err)
	}
	if clamp01(-1) != 0 || clamp01(2) != 1 || clamp01(0.5) != 0.5 {
		t.Fatal("clamp01 failed")
	}
}

// TestWeldRefusesNilInvalidToleranceAndTotalCollapse
//
//	tests: Weld
//	behaviour: nil surfaces, negative tolerances, and welds that collapse every triangle are refused
//	anti-test of: TestWeldMergesExactAndToleranceVerticesAndBlendsColours
//	added: 2026-12-11
func TestWeldRefusesNilInvalidToleranceAndTotalCollapse(t *testing.T) {
	if _, _, err := Weld(nil, 0); err == nil {
		t.Fatal("nil surface accepted")
	}
	raw, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(0.1, 0, 0), maths.V(0, 0.1, 0)},
		[][3]uint32{{0, 1, 2}}, mesh.RawSurfaceOptions{},
	)
	if _, _, err := Weld(raw, -0.1); err == nil {
		t.Fatal("negative tolerance accepted")
	}
	if _, _, err := Weld(raw, 1.0); err == nil {
		t.Fatal("total collapse weld accepted")
	}
	if _, _, err := weldWith(raw, 0, failRaw); err == nil {
		t.Fatal("weldWith did not propagate build error")
	}
}

// TestPruneComponentsFiltersByAreaExtentTrianglesConfidenceAndLargest
//
//	tests: PruneComponents
//	behaviour: small or low-confidence components are pruned while kept geometry and attributes compact
//	added: 2026-12-11
func TestPruneComponentsFiltersByAreaExtentTrianglesConfidenceAndLargest(t *testing.T) {
	// 4 disconnected components: large high-conf, medium high-conf, medium low-conf, tiny speck.
	p1, t1 := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false) // area 600
	p2, t2 := boxRaw(maths.V(20, 0, 0), maths.V(4, 4, 4), false)   // area 96
	p3, t3 := boxRaw(maths.V(40, 0, 0), maths.V(4, 4, 4), false)   // area 96, low conf
	p4 := []maths.Vec{maths.V(60, 0, 0), maths.V(60.1, 0, 0), maths.V(60, 0.1, 0)}
	t4 := [][3]uint32{{0, 1, 2}}

	pts := append(append(append(p1, p2...), p3...), p4...)
	var tris [][3]uint32
	tris = append(tris, t1...)
	for _, tr := range t2 {
		tris = append(tris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	for _, tr := range t3 {
		tris = append(tris, [3]uint32{tr[0] + 16, tr[1] + 16, tr[2] + 16})
	}
	for _, tr := range t4 {
		tris = append(tris, [3]uint32{tr[0] + 24, tr[1] + 24, tr[2] + 24})
	}
	norms := make([]maths.Vec, len(pts))
	rgb := make([][3]float32, len(pts))
	conf := make([]float32, len(pts))
	for i := range pts {
		norms[i] = maths.V(0, 0, 1)
		rgb[i] = [3]float32{0.4, 0.5, 0.6}
		conf[i] = 0.9
		if i >= 16 && i < 24 {
			conf[i] = 0.1
		}
	}
	vc, _ := mesh.NewVertexColour(mesh.ColourLinearSRGB, mesh.ColourAuthoredAlbedo, rgb)
	inf := make([]uint8, len(tris))
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{
		Normals: norms, Colours: vc, Confidence: conf, Inferred: inf,
	})
	pruned, rep, err := PruneComponents(raw, PruneOptions{
		MinArea:           1,
		MinTriangles:      2,
		MinExtent:         1,
		MinMeanConfidence: 0.5,
		KeepLargest:       1,
	})
	if err != nil || rep.InputComponents != 4 || rep.OutputComponents != 1 ||
		rep.RemovedComponents != 3 || pruned.TriangleCount() != 12 {
		t.Fatalf("PruneComponents failed: rep=%+v err=%v", rep, err)
	}
	// Tie-break on equal area when KeepLargest == 2 across 3 equal-area boxes.
	pa, ta := boxRaw(maths.V(0, 0, 0), maths.V(2, 2, 2), false)
	pb, tb := boxRaw(maths.V(10, 0, 0), maths.V(2, 2, 2), false)
	pc, tc := boxRaw(maths.V(20, 0, 0), maths.V(2, 2, 2), false)
	tiePts := append(append(pa, pb...), pc...)
	tieTris := append([][3]uint32(nil), ta...)
	for _, tr := range tb {
		tieTris = append(tieTris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	for _, tr := range tc {
		tieTris = append(tieTris, [3]uint32{tr[0] + 16, tr[1] + 16, tr[2] + 16})
	}
	tieRaw, _ := mesh.NewRawSurface(tiePts, tieTris, mesh.RawSurfaceOptions{})
	if _, tRep, err := PruneComponents(tieRaw, PruneOptions{KeepLargest: 2}); err != nil || tRep.OutputComponents != 2 {
		t.Fatalf("equal-area KeepLargest failed: %+v, %v", tRep, err)
	}
}

// TestPruneComponentsRefusesNilBadThresholdsAndEmptyResult
//
//	tests: PruneComponents
//	behaviour: nil surfaces, invalid thresholds, and options that remove all components fail
//	anti-test of: TestPruneComponentsFiltersByAreaExtentTrianglesConfidenceAndLargest
//	added: 2026-12-11
func TestPruneComponentsRefusesNilBadThresholdsAndEmptyResult(t *testing.T) {
	if _, _, err := PruneComponents(nil, PruneOptions{}); err == nil {
		t.Fatal("nil surface accepted")
	}
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(2, 2, 2), false)
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if _, _, err := PruneComponents(raw, PruneOptions{MinArea: -1}); err == nil {
		t.Fatal("negative MinArea accepted")
	}
	if _, _, err := PruneComponents(raw, PruneOptions{MinArea: 1000}); err == nil {
		t.Fatal("all-removed prune accepted")
	}
	if _, _, err := pruneWith(raw, PruneOptions{}, failRaw); err == nil {
		t.Fatal("pruneWith did not propagate build error")
	}
}

// TestOrientShellsFixesInconsistentAndInvertedClosedShells
//
//	tests: OrientShells
//	behaviour: scrambled and inside-out closed boxes become consistently outward-oriented
//	added: 2026-12-11
func TestOrientShellsFixesInconsistentAndInvertedClosedShells(t *testing.T) {
	// Start with a cleanly inverted closed box (hits closed && vol6 < 0 flip) and a scrambled box.
	invPts, invTris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), true)
	invRaw, _ := mesh.NewRawSurface(invPts, invTris, mesh.RawSurfaceOptions{})
	invFixed, invRep, err := OrientShells(invRaw)
	if err != nil || invRep.FlippedTriangles != 12 {
		t.Fatalf("inverted box OrientShells failed: rep=%+v err=%v", invRep, err)
	}
	if m, err := invFixed.ToMesh(false); err != nil || !m.Closed() {
		t.Fatalf("flipped inverted box failed canonical mesh validation: %v", err)
	}
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), true)
	tris[0][1], tris[0][2] = tris[0][2], tris[0][1]
	tris[5][1], tris[5][2] = tris[5][2], tris[5][1]
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	fixed, rep, err := OrientShells(raw)
	if err != nil || rep.ConflictingEdges != 0 || rep.FlippedTriangles == 0 {
		t.Fatalf("OrientShells failed: rep=%+v err=%v", rep, err)
	}
	if m, err := fixed.ToMesh(false); err != nil || !m.Closed() {
		t.Fatalf("oriented box failed canonical mesh validation: %v", err)
	}
	// Open sheet with 1 flipped triangle aligns cleanly without volume inversion.
	sheet, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(1, 1, 0), maths.V(0, 1, 0)},
		[][3]uint32{{0, 1, 2}, {0, 3, 2}}, // second tri runs shared edge (0,2) same way
		mesh.RawSurfaceOptions{},
	)
	if _, sRep, err := OrientShells(sheet); err != nil || sRep.ConflictingEdges != 0 || sRep.FlippedTriangles != 1 {
		t.Fatalf("open sheet orient failed: %+v, %v", sRep, err)
	}
}

// TestOrientShellsRefusesNilAndReportsNonOrientableConflict
//
//	tests: OrientShells
//	behaviour: nil input fails and a non-orientable Möbius strip reports a nonzero conflict fraction
//	anti-test of: TestOrientShellsFixesInconsistentAndInvertedClosedShells
//	added: 2026-12-11
func TestOrientShellsRefusesNilAndReportsNonOrientableConflict(t *testing.T) {
	if _, _, err := OrientShells(nil); err == nil {
		t.Fatal("nil surface accepted")
	}
	// Closed 3-strip Möbius loop (non-orientable): 6 vertices, 6 triangles.
	pts := []maths.Vec{
		maths.V(2, 0, 0), maths.V(3, 0, 0),
		maths.V(-1, 1.7, 0.3), maths.V(-1.5, 2.5, -0.3),
		maths.V(-1, -1.7, -0.3), maths.V(-1.5, -2.5, 0.3),
	}
	// Segment 0->1: (0,1)->(2,3); 1->2: (2,3)->(4,5); 2->0 twisted: (4,5)->(1,0).
	tris := [][3]uint32{
		{0, 1, 3}, {0, 3, 2},
		{2, 3, 5}, {2, 5, 4},
		{4, 5, 0}, {4, 0, 1},
	}
	mobius, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	_, rep, err := OrientShells(mobius)
	if err != nil || rep.ConflictingEdges == 0 || rep.ConflictFraction <= 0 {
		t.Fatalf("Möbius strip failed to report non-orientable conflict: %+v, %v", rep, err)
	}
	if _, _, err := orientWith(mobius, failRaw); err == nil {
		t.Fatal("orientWith did not propagate build error")
	}
}

// TestCapPlanarAndAddPlinthCloseOpenSurfacesAndTagInferredFaces
//
//	tests: CapPlanar, AddPlinth
//	behaviour: planar capping and concave terrain plinth extrusion yield watertight solids with inferred tags
//	added: 2026-12-11
func TestCapPlanarAndAddPlinthCloseOpenSurfacesAndTagInferredFaces(t *testing.T) {
	// Open-bottom box (missing -Z faces 0,1) -> CapPlanar closes it cleanly.
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false)
	openBox, _ := mesh.NewRawSurface(pts, tris[2:], mesh.RawSurfaceOptions{})
	capped, cRep, err := CapPlanar(openBox, 0, 0.01)
	if err != nil || cRep.CappedLoops != 1 || cRep.AddedTriangles != 2 {
		t.Fatalf("CapPlanar failed: %+v, %v", cRep, err)
	}
	if m, err := capped.ToMesh(false); err != nil || !m.Closed() {
		t.Fatalf("planar-capped box is not closed: %v", err)
	}
	if capped.Inferred()[0] != 0 || capped.Inferred()[capped.TriangleCount()-1] != 1 {
		t.Fatal("CapPlanar did not tag added faces as inferred")
	}

	// Concave L-shaped terrain patch (6 perimeter vertices, exercises ear-clipping reflex vertex) + attributes.
	lPts := []maths.Vec{
		maths.V(0, 0, 2), maths.V(10, 0, 2), maths.V(10, 4, 2),
		maths.V(4, 4, 3), maths.V(4, 10, 2), maths.V(0, 10, 2),
	}
	lTris := [][3]uint32{{0, 1, 2}, {0, 2, 3}, {0, 3, 4}, {0, 4, 5}}
	norms := make([]maths.Vec, len(lPts))
	rgb := make([][3]float32, len(lPts))
	conf := make([]float32, len(lPts))
	for i := range lPts {
		norms[i] = maths.V(0, 0, 1)
		rgb[i] = [3]float32{0.2, 0.4, 0.6}
		conf[i] = 0.8
	}
	vc, _ := mesh.NewVertexColour(mesh.ColourSRGB, mesh.ColourObservedRadiance, rgb)
	lRaw, _ := mesh.NewRawSurface(lPts, lTris, mesh.RawSurfaceOptions{
		Normals: norms, Colours: vc, Confidence: conf, Inferred: []uint8{0, 0, 0, 0},
	})
	plinthed, pRep, err := AddPlinth(lRaw, 8)
	if err != nil || pRep.SkirtLoops != 1 || pRep.FloorZ != -6 || pRep.AddedTriangles != 16 {
		t.Fatalf("AddPlinth failed: %+v, %v", pRep, err)
	}
	if m, err := plinthed.ToMesh(false); err != nil || !m.Closed() {
		t.Fatalf("plinthed terrain is not watertight: %v", err)
	}
	// Also test faceUp=true directly on triangulateLoopXY + CW input ring reversal.
	cwRing := []uint32{0, 5, 4, 3, 2, 1}
	if upTris, err := triangulateLoopXY(cwRing, lPts, true); err != nil || len(upTris) != 4 {
		t.Fatalf("triangulateLoopXY faceUp CW failed: %d, %v", len(upTris), err)
	}
}

// TestCapPlanarAndAddPlinthRefuseClosedNonPlanarOpenChainAndSelfIntersectingLoops
//
//	tests: CapPlanar, AddPlinth
//	behaviour: closed inputs, off-plane rims, open chains, and XY self-intersecting loops are refused
//	anti-test of: TestCapPlanarAndAddPlinthCloseOpenSurfacesAndTagInferredFaces
//	added: 2026-12-11
func TestCapPlanarAndAddPlinthRefuseClosedNonPlanarOpenChainAndSelfIntersectingLoops(t *testing.T) {
	if _, _, err := CapPlanar(nil, 0, 1); err == nil {
		t.Fatal("nil CapPlanar accepted")
	}
	if _, _, err := AddPlinth(nil, 5); err == nil {
		t.Fatal("nil AddPlinth accepted")
	}
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false)
	closedBox, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if _, _, err := CapPlanar(closedBox, 0, -1); err == nil {
		t.Fatal("negative tolerance accepted")
	}
	if _, _, err := CapPlanar(closedBox, 0, 0.1); err == nil {
		t.Fatal("closed box accepted by CapPlanar")
	}
	if _, _, err := AddPlinth(closedBox, 0); err == nil {
		t.Fatal("non-positive plinthHeight accepted")
	}
	if _, _, err := AddPlinth(closedBox, 5); err == nil {
		t.Fatal("closed box accepted by AddPlinth")
	}
	// Non-planar boundary loop rejected by CapPlanar.
	openBox, _ := mesh.NewRawSurface(pts, tris[2:], mesh.RawSurfaceOptions{})
	if _, _, err := CapPlanar(openBox, 5, 0.1); err == nil {
		t.Fatal("off-plane boundary loop accepted by CapPlanar")
	}
	// Open non-closed boundary chain (3 triangles sharing 1 edge).
	nmPts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(0, 2, 0),
		maths.V(0, -2, 0), maths.V(0, 0, 2),
	}
	nmRaw, _ := mesh.NewRawSurface(nmPts, [][3]uint32{{0, 1, 2}, {0, 1, 3}, {0, 1, 4}}, mesh.RawSurfaceOptions{})
	if _, _, err := CapPlanar(nmRaw, 0, 10); err == nil {
		t.Fatal("open boundary chain accepted by CapPlanar")
	}
	if _, _, err := AddPlinth(nmRaw, 5); err == nil {
		t.Fatal("open boundary chain accepted by AddPlinth")
	}
	// Self-intersecting bowtie boundary loop in XY (overhanging partial scan) refused by both!
	bowPts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(4, 4, 0), maths.V(0, 4, 0), maths.V(4, 0, 0),
		maths.V(2, 2, 2),
	}
	bowTris := [][3]uint32{{0, 1, 4}, {1, 2, 4}, {2, 3, 4}, {3, 0, 4}}
	bowRaw, _ := mesh.NewRawSurface(bowPts, bowTris, mesh.RawSurfaceOptions{})
	if _, _, err := CapPlanar(bowRaw, 0, 1); err == nil {
		t.Fatal("XY self-intersecting loop accepted by CapPlanar")
	}
	if _, _, err := AddPlinth(bowRaw, 5); err == nil {
		t.Fatal("XY self-intersecting loop accepted by AddPlinth")
	}
	// Zero-area collinear ring refused by triangulateLoopXY.
	colPts := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0), maths.V(3, 0, 0)}
	if _, err := triangulateLoopXY([]uint32{0, 1, 2, 3}, colPts, false); err == nil {
		t.Fatal("zero-area XY loop accepted")
	}
	// Degenerate vertex-overlap polygon where no valid ear exists.
	dupPts := []maths.Vec{maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(2, 1, 0), maths.V(2, 1, 0), maths.V(0, 4, 0)}
	if _, err := triangulateLoopXY([]uint32{0, 1, 2, 3, 4}, dupPts, false); err == nil {
		t.Fatal("degenerate non-ear polygon accepted")
	}
	// Vertical planar triangle has a zero-XY-area boundary loop that fails bottom cap triangulation in AddPlinth.
	vertTri, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(1, 0, 2)},
		[][3]uint32{{0, 1, 2}}, mesh.RawSurfaceOptions{},
	)
	if _, _, err := AddPlinth(vertTri, 4); err == nil {
		t.Fatal("zero-XY-area vertical triangle accepted by AddPlinth")
	}
	if _, _, err := capPlanarWith(openBox, 0, 0.1, failRaw); err == nil {
		t.Fatal("capPlanarWith did not propagate build error")
	}
	if _, _, err := addPlinthWith(openBox, 5, failRaw); err == nil {
		t.Fatal("addPlinthWith did not propagate build error")
	}
}

// TestWindingRemeshClosesOpenBoxTransfersAttributesAndReportsStats
//
//	tests: WindingRemesh
//	behaviour: an open-bottom box remeshes into a closed solid with attributes, deviations, and printcheck
//	added: 2026-12-11
func TestWindingRemeshClosesOpenBoxTransfersAttributesAndReportsStats(t *testing.T) {
	// Open-bottom 10mm cube (missing bottom face, ~16.7% inferred area < 35% threshold).
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false)
	rgb := make([][3]float32, len(pts))
	conf := make([]float32, len(pts))
	for i := range pts {
		rgb[i] = [3]float32{0.2, 0.7, 0.4}
		conf[i] = 0.9
	}
	vc, _ := mesh.NewVertexColour(mesh.ColourSRGB, mesh.ColourObservedRadiance, rgb)
	openBox, _ := mesh.NewRawSurface(pts, tris[2:], mesh.RawSurfaceOptions{Colours: vc, Confidence: conf})

	out, rep, err := WindingRemesh(openBox, WindingOptions{
		Pitch:   1.5,
		Profile: printcheck.SLSPA12Std(),
	})
	if err != nil {
		t.Fatalf("WindingRemesh: %v", err)
	}
	if rep.InputBoundaryLoops != 1 || rep.OutputBoundaryLoops != 0 || !rep.HasCheck || rep.Check.HasViolations() {
		t.Fatalf("remesh did not produce a clean closed solid: rep=%+v findings=%+v", rep, rep.Check.Findings())
	}
	if out.Colours() == nil || out.Confidence() == nil || out.Inferred() == nil {
		t.Fatal("remesh dropped colour, confidence, or inferred attributes")
	}
	if rep.InferredAreaFraction <= 0 || rep.InferredAreaFraction > 0.35 || rep.DeviationP50 < 0 {
		t.Fatalf("unexpected inferred/deviation stats: %+v", rep)
	}
}

// TestWindingRemeshRefusesBadInputsBudgetsConflictsAndExcessInferredArea
//
//	tests: WindingRemesh
//	behaviour: nil, bad pitch, budget caps, conflicting normals, and high inferred area are refused
//	anti-test of: TestWindingRemeshClosesOpenBoxTransfersAttributesAndReportsStats
//	added: 2026-12-11
func TestWindingRemeshRefusesBadInputsBudgetsConflictsAndExcessInferredArea(t *testing.T) {
	if _, _, err := WindingRemesh(nil, WindingOptions{Pitch: 1}); err == nil {
		t.Fatal("nil input accepted")
	}
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false)
	openBox, _ := mesh.NewRawSurface(pts, tris[2:], mesh.RawSurfaceOptions{})
	if _, _, err := WindingRemesh(openBox, WindingOptions{Pitch: 0}); err == nil {
		t.Fatal("zero pitch accepted")
	}
	if _, _, err := WindingRemesh(openBox, WindingOptions{Pitch: 1, Budget: Budget{MaxFieldSamples: -1}}); err == nil {
		t.Fatal("invalid budget accepted")
	}
	if _, _, err := WindingRemesh(openBox, WindingOptions{Pitch: 0.05, Budget: Budget{MaxFieldSamples: 1000}}); err == nil {
		t.Fatal("budget-exceeding grid accepted")
	}
	if _, _, err := WindingRemesh(openBox, WindingOptions{Pitch: 1.5, Budget: Budget{MaxOutputTriangles: 10}}); err == nil {
		t.Fatal("output triangle budget violation accepted")
	}
	// Very tight MaxInferredAreaFraction refuses the open-bottom cap unless AllowHighInferred is set.
	if _, _, err := WindingRemesh(openBox, WindingOptions{Pitch: 1.5, MaxInferredAreaFraction: 0.001}); err == nil {
		t.Fatal("excess inferred area was accepted without override")
	}
	// High orientation conflict (>30%) refused before allocating grid.
	scrambled := append([][3]uint32(nil), tris...)
	for i := 0; i < len(scrambled); i += 2 {
		scrambled[i][1], scrambled[i][2] = scrambled[i][2], scrambled[i][1]
	}
	badOrient, _ := mesh.NewRawSurface(pts, scrambled, mesh.RawSurfaceOptions{})
	if _, _, err := WindingRemesh(badOrient, WindingOptions{Pitch: 2}); err == nil {
		t.Fatal("heavily scrambled normals accepted by WindingRemesh")
	}
	// Single open flat triangle has no winding >= 0.5 crossings -> voxel field error.
	flat, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(5, 0, 0), maths.V(0, 5, 0)},
		[][3]uint32{{0, 1, 2}}, mesh.RawSurfaceOptions{},
	)
	if _, _, err := WindingRemesh(flat, WindingOptions{Pitch: 1}); err == nil {
		t.Fatal("zero-crossing single flat triangle accepted")
	}
	// Invalid printcheck ScaleToMM propagated cleanly.
	if _, _, err := WindingRemesh(openBox, WindingOptions{
		Pitch: 2, AllowHighInferred: true, Profile: printcheck.SLSPA12Std(), ScaleToMM: -1,
	}); err == nil {
		t.Fatal("invalid printcheck ScaleToMM accepted")
	}
	if _, _, err := windingRemeshWith(openBox, WindingOptions{Pitch: 2}, failGrid, mesh.NewRawSurface); err == nil {
		t.Fatal("windingRemeshWith did not propagate grid error")
	}
	if _, _, err := windingRemeshWith(openBox, WindingOptions{Pitch: 2, AllowHighInferred: true}, voxel.New, failRaw); err == nil {
		t.Fatal("windingRemeshWith did not propagate raw build error")
	}
}

// TestReconstructPointCloudBuildsMeshFromOrientedAndUnorientedClouds
//
//	tests: ReconstructPointCloud
//	behaviour: oriented clouds and opt-in normal-estimated clouds reconstruct into closed surfaces
//	added: 2026-12-11
func TestReconstructPointCloudBuildsMeshFromOrientedAndUnorientedClouds(t *testing.T) {
	oriented := sphereCloud(t, 120, 5.0, true, true)
	out, rep, err := ReconstructPointCloud(oriented, CloudOptions{Pitch: 1.0})
	if err != nil {
		t.Fatalf("ReconstructPointCloud oriented: %v", err)
	}
	if rep.InputPoints != 120 || rep.EstimatedNormals || out.TriangleCount() == 0 ||
		out.Colours() == nil || out.Confidence() == nil {
		t.Fatalf("unexpected oriented cloud result: rep=%+v", rep)
	}
	if len(out.BoundaryLoops()) != 0 {
		t.Fatalf("reconstructed sphere cloud left open loops: %d", len(out.BoundaryLoops()))
	}

	unoriented := sphereCloud(t, 120, 5.0, false, false)
	out2, rep2, err := ReconstructPointCloud(unoriented, CloudOptions{
		Pitch:           1.0,
		EstimateNormals: true,
		Neighbours:      10,
	})
	if err != nil || !rep2.EstimatedNormals || out2.TriangleCount() == 0 {
		t.Fatalf("ReconstructPointCloud unoriented failed: rep=%+v err=%v", rep2, err)
	}
	// Also cover Neighbours > len(pts) clamping and default Neighbours == 0.
	small := sphereCloud(t, 6, 3.0, false, false)
	_ = estimateOutwardNormals(small.Positions(), 20)
	if _, _, err := ReconstructPointCloud(unoriented, CloudOptions{
		Pitch: 1.5, EstimateNormals: true,
	}); err != nil {
		t.Fatalf("default Neighbours failed: %v", err)
	}
}

// TestReconstructPointCloudRefusesMissingNormalsBadParamsAndBudgetOverruns
//
//	tests: ReconstructPointCloud
//	behaviour: nil clouds, missing normals without opt-in, tiny clouds, and budget overruns fail
//	anti-test of: TestReconstructPointCloudBuildsMeshFromOrientedAndUnorientedClouds
//	added: 2026-12-11
func TestReconstructPointCloudRefusesMissingNormalsBadParamsAndBudgetOverruns(t *testing.T) {
	if _, _, err := ReconstructPointCloud(nil, CloudOptions{Pitch: 1}); err == nil {
		t.Fatal("nil cloud accepted")
	}
	unoriented := sphereCloud(t, 20, 5.0, false, false)
	if _, _, err := ReconstructPointCloud(unoriented, CloudOptions{Pitch: 0}); err == nil {
		t.Fatal("zero pitch accepted")
	}
	if _, _, err := ReconstructPointCloud(unoriented, CloudOptions{Pitch: 1, Budget: Budget{MaxFieldSamples: -1}}); err == nil {
		t.Fatal("invalid budget accepted")
	}
	if _, _, err := ReconstructPointCloud(unoriented, CloudOptions{Pitch: 1}); err == nil {
		t.Fatal("unoriented cloud accepted without EstimateNormals")
	}
	tiny, _ := mesh.NewPointCloud([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}, mesh.PointCloudOptions{})
	if _, _, err := ReconstructPointCloud(tiny, CloudOptions{Pitch: 1, EstimateNormals: true}); err == nil {
		t.Fatal("<4-point unoriented cloud accepted")
	}
	oriented := sphereCloud(t, 80, 5.0, true, false)
	if _, _, err := ReconstructPointCloud(oriented, CloudOptions{Pitch: 1, SupportRadius: -1}); err == nil {
		t.Fatal("negative SupportRadius accepted")
	}
	if _, _, err := ReconstructPointCloud(oriented, CloudOptions{Pitch: 0.05, Budget: Budget{MaxFieldSamples: 1000}}); err == nil {
		t.Fatal("over-budget cloud grid accepted")
	}
	if _, _, err := ReconstructPointCloud(oriented, CloudOptions{Pitch: 1, Budget: Budget{MaxOutputTriangles: 5}}); err == nil {
		t.Fatal("MaxOutputTriangles overrun accepted")
	}
	// Tiny support radius produces zero crossing -> error.
	if _, _, err := ReconstructPointCloud(oriented, CloudOptions{Pitch: 2, SupportRadius: 0.01}); err == nil {
		t.Fatal("zero-crossing cloud accepted")
	}
	if _, _, err := reconstructCloudWith(oriented, CloudOptions{Pitch: 2}, failGrid, mesh.NewRawSurface); err == nil {
		t.Fatal("reconstructCloudWith did not propagate grid error")
	}
	if _, _, err := reconstructCloudWith(oriented, CloudOptions{Pitch: 1}, voxel.New, failRaw); err == nil {
		t.Fatal("reconstructCloudWith did not propagate raw build error")
	}
}
