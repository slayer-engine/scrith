package voxel

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Bound local refinement to one eighth of a base edge, and share one
// midpoint per requested edge across every triangle that uses it.
const fieldRefinementPasses = 3

// minRefineSinSq is a picked quality threshold (sin theta > 1e-4 at every
// triangle corner) that keeps refined children far above shape.Mesh's 1e-12
// collinearity refusal even after subsequent paint-boundary edge splits.
const minRefineSinSq = 1e-8

type surfaceEdge [2]int

// edgeOf assigns an unordered vertex pair a stable key.
func edgeOf(a, b int) surfaceEdge { return surfaceEdge{min(a, b), max(a, b)} }

// refine splits shared edges to improve the fit to the authored field.
func (skin *fittedSurface) refine(tolerance float64) error {
	for range fieldRefinementPasses {
		splits := make(map[surfaceEdge]int)
		for _, face := range skin.faces {
			for i, a := range face.corners {
				edge := edgeOf(a, face.corners[(i+1)%3])
				if _, done := splits[edge]; done {
					continue
				}
				splits[edge] = skin.splitPoint(edge, tolerance)
			}
		}
		if skin.failure != nil {
			return skin.failure
		}
		skin.dropUnsafeSplits(splits)
		refined := make([]voxelTriangle, 0, len(skin.faces))
		for _, face := range skin.faces {
			pieces, count := splitFace(face, splits)
			refined = append(refined, pieces[:count]...)
			if len(refined) > skin.limit {
				return fmt.Errorf("refined voxel surface exceeds %d triangles: split fine detail into mated sub-assemblies or increase tolerance", skin.limit)
			}
		}
		if len(refined) == len(skin.faces) {
			return nil
		}
		skin.faces = refined
	}
	return nil
}

// dropUnsafeSplits cancels any edge split whose projected vertex would create a
// near-collinear or inverted child triangle in either incident face, preserving
// watertight shared edges with zero hanging vertices.
func (skin *fittedSurface) dropUnsafeSplits(splits map[surfaceEdge]int) {
	for {
		changed := false
		for _, face := range skin.faces {
			pieces, count := splitFace(face, splits)
			if count == 1 {
				continue
			}
			parentNormal := triangleNormal(skin.points, face.corners)
			unsafe := false
			for i := range count {
				child := pieces[i].corners
				if !wellFormedTriangle(skin.points, child) ||
					triangleNormal(skin.points, child).Dot(parentNormal) <= 0 {
					unsafe = true
					break
				}
			}
			if !unsafe {
				continue
			}
			for i, a := range face.corners {
				edge := edgeOf(a, face.corners[(i+1)%3])
				if splits[edge] >= 0 {
					splits[edge] = -1
					changed = true
				}
			}
		}
		if !changed {
			return
		}
	}
}

// wellFormedTriangle reports whether every corner of face stays strictly above
// minRefineSinSq in scale-invariant sine squared.
func wellFormedTriangle(points []maths.Vec, face [3]int) bool {
	a, b, c := points[face[0]], points[face[1]], points[face[2]]
	ab, bc, ca := b.Sub(a), c.Sub(b), a.Sub(c)
	l0, l1, l2 := ab.Dot(ab), bc.Dot(bc), ca.Dot(ca)
	maxProd := max(l0*l1, l1*l2, l2*l0)
	if !(maxProd > 0) {
		return false
	}
	area := ab.Cross(c.Sub(a))
	return area.Dot(area) > minRefineSinSq*maxProd
}

// splitPoint finds a refined point for the edge when the field error exceeds tolerance.
func (skin *fittedSurface) splitPoint(edge surfaceEdge, tolerance float64) int {
	a, b := skin.points[edge[0]], skin.points[edge[1]]
	middle := a.Add(b).Scale(0.5)
	distance, _ := skin.fieldAt(middle)
	if math.Abs(distance) <= tolerance {
		return -1
	}
	point := skin.project(middle, a.Sub(b).Len()/2)
	if point == middle {
		return -1
	}
	at := len(skin.points)
	skin.points = append(skin.points, point)
	skin.floor = append(skin.floor, false) // a split point is never on the floor
	return at
}

// project moves the candidate point toward the zero crossing within the allowed reach.
func (skin *fittedSurface) project(middle maths.Vec, reach float64) maths.Vec {
	point := middle
	for range 4 {
		distance, _ := skin.fieldAt(point)
		gradient := maths.V(skin.fieldSlope(point, maths.XAxis),
			skin.fieldSlope(point, maths.YAxis), skin.fieldSlope(point, maths.ZAxis))
		length := gradient.Dot(gradient)
		if !(length > 0) {
			return point
		}
		next := point.Sub(gradient.Scale(distance / length))
		if next.Sub(middle).Len() > reach {
			return point
		}
		point = next
	}
	return point
}

// fieldSlope estimates the field slope along an axis by symmetric sampling.
func (skin *fittedSurface) fieldSlope(point, axis maths.Vec) float64 {
	step := axis.Scale(fieldInset)
	a, _ := skin.fieldAt(point.Add(step))
	b, _ := skin.fieldAt(point.Sub(step))
	return (a - b) / (2 * fieldInset)
}

// Each original edge is split in both incident faces. Processing those
// edges in face order preserves winding and leaves no hanging vertices.
func splitFace(face voxelTriangle, splits map[surfaceEdge]int) ([4]voxelTriangle, int) {
	var pieces [4]voxelTriangle
	pieces[0] = face
	count := 1
	for i, a := range face.corners {
		b := face.corners[(i+1)%3]
		middle := splits[edgeOf(a, b)]
		if middle < 0 {
			continue
		}
		for j := range count {
			for k, start := range pieces[j].corners {
				if start != a || pieces[j].corners[(k+1)%3] != b {
					continue
				}
				other := pieces[j].corners[(k+2)%3]
				pieces[j].corners = [3]int{a, middle, other}
				pieces[count] = voxelTriangle{[3]int{middle, b, other}, face.paint}
				count++
				break
			}
		}
	}
	return pieces, count
}
