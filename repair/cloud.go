package repair

import (
	"fmt"
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// CloudOptions configures signed tangent-plane point-cloud reconstruction.
type CloudOptions struct {
	Pitch           float64
	SupportRadius   float64 // default 2.5 * Pitch
	EstimateNormals bool
	Neighbours      int // default 8 when EstimateNormals is true
	Budget          Budget
}

// CloudReport summarizes one point-cloud reconstruction pass.
type CloudReport struct {
	InputPoints      int
	OutputTriangles  int
	EstimatedNormals bool
	GridSamples      int64
	WorkingBytes     int64
}

// ReconstructPointCloud turns an oriented PointCloud into a RawSurface by
// evaluating local signed tangent-plane distance (Hoppe et al. 1992) in a
// budgeted voxel grid and contouring via voxel.FieldSurfacePainted.
//
// Clouds without normals are refused unless EstimateNormals is explicitly set.
// Default SupportRadius (2.5*Pitch) and Neighbours (8) are picked heuristics.
func ReconstructPointCloud(cloud *mesh.PointCloud, opts CloudOptions) (*mesh.RawSurface, CloudReport, error) {
	return reconstructCloudWith(cloud, opts, voxel.New, mesh.NewRawSurface)
}

// reconstructCloudWith is ReconstructPointCloud with injectable grid and raw
// surface constructors for refusal testing.
func reconstructCloudWith(cloud *mesh.PointCloud, opts CloudOptions,
	makeGrid func(maths.Vec, float64) (*voxel.Grid, error),
	build rawSurfaceFn,
) (*mesh.RawSurface, CloudReport, error) {
	if cloud == nil {
		return nil, CloudReport{}, fmt.Errorf("repair: point cloud is nil")
	}
	if !(opts.Pitch > 0) || math.IsInf(opts.Pitch, 0) {
		return nil, CloudReport{}, fmt.Errorf("repair: cloud reconstruction pitch must be positive and finite")
	}
	budget, err := opts.Budget.resolved()
	if err != nil {
		return nil, CloudReport{}, err
	}
	pts := cloud.Positions()
	norms := cloud.Normals()
	estimated := false
	if norms == nil {
		if !opts.EstimateNormals {
			return nil, CloudReport{}, fmt.Errorf("repair: point cloud has no normals; supply oriented normals or opt into EstimateNormals")
		}
		k := opts.Neighbours
		if k <= 0 {
			k = 8
		}
		if len(pts) < 4 {
			return nil, CloudReport{}, fmt.Errorf("repair: normal estimation requires at least 4 points")
		}
		norms = estimateOutwardNormals(pts, k)
		estimated = true
	}

	support := opts.SupportRadius
	if support == 0 {
		support = 2.5 * opts.Pitch
	}
	if !(support > 0) || math.IsInf(support, 0) {
		return nil, CloudReport{}, fmt.Errorf("repair: SupportRadius must be positive and finite")
	}

	bounds := cloud.Bounds()
	ext := bounds.Max.Sub(bounds.Min)
	pad := 3
	dims := [3]int{
		int(math.Ceil(ext.X/opts.Pitch)) + 2*pad,
		int(math.Ceil(ext.Y/opts.Pitch)) + 2*pad,
		int(math.Ceil(ext.Z/opts.Pitch)) + 2*pad,
	}
	samples, workingBytes, err := checkGridBudget(dims, 16, budget)
	if err != nil {
		return nil, CloudReport{}, err
	}
	grid, err := makeGrid(maths.V(float64(dims[0]), float64(dims[1]), float64(dims[2])), opts.Pitch)
	if err != nil {
		return nil, CloudReport{}, err
	}

	// Spatial hash over input points for fast local tangent-plane queries.
	type cell struct{ x, y, z int64 }
	buckets := make(map[cell][]int, len(pts))
	for i, p := range pts {
		c := cell{int64(math.Floor(p.X / support)), int64(math.Floor(p.Y / support)), int64(math.Floor(p.Z / support))}
		buckets[c] = append(buckets[c], i)
	}
	center := bounds.Min.Add(bounds.Max).Scale(0.5)
	sup2 := support * support

	field := func(local maths.Vec) (float64, voxel.Voxel) {
		w := local.Add(center)
		cx := int64(math.Floor(w.X / support))
		cy := int64(math.Floor(w.Y / support))
		cz := int64(math.Floor(w.Z / support))
		var wSum, dSum float64
		for dx := int64(-1); dx <= 1; dx++ {
			for dy := int64(-1); dy <= 1; dy++ {
				for dz := int64(-1); dz <= 1; dz++ {
					for _, idx := range buckets[cell{cx + dx, cy + dy, cz + dz}] {
						diff := w.Sub(pts[idx])
						r2 := diff.Dot(diff)
						if r2 > sup2 {
							continue
						}
						wt := 1 / (r2 + 1e-9)
						wSum += wt
						dSum += wt * diff.Dot(norms[idx])
					}
				}
			}
		}
		if wSum == 0 {
			return support, voxel.Empty
		}
		d := dSum / wSum
		if d < 0 {
			return d, 1
		}
		return d, voxel.Empty
	}

	painted, err := grid.FieldSurfacePainted(field, voxel.FieldFinish{Smoothing: 0.25})
	if err != nil {
		return nil, CloudReport{}, err
	}
	outSurf := painted.Surface()
	if outSurf.TriangleCount() > budget.MaxOutputTriangles {
		return nil, CloudReport{}, fmt.Errorf("repair: reconstructed triangles %d exceed MaxOutputTriangles %d",
			outSurf.TriangleCount(), budget.MaxOutputTriangles)
	}
	outPos := outSurf.Positions()
	for i := range outPos {
		outPos[i] = outPos[i].Add(center)
	}
	outTris := outSurf.Triangles()
	outNorm := outSurf.Normals()

	// Transfer optional point colours and confidence from nearest input sample.
	srcCol := cloud.Colours()
	srcConf := cloud.Confidence()
	var outRGB [][3]float32
	if srcCol != nil {
		outRGB = make([][3]float32, len(outPos))
	}
	var outConf []float32
	if srcConf != nil {
		outConf = make([]float32, len(outPos))
	}
	if outRGB != nil || outConf != nil {
		for i, p := range outPos {
			bestIdx := 0
			bestD2 := math.Inf(1)
			for j, sp := range pts {
				d := sp.Sub(p)
				if d2 := d.Dot(d); d2 < bestD2 {
					bestD2 = d2
					bestIdx = j
				}
			}
			if outRGB != nil {
				outRGB[i] = srcCol.At(bestIdx)
			}
			if outConf != nil {
				outConf[i] = srcConf[bestIdx]
			}
		}
	}
	var outCol *mesh.VertexColour
	if outRGB != nil {
		outCol, _ = mesh.NewVertexColour(srcCol.Space(), srcCol.Semantics(), outRGB)
	}
	rebuilt, err := build(outPos, outTris, mesh.RawSurfaceOptions{
		Normals:    outNorm,
		Colours:    outCol,
		Confidence: outConf,
	})
	if err != nil {
		return nil, CloudReport{}, err
	}
	return rebuilt, CloudReport{
		InputPoints:      len(pts),
		OutputTriangles:  rebuilt.TriangleCount(),
		EstimatedNormals: estimated,
		GridSamples:      samples,
		WorkingBytes:     workingBytes,
	}, nil
}

// estimateOutwardNormals estimates local tangent-plane normals via k-NN
// covariance smallest eigenvector and orients them consistently away from the
// cloud centroid.
func estimateOutwardNormals(pts []maths.Vec, k int) []maths.Vec {
	var centroid maths.Vec
	for _, p := range pts {
		centroid = centroid.Add(p)
	}
	centroid = centroid.Scale(1 / float64(len(pts)))
	if k >= len(pts) {
		k = len(pts) - 1
	}
	type pair struct {
		idx int
		d2  float64
	}
	norms := make([]maths.Vec, len(pts))
	nbrs := make([]pair, len(pts))
	for i, p := range pts {
		for j, q := range pts {
			d := q.Sub(p)
			nbrs[j] = pair{idx: j, d2: d.Dot(d)}
		}
		sort.Slice(nbrs, func(a, b int) bool { return nbrs[a].d2 < nbrs[b].d2 })
		var mean maths.Vec
		for m := 1; m <= k; m++ {
			mean = mean.Add(pts[nbrs[m].idx])
		}
		mean = mean.Scale(1 / float64(k))
		// 3x3 symmetric covariance matrix.
		var c [6]float64 // xx, xy, xz, yy, yz, zz
		for m := 1; m <= k; m++ {
			d := pts[nbrs[m].idx].Sub(mean)
			c[0] += d.X * d.X
			c[1] += d.X * d.Y
			c[2] += d.X * d.Z
			c[3] += d.Y * d.Y
			c[4] += d.Y * d.Z
			c[5] += d.Z * d.Z
		}
		n := smallestEigenvec3(c)
		outward := p.Sub(centroid)
		if n.Dot(outward) < 0 {
			n = n.Scale(-1)
		}
		norms[i] = n
	}
	return norms
}

// smallestEigenvec3 computes the unit eigenvector corresponding to the smallest
// eigenvalue of a 3x3 symmetric matrix [xx, xy, xz, yy, yz, zz] via Jacobi
// rotations.
func smallestEigenvec3(c [6]float64) maths.Vec {
	a := [3][3]float64{
		{c[0], c[1], c[2]},
		{c[1], c[3], c[4]},
		{c[2], c[4], c[5]},
	}
	v := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for range 20 {
		p, q := 0, 1
		maxOff := math.Abs(a[0][1])
		for _, pair := range [][2]int{{0, 2}, {1, 2}} {
			if m := math.Abs(a[pair[0]][pair[1]]); m > maxOff {
				maxOff = m
				p, q = pair[0], pair[1]
			}
		}
		if maxOff < 1e-15 {
			break
		}
		tau := (a[q][q] - a[p][p]) / (2 * a[p][q])
		t := 1 / (math.Abs(tau) + math.Sqrt(1+tau*tau))
		if tau < 0 {
			t = -t
		}
		cs := 1 / math.Sqrt(1+t*t)
		sn := t * cs
		app, aqq, apq := a[p][p], a[q][q], a[p][q]
		a[p][p] = app - t*apq
		a[q][q] = aqq + t*apq
		a[p][q], a[q][p] = 0, 0
		for r := range 3 {
			if r == p || r == q {
				continue
			}
			arp, arq := a[r][p], a[r][q]
			a[r][p] = cs*arp - sn*arq
			a[p][r] = a[r][p]
			a[r][q] = sn*arp + cs*arq
			a[q][r] = a[r][q]
		}
		for r := range 3 {
			vrp, vrq := v[r][p], v[r][q]
			v[r][p] = cs*vrp - sn*vrq
			v[r][q] = sn*vrp + cs*vrq
		}
	}
	best := 0
	if a[1][1] < a[best][best] {
		best = 1
	}
	if a[2][2] < a[best][best] {
		best = 2
	}
	return maths.V(v[0][best], v[1][best], v[2][best]).Unit()
}
