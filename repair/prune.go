package repair

import (
	"fmt"
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// PruneOptions selects connected components to keep using surface area,
// triangle count, spatial extent, and observation confidence rather than volume
// fraction so open architectural surfaces remain safe.
type PruneOptions struct {
	MinArea           float64
	MinTriangles      int
	MinExtent         float64
	MinMeanConfidence float32
	KeepLargest       int
}

// PruneReport summarizes one connected-component pruning pass.
type PruneReport struct {
	InputComponents   int
	OutputComponents  int
	RemovedComponents int
	RemovedTriangles  int
}

// PruneComponents drops edge-connected components below the requested
// thresholds and compacts vertices and aligned attributes cleanly.
func PruneComponents(raw *mesh.RawSurface, opts PruneOptions) (*mesh.RawSurface, PruneReport, error) {
	return pruneWith(raw, opts, mesh.NewRawSurface)
}

// pruneWith is PruneComponents with an injectable raw-surface constructor.
func pruneWith(raw *mesh.RawSurface, opts PruneOptions, build rawSurfaceFn) (*mesh.RawSurface, PruneReport, error) {
	if raw == nil {
		return nil, PruneReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	if math.IsNaN(opts.MinArea) || math.IsInf(opts.MinArea, 0) || opts.MinArea < 0 ||
		math.IsNaN(opts.MinExtent) || math.IsInf(opts.MinExtent, 0) || opts.MinExtent < 0 ||
		opts.MinTriangles < 0 || opts.KeepLargest < 0 ||
		opts.MinMeanConfidence < 0 || opts.MinMeanConfidence > 1 {
		return nil, PruneReport{}, fmt.Errorf("repair: prune thresholds out of valid range")
	}
	pts := raw.Positions()
	tris := raw.Triangles()
	conf := raw.Confidence()
	comps := raw.Components()

	type scored struct {
		tris []int
		area float64
		idx  int
	}
	var kept []scored
	for idx, comp := range comps {
		if len(comp) < opts.MinTriangles {
			continue
		}
		first := pts[tris[comp[0]][0]]
		lo, hi := first, first
		var area float64
		var confSum float64
		confSeen := make(map[uint32]struct{}, len(comp))
		for _, ti := range comp {
			t := tris[ti]
			a, b, c := pts[t[0]], pts[t[1]], pts[t[2]]
			area += b.Sub(a).Cross(c.Sub(a)).Len() * 0.5
			for _, v := range t {
				p := pts[v]
				lo = maths.V(min(lo.X, p.X), min(lo.Y, p.Y), min(lo.Z, p.Z))
				hi = maths.V(max(hi.X, p.X), max(hi.Y, p.Y), max(hi.Z, p.Z))
				if conf != nil {
					if _, ok := confSeen[v]; !ok {
						confSeen[v] = struct{}{}
						confSum += float64(conf[v])
					}
				}
			}
		}
		extent := hi.Sub(lo).Len()
		if area < opts.MinArea || extent < opts.MinExtent {
			continue
		}
		if conf != nil && opts.MinMeanConfidence > 0 {
			meanConf := float32(confSum / float64(len(confSeen)))
			if meanConf < opts.MinMeanConfidence {
				continue
			}
		}
		kept = append(kept, scored{tris: comp, area: area, idx: idx})
	}
	if opts.KeepLargest > 0 && len(kept) > opts.KeepLargest {
		sort.Slice(kept, func(i, j int) bool {
			if kept[i].area != kept[j].area {
				return kept[i].area > kept[j].area
			}
			return kept[i].idx < kept[j].idx
		})
		kept = kept[:opts.KeepLargest]
		sort.Slice(kept, func(i, j int) bool { return kept[i].idx < kept[j].idx })
	}
	if len(kept) == 0 {
		return nil, PruneReport{}, fmt.Errorf("repair: prune removed every component")
	}

	var keepTris []int
	for _, s := range kept {
		keepTris = append(keepTris, s.tris...)
	}
	sort.Ints(keepTris)
	compacted, err := subsetRaw(raw, keepTris, build)
	if err != nil {
		return nil, PruneReport{}, err
	}
	return compacted, PruneReport{
		InputComponents:   len(comps),
		OutputComponents:  len(kept),
		RemovedComponents: len(comps) - len(kept),
		RemovedTriangles:  len(tris) - len(keepTris),
	}, nil
}

// subsetRaw copies only the named triangle indices and compacts all vertices
// and optional attributes while preserving their order.
func subsetRaw(raw *mesh.RawSurface, keepTris []int, build rawSurfaceFn) (*mesh.RawSurface, error) {
	srcPos := raw.Positions()
	srcTris := raw.Triangles()
	srcNorm := raw.Normals()
	srcCol := raw.Colours()
	srcConf := raw.Confidence()
	srcInf := raw.Inferred()

	remap := make([]int, len(srcPos))
	for i := range remap {
		remap[i] = -1
	}
	var outPos []maths.Vec
	var outNorm []maths.Vec
	var outRGB [][3]float32
	var outConf []float32
	outTris := make([][3]uint32, 0, len(keepTris))
	var outInf []uint8
	for _, ti := range keepTris {
		t := srcTris[ti]
		var nt [3]uint32
		for k, v := range t {
			if remap[v] < 0 {
				remap[v] = len(outPos)
				outPos = append(outPos, srcPos[v])
				if srcNorm != nil {
					outNorm = append(outNorm, srcNorm[v])
				}
				if srcCol != nil {
					outRGB = append(outRGB, srcCol.At(int(v)))
				}
				if srcConf != nil {
					outConf = append(outConf, srcConf[v])
				}
			}
			nt[k] = uint32(remap[v])
		}
		outTris = append(outTris, nt)
		if srcInf != nil {
			outInf = append(outInf, srcInf[ti])
		}
	}
	var outCol *mesh.VertexColour
	if outRGB != nil {
		outCol, _ = mesh.NewVertexColour(srcCol.Space(), srcCol.Semantics(), outRGB)
	}
	return build(outPos, outTris, mesh.RawSurfaceOptions{
		Normals:    outNorm,
		Colours:    outCol,
		Confidence: outConf,
		Inferred:   outInf,
	})
}
