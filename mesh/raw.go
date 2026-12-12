package mesh

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// RawSurfaceOptions supplies optional per-vertex and per-triangle attributes
// when constructing a bounded RawSurface.
type RawSurfaceOptions struct {
	Normals    []maths.Vec
	Colours    *VertexColour
	Confidence []float32
	Inferred   []uint8
}

// RawSurface is a bounded, immutable triangle soup validated for structural
// safety (finite coordinates, valid indices, bounded counts, consistent
// attribute lengths) before strict manifold/closure validation in New.
//
// Explicit topology defects such as open boundaries, non-manifold edges,
// inconsistent winding, inward-facing shells, pinch vertices, and zero-area
// faces are preserved so repair and printcheck can inspect or fix them.
type RawSurface struct {
	positions  []maths.Vec
	triangles  [][3]uint32
	normals    []maths.Vec
	colours    *VertexColour
	confidence []float32
	inferred   []uint8
	box        maths.Box
	degenerate int
	treeOnce   sync.Once
	bvh        tree
	faces      []face
}

// NewRawSurface validates structural safety and returns an immutable RawSurface.
func NewRawSurface(positions []maths.Vec, triangles [][3]uint32,
	opts RawSurfaceOptions,
) (*RawSurface, error) {
	return newRawSurface(mostCorners, positions, triangles, opts)
}

// newRawSurface constructs a RawSurface with an explicit vertex cap for testing.
func newRawSurface(most int64, positions []maths.Vec, triangles [][3]uint32,
	opts RawSurfaceOptions,
) (*RawSurface, error) {
	if err := fits(len(positions), most); err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		return nil, fmt.Errorf("%w: raw surface has no positions", errMesh)
	}
	if len(triangles) == 0 {
		return nil, errNoFaces
	}
	for i, p := range positions {
		if !finite(p) {
			return nil, fmt.Errorf("%w: raw position %d is not finite", errNotPoint, i)
		}
	}
	if err := validateRawAttrs(len(positions), len(triangles), opts); err != nil {
		return nil, err
	}
	nPos := uint64(len(positions))
	degen := 0
	faces := make([]face, len(triangles))
	around := emptySpan()
	for i, tri := range triangles {
		for k, idx := range tri {
			if uint64(idx) >= nPos {
				return nil, fmt.Errorf("%w: triangle %d corner %d names %d of %d",
					errNoCorner, i, k, idx, len(positions))
			}
		}
		f := face{int32(tri[0]), int32(tri[1]), int32(tri[2])}
		faces[i] = f
		around = around.joined(spanOf(positions, f))
		a, b, c := positions[tri[0]], positions[tri[1]], positions[tri[2]]
		if !somewhere(b.Sub(a).Cross(c.Sub(a))) {
			degen++
		}
	}
	return &RawSurface{
		positions:  slices.Clone(positions),
		triangles:  slices.Clone(triangles),
		normals:    cloneOptionalNormals(opts.Normals),
		colours:    opts.Colours,
		confidence: slices.Clone(opts.Confidence),
		inferred:   slices.Clone(opts.Inferred),
		box:        maths.NewBox(vectorOf(around.low), vectorOf(around.high)),
		degenerate: degen,
		faces:      faces,
	}, nil
}

// validateRawAttrs checks optional per-vertex and per-triangle attributes.
func validateRawAttrs(nPos, nTri int, opts RawSurfaceOptions) error {
	if opts.Normals != nil {
		if len(opts.Normals) != nPos {
			return fmt.Errorf("%w: %d normals for %d positions",
				errNormalCount, len(opts.Normals), nPos)
		}
		for i, n := range opts.Normals {
			if !finite(n) {
				return fmt.Errorf("%w: raw normal %d is not finite", errNormalNowhere, i)
			}
		}
	}
	if opts.Colours != nil && opts.Colours.Len() != nPos {
		return fmt.Errorf("%w: %d vertex colours for %d positions",
			errMesh, opts.Colours.Len(), nPos)
	}
	if opts.Confidence != nil {
		if len(opts.Confidence) != nPos {
			return fmt.Errorf("%w: %d confidence values for %d positions",
				errMesh, len(opts.Confidence), nPos)
		}
		for i, v := range opts.Confidence {
			fv := float64(v)
			if math.IsNaN(fv) || math.IsInf(fv, 0) || fv < 0 || fv > 1 {
				return fmt.Errorf("%w: confidence %d out of [0,1]", errMesh, i)
			}
		}
	}
	if opts.Inferred != nil {
		if len(opts.Inferred) != nTri {
			return fmt.Errorf("%w: %d inferred flags for %d triangles",
				errMesh, len(opts.Inferred), nTri)
		}
		for i, flag := range opts.Inferred {
			if flag > 1 {
				return fmt.Errorf("%w: inferred flag %d has invalid value %d",
					errMesh, i, flag)
			}
		}
	}
	return nil
}

// cloneOptionalNormals clones normals and unitizes non-zero entries.
func cloneOptionalNormals(normals []maths.Vec) []maths.Vec {
	if normals == nil {
		return nil
	}
	return units(normals)
}

// PositionCount returns the number of vertex positions.
func (r *RawSurface) PositionCount() int { return len(r.positions) }

// TriangleCount returns the number of triangles.
func (r *RawSurface) TriangleCount() int { return len(r.triangles) }

// Positions returns a defensive copy of all vertex positions.
func (r *RawSurface) Positions() []maths.Vec { return slices.Clone(r.positions) }

// Triangles returns a defensive copy of all triangle vertex indices.
func (r *RawSurface) Triangles() [][3]uint32 { return slices.Clone(r.triangles) }

// Normals returns a defensive copy of optional vertex normals, or nil.
func (r *RawSurface) Normals() []maths.Vec { return slices.Clone(r.normals) }

// Colours returns the optional immutable per-vertex colour stream, or nil.
func (r *RawSurface) Colours() *VertexColour { return r.colours }

// Confidence returns a defensive copy of optional per-vertex confidence values, or nil.
func (r *RawSurface) Confidence() []float32 { return slices.Clone(r.confidence) }

// Inferred returns a defensive copy of optional per-triangle inferred tags (0=observed, 1=inferred), or nil.
func (r *RawSurface) Inferred() []uint8 { return slices.Clone(r.inferred) }

// Bounds returns the axis-aligned box enclosing all referenced vertices.
func (r *RawSurface) Bounds() maths.Box { return r.box }

// DegenerateTriangles returns the count of zero-area triangles present in the raw soup.
func (r *RawSurface) DegenerateTriangles() int { return r.degenerate }

// ensureTree lazily builds a BVH over all triangles for thread-safe spatial queries.
func (r *RawSurface) ensureTree() {
	r.treeOnce.Do(func() {
		r.bvh = grown(r.positions, r.faces)
	})
}

// rawEdge is an undirected vertex pair identifying a mesh edge.
type rawEdge struct {
	a, b uint32
}

// makeRawEdge canonicalizes an undirected vertex pair.
func makeRawEdge(u, v uint32) rawEdge {
	if u < v {
		return rawEdge{u, v}
	}
	return rawEdge{v, u}
}

// Components partitions triangle indices into edge-connected components,
// returned in deterministic ascending order of first triangle index.
func (r *RawSurface) Components() [][]int {
	edgeTris := make(map[rawEdge][]int, len(r.triangles)*3/2)
	for ti, tri := range r.triangles {
		for k := range 3 {
			e := makeRawEdge(tri[k], tri[(k+1)%3])
			edgeTris[e] = append(edgeTris[e], ti)
		}
	}
	visited := make([]bool, len(r.triangles))
	var comps [][]int
	queue := make([]int, 0, 64)
	for start := range r.triangles {
		if visited[start] {
			continue
		}
		visited[start] = true
		queue = append(queue[:0], start)
		var comp []int
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			comp = append(comp, cur)
			tri := r.triangles[cur]
			for k := range 3 {
				for _, nb := range edgeTris[makeRawEdge(tri[k], tri[(k+1)%3])] {
					if !visited[nb] {
						visited[nb] = true
						queue = append(queue, nb)
					}
				}
			}
		}
		sort.Ints(comp)
		comps = append(comps, comp)
	}
	return comps
}

// BoundaryLoops extracts ordered chains of boundary vertices from undirected
// edges with incidence count 1. Closed loops end at their starting vertex.
func (r *RawSurface) BoundaryLoops() [][]uint32 {
	type dirEdge struct {
		u, v uint32
	}
	counts := make(map[rawEdge]int, len(r.triangles)*3/2)
	dirs := make(map[rawEdge]dirEdge, len(r.triangles)*3/2)
	for _, tri := range r.triangles {
		for k := range 3 {
			u, v := tri[k], tri[(k+1)%3]
			e := makeRawEdge(u, v)
			counts[e]++
			dirs[e] = dirEdge{u, v}
		}
	}
	outgoing := make(map[uint32][]uint32)
	for e, c := range counts {
		if c == 1 {
			d := dirs[e]
			outgoing[d.u] = append(outgoing[d.u], d.v)
		}
	}
	starts := make([]uint32, 0, len(outgoing))
	for u := range outgoing {
		sort.Slice(outgoing[u], func(i, j int) bool { return outgoing[u][i] < outgoing[u][j] })
		starts = append(starts, u)
	}
	sort.Slice(starts, func(i, j int) bool { return starts[i] < starts[j] })
	used := make(map[dirEdge]bool)
	var loops [][]uint32
	for _, start := range starts {
		for _, next := range outgoing[start] {
			firstEdge := dirEdge{start, next}
			if used[firstEdge] {
				continue
			}
			used[firstEdge] = true
			loop := []uint32{start, next}
			cur := next
			for cur != start {
				progressed := false
				for _, cand := range outgoing[cur] {
					de := dirEdge{cur, cand}
					if !used[de] {
						used[de] = true
						loop = append(loop, cand)
						cur = cand
						progressed = true
						break
					}
				}
				if !progressed {
					break
				}
			}
			loops = append(loops, loop)
		}
	}
	return loops
}

// NearestPoint returns the closest point on any non-degenerate triangle of the
// raw surface, its triangle index, and Euclidean distance. If p is non-finite
// or every triangle is degenerate, tri is -1 and dist is +Inf.
func (r *RawSurface) NearestPoint(p maths.Vec) (point maths.Vec, tri int, dist float64) {
	if !finite(p) {
		return maths.Vec{}, noFace, math.Inf(plusInfinity)
	}
	r.ensureTree()
	at := parts(p)
	best := found{face: noFace, squared: math.Inf(plusInfinity)}
	var stack [deepest + pushed]waiting
	stack[0] = waiting{node: 0, enter: awayFrom(&r.bvh.nodes[0], at)}
	for top := 1; top > 0; {
		top--
		next := stack[top]
		if next.enter > best.squared {
			continue
		}
		nd := &r.bvh.nodes[next.node]
		if nd.count > 0 {
			for _, i := range r.bvh.run(nd) {
				t := r.triangles[i]
				a, b, c := r.positions[t[0]], r.positions[t[1]], r.positions[t[2]]
				if !somewhere(b.Sub(a).Cross(c.Sub(a))) {
					continue
				}
				on := closestOnCorners(a, b, c, p)
				pt := a.Scale(on[0]).Add(b.Scale(on[1])).Add(c.Scale(on[2]))
				gap := pt.Sub(p)
				sq := gap.Dot(gap)
				if best.beaten(sq, i) {
					best = found{face: i, weights: on, squared: sq}
				}
			}
			continue
		}
		top = closer(r.bvh.nodes, nd.first, at, &stack, top)
	}
	if best.face < 0 {
		return maths.Vec{}, noFace, math.Inf(plusInfinity)
	}
	t := r.triangles[best.face]
	a, b, c := r.positions[t[0]], r.positions[t[1]], r.positions[t[2]]
	pt := a.Scale(best.weights[0]).Add(b.Scale(best.weights[1])).Add(c.Scale(best.weights[2]))
	return pt, best.face, math.Sqrt(best.squared)
}

// closestOnCorners finds the barycentric weights of the point on triangle (a, b, c)
// nearest to p, using the Voronoi region partition from Ericson (2005),
// Real-Time Collision Detection, section 5.1.5.
func closestOnCorners(a, b, c, p maths.Vec) weights {
	ab, ac, ap := b.Sub(a), c.Sub(a), p.Sub(a)
	d1, d2 := ab.Dot(ap), ac.Dot(ap)
	if d1 <= 0 && d2 <= 0 {
		return weights{1, 0, 0}
	}
	bp := p.Sub(b)
	d3, d4 := ab.Dot(bp), ac.Dot(bp)
	if d3 >= 0 && d4 <= d3 {
		return weights{0, 1, 0}
	}
	if vc := d1*d4 - d3*d2; vc <= 0 && d1 >= 0 && d3 <= 0 {
		v := d1 / (d1 - d3)
		return weights{1 - v, v, 0}
	}
	cp := p.Sub(c)
	d5, d6 := ab.Dot(cp), ac.Dot(cp)
	if d6 >= 0 && d5 <= d6 {
		return weights{0, 0, 1}
	}
	if vb := d5*d2 - d1*d6; vb <= 0 && d2 >= 0 && d6 <= 0 {
		w := d2 / (d2 - d6)
		return weights{1 - w, 0, w}
	}
	if va := d3*d6 - d5*d4; va <= 0 && (d4-d3) >= 0 && (d5-d6) >= 0 {
		w := (d4 - d3) / ((d4 - d3) + (d5 - d6))
		return weights{0, 1 - w, w}
	}
	denom := 1 / (d1*d4 - d3*d2 + d5*d2 - d1*d6 + d3*d6 - d5*d4)
	v := (d5*d2 - d1*d6) * denom
	w := (d1*d4 - d3*d2) * denom
	return weights{1 - v - w, v, w}
}

// WindingNumber evaluates the Generalized Winding Number at p (Jacobson et al.
// 2013, using Van Oosterom & Strackee's exact solid angle formula). Zero-area
// triangles are skipped and counted in skipped. For a non-finite p it returns
// (0, len(triangles)).
func (r *RawSurface) WindingNumber(p maths.Vec) (winding float64, skipped int) {
	if !finite(p) {
		return 0, len(r.triangles)
	}
	var sum float64
	for _, tri := range r.triangles {
		a, b, c := r.positions[tri[0]], r.positions[tri[1]], r.positions[tri[2]]
		if !somewhere(b.Sub(a).Cross(c.Sub(a))) {
			skipped++
			continue
		}
		oa, ob, oc := a.Sub(p), b.Sub(p), c.Sub(p)
		la, lb, lc := oa.Len(), ob.Len(), oc.Len()
		above := oa.Dot(ob.Cross(oc))
		below := la*lb*lc + oa.Dot(ob)*lc + oa.Dot(oc)*lb + ob.Dot(oc)*la
		sum += pair * math.Atan2(above, below)
	}
	return sum / (4 * math.Pi), skipped
}

// HitRay returns the nearest non-degenerate triangle intersection along ray in
// [near, far], using the lazy BVH. Returns (-1, 0, false) on miss or invalid ray.
func (r *RawSurface) HitRay(ray maths.Ray, near, far float64) (tri int, along float64, hit bool) {
	if !finite(ray.At) || !somewhere(ray.Dir) || !(near >= 0) || !(far >= near) {
		return noFace, 0, false
	}
	r.ensureTree()
	look := aimed(ray)
	best := Met{along: far, face: noFace}
	var stack [deepest + pushed]waiting
	if enter, ok := look.enters(&r.bvh.nodes[0], near, best.along); ok {
		stack[0] = waiting{node: 0, enter: enter}
	} else {
		return noFace, 0, false
	}
	for top := 1; top > 0; {
		top--
		next := stack[top]
		if next.enter > best.along {
			continue
		}
		nd := &r.bvh.nodes[next.node]
		if nd.count > 0 {
			for _, i := range r.bvh.run(nd) {
				t := r.triangles[i]
				a, b, c := r.positions[t[0]], r.positions[t[1]], r.positions[t[2]]
				if d, ok := rayTriangle(ray, a, b, c, near, best.along); ok && best.beaten(d, i) {
					best = Met{along: d, face: i}
				}
			}
			continue
		}
		top = look.descend(r.bvh.nodes, nd.first, near, best.along, &stack, top)
	}
	if best.face < 0 {
		return noFace, 0, false
	}
	return best.face, best.along, true
}

// rayTriangle performs Möller-Trumbore (1997) ray-triangle intersection
// against (a, b, c). Parallel determinant (1e-15) and barycentric slack
// (1e-12) tolerances are picked for float64 stability.
func rayTriangle(ray maths.Ray, a, b, c maths.Vec, near, far float64) (float64, bool) {
	e1, e2 := b.Sub(a), c.Sub(a)
	pvec := ray.Dir.Cross(e2)
	det := e1.Dot(pvec)
	if math.Abs(det) < 1e-15 {
		return 0, false
	}
	invDet := 1 / det
	tvec := ray.At.Sub(a)
	u := tvec.Dot(pvec) * invDet
	if u < -1e-12 || u > 1+1e-12 {
		return 0, false
	}
	qvec := tvec.Cross(e1)
	v := ray.Dir.Dot(qvec) * invDet
	if v < -1e-12 || u+v > 1+1e-12 {
		return 0, false
	}
	t := e2.Dot(qvec) * invDet
	if t < near || t > far {
		return 0, false
	}
	return t, true
}

// ToMesh attempts strict canonical validation through New, attaching any
// per-vertex colour stream on success.
func (r *RawSurface) ToMesh(smooth bool) (*Mesh, error) {
	faces := make([][triangleCorners]int, len(r.triangles))
	for i, tri := range r.triangles {
		faces[i] = [triangleCorners]int{int(tri[0]), int(tri[1]), int(tri[2])}
	}
	built, err := New(r.positions, faces, r.normals, smooth)
	if err != nil {
		return nil, err
	}
	if r.colours != nil {
		built.colours = r.colours
	}
	return built, nil
}
