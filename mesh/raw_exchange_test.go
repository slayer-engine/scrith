package mesh

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// unitBoxRaw builds a valid closed unit cube [0,size]^3 shifted by origin as
// positions and uint32 triangles.
func unitBoxRaw(origin maths.Vec, size float64) ([]maths.Vec, [][3]uint32) {
	x0, y0, z0 := origin.X, origin.Y, origin.Z
	x1, y1, z1 := x0+size, y0+size, z0+size
	pts := []maths.Vec{
		maths.V(x0, y0, z0), maths.V(x1, y0, z0),
		maths.V(x1, y1, z0), maths.V(x0, y1, z0),
		maths.V(x0, y0, z1), maths.V(x1, y0, z1),
		maths.V(x1, y1, z1), maths.V(x0, y1, z1),
	}
	tris := [][3]uint32{
		{0, 2, 1}, {0, 3, 2}, // -Z
		{4, 5, 6}, {4, 6, 7}, // +Z
		{0, 1, 5}, {0, 5, 4}, // -Y
		{3, 7, 6}, {3, 6, 2}, // +Y
		{0, 4, 7}, {0, 7, 3}, // -X
		{1, 2, 6}, {1, 6, 5}, // +X
	}
	return pts, tris
}

// unitBoxMesh builds a validated closed box *Mesh at origin with edge size.
func unitBoxMesh(t *testing.T, origin maths.Vec, size float64) *Mesh {
	t.Helper()
	pts, tris := unitBoxRaw(origin, size)
	faces := make([][3]int, len(tris))
	for i, tr := range tris {
		faces[i] = [3]int{int(tr[0]), int(tr[1]), int(tr[2])}
	}
	m, err := New(pts, faces, nil, false)
	if err != nil {
		t.Fatalf("unitBoxMesh: %v", err)
	}
	return m
}

// subdividedGridRaw builds a 5x5 planar grid (32 triangles) so the raw BVH
// splits into multiple internal nodes.
func subdividedGridRaw() ([]maths.Vec, [][3]uint32) {
	const n = 5
	pts := make([]maths.Vec, 0, n*n)
	for j := range n {
		for i := range n {
			pts = append(pts, maths.V(float64(i), float64(j), 0))
		}
	}
	tris := make([][3]uint32, 0, (n-1)*(n-1)*2)
	for j := range n - 1 {
		for i := range n - 1 {
			a := uint32(j*n + i)
			b := a + 1
			c := a + n
			d := c + 1
			tris = append(tris, [3]uint32{a, b, d}, [3]uint32{a, d, c})
		}
	}
	return pts, tris
}

// TestVertexColourConstructsImmutableValidatedStreams
//
//	tests: NewVertexColour, ColourSpace.String, ColourSemantics.String, VertexColour.Space, VertexColour.Semantics, VertexColour.Len, VertexColour.At, VertexColour.RGB, Mesh.WithColours, Mesh.Colours
//	behaviour: valid sRGB and linear streams construct immutable copies and attach cleanly to meshes
//	added: 2026-12-11
func TestVertexColourConstructsImmutableValidatedStreams(t *testing.T) {
	if ColourSRGB.String() != "srgb" || ColourLinearSRGB.String() != "linear-srgb" ||
		ColourUnspecified.String() != "unspecified" {
		t.Fatal("unexpected colour space string")
	}
	if ColourObservedRadiance.String() != "observed-radiance" ||
		ColourAuthoredAlbedo.String() != "authored-albedo" ||
		ColourSemantics(99).String() != "unknown" {
		t.Fatal("unexpected colour semantics string")
	}
	src := [][3]float32{{0.1, 0.2, 0.3}, {0.4, 0.5, 0.6}, {0.7, 0.8, 0.9}, {1, 0, 0},
		{0, 1, 0}, {0, 0, 1}, {0.5, 0.5, 0.5}, {0.2, 0.8, 0.4}}
	vc, err := NewVertexColour(ColourSRGB, ColourObservedRadiance, src)
	if err != nil {
		t.Fatalf("NewVertexColour: %v", err)
	}
	src[0][0] = 0.99
	if vc.At(0)[0] != 0.1 || vc.Space() != ColourSRGB ||
		vc.Semantics() != ColourObservedRadiance || vc.Len() != 8 {
		t.Fatal("vertex colour did not preserve immutable values")
	}
	got := vc.RGB()
	got[0][0] = 0.77
	if vc.At(0)[0] != 0.1 {
		t.Fatal("RGB did not return defensive copy")
	}
	lin, err := NewVertexColour(ColourLinearSRGB, ColourAuthoredAlbedo, src)
	if err != nil || lin.Space() != ColourLinearSRGB || lin.Semantics() != ColourAuthoredAlbedo {
		t.Fatalf("linear albedo stream failed: %v", err)
	}
	box := unitBoxMesh(t, maths.V(0, 0, 0), 1)
	if box.Colours() != nil {
		t.Fatal("plain mesh should have nil colours")
	}
	coloured, err := box.WithColours(vc)
	if err != nil || coloured.Colours() != vc || box.Colours() != nil {
		t.Fatalf("WithColours failed: %v", err)
	}
	var nilVC *VertexColour
	if nilVC.Space() != ColourUnspecified || nilVC.Semantics() != ColourObservedRadiance ||
		nilVC.Len() != 0 || nilVC.RGB() != nil {
		t.Fatal("nil VertexColour accessors returned unexpected values")
	}
	var nilMesh *Mesh
	if nilMesh.Colours() != nil {
		t.Fatal("nil Mesh Colours should be nil")
	}
}

// TestVertexColourRefusesInvalidStreamsAndMismatchedMeshes
//
//	tests: NewVertexColour, Mesh.WithColours
//	behaviour: missing space, bad semantics, out-of-range channels, and wrong mesh counts are refused
//	anti-test of: TestVertexColourConstructsImmutableValidatedStreams
//	added: 2026-12-11
func TestVertexColourRefusesInvalidStreamsAndMismatchedMeshes(t *testing.T) {
	if _, err := NewVertexColour(ColourUnspecified, ColourObservedRadiance, [][3]float32{{0, 0, 0}}); !errors.Is(err, ErrMesh) {
		t.Fatal("unspecified colour space was accepted")
	}
	if _, err := NewVertexColour(ColourSRGB, ColourSemantics(99), [][3]float32{{0, 0, 0}}); !errors.Is(err, ErrMesh) {
		t.Fatal("unknown semantics was accepted")
	}
	if _, err := NewVertexColour(ColourSRGB, ColourObservedRadiance, nil); !errors.Is(err, ErrMesh) {
		t.Fatal("empty colour stream was accepted")
	}
	for _, bad := range [][3]float32{
		{-0.1, 0, 0},
		{0, 1.1, 0},
		{float32(math.NaN()), 0, 0},
		{0, 0, float32(math.Inf(1))},
	} {
		if _, err := NewVertexColour(ColourSRGB, ColourObservedRadiance, [][3]float32{bad}); !errors.Is(err, ErrMesh) {
			t.Fatalf("invalid channel %v was accepted", bad)
		}
	}
	vc, err := NewVertexColour(ColourSRGB, ColourAuthoredAlbedo, [][3]float32{{0.2, 0.3, 0.4}})
	if err != nil {
		t.Fatal(err)
	}
	var nilMesh *Mesh
	if _, err := nilMesh.WithColours(vc); !errors.Is(err, ErrMesh) {
		t.Fatal("nil mesh accepted WithColours")
	}
	box := unitBoxMesh(t, maths.V(0, 0, 0), 1)
	if _, err := box.WithColours(nil); !errors.Is(err, ErrMesh) {
		t.Fatal("nil colour stream accepted by WithColours")
	}
	if _, err := box.WithColours(vc); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched vertex colour count accepted by WithColours")
	}
}

// TestRawSurfaceAcceptsDamagedTopologyAndClonesAttributes
//
//	tests: NewRawSurface, RawSurface.PositionCount, RawSurface.TriangleCount, RawSurface.Positions, RawSurface.Triangles, RawSurface.Normals, RawSurface.Colours, RawSurface.Confidence, RawSurface.Inferred, RawSurface.Bounds, RawSurface.DegenerateTriangles, RawSurface.ToMesh
//	behaviour: valid raw soups preserve topology defects, clone attributes, and convert when clean
//	added: 2026-12-11
func TestRawSurfaceAcceptsDamagedTopologyAndClonesAttributes(t *testing.T) {
	pts, tris := unitBoxRaw(maths.V(0, 0, 0), 2)
	vc, err := NewVertexColour(ColourSRGB, ColourObservedRadiance, make([][3]float32, len(pts)))
	if err != nil {
		t.Fatal(err)
	}
	norms := make([]maths.Vec, len(pts))
	conf := make([]float32, len(pts))
	for i := range pts {
		norms[i] = maths.V(0, 0, 2)
		conf[i] = 0.75
	}
	inf := make([]uint8, len(tris))
	inf[0] = 1
	raw, err := NewRawSurface(pts, tris, RawSurfaceOptions{
		Normals:    norms,
		Colours:    vc,
		Confidence: conf,
		Inferred:   inf,
	})
	if err != nil {
		t.Fatalf("NewRawSurface: %v", err)
	}
	pts[0].X = 99
	tris[0][0] = 7
	norms[0].Z = 99
	conf[0] = 0.1
	inf[0] = 0
	if raw.PositionCount() != 8 || raw.TriangleCount() != 12 || raw.DegenerateTriangles() != 0 {
		t.Fatal("unexpected raw counts")
	}
	if raw.Positions()[0].X != 0 || raw.Triangles()[0][0] != 0 ||
		math.Abs(raw.Normals()[0].Z-1) > 1e-9 || raw.Colours() != vc ||
		raw.Confidence()[0] != 0.75 || raw.Inferred()[0] != 1 {
		t.Fatal("raw surface did not clone inputs")
	}
	if raw.Bounds().Min != maths.V(0, 0, 0) || raw.Bounds().Max != maths.V(2, 2, 2) {
		t.Fatalf("unexpected raw bounds: %+v", raw.Bounds())
	}
	m, err := raw.ToMesh(true)
	if err != nil || !m.Closed() || m.Colours() != vc {
		t.Fatalf("clean RawSurface ToMesh failed: %v", err)
	}
	// Degenerate triangles are counted and preserved in RawSurface.
	degenPts := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0)}
	degenRaw, err := NewRawSurface(degenPts, [][3]uint32{{0, 1, 2}}, RawSurfaceOptions{})
	if err != nil || degenRaw.DegenerateTriangles() != 1 {
		t.Fatalf("degenerate triangle not preserved: %v", err)
	}
}

// TestRawSurfaceRefusesStructurallyInvalidInputAndInvalidToMesh
//
//	tests: NewRawSurface, RawSurface.ToMesh
//	behaviour: empty, oversized, non-finite, out-of-range, or mismatched raw soups are refused
//	anti-test of: TestRawSurfaceAcceptsDamagedTopologyAndClonesAttributes
//	added: 2026-12-11
func TestRawSurfaceRefusesStructurallyInvalidInputAndInvalidToMesh(t *testing.T) {
	pts := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	tris := [][3]uint32{{0, 1, 2}}
	if _, err := newRawSurface(2, pts, tris, RawSurfaceOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("vertex cap overflow was accepted")
	}
	if _, err := NewRawSurface(nil, tris, RawSurfaceOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("empty positions were accepted")
	}
	if _, err := NewRawSurface(pts, nil, RawSurfaceOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("empty triangles were accepted")
	}
	badPts := []maths.Vec{maths.V(math.NaN(), 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
	if _, err := NewRawSurface(badPts, tris, RawSurfaceOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("NaN position was accepted")
	}
	if _, err := NewRawSurface(pts, [][3]uint32{{0, 1, 9}}, RawSurfaceOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("out-of-range index was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Normals: []maths.Vec{maths.V(0, 0, 1)}}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched normal count was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Normals: []maths.Vec{maths.V(math.Inf(1), 0, 0), maths.V(0, 0, 1), maths.V(0, 0, 1)}}); !errors.Is(err, ErrMesh) {
		t.Fatal("non-finite normal was accepted")
	}
	vc, _ := NewVertexColour(ColourSRGB, ColourObservedRadiance, [][3]float32{{0, 0, 0}})
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Colours: vc}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched colour length was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Confidence: []float32{0.5}}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched confidence length was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Confidence: []float32{0.5, 1.5, 0.5}}); !errors.Is(err, ErrMesh) {
		t.Fatal("out-of-range confidence was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Inferred: []uint8{0, 1}}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched inferred length was accepted")
	}
	if _, err := NewRawSurface(pts, tris, RawSurfaceOptions{Inferred: []uint8{2}}); !errors.Is(err, ErrMesh) {
		t.Fatal("invalid inferred flag was accepted")
	}
	degen, err := NewRawSurface([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0)}, tris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := degen.ToMesh(false); !errors.Is(err, ErrMesh) {
		t.Fatal("degenerate raw surface passed ToMesh")
	}
}

// TestRawSurfaceComponentsAndBoundaryLoopsClassifyTopology
//
//	tests: RawSurface.Components, RawSurface.BoundaryLoops
//	behaviour: disconnected shells split into components and open rims produce ordered boundary loops
//	added: 2026-12-11
func TestRawSurfaceComponentsAndBoundaryLoopsClassifyTopology(t *testing.T) {
	p1, t1 := unitBoxRaw(maths.V(0, 0, 0), 1)
	p2, t2 := unitBoxRaw(maths.V(5, 0, 0), 1)
	pts := append(p1, p2...)
	tris := append([][3]uint32(nil), t1[:10]...) // open box missing +X cap -> 1 loop of 4 edges
	for _, tr := range t2 {
		tris = append(tris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	raw, err := NewRawSurface(pts, tris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	comps := raw.Components()
	if len(comps) != 2 || len(comps[0]) != 10 || len(comps[1]) != 12 {
		t.Fatalf("unexpected components: %v", comps)
	}
	loops := raw.BoundaryLoops()
	if len(loops) != 1 || len(loops[0]) != 5 || loops[0][0] != loops[0][4] {
		t.Fatalf("expected one closed 4-edge boundary loop, got %v", loops)
	}
	// Three triangles sharing one edge leave open chains that do not form a closed cycle.
	nmPts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0),
		maths.V(0, -1, 0), maths.V(0, 0, 1),
	}
	nmTris := [][3]uint32{{0, 1, 2}, {0, 1, 3}, {0, 1, 4}}
	nmRaw, err := NewRawSurface(nmPts, nmTris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(nmRaw.BoundaryLoops()) == 0 {
		t.Fatal("expected boundary chains on open non-manifold fan")
	}
}

// TestClosedRawSurfaceHasNoBoundaryLoopsAndSingleComponent
//
//	tests: RawSurface.Components, RawSurface.BoundaryLoops
//	behaviour: a closed single box produces one component and zero boundary loops
//	anti-test of: TestRawSurfaceComponentsAndBoundaryLoopsClassifyTopology
//	added: 2026-12-11
func TestClosedRawSurfaceHasNoBoundaryLoopsAndSingleComponent(t *testing.T) {
	pts, tris := unitBoxRaw(maths.V(0, 0, 0), 1)
	raw, err := NewRawSurface(pts, tris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if comps := raw.Components(); len(comps) != 1 || len(comps[0]) != 12 {
		t.Fatalf("expected 1 component of 12 tris, got %v", comps)
	}
	if loops := raw.BoundaryLoops(); len(loops) != 0 {
		t.Fatalf("closed box reported boundary loops: %v", loops)
	}
}

// TestRawSurfaceSpatialQueriesHitNearestAndWinding
//
//	tests: RawSurface.NearestPoint, RawSurface.HitRay, RawSurface.WindingNumber
//	behaviour: BVH nearest-point, ray hit, and winding number match exact analytic geometry
//	added: 2026-12-11
func TestRawSurfaceSpatialQueriesHitNearestAndWinding(t *testing.T) {
	pts, tris := subdividedGridRaw()
	grid, err := NewRawSurface(pts, tris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	// Cover every Voronoi region of closestOnCorners + multi-level BVH pruning.
	probes := []struct {
		p    maths.Vec
		want float64
	}{
		{maths.V(-1, -1, 0), math.Sqrt(2)},
		{maths.V(5, -1, 0), math.Sqrt(2)},
		{maths.V(-1, 5, 0), math.Sqrt(2)},
		{maths.V(5, 5, 0), math.Sqrt(2)},
		{maths.V(2.5, -1, 0), 1},
		{maths.V(-1, 2.5, 0), 1},
		{maths.V(5, 2.5, 0), 1},
		{maths.V(2.5, 5, 0), 1},
		{maths.V(1.3, 2.4, 3.0), 3.0},
	}
	for _, tc := range probes {
		_, tri, dist := grid.NearestPoint(tc.p)
		if tri < 0 || math.Abs(dist-tc.want) > 1e-9 {
			t.Fatalf("NearestPoint(%v) = tri %d dist %v, want %v", tc.p, tri, dist, tc.want)
		}
	}
	// Single isolated triangle hits all three edge Voronoi regions directly.
	triOnly, err := NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(0, 2, 0)},
		[][3]uint32{{0, 1, 2}}, RawSurfaceOptions{},
	)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []maths.Vec{
		maths.V(-1, -1, 0), maths.V(3, -1, 0), maths.V(-1, 3, 0),
		maths.V(1, -1, 0), maths.V(-1, 1, 0), maths.V(2, 2, 0), maths.V(0.5, 0.5, 1),
	} {
		if _, idx, d := triOnly.NearestPoint(p); idx != 0 || math.IsInf(d, 0) {
			t.Fatalf("single triangle NearestPoint(%v) failed: idx=%d d=%v", p, idx, d)
		}
	}
	// Ray hits subdivided grid cleanly, and hits near plane pruning far plane in BVH.
	hitTri, along, hit := grid.HitRay(maths.Ray{At: maths.V(1.2, 2.3, 5), Dir: maths.V(0, 0, -1)}, 0, 20)
	if !hit || hitTri < 0 || math.Abs(along-5) > 1e-9 {
		t.Fatalf("HitRay failed: tri=%d along=%v hit=%v", hitTri, along, hit)
	}
	var stackPts []maths.Vec
	var stackTris [][3]uint32
	for layer := range 20 {
		base := uint32(len(stackPts))
		z := float64(layer)
		stackPts = append(stackPts, maths.V(0, 0, z), maths.V(2, 0, z), maths.V(0, 2, z))
		stackTris = append(stackTris, [3]uint32{base, base + 1, base + 2})
	}
	stacked, err := NewRawSurface(stackPts, stackTris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, d, ok := stacked.HitRay(maths.Ray{At: maths.V(0.5, 0.5, 25), Dir: maths.V(0, 0, -1)}, 0, 50); !ok || math.Abs(d-6) > 1e-9 {
		t.Fatalf("stacked HitRay = (%v, %v), want (6, true)", d, ok)
	}
	// Winding number inside vs outside closed box plus degenerate skipped face.
	bPts, bTris := unitBoxRaw(maths.V(0, 0, 0), 2)
	bTris = append(bTris, [3]uint32{0, 0, 1}) // degenerate triangle
	box, err := NewRawSurface(bPts, bTris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	wIn, skipped := box.WindingNumber(maths.V(1, 1, 1))
	if skipped != 1 || math.Abs(wIn-1) > 1e-9 {
		t.Fatalf("inside winding = %v (skipped %d), want 1 (skipped 1)", wIn, skipped)
	}
	wOut, _ := box.WindingNumber(maths.V(5, 5, 5))
	if math.Abs(wOut) > 1e-9 {
		t.Fatalf("outside winding = %v, want 0", wOut)
	}
	if _, idx, _ := box.NearestPoint(maths.V(1, 1, 1)); idx < 0 {
		t.Fatal("NearestPoint failed on box containing degenerate face")
	}
}

// TestRawSurfaceSpatialQueriesRejectInvalidInputsAndMisses
//
//	tests: RawSurface.NearestPoint, RawSurface.HitRay, RawSurface.WindingNumber
//	behaviour: non-finite points, degenerate-only soups, and missing or invalid rays fail safely
//	anti-test of: TestRawSurfaceSpatialQueriesHitNearestAndWinding
//	added: 2026-12-11
func TestRawSurfaceSpatialQueriesRejectInvalidInputsAndMisses(t *testing.T) {
	pts, tris := subdividedGridRaw()
	grid, err := NewRawSurface(pts, tris, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, idx, d := grid.NearestPoint(maths.V(math.NaN(), 0, 0)); idx != -1 || !math.IsInf(d, 1) {
		t.Fatal("NaN point returned a nearest triangle")
	}
	degen, err := NewRawSurface([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(2, 0, 0)}, [][3]uint32{{0, 1, 2}}, RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, idx, d := degen.NearestPoint(maths.V(0, 1, 0)); idx != -1 || !math.IsInf(d, 1) {
		t.Fatal("degenerate-only soup returned a nearest triangle")
	}
	if w, skip := grid.WindingNumber(maths.V(math.Inf(1), 0, 0)); w != 0 || skip != grid.TriangleCount() {
		t.Fatalf("non-finite winding returned (%v, %d)", w, skip)
	}
	// Invalid ray, bounding box miss, parallel ray, out-of-interval ray, and outside-u/v miss.
	if _, _, hit := grid.HitRay(maths.Ray{At: maths.V(0, 0, 1), Dir: maths.V(0, 0, 0)}, 0, 10); hit {
		t.Fatal("zero-direction ray hit")
	}
	if _, _, hit := grid.HitRay(maths.Ray{At: maths.V(100, 100, 1), Dir: maths.V(0, 0, -1)}, 0, 10); hit {
		t.Fatal("off-bounds ray hit")
	}
	if _, _, hit := grid.HitRay(maths.Ray{At: maths.V(1, 1, 0), Dir: maths.V(1, 0, 0)}, 0, 10); hit {
		t.Fatal("parallel coplanar ray hit")
	}
	if _, _, hit := grid.HitRay(maths.Ray{At: maths.V(1.2, 2.3, 5), Dir: maths.V(0, 0, -1)}, 0, 2); hit {
		t.Fatal("ray outside [near,far] hit")
	}
	triOnly, _ := NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)},
		[][3]uint32{{0, 1, 2}}, RawSurfaceOptions{},
	)
	if _, _, hit := triOnly.HitRay(maths.Ray{At: maths.V(0.9, 0.9, 1), Dir: maths.V(0, 0, -1)}, 0, 5); hit {
		t.Fatal("ray outside triangle (u+v>1) hit")
	}
	if _, _, hit := triOnly.HitRay(maths.Ray{At: maths.V(-0.1, 0.5, 1), Dir: maths.V(0, 0, -1)}, 0, 5); hit {
		t.Fatal("ray outside triangle (u<0) hit")
	}
	if _, _, hit := triOnly.HitRay(maths.Ray{At: maths.V(0.5, -0.2, 1), Dir: maths.V(0, 0, -1)}, 0, 5); hit {
		t.Fatal("ray outside triangle (v<0) hit")
	}
	slanted, _ := NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 1)},
		[][3]uint32{{0, 1, 2}}, RawSurfaceOptions{},
	)
	if _, _, hit := slanted.HitRay(maths.Ray{At: maths.V(0.2, 0.2, 1.5), Dir: maths.V(0, 0, -1)}, 1.4, 2); hit {
		t.Fatal("ray before near distance inside AABB hit")
	}
}

// TestPointCloudConstructsImmutableBoundedObservations
//
//	tests: NewPointCloud, PointCloud.Len, PointCloud.Positions, PointCloud.Normals, PointCloud.Colours, PointCloud.Confidence, PointCloud.Bounds
//	behaviour: valid point clouds unitize normals, clone attributes, and compute exact bounds
//	added: 2026-12-11
func TestPointCloudConstructsImmutableBoundedObservations(t *testing.T) {
	pts := []maths.Vec{maths.V(-1, 2, 0), maths.V(3, -4, 5)}
	norms := []maths.Vec{maths.V(0, 3, 0), maths.V(4, 0, 0)}
	vc, err := NewVertexColour(ColourSRGB, ColourObservedRadiance, [][3]float32{{0.1, 0.2, 0.3}, {0.4, 0.5, 0.6}})
	if err != nil {
		t.Fatal(err)
	}
	conf := []float32{0.8, 0.9}
	pc, err := NewPointCloud(pts, PointCloudOptions{Normals: norms, Colours: vc, Confidence: conf})
	if err != nil {
		t.Fatalf("NewPointCloud: %v", err)
	}
	pts[0].X = 99
	norms[0].Y = 99
	conf[0] = 0.0
	if pc.Len() != 2 || pc.Positions()[0].X != -1 || math.Abs(pc.Normals()[0].Y-1) > 1e-9 ||
		pc.Colours() != vc || pc.Confidence()[0] != 0.8 {
		t.Fatal("PointCloud did not preserve immutable copies")
	}
	if pc.Bounds().Min != maths.V(-1, -4, 0) || pc.Bounds().Max != maths.V(3, 2, 5) {
		t.Fatalf("unexpected PointCloud bounds: %+v", pc.Bounds())
	}
}

// TestPointCloudRefusesInvalidPositionsNormalsOrAttributes
//
//	tests: NewPointCloud
//	behaviour: empty, oversized, non-finite, zero-normal, or mismatched point clouds are refused
//	anti-test of: TestPointCloudConstructsImmutableBoundedObservations
//	added: 2026-12-11
func TestPointCloudRefusesInvalidPositionsNormalsOrAttributes(t *testing.T) {
	pts := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0)}
	if _, err := newPointCloud(1, pts, PointCloudOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("vertex cap overflow accepted")
	}
	if _, err := NewPointCloud(nil, PointCloudOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("empty point cloud accepted")
	}
	if _, err := NewPointCloud([]maths.Vec{maths.V(math.NaN(), 0, 0)}, PointCloudOptions{}); !errors.Is(err, ErrMesh) {
		t.Fatal("NaN point accepted")
	}
	if _, err := NewPointCloud(pts, PointCloudOptions{Normals: []maths.Vec{maths.V(0, 1, 0)}}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched normal count accepted")
	}
	if _, err := NewPointCloud(pts, PointCloudOptions{Normals: []maths.Vec{maths.V(0, 0, 0), maths.V(0, 1, 0)}}); !errors.Is(err, ErrMesh) {
		t.Fatal("zero normal accepted")
	}
	vc, _ := NewVertexColour(ColourSRGB, ColourObservedRadiance, [][3]float32{{0.1, 0.2, 0.3}})
	if _, err := NewPointCloud(pts, PointCloudOptions{Colours: vc}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched colour length accepted")
	}
	if _, err := NewPointCloud(pts, PointCloudOptions{Confidence: []float32{0.5}}); !errors.Is(err, ErrMesh) {
		t.Fatal("mismatched confidence length accepted")
	}
	if _, err := NewPointCloud(pts, PointCloudOptions{Confidence: []float32{-0.1, 0.5}}); !errors.Is(err, ErrMesh) {
		t.Fatal("negative confidence accepted")
	}
}

// TestSolidShellsCombinesOuterAndEnclosedVoidsWithInwardWinding
//
//	tests: NewSolidShells, SolidShells.Outer, SolidShells.Voids, SolidShells.Bounds, SolidShells.NetVolume, SolidShells.ToRawSurface
//	behaviour: valid hollow shells report net volume and invert void winding in ToRawSurface
//	added: 2026-12-11
func TestSolidShellsCombinesOuterAndEnclosedVoidsWithInwardWinding(t *testing.T) {
	outer := unitBoxMesh(t, maths.V(0, 0, 0), 4)       // volume 64
	voidA := unitBoxMesh(t, maths.V(0.5, 0.5, 0.5), 1) // volume 1
	voidB := unitBoxMesh(t, maths.V(2.5, 2.5, 2.5), 1) // volume 1
	solid, err := NewSolidShells(outer, voidA, voidB)
	if err != nil {
		t.Fatalf("NewSolidShells: %v", err)
	}
	if solid.Outer() != outer || len(solid.Voids()) != 2 {
		t.Fatal("SolidShells accessors mismatched")
	}
	if solid.Bounds() != outer.Bounds() {
		t.Fatal("SolidShells bounds mismatch")
	}
	if math.Abs(solid.NetVolume()-62) > 1e-9 {
		t.Fatalf("NetVolume = %v, want 62", solid.NetVolume())
	}
	raw, err := solid.ToRawSurface()
	if err != nil {
		t.Fatalf("ToRawSurface: %v", err)
	}
	if raw.TriangleCount() != 36 {
		t.Fatalf("expected 36 triangles, got %d", raw.TriangleCount())
	}
	// Inside solid wall -> winding ~1; inside voidA -> winding ~0!
	wWall, _ := raw.WindingNumber(maths.V(0.25, 0.25, 0.25))
	wVoid, _ := raw.WindingNumber(maths.V(1.0, 1.0, 1.0))
	if math.Abs(wWall-1) > 1e-6 || math.Abs(wVoid) > 1e-6 {
		t.Fatalf("winding wall=%v void=%v, want 1 and 0", wWall, wVoid)
	}
	var zero SolidShells
	if zero.Bounds() != (maths.Box{}) || zero.NetVolume() != 0 {
		t.Fatal("zero SolidShells accessors returned non-zero")
	}
}

// TestSolidShellsRefusesOpenOutsideOrOverlappingVoidShells
//
//	tests: NewSolidShells, SolidShells.ToRawSurface
//	behaviour: open shells, exterior voids, overlapping voids, and empty solids are refused
//	anti-test of: TestSolidShellsCombinesOuterAndEnclosedVoidsWithInwardWinding
//	added: 2026-12-11
func TestSolidShellsRefusesOpenOutsideOrOverlappingVoidShells(t *testing.T) {
	openMesh, err := New(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)},
		[][3]int{{0, 1, 2}}, nil, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	outer := unitBoxMesh(t, maths.V(0, 0, 0), 4)
	if _, err := NewSolidShells(nil); !errors.Is(err, ErrMesh) {
		t.Fatal("nil outer accepted")
	}
	if _, err := NewSolidShells(openMesh); !errors.Is(err, ErrMesh) {
		t.Fatal("open outer accepted")
	}
	if _, err := NewSolidShells(outer, openMesh); !errors.Is(err, ErrMesh) {
		t.Fatal("open void accepted")
	}
	outside := unitBoxMesh(t, maths.V(5, 5, 5), 1)
	if _, err := NewSolidShells(outer, outside); !errors.Is(err, ErrMesh) {
		t.Fatal("outside void accepted")
	}
	touching := unitBoxMesh(t, maths.V(0, 0, 0), 2)
	if _, err := NewSolidShells(outer, touching); !errors.Is(err, ErrMesh) {
		t.Fatal("boundary-touching void accepted")
	}
	v1 := unitBoxMesh(t, maths.V(1, 1, 1), 1.5)
	v2 := unitBoxMesh(t, maths.V(1.5, 1.5, 1.5), 1.5)
	if _, err := NewSolidShells(outer, v1, v2); !errors.Is(err, ErrMesh) {
		t.Fatal("overlapping voids accepted")
	}
	var zero SolidShells
	if _, err := zero.ToRawSurface(); !errors.Is(err, ErrMesh) {
		t.Fatal("empty SolidShells ToRawSurface accepted")
	}
}
