package warp

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Picked numerical constants for checked Coons shells and surface grooves.
const (
	// cornerCompatTol caps boundary corner gaps (0.1 mm) on Coons patches.
	cornerCompatTol = 1e-4
	// coonsTileDivs partitions [0, 1]^2 into 8x8 conservative pruning tiles.
	coonsTileDivs = 8
	// coonsCheckGrid sets the validation sample resolution per axis.
	coonsCheckGrid = 16
	// minPatchArea rejects singular or collapsed surface patches (|Su x Sv|).
	minPatchArea = 1e-8
	// coonsNewtonIter caps 2D safeguarded nearest-point projection iterations.
	coonsNewtonIter = 16
	// coonsUVTol is the UV convergence tolerance for Coons projection.
	coonsUVTol = 1e-11
	// coonsFiniteDiffStep estimates partial derivatives of boundary curves.
	coonsFiniteDiffStep = 1e-5
)

// CoonsShell and Groove construction refusals.
var (
	ErrCornerMismatch = errors.New("warp: Coons boundary curves do not meet at corners")
	ErrPatchFold      = errors.New("warp: Coons patch degenerates or folds over")
	ErrInvalidShell   = errors.New("warp: invalid Coons shell thickness or direction")
	ErrInvalidGroove  = errors.New("warp: invalid surface groove specification")
)

// ShellDirection declares how shell thickness is applied relative to the
// authored Coons patch S(u, v).
type ShellDirection int

const (
	// ShellCentered places S(u, v) on the mid-surface, extending +/-Thickness/2.
	ShellCentered ShellDirection = iota
	// ShellInward keeps S(u, v) as the exact exterior skin, offsetting inward
	// by Thickness along -Normal.
	ShellInward
	// ShellOutward keeps S(u, v) as the exact interior skin, offsetting outward
	// by Thickness along +Normal.
	ShellOutward
)

// Groove defines a linear cut or slot in patch (u, v) coordinates across a
// CoonsShell. When Depth >= Thickness the groove becomes an open through-slot
// (for cooling gills or deck louvers); smaller Depth carves a shutline or seam.
type Groove struct {
	U0, V0  float64
	U1, V1  float64
	Width   float64 // full groove width in metres
	Depth   float64 // cut depth from exterior skin in metres
	Bevel   float64 // optional lip bevel radius in metres (0 = crisp edge)
	Feature Feature // feature label assigned to cut faces
}

// SlotArraySpec builds Count evenly spaced parallel grooves or through-slots
// in patch UV space (e.g., three angled cooling gills or a bank of louvers).
type SlotArraySpec struct {
	StartU0, StartV0 float64
	StartU1, StartV1 float64
	StepU, StepV     float64
	Count            int
	Width            float64
	Depth            float64
	Bevel            float64
	Feature          Feature
}

// SlotArray generates Count parallel Groove specifications for CoonsShellSpec.
func SlotArray(spec SlotArraySpec) ([]Groove, error) {
	if spec.Count < 1 {
		return nil, fmt.Errorf("%w: slot array count must be >= 1", ErrInvalidGroove)
	}
	if !finiteNumber(spec.StepU) || !finiteNumber(spec.StepV) {
		return nil, fmt.Errorf("%w: slot array steps must be finite", ErrInvalidGroove)
	}
	out := make([]Groove, spec.Count)
	for i := range spec.Count {
		f := float64(i)
		g := Groove{
			U0:      spec.StartU0 + f*spec.StepU,
			V0:      spec.StartV0 + f*spec.StepV,
			U1:      spec.StartU1 + f*spec.StepU,
			V1:      spec.StartV1 + f*spec.StepV,
			Width:   spec.Width,
			Depth:   spec.Depth,
			Bevel:   spec.Bevel,
			Feature: spec.Feature,
		}
		if err := validateGroove(g); err != nil {
			return nil, fmt.Errorf("%w at slot %d", err, i)
		}
		out[i] = g
	}
	return out, nil
}

// CoonsShellSpec declares a checked closed bilinear Coons shell bounded by
// four Curves: South (u in [0,1], v=0), North (u in [0,1], v=1), West
// (v in [0,1], u=0), and East (v in [0,1], u=1).
//
// Reference: S. A. Coons, "Surfaces for Computer-Aided Design of Space Forms",
// MIT Project MAC, MAC-TR-41 (1967).
type CoonsShellSpec struct {
	South        *Curve
	North        *Curve
	West         *Curve
	East         *Curve
	Thickness    float64
	Direction    ShellDirection
	Grooves      []Groove
	OuterFeature Feature
	InnerFeature Feature
	EdgeFeature  Feature
}

type coonsTile struct {
	u0, u1 float64
	v0, v1 float64
	box    maths.Box
}

// CoonsShell is a checked parametric bilinear Coons surface inflated into a
// closed solid shell with optional UV-space grooves and through-slots.
type CoonsShell struct {
	south, north *Curve
	west, east   *Curve
	p00, p10     maths.Vec
	p01, p11     maths.Vec
	thickness    float64
	halfThick    float64
	midOffset    float64 // signed normal offset from S(u,v) to shell mid-surface
	grooves      []Groove
	grooveScale  float64 // divides a groove's figure: aspect, side spread and curvature
	tiles        [coonsTileDivs * coonsTileDivs]coonsTile
	bounds       maths.Box
	outerFeature Feature
	innerFeature Feature
	edgeFeature  Feature
}

// NewCoonsShell validates boundary corner compatibility, non-degeneracy,
// absence of folds, shell thickness against curvature, and optional grooves.
func NewCoonsShell(spec CoonsShellSpec) (*CoonsShell, error) {
	if spec.South == nil || spec.North == nil ||
		spec.West == nil || spec.East == nil {
		return nil, fmt.Errorf("%w: Coons shell requires South, North, West, and East curves",
			ErrNilCurve)
	}
	if !finiteNumber(spec.Thickness) || !(spec.Thickness > 0) {
		return nil, fmt.Errorf("%w: thickness %g must be finite and positive",
			ErrInvalidShell, spec.Thickness)
	}
	if spec.Direction != ShellCentered && spec.Direction != ShellInward &&
		spec.Direction != ShellOutward {
		return nil, fmt.Errorf("%w: unknown direction %d",
			ErrInvalidShell, spec.Direction)
	}

	// Verify all four Coons corners meet within cornerCompatTol.
	s0, s1 := spec.South.evalPoint(0), spec.South.evalPoint(1)
	n0, n1 := spec.North.evalPoint(0), spec.North.evalPoint(1)
	w0, w1 := spec.West.evalPoint(0), spec.West.evalPoint(1)
	e0, e1 := spec.East.evalPoint(0), spec.East.evalPoint(1)
	for _, corner := range []struct {
		name string
		a, b maths.Vec
	}{
		{"SW (0,0)", s0, w0},
		{"SE (1,0)", s1, e0},
		{"NW (0,1)", n0, w1},
		{"NE (1,1)", n1, e1},
	} {
		if gap := corner.a.Sub(corner.b).Len(); gap > cornerCompatTol {
			return nil, fmt.Errorf("%w at %s: gap %.3f mm exceeds %.3f mm",
				ErrCornerMismatch, corner.name, gap*1000, cornerCompatTol*1000)
		}
	}

	grooves := make([]Groove, len(spec.Grooves))
	for i, g := range spec.Grooves {
		if err := validateGroove(g); err != nil {
			return nil, fmt.Errorf("%w at groove %d", err, i)
		}
		if g.Feature == "" {
			g.Feature = "groove"
		}
		grooves[i] = g
	}

	half := 0.5 * spec.Thickness
	midOffset := 0.0
	if spec.Direction == ShellInward {
		midOffset = -half
	} else if spec.Direction == ShellOutward {
		midOffset = half
	}

	shell := &CoonsShell{
		south:        spec.South,
		north:        spec.North,
		west:         spec.West,
		east:         spec.East,
		p00:          s0.Add(w0).Scale(0.5),
		p10:          s1.Add(e0).Scale(0.5),
		p01:          n0.Add(w1).Scale(0.5),
		p11:          n1.Add(e1).Scale(0.5),
		thickness:    spec.Thickness,
		halfThick:    half,
		midOffset:    midOffset,
		grooves:      grooves,
		grooveScale:  1,
		outerFeature: defaultFeature(spec.OuterFeature, FeatureOuter),
		innerFeature: defaultFeature(spec.InnerFeature, FeatureInner),
		edgeFeature:  defaultFeature(spec.EdgeFeature, "edge"),
	}

	if err := shell.validateAndBuildTiles(); err != nil {
		return nil, err
	}
	return shell, nil
}

// validateGroove checks UV domain, finite endpoints, positive width and depth.
func validateGroove(g Groove) error {
	for _, coord := range [4]float64{g.U0, g.V0, g.U1, g.V1} {
		if !finiteNumber(coord) || coord < 0 || coord > 1 {
			return fmt.Errorf("%w: endpoints must lie in [0, 1]", ErrInvalidGroove)
		}
	}
	if math.Hypot(g.U1-g.U0, g.V1-g.V0) <= minTangentLen {
		return fmt.Errorf("%w: groove endpoints coincide", ErrInvalidGroove)
	}
	if !finiteNumber(g.Width) || !(g.Width > 0) ||
		!finiteNumber(g.Depth) || !(g.Depth > 0) ||
		!finiteNumber(g.Bevel) || g.Bevel < 0 {
		return fmt.Errorf("%w: width and depth must be positive and bevel nonnegative",
			ErrInvalidGroove)
	}
	return nil
}

// evalPoint evaluates a Curve at normalized parameter t in [0, 1].
func (curve *Curve) evalPoint(t float64) maths.Vec {
	segCount := len(curve.segments)
	scaled := clampUnit(t) * float64(segCount)
	idx := int(math.Floor(scaled))
	if idx >= segCount {
		idx = segCount - 1
	}
	return curve.segments[idx].eval(scaled - float64(idx))
}

// evalDeriv evaluates dp/dt of Curve at normalized parameter t in [0, 1].
func (curve *Curve) evalDeriv(t float64) maths.Vec {
	segCount := len(curve.segments)
	scaled := clampUnit(t) * float64(segCount)
	idx := int(math.Floor(scaled))
	if idx >= segCount {
		idx = segCount - 1
	}
	return curve.segments[idx].deriv(scaled - float64(idx)).Scale(float64(segCount))
}

// BasePoint evaluates the authored bilinear Coons surface S(u, v) for u,v in [0,1].
func (shell *CoonsShell) BasePoint(u, v float64) maths.Vec {
	su := shell.south.evalPoint(u)
	nu := shell.north.evalPoint(u)
	wv := shell.west.evalPoint(v)
	ev := shell.east.evalPoint(v)
	bilinear := shell.p00.Scale((1 - u) * (1 - v)).
		Add(shell.p10.Scale(u * (1 - v))).
		Add(shell.p01.Scale((1 - u) * v)).
		Add(shell.p11.Scale(u * v))
	return su.Scale(1 - v).Add(nu.Scale(v)).
		Add(wv.Scale(1 - u)).Add(ev.Scale(u)).
		Sub(bilinear)
}

// evalPartials returns S(u,v), dS/du, and dS/dv analytically.
func (shell *CoonsShell) evalPartials(u, v float64) (p, su, sv maths.Vec) {
	sU := shell.south.evalPoint(u)
	nU := shell.north.evalPoint(u)
	wV := shell.west.evalPoint(v)
	eV := shell.east.evalPoint(v)
	dsU := shell.south.evalDeriv(u)
	dnU := shell.north.evalDeriv(u)
	dwV := shell.west.evalDeriv(v)
	deV := shell.east.evalDeriv(v)

	bilinear := shell.p00.Scale((1 - u) * (1 - v)).
		Add(shell.p10.Scale(u * (1 - v))).
		Add(shell.p01.Scale((1 - u) * v)).
		Add(shell.p11.Scale(u * v))
	p = sU.Scale(1 - v).Add(nU.Scale(v)).
		Add(wV.Scale(1 - u)).Add(eV.Scale(u)).Sub(bilinear)

	duBilin := shell.p10.Sub(shell.p00).Scale(1 - v).
		Add(shell.p11.Sub(shell.p01).Scale(v))
	su = dsU.Scale(1 - v).Add(dnU.Scale(v)).Add(eV.Sub(wV)).Sub(duBilin)

	dvBilin := shell.p01.Sub(shell.p00).Scale(1 - u).
		Add(shell.p11.Sub(shell.p10).Scale(u))
	sv = nU.Sub(sU).Add(dwV.Scale(1 - u)).Add(deV.Scale(u)).Sub(dvBilin)
	return p, su, sv
}

// midPoint evaluates the shell mid-surface S(u,v) + midOffset*N(u,v).
func (shell *CoonsShell) midPoint(u, v float64) (p, su, sv, n maths.Vec) {
	p, su, sv = shell.evalPartials(u, v)
	n = su.Cross(sv).Unit()
	if shell.midOffset != 0 {
		p = p.Add(n.Scale(shell.midOffset))
	}
	return p, su, sv, n
}

// validateAndBuildTiles checks patch regularity, non-folding, curvature reach
// against shell thickness, computes conservative groove Lipschitz scaling, and
// populates the 8x8 tile AABB hierarchy.
func (shell *CoonsShell) validateAndBuildTiles() error {
	var normals [coonsCheckGrid + 1][coonsCheckGrid + 1]maths.Vec
	var pts [coonsCheckGrid + 1][coonsCheckGrid + 1]maths.Vec
	var sides [coonsCheckGrid + 1][coonsCheckGrid + 1][2]float64
	maxKappa := 0.0
	maxAspect := 1.0

	for iu := 0; iu <= coonsCheckGrid; iu++ {
		u := float64(iu) / float64(coonsCheckGrid)
		for iv := 0; iv <= coonsCheckGrid; iv++ {
			v := float64(iv) / float64(coonsCheckGrid)
			p, su, sv := shell.evalPartials(u, v)
			cross := su.Cross(sv)
			area := cross.Len()
			if !(area > minPatchArea) {
				return fmt.Errorf("%w at (u=%.2f, v=%.2f): singular tangent cross product",
					ErrPatchFold, u, v)
			}
			n := cross.Scale(1 / area)
			pts[iu][iv] = p
			normals[iu][iv] = n

			// Track local metric anisotropy for conservative UV groove distance.
			lu, lv := su.Len(), sv.Len()
			sides[iu][iv] = [2]float64{lu, lv}
			sinPhi := area / (lu * lv)
			if sinPhi > 0 {
				if invSin := 1 / sinPhi; invSin > maxAspect {
					maxAspect = invSin
				}
			}
		}
	}

	// Check adjacent normal alignment (catches folds and abrupt inversions) and
	// estimate maximum normal curvature kappa <= |dN| / |dP|.
	for iu := 0; iu <= coonsCheckGrid; iu++ {
		for iv := 0; iv <= coonsCheckGrid; iv++ {
			if iu < coonsCheckGrid {
				if err := checkPatchEdge(pts[iu][iv], pts[iu+1][iv],
					normals[iu][iv], normals[iu+1][iv], iu, iv, &maxKappa); err != nil {
					return err
				}
			}
			if iv < coonsCheckGrid {
				if err := checkPatchEdge(pts[iu][iv], pts[iu][iv+1],
					normals[iu][iv], normals[iu][iv+1], iu, iv, &maxKappa); err != nil {
					return err
				}
			}
		}
	}

	offsetReach := math.Abs(shell.midOffset) + shell.halfThick
	if ratio := maxKappa * offsetReach; ratio >= maxCurvatureRatio {
		// A centred shell reaches half its thickness from the patch, the others all of it.
		thickest := maxCurvatureRatio / maxKappa * shell.thickness / offsetReach
		return fmt.Errorf("%w: curvature*thickness = %.3f reaches %.2f (reduce thickness to %sm or less)",
			ErrInvalidShell, ratio, maxCurvatureRatio, justUnder(thickest))
	}
	// Conservative Lipschitz scale for UV-space groove evaluation.
	if len(shell.grooves) > 0 {
		shell.grooveScale = maxAspect * (1 + sideSpread(&sides)) / (1 - maxKappa*offsetReach)
	}

	// Build 8x8 conservative tile AABBs covering the offset shell.
	// Sample 4x4 points per tile and pad by halfThick + conservative chord sag.
	const tileSamples = 4
	firstTile := true
	for ti := range coonsTileDivs {
		u0 := float64(ti) / float64(coonsTileDivs)
		u1 := float64(ti+1) / float64(coonsTileDivs)
		for tj := range coonsTileDivs {
			v0 := float64(tj) / float64(coonsTileDivs)
			v1 := float64(tj+1) / float64(coonsTileDivs)
			var box maths.Box
			maxStep := 0.0
			var prev maths.Vec
			for a := 0; a <= tileSamples; a++ {
				u := u0 + (u1-u0)*float64(a)/float64(tileSamples)
				for b := 0; b <= tileSamples; b++ {
					v := v0 + (v1-v0)*float64(b)/float64(tileSamples)
					p, _, _, _ := shell.midPoint(u, v)
					if a == 0 && b == 0 {
						box = maths.Box{Min: p, Max: p}
					} else {
						box = joinBoxes(box, maths.Box{Min: p, Max: p})
						if b > 0 {
							if d := p.Sub(prev).Len(); d > maxStep {
								maxStep = d
							}
						}
					}
					prev = p
				}
			}
			// Pad by halfThick plus conservative chord excursion across sub-cells.
			box = padBox(box, shell.halfThick+0.25*maxStep)
			shell.tiles[ti*coonsTileDivs+tj] = coonsTile{
				u0: u0, u1: u1, v0: v0, v1: v1, box: box,
			}
			if firstTile {
				shell.bounds = box
				firstTile = false
			} else {
				shell.bounds = joinBoxes(shell.bounds, box)
			}
		}
	}
	return nil
}

// sideSpread bounds what a changing side length adds to a groove's slope. A groove is measured
// as a step in (u, v) times the lengths |Su| and |Sv| where it is asked, so where those change
// over the patch the distance changes with them. It is nought on a parallelogram.
func sideSpread(sides *[coonsCheckGrid + 1][coonsCheckGrid + 1][2]float64) float64 {
	shortest, sum := math.Inf(1), 0.0
	for side := range 2 {
		var steepU, steepV float64
		for iu := range coonsCheckGrid + 1 {
			for iv := range coonsCheckGrid + 1 {
				here := sides[iu][iv][side]
				shortest = math.Min(shortest, here)
				if iu < coonsCheckGrid {
					steepU = math.Max(steepU, math.Abs(sides[iu+1][iv][side]-here))
				}
				if iv < coonsCheckGrid {
					steepV = math.Max(steepV, math.Abs(sides[iu][iv+1][side]-here))
				}
			}
		}
		sum += steepU*steepU + steepV*steepV
	}
	return math.Sqrt(sum) * coonsCheckGrid / shortest
}

// justUnder writes limit to four figures, rounded down and never onto limit itself.
func justUnder(limit float64) string {
	unit := math.Pow(10, math.Floor(math.Log10(limit))-3)
	return strconv.FormatFloat(math.Floor(limit/unit*(1-1e-9))*unit, 'g', 4, 64)
}

// checkPatchEdge validates no normal fold-over between adjacent grid samples
// and updates the conservative curvature estimate.
func checkPatchEdge(p0, p1, n0, n1 maths.Vec, iu, iv int, maxKappa *float64) error {
	if n0.Dot(n1) <= 0 {
		return fmt.Errorf("%w near grid (%d,%d): adjacent normals invert (dot=%.3f)",
			ErrPatchFold, iu, iv, n0.Dot(n1))
	}
	chord := p1.Sub(p0).Len()
	if chord > minTangentLen {
		if k := n1.Sub(n0).Len() / chord; k > *maxKappa {
			*maxKappa = k
		}
	}
	return nil
}

// Thickness returns the shell thickness in local metres.
func (shell *CoonsShell) Thickness() float64 { return shell.thickness }

// Bounds returns a conservative bounding box enclosing the closed shell.
func (shell *CoonsShell) Bounds() maths.Box { return shell.bounds }

// nearestUV finds the closest point on the mid-surface S_mid(u, v) via
// seed-first tile AABB pruning and safeguarded 2D Gauss-Newton projection.
func (shell *CoonsShell) nearestUV(point maths.Vec) (
	bestU, bestV float64, bestPt, bestSu, bestSv, bestN maths.Vec, bestSq float64) {
	var tileDistSq [coonsTileDivs * coonsTileDivs]float64
	seedIdx := 0
	seedBoxSq := math.Inf(1)
	for i := range shell.tiles {
		dSq := pointBoxDistSq(point, shell.tiles[i].box)
		tileDistSq[i] = dSq
		if dSq < seedBoxSq {
			seedBoxSq = dSq
			seedIdx = i
		}
	}
	seed := &shell.tiles[seedIdx]
	bestU, bestV, _, _, _, _, bestSq = shell.projectTile(point,
		0.5*(seed.u0+seed.u1), 0.5*(seed.v0+seed.v1),
		seed.u0, seed.u1, seed.v0, seed.v1)

	for i := range shell.tiles {
		if i == seedIdx || tileDistSq[i] >= bestSq {
			continue
		}
		tile := &shell.tiles[i]
		u, v, _, _, _, _, sq := shell.projectTile(point,
			0.5*(tile.u0+tile.u1), 0.5*(tile.v0+tile.v1),
			tile.u0, tile.u1, tile.v0, tile.v1)
		if sq < bestSq {
			bestU, bestV, bestSq = u, v, sq
		}
	}
	// Polish global winner without tile clamping so boundary minima converge.
	return shell.projectTile(point, bestU, bestV, 0, 1, 0, 1)
}

// projectTile runs safeguarded 2D Gauss-Newton minimization of |S_mid(u,v) - p|^2
// inside [uMin, uMax] x [vMin, vMax].
func (shell *CoonsShell) projectTile(point maths.Vec, u, v,
	uMin, uMax, vMin, vMax float64) (
	float64, float64, maths.Vec, maths.Vec, maths.Vec, maths.Vec, float64) {
	p, su, sv, n := shell.midPoint(u, v)
	r := p.Sub(point)
	bestSq := r.Dot(r)

	for range coonsNewtonIter {
		a11 := su.Dot(su)
		a12 := su.Dot(sv)
		a22 := sv.Dot(sv)
		det := a11*a22 - a12*a12
		b1 := -r.Dot(su)
		b2 := -r.Dot(sv)
		du := (a22*b1 - a12*b2) / det
		dv := (a11*b2 - a12*b1) / det
		// Against an edge the step runs along it. Clamping the free step instead would
		// stop short of the nearest place, and the distance would be too long there.
		if (v <= vMin && dv < 0) || (v >= vMax && dv > 0) {
			du, dv = b1/a11, 0
		}
		if (u <= uMin && du < 0) || (u >= uMax && du > 0) {
			du, dv = 0, b2/a22
		}

		// Backtracking line search ensures monotonic decrease of |p - point|^2.
		step := 1.0
		improved := false
		for range 6 {
			nu := math.Min(math.Max(u+step*du, uMin), uMax)
			nv := math.Min(math.Max(v+step*dv, vMin), vMax)
			np, nsu, nsv, nn := shell.midPoint(nu, nv)
			nr := np.Sub(point)
			if nsq := nr.Dot(nr); nsq < bestSq {
				move := math.Hypot(nu-u, nv-v)
				u, v, p, su, sv, n, r, bestSq = nu, nv, np, nsu, nsv, nn, nr, nsq
				improved = true
				if move < coonsUVTol {
					return u, v, p, su, sv, n, bestSq
				}
				break
			}
			step *= 0.5
		}
		if !improved {
			break
		}
	}
	return u, v, p, su, sv, n, bestSq
}

// pointBoxDistSq returns squared Euclidean distance from point to box (0 inside).
func pointBoxDistSq(point maths.Vec, box maths.Box) float64 {
	dx := intervalGap(point.X, point.X, box.Min.X, box.Max.X)
	dy := intervalGap(point.Y, point.Y, box.Min.Y, box.Max.Y)
	dz := intervalGap(point.Z, point.Z, box.Min.Z, box.Max.Z)
	return dx*dx + dy*dy + dz*dz
}

// grooveCut evaluates the closest surface groove in local physical metres at
// patch coordinates (u, v) with signed normal offset h from the exterior face.
func (shell *CoonsShell) grooveCut(u, v float64, su, sv maths.Vec,
	depthFromOuter float64) (dCut float64, cutFeature Feature) {
	dCut = math.Inf(-1)
	lu, lv := su.Len(), sv.Len()
	for _, g := range shell.grooves {
		// Convert UV delta into local physical tangent metres via (|Su|, |Sv|).
		duSeg := (g.U1 - g.U0) * lu
		dvSeg := (g.V1 - g.V0) * lv
		duPt := (u - g.U0) * lu
		dvPt := (v - g.V0) * lv
		dLat := segDist2D(duPt, dvPt, 0, 0, duSeg, dvSeg) - 0.5*g.Width
		// Cutter is negative inside the groove slot: dLat < 0 and depthFromOuter < g.Depth.
		dDepth := depthFromOuter - g.Depth
		var cutter float64
		if g.Bevel > 0 {
			cutter, _ = smoothMax(dLat, dDepth, g.Bevel)
		} else {
			cutter = math.Max(dLat, dDepth)
		}
		// Subtract cutter: max(shellD, -cutter / grooveScale).
		cand := -cutter / shell.grooveScale
		if cand > dCut {
			dCut = cand
			cutFeature = g.Feature
		}
	}
	return dCut, cutFeature
}

// Distance returns a proven <= 1-Lipschitz conservative signed distance to the
// closed Coons shell (with optional UV surface grooves / through-slots).
func (shell *CoonsShell) Distance(point maths.Vec) float64 {
	if !point.Finite() {
		return math.Inf(1)
	}
	u, v, pt, su, sv, n, bestSq := shell.nearestUV(point)
	dShell := math.Sqrt(bestSq) - shell.halfThick
	if len(shell.grooves) == 0 {
		return dShell
	}
	signedN := point.Sub(pt).Dot(n)
	depthFromOuter := shell.halfThick - signedN
	dCut, _ := shell.grooveCut(u, v, su, sv, depthFromOuter)
	return math.Max(dShell, dCut)
}

// Normal returns the outward unit surface normal at point.
func (shell *CoonsShell) Normal(point maths.Vec) maths.Vec {
	return shell.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (shell *CoonsShell) GeometricNormal(point maths.Vec) maths.Vec {
	return shell.Surface(point).Normal
}

// Surface resolves outward unit normal, exact patch coordinates (U, V) in
// [0, 1]^2, and owning feature (outer, inner, edge, or active groove).
func (shell *CoonsShell) Surface(point maths.Vec) SurfaceSample {
	if !point.Finite() {
		return SurfaceSample{}
	}
	u, v, pt, su, sv, n, bestSq := shell.nearestUV(point)
	offset := point.Sub(pt)
	dShell := math.Sqrt(bestSq) - shell.halfThick
	signedN := offset.Dot(n)

	if len(shell.grooves) > 0 {
		depthFromOuter := shell.halfThick - signedN
		if dCut, feat := shell.grooveCut(u, v, su, sv, depthFromOuter); dCut > dShell+surfaceTieTol {
			return SurfaceSample{
				Normal:  distanceNormal(shell, point),
				U:       u,
				V:       v,
				HasUV:   true,
				Feature: feat,
			}
		}
	}

	outNormal := offset.Unit()
	if outNormal == (maths.Vec{}) {
		outNormal = n
	}
	feat := shell.outerFeature
	const edgeEps = 1e-6
	if (u <= edgeEps || u >= 1-edgeEps || v <= edgeEps || v >= 1-edgeEps) &&
		math.Abs(outNormal.Dot(n)) < 0.7 {
		feat = shell.edgeFeature
	} else if signedN < 0 {
		feat = shell.innerFeature
	}
	return SurfaceSample{
		Normal:  outNormal,
		U:       u,
		V:       v,
		HasUV:   true,
		Feature: feat,
	}
}

// distanceNormal estimates the outward unit normal from central differences of
// solid.Distance directly (avoiding recursion through Solid.Normal).
func distanceNormal(solid Solid, point maths.Vec) maths.Vec {
	const h = coonsFiniteDiffStep
	return maths.V(
		solid.Distance(point.Add(maths.V(h, 0, 0)))-solid.Distance(point.Add(maths.V(-h, 0, 0))),
		solid.Distance(point.Add(maths.V(0, h, 0)))-solid.Distance(point.Add(maths.V(0, -h, 0))),
		solid.Distance(point.Add(maths.V(0, 0, h)))-solid.Distance(point.Add(maths.V(0, 0, -h))),
	).Unit()
}

var (
	_ shape.Shape             = (*CoonsShell)(nil)
	_ shape.GeometricNormaler = (*CoonsShell)(nil)
	_ Solid                   = (*CoonsShell)(nil)
)
