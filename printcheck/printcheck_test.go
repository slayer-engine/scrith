package printcheck

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// boxRaw builds a closed outward-oriented box [x0,x0+sx] x [y0,y0+sy] x [z0,z0+sz].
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
		{0, 2, 1}, {0, 3, 2}, // -Z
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

// boxMesh builds a canonical closed box *mesh.Mesh.
func boxMesh(t *testing.T, origin, size maths.Vec) *mesh.Mesh {
	t.Helper()
	pts, tris := boxRaw(origin, size, false)
	faces := make([][3]int, len(tris))
	for i, tr := range tris {
		faces[i] = [3]int{int(tr[0]), int(tr[1]), int(tr[2])}
	}
	m, err := mesh.New(pts, faces, nil, false)
	if err != nil {
		t.Fatalf("boxMesh: %v", err)
	}
	return m
}

// hollowTubeRaw builds a closed square-section open-ended hollow tube (genus 1,
// Euler characteristic 0) with outer width outerW, inner bore width innerW,
// and length along Z.
func hollowTubeRaw(outerW, innerW, length float64) ([]maths.Vec, [][3]uint32) {
	oh, ih := outerW/2, innerW/2
	// 8 bottom vertices (0..3 outer, 4..7 inner), 8 top vertices (8..11 outer, 12..15 inner).
	ring := func(z float64) []maths.Vec {
		return []maths.Vec{
			maths.V(-oh, -oh, z), maths.V(oh, -oh, z), maths.V(oh, oh, z), maths.V(-oh, oh, z),
			maths.V(-ih, -ih, z), maths.V(ih, -ih, z), maths.V(ih, ih, z), maths.V(-ih, ih, z),
		}
	}
	pts := append(ring(0), ring(length)...)
	var tris [][3]uint32
	for i := uint32(0); i < 4; i++ {
		next := (i + 1) % 4
		// Outer wall (outward)
		tris = append(tris,
			[3]uint32{i, next, 8 + next},
			[3]uint32{i, 8 + next, 8 + i},
		)
		// Inner wall (facing inward toward bore center)
		bi, bn := 4+i, 4+next
		tris = append(tris,
			[3]uint32{bi, 8 + bn, bn},
			[3]uint32{bi, 8 + bi, 8 + bn},
		)
		// Bottom rim (facing -Z)
		tris = append(tris,
			[3]uint32{i, bi, bn},
			[3]uint32{i, bn, next},
		)
		// Top rim (facing +Z)
		tris = append(tris,
			[3]uint32{8 + i, 8 + next, 8 + bn},
			[3]uint32{8 + i, 8 + bn, 8 + bi},
		)
	}
	return pts, tris
}

// hasCode reports whether any finding in rep carries code and severity.
func hasCode(rep Report, code string, sev Severity) bool {
	for _, f := range rep.Findings() {
		if f.Code == code && f.Severity == sev {
			return true
		}
	}
	return false
}

// TestProfilesValidateStarterBundlesAndRejectInvalidSpecs
//
//	tests: Profile.Validate, SLSPA12Std, SLSPA12Large, SLAResinStd, FDM04PLA, DMLSTiStd, Severity.String
//	behaviour: all starter profiles validate cleanly and severities format predictably
//	added: 2026-12-11
func TestProfilesValidateStarterBundlesAndRejectInvalidSpecs(t *testing.T) {
	for _, p := range []Profile{SLSPA12Std(), SLSPA12Large(), SLAResinStd(), FDM04PLA(), DMLSTiStd()} {
		if err := p.Validate(); err != nil {
			t.Fatalf("starter profile %s failed validate: %v", p.Name, err)
		}
	}
	if SeverityOK.String() != "ok" || SeverityWarning.String() != "warning" ||
		SeverityViolation.String() != "violation" || Severity(99).String() != "unknown" {
		t.Fatal("unexpected Severity string")
	}
}

// TestProfilesRefuseInvalidEnvelopeMaterialOrProcessBounds
//
//	tests: Profile.Validate, CheckRaw, CheckMesh, CheckSolid
//	behaviour: invalid profile bounds, nil inputs, and non-positive scale factors are refused
//	anti-test of: TestProfilesValidateStarterBundlesAndRejectInvalidSpecs
//	added: 2026-12-11
func TestProfilesRefuseInvalidEnvelopeMaterialOrProcessBounds(t *testing.T) {
	badEnv := SLSPA12Std()
	badEnv.Envelope.BedMM[0] = 0
	if err := badEnv.Validate(); err == nil {
		t.Fatal("zero bed axis accepted")
	}
	badMat := SLSPA12Std()
	badMat.Material.MinWallMM = -1
	if err := badMat.Validate(); err == nil {
		t.Fatal("negative min wall accepted")
	}
	badProc := SLSPA12Std()
	badProc.Process.MaxOverhangDeg = 95
	if err := badProc.Validate(); err == nil {
		t.Fatal("overhang > 90 deg accepted")
	}
	if _, err := CheckMesh(nil, Options{Profile: SLSPA12Std()}); err == nil {
		t.Fatal("nil mesh accepted")
	}
	validBox := boxMesh(t, maths.V(0, 0, 0), maths.V(10, 10, 10))
	if _, err := checkMesh(validBox, Options{Profile: SLSPA12Std()}, func([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error) {
		return nil, errors.New("raw build failed")
	}); err == nil {
		t.Fatal("checkMesh did not propagate builder error")
	}
	if _, err := CheckSolid(mesh.SolidShells{}, Options{Profile: SLSPA12Std()}); err == nil {
		t.Fatal("empty solid accepted")
	}
	if _, err := CheckRaw(nil, Options{Profile: SLSPA12Std()}); err == nil {
		t.Fatal("nil raw surface accepted")
	}
	pts, tris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), false)
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if _, err := CheckRaw(raw, Options{ScaleToMM: -1, Profile: SLSPA12Std()}); err == nil {
		t.Fatal("negative ScaleToMM accepted")
	}
	if _, err := CheckRaw(raw, Options{Profile: badEnv}); err == nil {
		t.Fatal("invalid profile accepted in CheckRaw")
	}
}

// TestCleanClosedBoxPassesAllChecksAndReportsExactMeasurements
//
//	tests: CheckMesh, CheckRaw, Report.OK, Report.HasViolations, Report.HasWarnings, Report.Findings, Report.Shells, Report.BoundsMM, Report.TotalVolumeMM3, Report.OverhangFraction, Report.BedContactAreaMM2, Report.Wall, Report.EvacuationThroatMM, Report.OpenEdges, Report.NonManifoldEdges, Report.OrientationConflicts, Report.PinchVertices, Report.SelfIntersections, Report.DegenerateTriangles
//	behaviour: a clean 20mm closed box passes SLS checks with exact volume, bed contact, and wall thickness
//	added: 2026-12-11
func TestCleanClosedBoxPassesAllChecksAndReportsExactMeasurements(t *testing.T) {
	m := boxMesh(t, maths.V(0, 0, 0), maths.V(0.02, 0.02, 0.02)) // 20mm cube in metres
	rep, err := CheckMesh(m, Options{
		PartID:    "cube-20",
		ScaleToMM: 1000,
		Profile:   SLSPA12Std(),
	})
	if err != nil {
		t.Fatalf("CheckMesh: %v", err)
	}
	if !rep.OK() || rep.HasViolations() || rep.HasWarnings() {
		t.Fatalf("clean box reported issues: %+v", rep.Findings())
	}
	if len(rep.Shells()) != 1 || math.Abs(rep.TotalVolumeMM3()-8000) > 1e-6 {
		t.Fatalf("unexpected volume %v or shells %d", rep.TotalVolumeMM3(), len(rep.Shells()))
	}
	if math.Abs(rep.BedContactAreaMM2()-400) > 1e-6 || rep.OverhangFraction() != 0 {
		t.Fatalf("bed=%v overhang=%v", rep.BedContactAreaMM2(), rep.OverhangFraction())
	}
	if math.Abs(rep.Wall().MinObservedMM-20) > 1e-4 || rep.Wall().CoverageFraction != 1 {
		t.Fatalf("wall summary = %+v", rep.Wall())
	}
	if _, has := rep.EvacuationThroatMM(); has {
		t.Fatal("solid box should not report passage evacuation sample")
	}
	if rep.OpenEdges() != 0 || rep.NonManifoldEdges() != 0 || rep.OrientationConflicts() != 0 ||
		rep.PinchVertices() != 0 || rep.SelfIntersections() != 0 || rep.DegenerateTriangles() != 0 {
		t.Fatal("clean box reported topology defects")
	}
	if rep.BoundsMM().Max.X != 20 {
		t.Fatalf("unexpected bounds: %+v", rep.BoundsMM())
	}
}

// TestTopologyDefectsOpenNonManifoldPinchAndOrientationAreViolations
//
//	tests: CheckRaw, Report.OpenEdges, Report.NonManifoldEdges, Report.OrientationConflicts, Report.PinchVertices, Report.DegenerateTriangles
//	behaviour: open edges, >2-face edges, conflicting winding, pinch vertices, and degenerate faces fail
//	anti-test of: TestCleanClosedBoxPassesAllChecksAndReportsExactMeasurements
//	added: 2026-12-11
func TestTopologyDefectsOpenNonManifoldPinchAndOrientationAreViolations(t *testing.T) {
	// Open box + degenerate face + orientation conflict + 3-face edge + bowtie pinch vertex.
	pts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(10, 0, 0), maths.V(0, 10, 0),
		maths.V(0, -10, 0), maths.V(0, 0, 10),
		maths.V(20, 0, 0), maths.V(20, 10, 0), maths.V(30, 0, 0), maths.V(30, 10, 0),
		// Two tetrahedra sharing ONLY vertex 0 (pinch vertex!)
		maths.V(-5, 0, 0), maths.V(-5, 5, 0), maths.V(-5, 0, 5),
	}
	tris := [][3]uint32{
		{0, 1, 2}, {0, 1, 3}, {0, 1, 4}, // 3 faces share edge (0,1) -> non-manifold
		{5, 6, 7}, {5, 6, 8}, // edge (5,6) shared same direction -> orientation conflict
		{0, 0, 1},                                        // degenerate
		{0, 9, 10}, {0, 10, 11}, {0, 11, 9}, {9, 11, 10}, // closed tet touching vertex 0 -> pinch!
	}
	raw, err := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := CheckRaw(raw, Options{PartID: "broken", Profile: SLSPA12Std()})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.HasViolations() || rep.OK() {
		t.Fatal("broken raw soup passed without violations")
	}
	for _, code := range []string{
		"degenerate-triangles", "open-boundary", "non-manifold-edge",
		"orientation-conflict", "pinch-vertex",
	} {
		if !hasCode(rep, code, SeverityViolation) {
			t.Errorf("missing expected violation %q in %+v", code, rep.Findings())
		}
	}
}

// TestSelfIntersectionsCatchTransverseAndCoplanarOverlaps
//
//	tests: CheckRaw, Report.SelfIntersections
//	behaviour: intersecting shells and coplanar overlapping triangles are flagged as self-intersections
//	added: 2026-12-11
func TestSelfIntersectionsCatchTransverseAndCoplanarOverlaps(t *testing.T) {
	// Two overlapping closed boxes (transverse intersection) + enough faces to exercise BVH splits on X, Y, Z.
	p1, t1 := boxRaw(maths.V(0, 0, 0), maths.V(10, 4, 2), false)
	p2, t2 := boxRaw(maths.V(5, 1, 0.5), maths.V(4, 12, 2), false)
	p3, t3 := boxRaw(maths.V(20, 0, 0), maths.V(2, 2, 15), false)
	pts := append(append(p1, p2...), p3...)
	tris := append([][3]uint32(nil), t1...)
	for _, tr := range t2 {
		tris = append(tris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	for _, tr := range t3 {
		tris = append(tris, [3]uint32{tr[0] + 16, tr[1] + 16, tr[2] + 16})
	}
	raw, err := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	if err != nil {
		t.Fatal(err)
	}
	rep, err := CheckRaw(raw, Options{Profile: SLSPA12Std()})
	if err != nil {
		t.Fatal(err)
	}
	if rep.SelfIntersections() == 0 || !hasCode(rep, "self-intersection", SeverityViolation) {
		t.Fatalf("overlapping boxes missed self-intersection: %+v", rep.Findings())
	}
	// Large horizontal triangle A pierced through its interior by small vertical triangle B
	// so A's edges miss B while B's edges pierce A.
	pierceRaw, _ := mesh.NewRawSurface(
		[]maths.Vec{
			maths.V(-10, -10, 0), maths.V(10, -10, 0), maths.V(0, 10, 0),
			maths.V(0, 0, -2), maths.V(0, 0, 2), maths.V(0.5, 0, 2),
		},
		[][3]uint32{{0, 1, 2}, {3, 4, 5}}, mesh.RawSurfaceOptions{},
	)
	if pRep, err := CheckRaw(pierceRaw, Options{Profile: SLSPA12Std()}); err != nil || pRep.SelfIntersections() != 1 {
		t.Fatalf("interior piercing triangle missed: %d, %v", pRep.SelfIntersections(), err)
	}
	// Coplanar overlapping triangles on each axis (X, Y, Z normals) + containment case.
	for _, tc := range []struct {
		name string
		pts  []maths.Vec
	}{
		{"z-cross", []maths.Vec{
			maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(2, 4, 0),
			maths.V(0, 3, 0), maths.V(4, 3, 0), maths.V(2, -1, 0),
		}},
		{"x-contain", []maths.Vec{
			maths.V(0, 0, 0), maths.V(0, 10, 0), maths.V(0, 0, 10),
			maths.V(0, 1, 1), maths.V(0, 3, 1), maths.V(0, 1, 3),
		}},
		{"y-cross", []maths.Vec{
			maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(2, 0, 4),
			maths.V(0, 0, 3), maths.V(4, 0, 3), maths.V(2, 0, -1),
		}},
	} {
		coRaw, err := mesh.NewRawSurface(tc.pts, [][3]uint32{{0, 1, 2}, {3, 4, 5}}, mesh.RawSurfaceOptions{})
		if err != nil {
			t.Fatal(err)
		}
		coRep, err := CheckRaw(coRaw, Options{Profile: SLSPA12Std()})
		if err != nil || coRep.SelfIntersections() == 0 {
			t.Fatalf("%s: expected coplanar self-intersection, got %d (err %v)", tc.name, coRep.SelfIntersections(), err)
		}
	}
}

// TestDisjointNonIntersectingTrianglesHaveZeroSelfIntersections
//
//	tests: CheckRaw, Report.SelfIntersections
//	behaviour: disjoint triangles including coplanar non-overlapping ones report zero intersections
//	anti-test of: TestSelfIntersectionsCatchTransverseAndCoplanarOverlaps
//	added: 2026-12-11
func TestDisjointNonIntersectingTrianglesHaveZeroSelfIntersections(t *testing.T) {
	// Single triangle (<2 boxes) and coplanar non-overlapping pair.
	single, _ := mesh.NewRawSurface(
		[]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)},
		[][3]uint32{{0, 1, 2}}, mesh.RawSurfaceOptions{},
	)
	if rep, err := CheckRaw(single, Options{Profile: SLSPA12Std()}); err != nil || rep.SelfIntersections() != 0 {
		t.Fatalf("single triangle reported intersections: %d, %v", rep.SelfIntersections(), err)
	}
	// Coplanar separated triangles whose AABBs overlap slightly (diagonal offset).
	coDisjoint, _ := mesh.NewRawSurface(
		[]maths.Vec{
			maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(0, 4, 0),
			maths.V(3, 3, 0), maths.V(5, 3, 0), maths.V(3, 5, 0),
		},
		[][3]uint32{{0, 1, 2}, {3, 4, 5}}, mesh.RawSurfaceOptions{},
	)
	if rep, err := CheckRaw(coDisjoint, Options{Profile: SLSPA12Std()}); err != nil || rep.SelfIntersections() != 0 {
		t.Fatalf("disjoint coplanar triangles reported intersections: %d", rep.SelfIntersections())
	}
	// Non-coplanar near-miss where planes straddle each other (edges miss).
	skew, _ := mesh.NewRawSurface(
		[]maths.Vec{
			maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(0, 4, 0),
			maths.V(3, 3, -1), maths.V(5, 3, 1), maths.V(3, 5, 1),
		},
		[][3]uint32{{0, 1, 2}, {3, 4, 5}}, mesh.RawSurfaceOptions{},
	)
	if rep, err := CheckRaw(skew, Options{Profile: SLSPA12Std()}); err != nil || rep.SelfIntersections() != 0 {
		t.Fatalf("disjoint skew triangles reported intersections: %d", rep.SelfIntersections())
	}
	// Triangle B straddles A's plane (z=0) and overlaps A's AABB, while all of A lies strictly on one side of B's plane (x+y=3).
	oneSidedPts := []maths.Vec{
		maths.V(0, 0, 0), maths.V(2, 0, 0), maths.V(0, 2, 0),
		maths.V(1.5, 1.5, -1), maths.V(2.5, 0.5, 1), maths.V(0.5, 2.5, 1),
	}
	for _, order := range [][][3]uint32{{{0, 1, 2}, {3, 4, 5}}, {{3, 4, 5}, {0, 1, 2}}} {
		oneSided, _ := mesh.NewRawSurface(oneSidedPts, order, mesh.RawSurfaceOptions{})
		if rep, err := CheckRaw(oneSided, Options{Profile: SLSPA12Std()}); err != nil || rep.SelfIntersections() != 0 {
			t.Fatalf("one-sided disjoint triangles reported intersections: %d", rep.SelfIntersections())
		}
	}
}

// TestShellContainmentClassifiesCavitiesInvertedCaptiveAndDisconnectedIslands
//
//	tests: CheckSolid, CheckRaw, Report.Shells
//	behaviour: sealed cavities, inverted shells, captive islands, and disconnected islands are distinguished
//	added: 2026-12-11
func TestShellContainmentClassifiesCavitiesInvertedCaptiveAndDisconnectedIslands(t *testing.T) {
	outer := boxMesh(t, maths.V(0, 0, 0), maths.V(20, 20, 20))
	voidBox := boxMesh(t, maths.V(5, 5, 5), maths.V(10, 10, 10))
	solid, err := mesh.NewSolidShells(outer, voidBox)
	if err != nil {
		t.Fatal(err)
	}
	// Sealed cavity is a Violation for SLS/SLA, Warning for FDM.
	slsRep, err := CheckSolid(solid, Options{Profile: SLSPA12Std()})
	if err != nil || !hasCode(slsRep, "sealed-cavity", SeverityViolation) {
		t.Fatalf("SLS missed sealed-cavity violation: %+v", slsRep.Findings())
	}
	fdmRep, err := CheckSolid(solid, Options{Profile: FDM04PLA()})
	if err != nil || !fdmRep.HasWarnings() || !hasCode(fdmRep, "sealed-cavity", SeverityWarning) {
		t.Fatalf("FDM missed sealed-cavity warning: %+v", fdmRep.Findings())
	}
	// Unenclosed inverted shell -> inverted-shell violation.
	invPts, invTris := boxRaw(maths.V(0, 0, 0), maths.V(10, 10, 10), true)
	invRaw, _ := mesh.NewRawSurface(invPts, invTris, mesh.RawSurfaceOptions{})
	invRep, err := CheckRaw(invRaw, Options{Profile: SLSPA12Std()})
	if err != nil || !hasCode(invRep, "inverted-shell", SeverityViolation) {
		t.Fatalf("inverted shell missed violation: %+v", invRep.Findings())
	}
	// Captive island inside a void + second disconnected exterior island.
	pO, tO := boxRaw(maths.V(0, 0, 0), maths.V(30, 30, 30), false)
	pV, tV := boxRaw(maths.V(4, 4, 4), maths.V(22, 22, 22), true)
	pC, tC := boxRaw(maths.V(10, 10, 10), maths.V(6, 6, 6), false)
	pD, tD := boxRaw(maths.V(40, 0, 0), maths.V(10, 10, 10), false)
	pts := append(append(append(pO, pV...), pC...), pD...)
	var tris [][3]uint32
	for idx, set := range [][][3]uint32{tO, tV, tC, tD} {
		off := uint32(idx * 8)
		for _, tr := range set {
			tris = append(tris, [3]uint32{tr[0] + off, tr[1] + off, tr[2] + off})
		}
	}
	multiRaw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	multiRep, err := CheckRaw(multiRaw, Options{Profile: FDM04PLA(), SinglePiece: true})
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(multiRep, "captive-island", SeverityViolation) ||
		!hasCode(multiRep, "disconnected-islands", SeverityViolation) {
		t.Fatalf("missing captive/disconnected island violations: %+v", multiRep.Findings())
	}
	// Non-single-piece with AllowCaptiveIslands downgrades disconnected-islands to warning.
	kitRep, err := CheckRaw(multiRaw, Options{Profile: FDM04PLA(), AllowCaptiveIslands: true})
	if err != nil || hasCode(kitRep, "captive-island", SeverityViolation) ||
		!hasCode(kitRep, "disconnected-islands", SeverityWarning) {
		t.Fatalf("unexpected kit findings: %+v", kitRep.Findings())
	}
}

// TestOpenPassageTubeIsDistinguishedFromSealedCavityAndChecksEvacuation
//
//	tests: CheckRaw, Report.EvacuationThroatMM, Report.Shells
//	behaviour: a genus-1 hollow tube is one outward shell checked for evacuation throat, not a cavity
//	anti-test of: TestShellContainmentClassifiesCavitiesInvertedCaptiveAndDisconnectedIslands
//	added: 2026-12-11
func TestOpenPassageTubeIsDistinguishedFromSealedCavityAndChecksEvacuation(t *testing.T) {
	// Wide bore (10mm) and thick walls (5mm) -> passes SLS cleanly with zero cavity findings.
	widePts, wideTris := hollowTubeRaw(20, 10, 20)
	wideRaw, _ := mesh.NewRawSurface(widePts, wideTris, mesh.RawSurfaceOptions{})
	wideRep, err := CheckRaw(wideRaw, Options{Profile: SLSPA12Std()})
	if err != nil {
		t.Fatal(err)
	}
	if len(wideRep.Shells()) != 1 || wideRep.Shells()[0].IsVoid || wideRep.Shells()[0].EulerCharacteristic != 0 {
		t.Fatalf("hollow tube shell misclassified: %+v", wideRep.Shells())
	}
	if hasCode(wideRep, "sealed-cavity", SeverityViolation) || hasCode(wideRep, "sealed-cavity", SeverityWarning) {
		t.Fatal("open hollow tube was misclassified as a sealed cavity")
	}
	throat, ok := wideRep.EvacuationThroatMM()
	if !ok || math.Abs(throat-10) > 1e-3 {
		t.Fatalf("wide tube throat = (%v, %v), want (10, true)", throat, ok)
	}
	// Narrow bore (2mm < 3mm SLS MinEvacuationMM) and thin wall (0.5mm < 1mm MinWallMM).
	narrowPts, narrowTris := hollowTubeRaw(3, 2, 10)
	narrowRaw, _ := mesh.NewRawSurface(narrowPts, narrowTris, mesh.RawSurfaceOptions{})
	narrowRep, err := CheckRaw(narrowRaw, Options{Profile: SLSPA12Std(), StrictDfAM: true})
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(narrowRep, "narrow-passage", SeverityViolation) ||
		!hasCode(narrowRep, "thin-wall", SeverityViolation) {
		t.Fatalf("narrow thin tube missed strict DfAM violations: %+v", narrowRep.Findings())
	}
}

// TestOverhangThinWallAndEnvelopeViolationsAreReportedAccurately
//
//	tests: CheckRaw, Report.OverhangFraction, Report.Wall, Report.Findings
//	behaviour: lifted downward overhangs, thin walls, and oversized parts emit matching findings
//	added: 2026-12-11
func TestOverhangThinWallAndEnvelopeViolationsAreReportedAccurately(t *testing.T) {
	// 400mm long, 0.5mm thin floating slab (lifted to z=5..5.5 -> overhang on bottom + thin wall + exceeds 300mm X).
	pts, tris := boxRaw(maths.V(0, 0, 5), maths.V(400, 20, 0.5), false)
	// Add a tiny ground contact foot at z=0..1 so minZ=0 and slab bottom at z=5 is an overhang above 0.2mm.
	fPts, fTris := boxRaw(maths.V(0, 0, 0), maths.V(5, 5, 1), false)
	pts = append(pts, fPts...)
	for _, tr := range fTris {
		tris = append(tris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	rep, err := CheckRaw(raw, Options{PartID: "airframe-unsplit", Profile: FDM04PLA()})
	if err != nil {
		t.Fatal(err)
	}
	if !hasCode(rep, "exceeds-envelope", SeverityViolation) ||
		!hasCode(rep, "thin-wall", SeverityWarning) ||
		!hasCode(rep, "overhang", SeverityWarning) {
		t.Fatalf("expected envelope, thin-wall, overhang findings; got %+v", rep.Findings())
	}
}

// TestSmallThickPowderPartHasNoOverhangThinWallOrEnvelopeIssues
//
//	tests: CheckRaw, Report.OverhangFraction, Report.Findings
//	behaviour: a 20mm thick part within the bed under a self-supporting powder profile passes cleanly
//	anti-test of: TestOverhangThinWallAndEnvelopeViolationsAreReportedAccurately
//	added: 2026-12-11
func TestSmallThickPowderPartHasNoOverhangThinWallOrEnvelopeIssues(t *testing.T) {
	pts, tris := boxRaw(maths.V(0, 0, 5), maths.V(20, 20, 20), false)
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	rep, err := CheckRaw(raw, Options{PartID: "block", Profile: SLSPA12Std()})
	if err != nil {
		t.Fatal(err)
	}
	if !rep.OK() {
		t.Fatalf("thick powder-bed block reported issues: %+v", rep.Findings())
	}
}

// TestReportAssessFindingsConvertsViolationsAndWarnings
//
//	tests: Report.AssessFindings, Severity.AssessSeverity
//	behaviour: manufacturing violations and warnings map to shared assess.Finding values with printcheck codes
//	added: 2026-12-12
func TestReportAssessFindingsConvertsViolationsAndWarnings(t *testing.T) {
	pts, tris := boxRaw(maths.V(0, 0, 5), maths.V(400, 20, 0.5), false)
	fPts, fTris := boxRaw(maths.V(0, 0, 0), maths.V(5, 5, 1), false)
	pts = append(pts, fPts...)
	for _, tr := range fTris {
		tris = append(tris, [3]uint32{tr[0] + 8, tr[1] + 8, tr[2] + 8})
	}
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	rep, err := CheckRaw(raw, Options{PartID: "airframe-unsplit", Profile: FDM04PLA()})
	if err != nil {
		t.Fatal(err)
	}
	got := rep.AssessFindings()
	if len(got) != len(rep.Findings()) || len(got) == 0 {
		t.Fatalf("AssessFindings len = %d, want %d", len(got), len(rep.Findings()))
	}
	var sawViolation, sawWarning bool
	for _, f := range got {
		if f.PartPath != "airframe-unsplit" {
			t.Fatalf("PartPath = %q, want airframe-unsplit", f.PartPath)
		}
		if f.Severity == assess.SeverityViolation {
			sawViolation = true
		}
		if f.Severity == assess.SeverityWarning {
			sawWarning = true
		}
	}
	if !sawViolation || !sawWarning {
		t.Fatalf("expected both violation and warning in %+v", got)
	}
}

// TestCleanReportAssessFindingsIsEmptyAndOKMapsToOK
//
//	tests: Report.AssessFindings, Severity.AssessSeverity
//	behaviour: a clean printcheck report yields zero assess findings and SeverityOK maps to assess.SeverityOK
//	anti-test of: TestReportAssessFindingsConvertsViolationsAndWarnings
//	added: 2026-12-12
func TestCleanReportAssessFindingsIsEmptyAndOKMapsToOK(t *testing.T) {
	if SeverityOK.AssessSeverity() != assess.SeverityOK {
		t.Fatalf("SeverityOK.AssessSeverity() = %v, want SeverityOK", SeverityOK.AssessSeverity())
	}
	pts, tris := boxRaw(maths.V(0, 0, 5), maths.V(20, 20, 20), false)
	raw, _ := mesh.NewRawSurface(pts, tris, mesh.RawSurfaceOptions{})
	rep, err := CheckRaw(raw, Options{PartID: "block", Profile: SLSPA12Std()})
	if err != nil {
		t.Fatal(err)
	}
	if got := rep.AssessFindings(); len(got) != 0 {
		t.Fatalf("expected zero assess findings for clean report, got %+v", got)
	}
}
