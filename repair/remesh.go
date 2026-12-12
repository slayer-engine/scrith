package repair

import (
	"fmt"
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/printcheck"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// WindingOptions configures Generalized Winding Number solid reconstruction.
type WindingOptions struct {
	Pitch                   float64
	Budget                  Budget
	MaxOrientationConflict  float64 // default 0.30
	MaxInferredAreaFraction float64 // default 0.35
	AllowHighInferred       bool
	Profile                 printcheck.Profile // optional: if BedMM[0] > 0, runs final printcheck
	ScaleToMM               float64
}

// RemeshReport summarizes Generalized Winding Number reconstruction, including
// deviation statistics, inferred-surface coverage, and final topology checks.
type RemeshReport struct {
	InputComponents      int
	OutputComponents     int
	InputBoundaryLoops   int
	OutputBoundaryLoops  int
	InputBounds          maths.Box
	OutputBounds         maths.Box
	Pitch                float64
	GridSamples          int64
	WorkingBytes         int64
	DeviationP50         float64
	DeviationP95         float64
	DeviationMax         float64
	InferredTriFraction  float64
	InferredAreaFraction float64
	Check                printcheck.Report
	HasCheck             bool
}

// WindingRemesh reconstructs a closed surface from raw using the Generalized
// Winding Number (Jacobson et al. 2013) contoured through voxel.FieldSurfacePainted.
//
// Pre-allocation budgets are enforced before creating the grid, excessive
// normal conflicts or invented surface fractions are refused, and output faces
// farther than 1.5*Pitch from input observations are tagged inferred = 1.
func WindingRemesh(raw *mesh.RawSurface, opts WindingOptions) (*mesh.RawSurface, RemeshReport, error) {
	return windingRemeshWith(raw, opts, voxel.New, mesh.NewRawSurface)
}

// windingRemeshWith is WindingRemesh with injectable grid and raw surface
// constructors for refusal testing.
func windingRemeshWith(raw *mesh.RawSurface, opts WindingOptions,
	makeGrid func(maths.Vec, float64) (*voxel.Grid, error),
	build rawSurfaceFn,
) (*mesh.RawSurface, RemeshReport, error) {
	if raw == nil {
		return nil, RemeshReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	if !(opts.Pitch > 0) || math.IsInf(opts.Pitch, 0) {
		return nil, RemeshReport{}, fmt.Errorf("repair: remesh pitch must be positive and finite")
	}
	budget, err := opts.Budget.resolved()
	if err != nil {
		return nil, RemeshReport{}, err
	}
	// Picked refusal defaults: 30% orientation conflict and 35% invented area.
	maxConflict := opts.MaxOrientationConflict
	if maxConflict == 0 {
		maxConflict = 0.30
	}
	if conflict := orientationConflictFraction(raw); conflict > maxConflict {
		return nil, RemeshReport{}, fmt.Errorf("repair: input orientation conflict %.2f exceeds limit %.2f",
			conflict, maxConflict)
	}
	maxInferred := opts.MaxInferredAreaFraction
	if maxInferred == 0 {
		maxInferred = 0.35
	}

	bounds := raw.Bounds()
	ext := bounds.Max.Sub(bounds.Min)
	pad := 3 // 3 voxels padding around geometry so exterior boundary samples are outside
	dims := [3]int{
		int(math.Ceil(ext.X/opts.Pitch)) + 2*pad,
		int(math.Ceil(ext.Y/opts.Pitch)) + 2*pad,
		int(math.Ceil(ext.Z/opts.Pitch)) + 2*pad,
	}
	// Grid + contour working memory budget (16 bytes/sample conservative estimate).
	samples, workingBytes, err := checkGridBudget(dims, 16, budget)
	if err != nil {
		return nil, RemeshReport{}, err
	}
	grid, err := makeGrid(maths.V(float64(dims[0]), float64(dims[1]), float64(dims[2])), opts.Pitch)
	if err != nil {
		return nil, RemeshReport{}, err
	}
	center := bounds.Min.Add(bounds.Max).Scale(0.5)
	field := func(local maths.Vec) (float64, voxel.Voxel) {
		world := local.Add(center)
		w, _ := raw.WindingNumber(world)
		d := (0.5 - w) * opts.Pitch
		if d < 0 {
			return d, 1
		}
		return d, voxel.Empty
	}
	painted, err := grid.FieldSurfacePainted(field, voxel.FieldFinish{Smoothing: 0.25})
	if err != nil {
		return nil, RemeshReport{}, err
	}
	outSurf := painted.Surface()
	if outSurf.TriangleCount() > budget.MaxOutputTriangles {
		return nil, RemeshReport{}, fmt.Errorf("repair: output triangles %d exceed MaxOutputTriangles %d",
			outSurf.TriangleCount(), budget.MaxOutputTriangles)
	}

	// Shift back to world coordinates, transfer attributes, and tag inferred faces.
	outPos := outSurf.Positions()
	for i := range outPos {
		outPos[i] = outPos[i].Add(center)
	}
	outTris := outSurf.Triangles()
	outNorm := outSurf.Normals()
	// Picked observation proximity band (1.5x voxel pitch) separating observed
	// faces from inferred hole caps.
	inferredTol := 1.5 * opts.Pitch

	srcPos := raw.Positions()
	srcTris := raw.Triangles()
	srcCol := raw.Colours()
	srcConf := raw.Confidence()

	var outRGB [][3]float32
	if srcCol != nil {
		outRGB = make([][3]float32, len(outPos))
	}
	var outConf []float32
	if srcConf != nil {
		outConf = make([]float32, len(outPos))
	}
	vertDist := make([]float64, len(outPos))
	for i, p := range outPos {
		_, tri, dist := raw.NearestPoint(p)
		vertDist[i] = dist
		if tri >= 0 && dist <= inferredTol {
			nv := nearestCorner(p, srcPos, srcTris[tri])
			if outRGB != nil {
				outRGB[i] = srcCol.At(int(nv))
			}
			if outConf != nil {
				outConf[i] = srcConf[nv]
			}
		} else if outRGB != nil {
			outRGB[i] = [3]float32{0.5, 0.5, 0.5}
		}
	}

	outInf := make([]uint8, len(outTris))
	var totalArea, inferredArea float64
	inferredCount := 0
	for ti, t := range outTris {
		a, b, c := outPos[t[0]], outPos[t[1]], outPos[t[2]]
		area := b.Sub(a).Cross(c.Sub(a)).Len() * 0.5
		totalArea += area
		if vertDist[t[0]] > inferredTol || vertDist[t[1]] > inferredTol || vertDist[t[2]] > inferredTol {
			outInf[ti] = 1
			inferredCount++
			inferredArea += area
		}
	}
	infAreaFrac := 0.0
	if totalArea > 0 {
		infAreaFrac = inferredArea / totalArea
	}
	if !opts.AllowHighInferred && infAreaFrac > maxInferred {
		return nil, RemeshReport{}, fmt.Errorf("repair: inferred surface area %.2f exceeds limit %.2f (insufficient observation evidence)",
			infAreaFrac, maxInferred)
	}

	var outCol *mesh.VertexColour
	if outRGB != nil {
		outCol, _ = mesh.NewVertexColour(srcCol.Space(), srcCol.Semantics(), outRGB)
	}
	rebuilt, err := build(outPos, outTris, mesh.RawSurfaceOptions{
		Normals:    outNorm,
		Colours:    outCol,
		Confidence: outConf,
		Inferred:   outInf,
	})
	if err != nil {
		return nil, RemeshReport{}, err
	}

	// Sampled deviation from original observed vertices to remeshed surface.
	devs := make([]float64, len(srcPos))
	for i, p := range srcPos {
		_, _, d := rebuilt.NearestPoint(p)
		devs[i] = d
	}
	sort.Float64s(devs)
	p50 := devs[len(devs)/2]
	p95 := devs[(len(devs)*95)/100]
	dmax := devs[len(devs)-1]

	rep := RemeshReport{
		InputComponents:      len(raw.Components()),
		OutputComponents:     len(rebuilt.Components()),
		InputBoundaryLoops:   len(raw.BoundaryLoops()),
		OutputBoundaryLoops:  len(rebuilt.BoundaryLoops()),
		InputBounds:          bounds,
		OutputBounds:         rebuilt.Bounds(),
		Pitch:                opts.Pitch,
		GridSamples:          samples,
		WorkingBytes:         workingBytes,
		DeviationP50:         p50,
		DeviationP95:         p95,
		DeviationMax:         dmax,
		InferredTriFraction:  float64(inferredCount) / float64(len(outTris)),
		InferredAreaFraction: infAreaFrac,
	}
	if opts.Profile.Envelope.BedMM[0] > 0 {
		chk, err := printcheck.CheckRaw(rebuilt, printcheck.Options{
			ScaleToMM: opts.ScaleToMM,
			Profile:   opts.Profile,
		})
		if err != nil {
			return nil, RemeshReport{}, err
		}
		rep.Check = chk
		rep.HasCheck = true
	}
	return rebuilt, rep, nil
}

// nearestCorner returns the index of the triangle corner closest to p.
func nearestCorner(p maths.Vec, pts []maths.Vec, tri [3]uint32) uint32 {
	best := tri[0]
	bestD := pts[tri[0]].Sub(p).Len()
	for _, v := range tri[1:] {
		if d := pts[v].Sub(p).Len(); d < bestD {
			bestD = d
			best = v
		}
	}
	return best
}
