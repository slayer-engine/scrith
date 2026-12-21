package warp

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"math"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

// Spatial audit refusal errors.
var (
	ErrInvalidAuditConfig = errors.New("warp: invalid audit configuration")
)

// Bounds returns the conservative world-space bounding box of the assembly.
func (assembly *Assembly) Bounds() maths.Box {
	return assembly.aggregate.Box
}

// PartsIn returns every flattened leaf PlacedPart whose world-space bounding
// box overlaps area. Callers pair this with assess.Finding.Region.Area to
// inspect and refine the exact part(s) implicated by a spatial finding.
func (assembly *Assembly) PartsIn(area maths.Box) []PlacedPart {
	all := assembly.Parts()
	var hit []PlacedPart
	for _, p := range all {
		if assess.BoxOverlaps(transformBox(p.Solid.Bounds(), p.Space), area) {
			hit = append(hit, p)
		}
	}
	return hit
}

// Part returns the flattened leaf PlacedPart matching path, if present.
func (assembly *Assembly) Part(path string) (PlacedPart, bool) {
	for _, p := range assembly.Parts() {
		if p.Path == path {
			return p, true
		}
	}
	return PlacedPart{}, false
}

// Subject adapts the assembly to the shared scrith/assess.Subject interface
// while preserving its scrooge.Node implementation for LOD criteria.
func (assembly *Assembly) Subject() assess.Subject {
	return assemblySubject{assembly: assembly}
}

// Assess runs suite against the assembly using its shared assess.Subject view.
func (assembly *Assembly) Assess(ctx context.Context, suite assess.Suite) (assess.Report, error) {
	return suite.Assess(ctx, assembly.Subject())
}

type assemblySubject struct {
	assembly *Assembly
}

// Name returns the wrapped assembly's identifier.
func (s assemblySubject) Name() string { return s.assembly.Name() }

// Bounds returns the wrapped assembly's conservative bounding box.
func (s assemblySubject) Bounds() maths.Box { return s.assembly.Bounds() }

// Parts returns all flattened leaf parts as assess.PartRef records.
func (s assemblySubject) Parts() []assess.PartRef {
	placed := s.assembly.Parts()
	out := make([]assess.PartRef, len(placed))
	for i, p := range placed {
		out[i] = placedToRef(p)
	}
	return out
}

// PartsIn returns all leaf parts overlapping area as assess.PartRef records.
func (s assemblySubject) PartsIn(area maths.Box) []assess.PartRef {
	placed := s.assembly.PartsIn(area)
	out := make([]assess.PartRef, len(placed))
	for i, p := range placed {
		out[i] = placedToRef(p)
	}
	return out
}

// Part looks up one leaf part by path as an assess.PartRef record.
func (s assemblySubject) Part(path string) (assess.PartRef, bool) {
	p, ok := s.assembly.Part(path)
	if !ok {
		return assess.PartRef{}, false
	}
	return placedToRef(p), true
}

// Aggregate forwards the wrapped assembly's Scrooge aggregate.
func (s assemblySubject) Aggregate() scrooge.Aggregate { return s.assembly.Aggregate() }

// Coverage forwards the wrapped assembly's Scrooge coverage estimate.
func (s assemblySubject) Coverage(cell float64) float64 {
	return s.assembly.Coverage(cell)
}

// Detail forwards the wrapped assembly's Scrooge detail expansion.
func (s assemblySubject) Detail(at scrooge.Footprint) iter.Seq[scrooge.Node] {
	return s.assembly.Detail(at)
}

// placedToRef converts a PlacedPart into a generic assess.PartRef.
func placedToRef(p PlacedPart) assess.PartRef {
	return assess.PartRef{
		Path:   p.Path,
		Bounds: transformBox(p.Solid.Bounds(), p.Space),
		Value:  p,
	}
}

// boxCenter returns the midpoint of an axis-aligned box.
func boxCenter(b maths.Box) maths.Vec {
	return b.Min.Add(b.Max).Scale(0.5)
}

// SharpExteriorEdgeCriterion returns an assess.Criterion that probes exterior
// surface normal transitions on every warp.PlacedPart in a Subject and flags
// edges whose inferred local bend radius falls below minRadiusM.
//
// For a circular fillet of radius R, stepping along a surface tangent by
// delta = 0.5*minRadiusM rotates the surface normal by theta = delta/R. An
// unrounded 90-degree crease rotates by pi/2, yielding an inferred radius well
// below minRadiusM.
func SharpExteriorEdgeCriterion(minRadiusM float64, severity assess.Severity) (assess.Criterion, error) {
	if !finiteNumber(minRadiusM) || !(minRadiusM > 0) {
		return nil, fmt.Errorf("%w: minRadiusM %g must be finite and positive",
			ErrInvalidAuditConfig, minRadiusM)
	}
	return assess.NewCriterion("warp.sharp-exterior-edge", func(_ context.Context, subj assess.Subject) ([]assess.Finding, error) {
		var findings []assess.Finding
		step := 0.5 * minRadiusM
		for _, ref := range subj.Parts() {
			placed, ok := ref.Value.(PlacedPart)
			if !ok {
				continue
			}
			minR, focusLocal, found := probeSharpestEdge(placed.Solid, step, minRadiusM)
			if !found {
				continue
			}
			focusWorld := placed.Space.Out(focusLocal)
			findings = append(findings, assess.Finding{
				Code:     "warp.sharp-exterior-edge",
				Severity: severity,
				PartPath: placed.Path,
				Region:   assess.PointRegion(focusWorld, 2*minRadiusM),
				Measurement: assess.Measurement{
					Quantity: "bend-radius",
					Unit:     "m",
					Measured: minR,
					Limit:    minRadiusM,
					Minimum:  true,
				},
				Message: fmt.Sprintf("exterior edge bend radius %.2f mm is sharper than %.2f mm minimum",
					minR*1000, minRadiusM*1000),
				Hint: "wrap into a continuous CoonsShell, increase RoundedRect corner radius, or blend adjacent panels with SmoothUnion",
			})
		}
		return findings, nil
	})
}

// probeSharpestEdge samples exterior surface points and returns the sharpest
// inferred bend radius below minRadiusM.
func probeSharpestEdge(solid Solid, step, minRadiusM float64) (minEstRadius float64, worstPt maths.Vec, flagged bool) {
	box := solid.Bounds()
	span := box.Max.Sub(box.Min)
	pad := 0.05*span.Len() + step
	const grid = 5
	minEstRadius = math.Inf(1)

	trySeed := func(seed maths.Vec) {
		p, ok := projectToSurface(solid, seed, 8, step*0.25)
		if !ok {
			return
		}
		n0 := unitNormal(solid, p)
		t1, t2 := tangentBasis(n0)
		for _, dir := range [4]maths.Vec{t1, t1.Scale(-1), t2, t2.Scale(-1)} {
			q, okQ := projectToSurface(solid, p.Add(dir.Scale(step)), 4, step*0.25)
			if !okQ {
				continue
			}
			n1 := unitNormal(solid, q)
			dot := math.Max(-1, math.Min(1, n0.Dot(n1)))
			theta := math.Acos(dot)
			if theta <= 1e-4 {
				continue
			}
			estR := step / theta
			if estR < minRadiusM && estR < minEstRadius {
				minEstRadius = estR
				worstPt = p
				flagged = true
			}
		}
	}

	// Project inward from all 6 faces of the padded local AABB to sample exterior walls and edges.
	for i := range grid {
		u := (float64(i) + 0.5) / float64(grid)
		for j := range grid {
			v := (float64(j) + 0.5) / float64(grid)
			x := box.Min.X + u*span.X
			y := box.Min.Y + u*span.Y
			y2 := box.Min.Y + v*span.Y
			z := box.Min.Z + v*span.Z
			trySeed(maths.V(box.Min.X-pad, y, z))
			trySeed(maths.V(box.Max.X+pad, y, z))
			trySeed(maths.V(x, box.Min.Y-pad, z))
			trySeed(maths.V(x, box.Max.Y+pad, z))
			trySeed(maths.V(x, y2, box.Min.Z-pad))
			trySeed(maths.V(x, y2, box.Max.Z+pad))
		}
	}
	return minEstRadius, worstPt, flagged
}

// projectToSurface marches p along the local surface normal onto the zero set.
func projectToSurface(solid Solid, p maths.Vec, maxSteps int, tol float64) (maths.Vec, bool) {
	for range maxSteps {
		d := solid.Distance(p)
		if math.Abs(d) <= tol {
			return p, true
		}
		n := unitNormal(solid, p)
		p = p.Sub(n.Scale(d))
	}
	return p, math.Abs(solid.Distance(p)) <= tol
}

// unitNormal returns a unit surface normal at p, defaulting to +Z when degenerate.
func unitNormal(solid Solid, p maths.Vec) maths.Vec {
	n := solid.Surface(p).Normal
	l := n.Len()
	if l > 1e-9 {
		return n.Scale(1 / l)
	}
	return maths.ZAxis
}

// tangentBasis builds two orthonormal vectors perpendicular to unit normal n.
func tangentBasis(n maths.Vec) (maths.Vec, maths.Vec) {
	ref := maths.Up
	if math.Abs(n.Dot(ref)) > 0.9 {
		ref = maths.XAxis
	}
	t1 := n.Cross(ref)
	t1 = t1.Scale(1 / t1.Len())
	t2 := n.Cross(t1)
	return t1, t2
}

// SeamOverlapCriterion returns an assess.Criterion that inspects every pair of
// distinct warp.PlacedParts whose world bounding boxes overlap and flags
// interpenetration deeper than maxOverlapM.
func SeamOverlapCriterion(maxOverlapM float64, severity assess.Severity) (assess.Criterion, error) {
	if !finiteNumber(maxOverlapM) || maxOverlapM < 0 {
		return nil, fmt.Errorf("%w: maxOverlapM %g must be finite and nonnegative",
			ErrInvalidAuditConfig, maxOverlapM)
	}
	return assess.NewCriterion("warp.seam-overlap", func(_ context.Context, subj assess.Subject) ([]assess.Finding, error) {
		refs := subj.Parts()
		var findings []assess.Finding
		for i := range refs {
			a, okA := refs[i].Value.(PlacedPart)
			if !okA {
				continue
			}
			for j := i + 1; j < len(refs); j++ {
				b, okB := refs[j].Value.(PlacedPart)
				if !okB {
					continue
				}
				if !assess.BoxOverlaps(refs[i].Bounds, refs[j].Bounds) {
					continue
				}
				inter := intersectBoxes(refs[i].Bounds, refs[j].Bounds)
				depth, pt := deepestOverlap(a, b, inter, maxOverlapM)
				if depth <= maxOverlapM {
					continue
				}
				findings = append(findings, assess.Finding{
					Code:     "warp.seam-overlap",
					Severity: severity,
					PartPath: a.Path + " <> " + b.Path,
					Region:   assess.PointRegion(pt, math.Max(depth, 0.01)),
					Measurement: assess.Measurement{
						Quantity: "overlap-depth",
						Unit:     "m",
						Measured: depth,
						Limit:    maxOverlapM,
						Minimum:  false,
					},
					Message: fmt.Sprintf("parts %q and %q interpenetrate by %.2f mm (limit %.2f mm)",
						a.Path, b.Path, depth*1000, maxOverlapM*1000),
					Hint: "adjust MateFrame placement, trim with Difference/SmoothDifference, or fuse with SmoothUnion",
				})
			}
		}
		return findings, nil
	})
}

// deepestOverlap samples the box intersection of a and b for the deepest mutual
// interior penetration beyond maxOverlapM.
func deepestOverlap(a, b PlacedPart, inter maths.Box, maxOverlapM float64) (float64, maths.Vec) {
	const grid = 5
	span := inter.Max.Sub(inter.Min)
	bestDepth := 0.0
	var bestPt maths.Vec
	for ix := range grid {
		fx := (float64(ix) + 0.5) / float64(grid)
		for iy := range grid {
			fy := (float64(iy) + 0.5) / float64(grid)
			for iz := range grid {
				fz := (float64(iz) + 0.5) / float64(grid)
				p := maths.V(inter.Min.X+fx*span.X, inter.Min.Y+fy*span.Y, inter.Min.Z+fz*span.Z)
				dA := a.Solid.Distance(a.Space.In(p))
				dB := b.Solid.Distance(b.Space.In(p))
				if dA < -maxOverlapM && dB < -maxOverlapM {
					depth := math.Min(-dA, -dB)
					if depth > bestDepth {
						bestDepth = depth
						bestPt = p
					}
				}
			}
		}
	}
	return bestDepth, bestPt
}

// EnvelopeCriterion returns an assess.Criterion verifying that targetPath fits
// inside containerPath's bounding box expanded by marginM on every axis.
// Because it inspects Subject.Part bounds, it works across warp assemblies,
// manufactory machines, and rigs alike.
func EnvelopeCriterion(containerPath, targetPath string, marginM float64) (assess.Criterion, error) {
	if containerPath == "" || targetPath == "" {
		return nil, fmt.Errorf("%w: containerPath and targetPath are required", ErrInvalidAuditConfig)
	}
	if !finiteNumber(marginM) || marginM < 0 {
		return nil, fmt.Errorf("%w: marginM %g must be finite and nonnegative", ErrInvalidAuditConfig, marginM)
	}
	return assess.NewCriterion("warp.envelope:"+targetPath, func(_ context.Context, subj assess.Subject) ([]assess.Finding, error) {
		container, okC := subj.Part(containerPath)
		target, okT := subj.Part(targetPath)
		if !okC || !okT {
			missing := containerPath
			if okC {
				missing = targetPath
			}
			return []assess.Finding{{
				Code:     "warp.part-missing",
				Severity: assess.SeverityViolation,
				PartPath: missing,
				Region:   assess.Region{Area: subj.Bounds(), Focus: boxCenter(subj.Bounds())},
				Message:  fmt.Sprintf("envelope check could not find part %q", missing),
				Hint:     "verify part path matches Assembly.Parts() or add the missing sub-assembly",
			}}, nil
		}

		env := maths.Box{
			Min: container.Bounds.Min.Sub(maths.V(marginM, marginM, marginM)),
			Max: container.Bounds.Max.Add(maths.V(marginM, marginM, marginM)),
		}
		maxOver := 0.0
		worstAxis := ""
		for _, axis := range []struct {
			name string
			over float64
		}{
			{"-X", env.Min.X - target.Bounds.Min.X},
			{"+X", target.Bounds.Max.X - env.Max.X},
			{"-Y", env.Min.Y - target.Bounds.Min.Y},
			{"+Y", target.Bounds.Max.Y - env.Max.Y},
			{"-Z", env.Min.Z - target.Bounds.Min.Z},
			{"+Z", target.Bounds.Max.Z - env.Max.Z},
		} {
			if axis.over > maxOver {
				maxOver = axis.over
				worstAxis = axis.name
			}
		}
		if maxOver == 0 {
			return nil, nil
		}
		return []assess.Finding{{
			Code:     "warp.envelope-exceeded",
			Severity: assess.SeverityViolation,
			PartPath: targetPath,
			Region:   assess.Region{Area: target.Bounds, Focus: boxCenter(target.Bounds)},
			Measurement: assess.Measurement{
				Quantity: "envelope-overshoot",
				Unit:     "m",
				Measured: maxOver,
				Limit:    marginM,
				Minimum:  false,
			},
			Message: fmt.Sprintf("part %q exceeds %q envelope on %s by %.2f mm",
				targetPath, containerPath, worstAxis, maxOver*1000),
			Hint: "recess the child inside its host MateFrame or reduce its radial/axial span",
		}}, nil
	})
}

// SeatProbeSpec configures one ProbeSeat check within SeatOpennessCriterion.
type SeatProbeSpec struct {
	Name       string
	PartPath   string
	Frame      MateFrame
	WallRadius float64
	Depth      float64
}

// SeatOpennessCriterion returns an assess.Criterion that runs ProbeSeat for
// every declared socket, lamp housing, or port opening and reports any blocked
// bore, missing wall engagement, or proud protrusion as a violation.
func SeatOpennessCriterion(probes []SeatProbeSpec) (assess.Criterion, error) {
	if len(probes) == 0 {
		return nil, fmt.Errorf("%w: at least one seat probe is required", ErrInvalidAuditConfig)
	}
	copied := make([]SeatProbeSpec, len(probes))
	for i, p := range probes {
		if p.PartPath == "" || !p.Frame.valid() ||
			!finiteNumber(p.WallRadius) || !(p.WallRadius > 0) ||
			!finiteNumber(p.Depth) || !(p.Depth > 0) {
			return nil, fmt.Errorf("%w: seat probe %d (%q) is invalid", ErrInvalidAuditConfig, i, p.Name)
		}
		copied[i] = p
	}
	return assess.NewCriterion("warp.seat-openness", func(_ context.Context, subj assess.Subject) ([]assess.Finding, error) {
		var findings []assess.Finding
		for _, probe := range copied {
			ref, ok := subj.Part(probe.PartPath)
			if !ok {
				findings = append(findings, assess.Finding{
					Code:     "warp.part-missing",
					Severity: assess.SeverityViolation,
					PartPath: probe.PartPath,
					Region:   assess.Region{Area: subj.Bounds(), Focus: boxCenter(subj.Bounds())},
					Message:  fmt.Sprintf("seat probe %q could not find part %q", probe.Name, probe.PartPath),
					Hint:     "verify part path matches Assembly.Parts() or add the missing host part",
				})
				continue
			}
			placed, okPlaced := ref.Value.(PlacedPart)
			if !okPlaced {
				continue
			}
			rep := ProbeSeat(placed.Solid, probe.Frame, probe.WallRadius, probe.Depth)
			if rep.OK() {
				continue
			}
			worldOrigin := placed.Space.Out(probe.Frame.Origin)
			findings = append(findings, assess.Finding{
				Code:     "warp.seat-blocked",
				Severity: assess.SeverityViolation,
				PartPath: probe.PartPath,
				Region:   assess.PointRegion(worldOrigin, probe.WallRadius),
				Message: fmt.Sprintf("seat %q failed probe (boreOpen=%t wallSolid=%t seated=%t noProtrusion=%t)",
					probe.Name, rep.BoreOpen, rep.WallSolid, rep.SeatedAtDepth, rep.NoProtrusion),
				Hint: "check cutter depth, wall radius, and MateFrame outward normal so the recess stays open and seated",
			})
		}
		return findings, nil
	})
}

// FrugalLODCriterion returns an assess.Criterion verifying that any Subject
// implementing scrooge.Node satisfies scrooge.Frugal at near, mid, and far
// camera footprints.
func FrugalLODCriterion() assess.Criterion {
	c, _ := assess.NewCriterion("warp.lod-frugal", func(_ context.Context, subj assess.Subject) ([]assess.Finding, error) {
		node, ok := subj.(scrooge.Node)
		if !ok {
			return nil, nil
		}
		box := subj.Bounds()
		center := boxCenter(box)
		size := math.Max(box.Max.Sub(box.Min).Len(), 1e-3)
		footprints := []scrooge.Footprint{
			{From: center.Add(maths.V(0, 0, size*0.5)), Width: size * 0.002, Spread: 0.001},
			{From: center.Add(maths.V(0, 0, size*5)), Width: size * 0.02, Spread: 0.005},
			{From: center.Add(maths.V(0, 0, size*100)), Width: size * 2, Spread: 0.01},
		}
		for _, fp := range footprints {
			if err := scrooge.Frugal(node, fp, 1e-9); err != nil {
				return []assess.Finding{{
					Code:     "warp.lod-not-frugal",
					Severity: assess.SeverityViolation,
					PartPath: subj.Name(),
					Region:   assess.Region{Area: box, Focus: center},
					Message:  fmt.Sprintf("Scrooge LOD invariant failed: %v", err),
					Hint:     "decompose oversized geometry into mated sub-assemblies with conservative bounds and nonnegative grain",
				}}, nil
			}
		}
		return nil, nil
	})
	return c
}
