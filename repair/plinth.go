package repair

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// CapReport summarizes one planar boundary capping pass.
type CapReport struct {
	CappedLoops    int
	AddedTriangles int
}

// PlinthReport summarizes one vertical skirt and base plinth extrusion pass.
type PlinthReport struct {
	SkirtLoops     int
	FloorZ         float64
	AddedTriangles int
}

// CapPlanar closes every closed boundary loop whose vertices lie within
// tolerance of baseZ using 2D XY ear-clipping triangulation facing -Z. Added
// cap faces are tagged inferred = 1.
func CapPlanar(raw *mesh.RawSurface, baseZ, tolerance float64) (*mesh.RawSurface, CapReport, error) {
	return capPlanarWith(raw, baseZ, tolerance, mesh.NewRawSurface)
}

// capPlanarWith is CapPlanar with an injectable raw-surface constructor.
func capPlanarWith(raw *mesh.RawSurface, baseZ, tolerance float64, build rawSurfaceFn) (*mesh.RawSurface, CapReport, error) {
	if raw == nil {
		return nil, CapReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	if math.IsNaN(baseZ) || math.IsInf(baseZ, 0) || math.IsNaN(tolerance) || math.IsInf(tolerance, 0) || tolerance <= 0 {
		return nil, CapReport{}, fmt.Errorf("repair: CapPlanar requires finite baseZ and positive tolerance")
	}
	loops := raw.BoundaryLoops()
	if len(loops) == 0 {
		return nil, CapReport{}, fmt.Errorf("repair: surface has no boundary loops to cap")
	}
	pts := raw.Positions()
	tris := raw.Triangles()
	inf := cloneOrZeroInferred(raw)
	added := 0
	capped := 0
	for _, loop := range loops {
		if len(loop) < 4 || loop[0] != loop[len(loop)-1] {
			return nil, CapReport{}, fmt.Errorf("repair: open boundary chain cannot be planar-capped")
		}
		ring := loop[:len(loop)-1]
		for _, v := range ring {
			if math.Abs(pts[v].Z-baseZ) > tolerance {
				return nil, CapReport{}, fmt.Errorf("repair: boundary vertex %d deviates %.4f from baseZ", v, math.Abs(pts[v].Z-baseZ))
			}
		}
		capTris, err := triangulateLoopXY(ring, pts, false)
		if err != nil {
			return nil, CapReport{}, err
		}
		tris = append(tris, capTris...)
		for range capTris {
			inf = append(inf, 1)
		}
		added += len(capTris)
		capped++
	}
	rebuilt, err := build(pts, tris, mesh.RawSurfaceOptions{
		Normals:    raw.Normals(),
		Colours:    raw.Colours(),
		Confidence: raw.Confidence(),
		Inferred:   inf,
	})
	if err != nil {
		return nil, CapReport{}, err
	}
	return rebuilt, CapReport{CappedLoops: capped, AddedTriangles: added}, nil
}

// AddPlinth extrudes a vertical skirt from closed boundary loops down to
// minZ - plinthHeight and adds a flat bottom cap. It explicitly refuses loops
// whose XY projection self-intersects (such as partial building overhangs).
func AddPlinth(raw *mesh.RawSurface, plinthHeight float64) (*mesh.RawSurface, PlinthReport, error) {
	return addPlinthWith(raw, plinthHeight, mesh.NewRawSurface)
}

// addPlinthWith is AddPlinth with an injectable raw-surface constructor.
func addPlinthWith(raw *mesh.RawSurface, plinthHeight float64, build rawSurfaceFn) (*mesh.RawSurface, PlinthReport, error) {
	if raw == nil {
		return nil, PlinthReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	if !(plinthHeight > 0) || math.IsInf(plinthHeight, 0) {
		return nil, PlinthReport{}, fmt.Errorf("repair: plinthHeight must be positive and finite")
	}
	loops := raw.BoundaryLoops()
	if len(loops) == 0 {
		return nil, PlinthReport{}, fmt.Errorf("repair: surface has no boundary loops for plinth")
	}
	pts := raw.Positions()
	tris := raw.Triangles()
	norms := raw.Normals()
	col := raw.Colours()
	conf := raw.Confidence()
	inf := cloneOrZeroInferred(raw)
	floorZ := raw.Bounds().Min.Z - plinthHeight

	var rgb [][3]float32
	if col != nil {
		rgb = col.RGB()
	}

	added := 0
	for _, loop := range loops {
		if len(loop) < 4 || loop[0] != loop[len(loop)-1] {
			return nil, PlinthReport{}, fmt.Errorf("repair: open boundary chain cannot be extruded into a plinth")
		}
		ring := loop[:len(loop)-1]
		if loopSelfIntersectsXY(ring, pts) {
			return nil, PlinthReport{}, fmt.Errorf("repair: boundary loop self-intersects in XY projection; crop and winding-remesh instead")
		}
		// Copy boundary loop vertices down to floorZ.
		bottom := make([]uint32, len(ring))
		for i, v := range ring {
			bottom[i] = uint32(len(pts))
			p := pts[v]
			pts = append(pts, maths.V(p.X, p.Y, floorZ))
			if norms != nil {
				norms = append(norms, maths.V(0, 0, -1))
			}
			if rgb != nil {
				rgb = append(rgb, [3]float32{0.5, 0.5, 0.5})
			}
			if conf != nil {
				conf = append(conf, 0)
			}
		}
		// Add vertical skirt quads matching opposite half-edge direction of boundary loop.
		for i := range ring {
			next := (i + 1) % len(ring)
			u, v := ring[i], ring[next]
			bu, bv := bottom[i], bottom[next]
			tris = append(tris,
				[3]uint32{v, u, bu},
				[3]uint32{v, bu, bv},
			)
			inf = append(inf, 1, 1)
			added += 2
		}
		capTris, err := triangulateLoopXY(bottom, pts, false)
		if err != nil {
			return nil, PlinthReport{}, err
		}
		tris = append(tris, capTris...)
		for range capTris {
			inf = append(inf, 1)
		}
		added += len(capTris)
	}

	var outCol *mesh.VertexColour
	if rgb != nil {
		outCol, _ = mesh.NewVertexColour(col.Space(), col.Semantics(), rgb)
	}
	rebuilt, err := build(pts, tris, mesh.RawSurfaceOptions{
		Normals:    norms,
		Colours:    outCol,
		Confidence: conf,
		Inferred:   inf,
	})
	if err != nil {
		return nil, PlinthReport{}, err
	}
	return rebuilt, PlinthReport{
		SkirtLoops:     len(loops),
		FloorZ:         floorZ,
		AddedTriangles: added,
	}, nil
}

// cloneOrZeroInferred returns a mutable copy of raw.Inferred(), or a zero slice.
func cloneOrZeroInferred(raw *mesh.RawSurface) []uint8 {
	if existing := raw.Inferred(); existing != nil {
		return existing
	}
	return make([]uint8, raw.TriangleCount())
}

// loopSelfIntersectsXY reports whether any non-adjacent edges of ring cross in XY.
func loopSelfIntersectsXY(ring []uint32, pts []maths.Vec) bool {
	n := len(ring)
	for i := range n {
		a := [2]float64{pts[ring[i]].X, pts[ring[i]].Y}
		b := [2]float64{pts[ring[(i+1)%n]].X, pts[ring[(i+1)%n]].Y}
		for j := i + 2; j < n; j++ {
			if i == 0 && j == n-1 {
				continue
			}
			c := [2]float64{pts[ring[j]].X, pts[ring[j]].Y}
			d := [2]float64{pts[ring[(j+1)%n]].X, pts[ring[(j+1)%n]].Y}
			if segsCross2D(a, b, c, d) {
				return true
			}
		}
	}
	return false
}

// cross2D computes the 2D cross product (b-a) x (c-a).
func cross2D(a, b, c [2]float64) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}

// segsCross2D tests whether segments ab and cd cross or touch properly in 2D.
func segsCross2D(a, b, c, d [2]float64) bool {
	d1, d2 := cross2D(a, b, c), cross2D(a, b, d)
	d3, d4 := cross2D(c, d, a), cross2D(c, d, b)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

// triangulateLoopXY ear-clips a simple 2D polygon in XY. When faceUp is false,
// triangles wind clockwise in XY (normal pointing -Z) to close bottom caps.
func triangulateLoopXY(ring []uint32, pts []maths.Vec, faceUp bool) ([][3]uint32, error) {
	if loopSelfIntersectsXY(ring, pts) {
		return nil, fmt.Errorf("repair: boundary loop self-intersects in XY")
	}
	// Compute signed 2D area to establish CCW working order.
	var area2 float64
	for i := range ring {
		p := pts[ring[i]]
		q := pts[ring[(i+1)%len(ring)]]
		area2 += p.X*q.Y - q.X*p.Y
	}
	if math.Abs(area2) < 1e-12 {
		return nil, fmt.Errorf("repair: boundary loop has zero XY area")
	}
	work := make([]uint32, len(ring))
	copy(work, ring)
	if area2 < 0 {
		for i, j := 0, len(work)-1; i < j; i, j = i+1, j-1 {
			work[i], work[j] = work[j], work[i]
		}
	}
	tris := make([][3]uint32, 0, len(work)-2)
	for len(work) > 3 {
		clipped := false
		for i := range work {
			prev := work[(i+len(work)-1)%len(work)]
			cur := work[i]
			next := work[(i+1)%len(work)]
			a := [2]float64{pts[prev].X, pts[prev].Y}
			b := [2]float64{pts[cur].X, pts[cur].Y}
			c := [2]float64{pts[next].X, pts[next].Y}
			if cross2D(a, b, c) <= 1e-12 {
				continue
			}
			empty := true
			for j, cand := range work {
				if j == i || j == (i+len(work)-1)%len(work) || j == (i+1)%len(work) {
					continue
				}
				p := [2]float64{pts[cand].X, pts[cand].Y}
				if pointInTri2D(p, a, b, c) {
					empty = false
					break
				}
			}
			if !empty {
				continue
			}
			if faceUp {
				tris = append(tris, [3]uint32{prev, cur, next})
			} else {
				tris = append(tris, [3]uint32{prev, next, cur})
			}
			work = append(work[:i], work[i+1:]...)
			clipped = true
			break
		}
		if !clipped {
			return nil, fmt.Errorf("repair: ear clipping failed on degenerate boundary loop")
		}
	}
	if faceUp {
		tris = append(tris, [3]uint32{work[0], work[1], work[2]})
	} else {
		tris = append(tris, [3]uint32{work[0], work[2], work[1]})
	}
	return tris, nil
}

// pointInTri2D reports whether p lies inside or on CCW triangle (a, b, c).
func pointInTri2D(p, a, b, c [2]float64) bool {
	return cross2D(a, b, p) >= 0 && cross2D(b, c, p) >= 0 && cross2D(c, a, p) >= 0
}
