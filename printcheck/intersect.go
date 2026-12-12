package printcheck

import (
	"math"
	"sort"

	"github.com/slayer-engine/scrith/maths"
)

// triBox stores an axis-aligned box for one triangle index.
type triBox struct {
	tri      int
	min, max maths.Vec
}

// bvhNode is one node in a compact binary AABB tree used to accelerate
// non-adjacent triangle-triangle intersection checks.
type bvhNode struct {
	min, max    maths.Vec
	left, right int // negative leaf: start = -left-1, count = right
}

// countSelfIntersections returns the count of non-adjacent triangle pairs
// (sharing zero vertex indices) that intersect in 3D.
func countSelfIntersections(pts []maths.Vec, tris [][3]uint32) int {
	boxes := make([]triBox, 0, len(tris))
	for i, t := range tris {
		a, b, c := pts[t[0]], pts[t[1]], pts[t[2]]
		if b.Sub(a).Cross(c.Sub(a)).Len() == 0 {
			continue
		}
		lo := maths.V(min(a.X, b.X, c.X), min(a.Y, b.Y, c.Y), min(a.Z, b.Z, c.Z))
		hi := maths.V(max(a.X, b.X, c.X), max(a.Y, b.Y, c.Y), max(a.Z, b.Z, c.Z))
		boxes = append(boxes, triBox{tri: i, min: lo, max: hi})
	}
	if len(boxes) < 2 {
		return 0
	}
	nodes := make([]bvhNode, 0, len(boxes))
	buildBVH(&nodes, boxes, 0, len(boxes))
	hits := 0
	for idx := range boxes {
		tb := boxes[idx]
		queryBVH(nodes, boxes, 0, tb, pts, tris, &hits)
	}
	return hits
}

// buildBVH constructs a median-split binary AABB tree over boxes[lo:hi].
func buildBVH(nodes *[]bvhNode, boxes []triBox, lo, hi int) int {
	cur := len(*nodes)
	bmin, bmax := boxes[lo].min, boxes[lo].max
	for i := lo + 1; i < hi; i++ {
		bmin = maths.V(min(bmin.X, boxes[i].min.X), min(bmin.Y, boxes[i].min.Y), min(bmin.Z, boxes[i].min.Z))
		bmax = maths.V(max(bmax.X, boxes[i].max.X), max(bmax.Y, boxes[i].max.Y), max(bmax.Z, boxes[i].max.Z))
	}
	if hi-lo <= 8 {
		*nodes = append(*nodes, bvhNode{min: bmin, max: bmax, left: -lo - 1, right: hi - lo})
		return cur
	}
	*nodes = append(*nodes, bvhNode{min: bmin, max: bmax})
	dx, dy, dz := bmax.X-bmin.X, bmax.Y-bmin.Y, bmax.Z-bmin.Z
	axis := 0
	if dy >= dx && dy >= dz {
		axis = 1
	} else if dz >= dx && dz >= dy {
		axis = 2
	}
	sort.Slice(boxes[lo:hi], func(i, j int) bool {
		return boxCenterAxis(boxes[lo+i], axis) < boxCenterAxis(boxes[lo+j], axis)
	})
	mid := (lo + hi) / 2
	left := buildBVH(nodes, boxes, lo, mid)
	right := buildBVH(nodes, boxes, mid, hi)
	(*nodes)[cur].left = left
	(*nodes)[cur].right = right
	return cur
}

// boxCenterAxis returns the box midpoint along axis 0, 1, or 2.
func boxCenterAxis(b triBox, axis int) float64 {
	switch axis {
	case 0:
		return b.min.X + b.max.X
	case 1:
		return b.min.Y + b.max.Y
	default:
		return b.min.Z + b.max.Z
	}
}

// boxesOverlap tests whether two AABBs overlap with a tiny epsilon slack.
func boxesOverlap(aMin, aMax, bMin, bMax maths.Vec) bool {
	const eps = 1e-12
	return aMin.X <= bMax.X+eps && aMax.X+eps >= bMin.X &&
		aMin.Y <= bMax.Y+eps && aMax.Y+eps >= bMin.Y &&
		aMin.Z <= bMax.Z+eps && aMax.Z+eps >= bMin.Z
}

// queryBVH counts non-adjacent triangle intersections where other.tri > target.tri.
func queryBVH(nodes []bvhNode, boxes []triBox, nodeIdx int, target triBox,
	pts []maths.Vec, tris [][3]uint32, hits *int,
) {
	nd := nodes[nodeIdx]
	if !boxesOverlap(target.min, target.max, nd.min, nd.max) {
		return
	}
	if nd.left < 0 {
		start := -nd.left - 1
		end := start + nd.right
		ti := tris[target.tri]
		for k := start; k < end; k++ {
			other := boxes[k]
			if other.tri <= target.tri {
				continue
			}
			if !boxesOverlap(target.min, target.max, other.min, other.max) {
				continue
			}
			tj := tris[other.tri]
			if shareVertex(ti, tj) {
				continue
			}
			if trianglesIntersect(
				pts[ti[0]], pts[ti[1]], pts[ti[2]],
				pts[tj[0]], pts[tj[1]], pts[tj[2]],
			) {
				*hits++
			}
		}
		return
	}
	queryBVH(nodes, boxes, nd.left, target, pts, tris, hits)
	queryBVH(nodes, boxes, nd.right, target, pts, tris, hits)
}

// shareVertex reports whether two triangles reference any common vertex index.
func shareVertex(a, b [3]uint32) bool {
	for _, u := range a {
		for _, v := range b {
			if u == v {
				return true
			}
		}
	}
	return false
}

// trianglesIntersect tests whether two non-adjacent 3D triangles intersect,
// handling both transverse (Möller 1997 plane-straddle + Möller-Trumbore edge
// segment piercing) and coplanar 2D overlap cases.
func trianglesIntersect(a0, a1, a2, b0, b1, b2 maths.Vec) bool {
	na := a1.Sub(a0).Cross(a2.Sub(a0))
	nb := b1.Sub(b0).Cross(b2.Sub(b0))
	const eps = 1e-12 // picked float64 coplanarity tolerance
	da := [3]float64{b0.Sub(a0).Dot(na), b1.Sub(a0).Dot(na), b2.Sub(a0).Dot(na)}
	if allSameStrictSign(da, eps) {
		return false
	}
	db := [3]float64{a0.Sub(b0).Dot(nb), a1.Sub(b0).Dot(nb), a2.Sub(b0).Dot(nb)}
	if allSameStrictSign(db, eps) {
		return false
	}
	if math.Abs(da[0]) <= eps && math.Abs(da[1]) <= eps && math.Abs(da[2]) <= eps {
		return coplanarTrianglesIntersect(a0, a1, a2, b0, b1, b2, na)
	}
	if edgesHitTriangle(a0, a1, a2, b0, b1, b2) {
		return true
	}
	return edgesHitTriangle(b0, b1, b2, a0, a1, a2)
}

// allSameStrictSign reports whether all three values are strictly > eps or all < -eps.
func allSameStrictSign(d [3]float64, eps float64) bool {
	return (d[0] > eps && d[1] > eps && d[2] > eps) ||
		(d[0] < -eps && d[1] < -eps && d[2] < -eps)
}

// edgesHitTriangle checks whether any edge segment of (p0,p1,p2) pierces triangle (q0,q1,q2).
func edgesHitTriangle(p0, p1, p2, q0, q1, q2 maths.Vec) bool {
	edges := [3][2]maths.Vec{{p0, p1}, {p1, p2}, {p2, p0}}
	for _, e := range edges {
		if segmentIntersectsTriangle(e[0], e[1], q0, q1, q2) {
			return true
		}
	}
	return false
}

// segmentIntersectsTriangle tests whether closed segment [s0, s1] hits triangle (t0, t1, t2).
func segmentIntersectsTriangle(s0, s1, t0, t1, t2 maths.Vec) bool {
	dir := s1.Sub(s0)
	e1, e2 := t1.Sub(t0), t2.Sub(t0)
	pvec := dir.Cross(e2)
	det := e1.Dot(pvec)
	const eps = 1e-12
	if math.Abs(det) < eps {
		return false
	}
	inv := 1 / det
	tvec := s0.Sub(t0)
	u := tvec.Dot(pvec) * inv
	if u < -eps || u > 1+eps {
		return false
	}
	qvec := tvec.Cross(e1)
	v := dir.Dot(qvec) * inv
	if v < -eps || u+v > 1+eps {
		return false
	}
	t := e2.Dot(qvec) * inv
	return t >= -eps && t <= 1+eps
}

// coplanarTrianglesIntersect projects coplanar triangles onto the dominant plane
// of normal n and checks 2D edge intersections or containment.
func coplanarTrianglesIntersect(a0, a1, a2, b0, b1, b2, n maths.Vec) bool {
	proj := project2D(n)
	pa := [3][2]float64{proj(a0), proj(a1), proj(a2)}
	pb := [3][2]float64{proj(b0), proj(b1), proj(b2)}
	for i := range 3 {
		for j := range 3 {
			if segs2DIntersect(pa[i], pa[(i+1)%3], pb[j], pb[(j+1)%3]) {
				return true
			}
		}
	}
	return pointInTri2D(pa[0], pb[0], pb[1], pb[2]) || pointInTri2D(pb[0], pa[0], pa[1], pa[2])
}

// project2D picks the coordinate pair orthogonal to the largest component of n.
func project2D(n maths.Vec) func(maths.Vec) [2]float64 {
	ax, ay, az := math.Abs(n.X), math.Abs(n.Y), math.Abs(n.Z)
	if ax >= ay && ax >= az {
		return func(v maths.Vec) [2]float64 { return [2]float64{v.Y, v.Z} }
	}
	if ay >= ax && ay >= az {
		return func(v maths.Vec) [2]float64 { return [2]float64{v.X, v.Z} }
	}
	return func(v maths.Vec) [2]float64 { return [2]float64{v.X, v.Y} }
}

// cross2D computes the 2D signed cross product (b-a) x (c-a).
func cross2D(a, b, c [2]float64) float64 {
	return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0])
}

// segs2DIntersect tests whether two 2D closed segments properly intersect.
func segs2DIntersect(a, b, c, d [2]float64) bool {
	d1, d2 := cross2D(a, b, c), cross2D(a, b, d)
	d3, d4 := cross2D(c, d, a), cross2D(c, d, b)
	return ((d1 > 0 && d2 < 0) || (d1 < 0 && d2 > 0)) &&
		((d3 > 0 && d4 < 0) || (d3 < 0 && d4 > 0))
}

// pointInTri2D reports whether p lies inside or on triangle (a, b, c).
func pointInTri2D(p, a, b, c [2]float64) bool {
	c1 := cross2D(a, b, p)
	c2 := cross2D(b, c, p)
	c3 := cross2D(c, a, p)
	return (c1 >= 0 && c2 >= 0 && c3 >= 0) || (c1 <= 0 && c2 <= 0 && c3 <= 0)
}
