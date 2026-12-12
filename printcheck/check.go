package printcheck

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// CheckMesh inspects a canonical mesh without mutating it.
func CheckMesh(m *mesh.Mesh, opts Options) (Report, error) {
	return checkMesh(m, opts, mesh.NewRawSurface)
}

// checkMesh is CheckMesh with an injectable raw-surface constructor.
func checkMesh(m *mesh.Mesh, opts Options,
	build func([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error),
) (Report, error) {
	if m == nil {
		return Report{}, fmt.Errorf("printcheck: mesh is nil")
	}
	faces := m.Faces()
	tris := make([][3]uint32, len(faces))
	for i, f := range faces {
		tris[i] = [3]uint32{uint32(f[0]), uint32(f[1]), uint32(f[2])}
	}
	raw, err := build(m.Points(), tris, mesh.RawSurfaceOptions{})
	if err != nil {
		return Report{}, err
	}
	return CheckRaw(raw, opts)
}

// CheckSolid inspects a validated SolidShells container without mutating it.
func CheckSolid(solid mesh.SolidShells, opts Options) (Report, error) {
	raw, err := solid.ToRawSurface()
	if err != nil {
		return Report{}, err
	}
	return CheckRaw(raw, opts)
}

// CheckRaw performs all read-only topology, self-intersection, shell
// containment, sampled wall-thickness, evacuation, overhang, bed-contact, and
// build-envelope checks on raw without modifying it.
func CheckRaw(raw *mesh.RawSurface, opts Options) (Report, error) {
	if raw == nil {
		return Report{}, fmt.Errorf("printcheck: raw surface is nil")
	}
	scale := opts.ScaleToMM
	if scale == 0 {
		scale = 1
	}
	if !(scale > 0) || math.IsInf(scale, 0) {
		return Report{}, fmt.Errorf("printcheck: ScaleToMM must be positive and finite")
	}
	if err := opts.Profile.Validate(); err != nil {
		return Report{}, err
	}
	pts := raw.Positions()
	if scale != 1 {
		for i, p := range pts {
			pts[i] = p.Scale(scale)
		}
	}
	tris := raw.Triangles()
	rep := Report{
		boundsMM: maths.NewBox(
			raw.Bounds().Min.Scale(scale),
			raw.Bounds().Max.Scale(scale),
		),
		degenerateTriangles: raw.DegenerateTriangles(),
	}
	if rep.degenerateTriangles > 0 {
		rep.add(Finding{
			Code:     "degenerate-triangles",
			Severity: SeverityViolation,
			PartID:   opts.PartID,
			Message:  fmt.Sprintf("%d zero-area triangles present", rep.degenerateTriangles),
		})
	}
	analyzeEdgesAndVertices(tris, &rep, opts.PartID)
	rep.selfIntersections = countSelfIntersections(pts, tris)
	if rep.selfIntersections > 0 {
		rep.add(Finding{
			Code:     "self-intersection",
			Severity: SeverityViolation,
			PartID:   opts.PartID,
			Message:  fmt.Sprintf("%d intersecting non-adjacent triangle pairs detected", rep.selfIntersections),
		})
	}
	analyzeShells(raw, pts, tris, &rep, opts)
	measureGeometry(raw, pts, tris, scale, &rep, opts)
	checkEnvelope(&rep, opts)
	return rep, nil
}

// add appends a finding to the report.
func (r *Report) add(f Finding) { r.findings = append(r.findings, f) }

// undirEdge canonicalizes an undirected vertex pair.
type undirEdge struct{ a, b uint32 }

// makeEdge returns the canonical undirected edge for (u, v).
func makeEdge(u, v uint32) undirEdge {
	if u < v {
		return undirEdge{u, v}
	}
	return undirEdge{v, u}
}

// analyzeEdgesAndVertices checks edge manifoldness, winding consistency, and
// vertex-link manifoldness (pinch/bowtie vertices).
func analyzeEdgesAndVertices(tris [][3]uint32, rep *Report, partID string) {
	type edgeRec struct {
		count   int
		forward int
		reverse int
	}
	edges := make(map[undirEdge]edgeRec, len(tris)*3/2)
	vertTris := make(map[uint32][]int)
	for ti, t := range tris {
		for k := range 3 {
			u, v := t[k], t[(k+1)%3]
			vertTris[u] = append(vertTris[u], ti)
			e := makeEdge(u, v)
			rec := edges[e]
			rec.count++
			if u < v {
				rec.forward++
			} else {
				rec.reverse++
			}
			edges[e] = rec
		}
	}
	for _, rec := range edges {
		switch {
		case rec.count == 1:
			rep.openEdges++
		case rec.count > 2:
			rep.nonManifoldEdges++
		case rec.forward != 1 || rec.reverse != 1:
			rep.orientationConflicts++
		}
	}
	for v, incident := range vertTris {
		if countVertexFans(v, incident, tris) > 1 {
			rep.pinchVertices++
		}
	}
	if rep.openEdges > 0 {
		rep.add(Finding{
			Code:     "open-boundary",
			Severity: SeverityViolation,
			PartID:   partID,
			Message:  fmt.Sprintf("%d open boundary edges (mesh is not watertight)", rep.openEdges),
		})
	}
	if rep.nonManifoldEdges > 0 {
		rep.add(Finding{
			Code:     "non-manifold-edge",
			Severity: SeverityViolation,
			PartID:   partID,
			Message:  fmt.Sprintf("%d edges shared by more than two faces", rep.nonManifoldEdges),
		})
	}
	if rep.orientationConflicts > 0 {
		rep.add(Finding{
			Code:     "orientation-conflict",
			Severity: SeverityViolation,
			PartID:   partID,
			Message:  fmt.Sprintf("%d manifold edges have conflicting face winding", rep.orientationConflicts),
		})
	}
	if rep.pinchVertices > 0 {
		rep.add(Finding{
			Code:     "pinch-vertex",
			Severity: SeverityViolation,
			PartID:   partID,
			Message:  fmt.Sprintf("%d non-manifold pinch vertices detected", rep.pinchVertices),
		})
	}
}

// countVertexFans returns how many edge-connected triangle fans meet at vertex v.
func countVertexFans(v uint32, incident []int, tris [][3]uint32) int {
	// Map each neighbour vertex u (forming an edge (v, u)) to incident triangle positions.
	nbrTris := make(map[uint32][]int, len(incident)*2)
	for localIdx, ti := range incident {
		t := tris[ti]
		for _, c := range t {
			if c != v {
				nbrTris[c] = append(nbrTris[c], localIdx)
			}
		}
	}
	seen := make([]bool, len(incident))
	fans := 0
	queue := make([]int, 0, len(incident))
	for start := range incident {
		if seen[start] {
			continue
		}
		fans++
		seen[start] = true
		queue = append(queue[:0], start)
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			for _, c := range tris[incident[cur]] {
				if c == v {
					continue
				}
				for _, nb := range nbrTris[c] {
					if !seen[nb] {
						seen[nb] = true
						queue = append(queue, nb)
					}
				}
			}
		}
	}
	return fans
}

// analyzeShells decomposes connected components, computes exact signed volumes
// and Euler characteristics, builds the shell containment tree, and classifies
// cavities, inverted shells, captive islands, and disconnected islands.
func analyzeShells(raw *mesh.RawSurface, pts []maths.Vec, tris [][3]uint32,
	rep *Report, opts Options,
) {
	comps := raw.Components()
	shells := make([]ShellSummary, len(comps))
	for idx, comp := range comps {
		shells[idx] = summarizeShell(idx, comp, pts, tris)
		if shells[idx].Closed {
			rep.totalVolumeMM3 += shells[idx].SignedVolumeMM3
		}
	}
	// Build containment tree among closed shells using exact signed solid angle.
	for i := range shells {
		if !shells[i].Closed {
			continue
		}
		sample := pts[tris[comps[i][0]][0]]
		bestParent := -1
		bestAbsVol := math.Inf(1)
		for j := range shells {
			if i == j || !shells[j].Closed {
				continue
			}
			if !boxContainsPoint(shells[j].BoundsMM, sample) {
				continue
			}
			if math.Abs(shells[j].SignedVolumeMM3) <= math.Abs(shells[i].SignedVolumeMM3) {
				continue
			}
			w := componentWinding(pts, tris, comps[j], sample)
			if math.Abs(w) > 0.5 && math.Abs(shells[j].SignedVolumeMM3) < bestAbsVol {
				bestAbsVol = math.Abs(shells[j].SignedVolumeMM3)
				bestParent = j
			}
		}
		shells[i].EnclosingShell = bestParent
	}
	// Classify shells and emit findings.
	outerSolidCount := 0
	for i := range shells {
		s := &shells[i]
		if !s.Closed {
			continue
		}
		if s.SignedVolumeMM3 <= 0 {
			if s.EnclosingShell >= 0 && shells[s.EnclosingShell].SignedVolumeMM3 > 0 {
				s.IsVoid = true
				sev := SeverityWarning
				if !opts.Profile.Material.AllowsSealedVoid {
					sev = SeverityViolation
				}
				rep.add(Finding{
					Code:       "sealed-cavity",
					Severity:   sev,
					PartID:     opts.PartID,
					Message:    fmt.Sprintf("shell %d is an enclosed sealed cavity inside shell %d", s.Index, s.EnclosingShell),
					MeasuredMM: math.Abs(s.SignedVolumeMM3),
					LocationMM: boxCenter(s.BoundsMM),
				})
			} else {
				rep.add(Finding{
					Code:       "inverted-shell",
					Severity:   SeverityViolation,
					PartID:     opts.PartID,
					Message:    fmt.Sprintf("closed shell %d has non-positive signed volume %.3f mm^3", s.Index, s.SignedVolumeMM3),
					MeasuredMM: s.SignedVolumeMM3,
					LocationMM: boxCenter(s.BoundsMM),
				})
			}
			continue
		}
		if s.EnclosingShell >= 0 && shells[s.EnclosingShell].SignedVolumeMM3 < 0 {
			if !opts.AllowCaptiveIslands {
				rep.add(Finding{
					Code:       "captive-island",
					Severity:   SeverityViolation,
					PartID:     opts.PartID,
					Message:    fmt.Sprintf("shell %d is an unattached island inside cavity shell %d", s.Index, s.EnclosingShell),
					LocationMM: boxCenter(s.BoundsMM),
				})
			}
			continue
		}
		if s.EnclosingShell < 0 {
			outerSolidCount++
		}
	}
	if outerSolidCount > 1 {
		sev := SeverityWarning
		if opts.SinglePiece {
			sev = SeverityViolation
		}
		rep.add(Finding{
			Code:       "disconnected-islands",
			Severity:   sev,
			PartID:     opts.PartID,
			Message:    fmt.Sprintf("%d disconnected exterior solid shells found", outerSolidCount),
			MeasuredMM: float64(outerSolidCount),
		})
	}
	rep.shells = shells
}

// summarizeShell computes closure, volume, Euler characteristic, and bounds
// for one triangle component.
func summarizeShell(index int, comp []int, pts []maths.Vec, tris [][3]uint32) ShellSummary {
	type dirRec struct{ fwd, rev int }
	edges := make(map[undirEdge]dirRec, len(comp)*3/2)
	verts := make(map[uint32]struct{}, len(comp))
	firstPt := pts[tris[comp[0]][0]]
	lo, hi := firstPt, firstPt
	var vol6 float64
	for _, ti := range comp {
		t := tris[ti]
		a, b, c := pts[t[0]], pts[t[1]], pts[t[2]]
		vol6 += a.Dot(b.Cross(c))
		for k := range 3 {
			p := pts[t[k]]
			lo = maths.V(min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z))
			hi = maths.V(max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z))
			verts[t[k]] = struct{}{}
			u, v := t[k], t[(k+1)%3]
			e := makeEdge(u, v)
			r := edges[e]
			if u < v {
				r.fwd++
			} else {
				r.rev++
			}
			edges[e] = r
		}
	}
	closed := true
	for _, r := range edges {
		if r.fwd != 1 || r.rev != 1 {
			closed = false
			break
		}
	}
	return ShellSummary{
		Index:               index,
		Closed:              closed,
		Triangles:           len(comp),
		SignedVolumeMM3:     vol6 / 6,
		EulerCharacteristic: len(verts) - len(edges) + len(comp),
		EnclosingShell:      -1,
		BoundsMM:            maths.NewBox(lo, hi),
	}
}

// componentWinding computes the exact signed winding number of one triangle
// component around point p using Van Oosterom and Strackee's (1983) solid
// angle formula divided by 4*pi.
func componentWinding(pts []maths.Vec, tris [][3]uint32, comp []int, p maths.Vec) float64 {
	var sum float64
	for _, ti := range comp {
		t := tris[ti]
		a, b, c := pts[t[0]].Sub(p), pts[t[1]].Sub(p), pts[t[2]].Sub(p)
		la, lb, lc := a.Len(), b.Len(), c.Len()
		above := a.Dot(b.Cross(c))
		below := la*lb*lc + a.Dot(b)*lc + a.Dot(c)*lb + b.Dot(c)*la
		sum += 2 * math.Atan2(above, below)
	}
	return sum / (4 * math.Pi)
}

// boxContainsPoint reports whether p lies within box b.
func boxContainsPoint(b maths.Box, p maths.Vec) bool {
	return p.X >= b.Min.X && p.X <= b.Max.X &&
		p.Y >= b.Min.Y && p.Y <= b.Max.Y &&
		p.Z >= b.Min.Z && p.Z <= b.Max.Z
}

// boxCenter returns the midpoint of box b.
func boxCenter(b maths.Box) maths.Vec { return b.Min.Add(b.Max).Scale(0.5) }

// measureGeometry computes sampled wall thickness, open-passage evacuation
// throat, overhang fraction, and bed contact area in printed mm.
func measureGeometry(raw *mesh.RawSurface, pts []maths.Vec, tris [][3]uint32,
	scale float64, rep *Report, opts Options,
) {
	rawPts := raw.Positions()
	minZ := rep.boundsMM.Min.Z
	overhangCos := -math.Cos(opts.Profile.Process.MaxOverhangDeg * math.Pi / 180)
	// Picked print-bed contact and overhang elevation tolerances in mm.
	const bedTolMM = 0.1
	const overhangFloorMM = 0.2

	var totalArea, overhangArea, bedArea float64
	wallMin := math.Inf(1)
	var wallLoc maths.Vec
	sampled, measured := 0, 0

	hasOpenPassage := false
	for _, s := range rep.shells {
		if s.Closed && !s.IsVoid && s.EulerCharacteristic <= 0 {
			hasOpenPassage = true
			break
		}
	}
	evacMin := math.Inf(1)
	var evacLoc maths.Vec

	diagRaw := raw.Bounds().Max.Sub(raw.Bounds().Min).Len()
	rayEps := max(diagRaw*1e-5, 1e-7)
	maxDist := diagRaw*2 + 1

	for _, t := range tris {
		a, b, c := pts[t[0]], pts[t[1]], pts[t[2]]
		cross := b.Sub(a).Cross(c.Sub(a))
		area := cross.Len() * 0.5
		if area == 0 {
			continue
		}
		n := cross.Unit()
		totalArea += area
		centroidMM := a.Add(b).Add(c).Scale(1.0 / 3)
		if centroidMM.Z > minZ+overhangFloorMM && n.Z < overhangCos {
			overhangArea += area
		}
		if max(a.Z, b.Z, c.Z) <= minZ+bedTolMM && n.Z < -0.9 {
			bedArea += area
		}
		sampled++
		ra, rb, rc := rawPts[t[0]], rawPts[t[1]], rawPts[t[2]]
		rcentroid := ra.Add(rb).Add(rc).Scale(1.0 / 3)
		inRay := maths.NewRay(rcentroid.Sub(n.Scale(rayEps)), n.Scale(-1))
		if _, along, hit := raw.HitRay(inRay, rayEps, maxDist); hit {
			measured++
			thickMM := (along + rayEps) * scale
			if thickMM < wallMin {
				wallMin = thickMM
				wallLoc = centroidMM
			}
		}
		if hasOpenPassage && opts.Profile.Material.MinEvacuationMM > 0 {
			outRay := maths.NewRay(rcentroid.Add(n.Scale(rayEps)), n)
			if _, along, hit := raw.HitRay(outRay, rayEps, maxDist); hit {
				throatMM := (along + rayEps) * scale
				if throatMM < evacMin {
					evacMin = throatMM
					evacLoc = centroidMM
				}
			}
		}
	}

	if totalArea > 0 {
		rep.overhangFraction = overhangArea / totalArea
	}
	rep.bedContactAreaMM2 = bedArea
	if sampled > 0 {
		rep.wall = WallSummary{
			SampledFaces:     sampled,
			UnmeasuredFaces:  sampled - measured,
			CoverageFraction: float64(measured) / float64(sampled),
		}
		if measured > 0 {
			rep.wall.MinObservedMM = wallMin
			rep.wall.LocationMM = wallLoc
			if opts.Profile.Material.MinWallMM > 0 && wallMin < opts.Profile.Material.MinWallMM {
				sev := SeverityWarning
				if opts.StrictDfAM {
					sev = SeverityViolation
				}
				rep.add(Finding{
					Code:       "thin-wall",
					Severity:   sev,
					PartID:     opts.PartID,
					Message:    fmt.Sprintf("sampled minimum wall %.3f mm is below %.3f mm", wallMin, opts.Profile.Material.MinWallMM),
					MeasuredMM: wallMin,
					LimitMM:    opts.Profile.Material.MinWallMM,
					LocationMM: wallLoc,
				})
			}
		}
	}
	if !math.IsInf(evacMin, 1) {
		rep.evacuationThroatMM = evacMin
		rep.hasEvacuationSample = true
		if evacMin < opts.Profile.Material.MinEvacuationMM {
			sev := SeverityWarning
			if opts.StrictDfAM {
				sev = SeverityViolation
			}
			rep.add(Finding{
				Code:       "narrow-passage",
				Severity:   sev,
				PartID:     opts.PartID,
				Message:    fmt.Sprintf("sampled passage throat %.3f mm is below evacuation minimum %.3f mm", evacMin, opts.Profile.Material.MinEvacuationMM),
				MeasuredMM: evacMin,
				LimitMM:    opts.Profile.Material.MinEvacuationMM,
				LocationMM: evacLoc,
			})
		}
	}
	if rep.overhangFraction > 0 && opts.Profile.Process.MaxOverhangDeg < 90 {
		rep.add(Finding{
			Code:       "overhang",
			Severity:   SeverityWarning,
			PartID:     opts.PartID,
			Message:    fmt.Sprintf("%.1f%% of surface area exceeds %.0f deg overhang threshold", rep.overhangFraction*100, opts.Profile.Process.MaxOverhangDeg),
			MeasuredMM: rep.overhangFraction,
		})
	}
}

// checkEnvelope compares final oriented part dimensions against Envelope.BedMM.
func checkEnvelope(rep *Report, opts Options) {
	ext := rep.boundsMM.Max.Sub(rep.boundsMM.Min)
	dims := [3]float64{ext.X, ext.Y, ext.Z}
	axes := [3]string{"X", "Y", "Z"}
	for i, dim := range dims {
		if dim > opts.Profile.Envelope.BedMM[i] {
			rep.add(Finding{
				Code:       "exceeds-envelope",
				Severity:   SeverityViolation,
				PartID:     opts.PartID,
				Message:    fmt.Sprintf("oriented %s extent %.2f mm exceeds %.2f mm bed limit", axes[i], dim, opts.Profile.Envelope.BedMM[i]),
				MeasuredMM: dim,
				LimitMM:    opts.Profile.Envelope.BedMM[i],
			})
		}
	}
}
