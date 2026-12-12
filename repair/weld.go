package repair

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// WeldReport summarizes one vertex-welding pass.
type WeldReport struct {
	InputVertices     int
	OutputVertices    int
	InputTriangles    int
	OutputTriangles   int
	DroppedDegenerate int
	Tolerance         float64
}

// Weld merges duplicate vertices on raw. Tolerance 0 merges only exact
// bit-identical coordinates; positive tolerance merges vertices within
// Euclidean distance <= tolerance via deterministic spatial hashing.
//
// Optional vertex colours are blended in linear light weighted by confidence,
// and collapsed zero-area triangles are dropped.
func Weld(raw *mesh.RawSurface, tolerance float64) (*mesh.RawSurface, WeldReport, error) {
	return weldWith(raw, tolerance, mesh.NewRawSurface)
}

// weldWith is Weld with an injectable raw-surface constructor.
func weldWith(raw *mesh.RawSurface, tolerance float64, build rawSurfaceFn) (*mesh.RawSurface, WeldReport, error) {
	if raw == nil {
		return nil, WeldReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	if math.IsNaN(tolerance) || math.IsInf(tolerance, 0) || tolerance < 0 {
		return nil, WeldReport{}, fmt.Errorf("repair: weld tolerance must be finite and non-negative")
	}
	srcPos := raw.Positions()
	srcTris := raw.Triangles()
	srcNorm := raw.Normals()
	srcCol := raw.Colours()
	srcConf := raw.Confidence()
	srcInf := raw.Inferred()

	remap := make([]uint32, len(srcPos))
	type cluster struct {
		sumPos  maths.Vec
		sumNorm maths.Vec
		sumCol  [3]float64
		sumConf float64
		colW    float64
		count   int
		rep     maths.Vec
	}
	var clusters []cluster

	if tolerance == 0 {
		type bitKey struct{ x, y, z uint64 }
		seen := make(map[bitKey]uint32, len(srcPos))
		for i, p := range srcPos {
			k := bitKey{math.Float64bits(p.X), math.Float64bits(p.Y), math.Float64bits(p.Z)}
			id, ok := seen[k]
			if !ok {
				id = uint32(len(clusters))
				seen[k] = id
				clusters = append(clusters, cluster{rep: p})
			}
			remap[i] = id
		}
	} else {
		type cellKey struct{ x, y, z int64 }
		grid := make(map[cellKey][]uint32, len(srcPos))
		tol2 := tolerance * tolerance
		for i, p := range srcPos {
			cx := int64(math.Floor(p.X / tolerance))
			cy := int64(math.Floor(p.Y / tolerance))
			cz := int64(math.Floor(p.Z / tolerance))
			foundID := -1
			for dx := int64(-1); dx <= 1 && foundID < 0; dx++ {
				for dy := int64(-1); dy <= 1 && foundID < 0; dy++ {
					for dz := int64(-1); dz <= 1 && foundID < 0; dz++ {
						for _, cand := range grid[cellKey{cx + dx, cy + dy, cz + dz}] {
							d := p.Sub(clusters[cand].rep)
							if d.Dot(d) <= tol2 {
								foundID = int(cand)
								break
							}
						}
					}
				}
			}
			if foundID < 0 {
				id := uint32(len(clusters))
				clusters = append(clusters, cluster{rep: p})
				grid[cellKey{cx, cy, cz}] = append(grid[cellKey{cx, cy, cz}], id)
				remap[i] = id
			} else {
				remap[i] = uint32(foundID)
			}
		}
	}

	for i, id := range remap {
		cl := &clusters[id]
		cl.sumPos = cl.sumPos.Add(srcPos[i])
		cl.count++
		if srcNorm != nil {
			cl.sumNorm = cl.sumNorm.Add(srcNorm[i])
		}
		w := 1.0
		if srcConf != nil {
			cl.sumConf += float64(srcConf[i])
			if srcConf[i] > 0 {
				w = float64(srcConf[i])
			} else {
				w = 1e-6
			}
		}
		if srcCol != nil {
			rgb := srcCol.At(i)
			for ch := range 3 {
				lin := float64(rgb[ch])
				if srcCol.Space() == mesh.ColourSRGB {
					lin = srgbToLinear(lin)
				}
				cl.sumCol[ch] += lin * w
			}
			cl.colW += w
		}
	}

	outPos := make([]maths.Vec, len(clusters))
	var outNorm []maths.Vec
	if srcNorm != nil {
		outNorm = make([]maths.Vec, len(clusters))
	}
	var outRGB [][3]float32
	if srcCol != nil {
		outRGB = make([][3]float32, len(clusters))
	}
	var outConf []float32
	if srcConf != nil {
		outConf = make([]float32, len(clusters))
	}
	for i, cl := range clusters {
		inv := 1 / float64(cl.count)
		outPos[i] = cl.sumPos.Scale(inv)
		if outNorm != nil {
			outNorm[i] = cl.sumNorm
		}
		if outConf != nil {
			outConf[i] = float32(cl.sumConf * inv)
		}
		if outRGB != nil {
			for ch := range 3 {
				lin := clamp01(cl.sumCol[ch] / cl.colW)
				if srcCol.Space() == mesh.ColourSRGB {
					lin = linearToSRGB(lin)
				}
				outRGB[i][ch] = float32(clamp01(lin))
			}
		}
	}

	outTris := make([][3]uint32, 0, len(srcTris))
	var outInf []uint8
	if srcInf != nil {
		outInf = make([]uint8, 0, len(srcTris))
	}
	dropped := 0
	for ti, t := range srcTris {
		nt := [3]uint32{remap[t[0]], remap[t[1]], remap[t[2]]}
		if nt[0] == nt[1] || nt[1] == nt[2] || nt[2] == nt[0] {
			dropped++
			continue
		}
		a, b, c := outPos[nt[0]], outPos[nt[1]], outPos[nt[2]]
		if b.Sub(a).Cross(c.Sub(a)).Len() == 0 {
			dropped++
			continue
		}
		outTris = append(outTris, nt)
		if outInf != nil {
			outInf = append(outInf, srcInf[ti])
		}
	}
	if len(outTris) == 0 {
		return nil, WeldReport{}, fmt.Errorf("repair: weld collapsed every triangle")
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
		return nil, WeldReport{}, err
	}
	return rebuilt, WeldReport{
		InputVertices:     len(srcPos),
		OutputVertices:    len(outPos),
		InputTriangles:    len(srcTris),
		OutputTriangles:   len(outTris),
		DroppedDegenerate: dropped,
		Tolerance:         tolerance,
	}, nil
}

// srgbToLinear converts a non-linear sRGB component in [0,1] to linear light
// using the IEC 61966-2-1 standard piecewise transfer function.
func srgbToLinear(c float64) float64 {
	if c <= 0.04045 {
		return c / 12.92
	}
	return math.Pow((c+0.055)/1.055, 2.4)
}

// linearToSRGB converts a linear-light component in [0,1] to non-linear sRGB
// using the IEC 61966-2-1 standard inverse piecewise transfer function.
func linearToSRGB(c float64) float64 {
	if c <= 0.0031308 {
		return 12.92 * c
	}
	return 1.055*math.Pow(c, 1/2.4) - 0.055
}

// clamp01 clamps v into [0, 1].
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
