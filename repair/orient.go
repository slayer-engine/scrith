package repair

import (
	"fmt"

	"github.com/slayer-engine/scrith/mesh"
)

// OrientReport summarizes one half-edge orientation propagation pass.
type OrientReport struct {
	Components       int
	FlippedTriangles int
	ConflictingEdges int
	ConflictFraction float64
}

// edgeKey canonicalizes an undirected vertex pair.
type edgeKey struct{ a, b uint32 }

// makeEdgeKey orders vertex indices ascending.
func makeEdgeKey(u, v uint32) edgeKey {
	if u < v {
		return edgeKey{u, v}
	}
	return edgeKey{v, u}
}

// OrientShells propagates consistent winding across each edge-connected
// component and flips closed negative-volume components outward.
func OrientShells(raw *mesh.RawSurface) (*mesh.RawSurface, OrientReport, error) {
	return orientWith(raw, mesh.NewRawSurface)
}

// orientWith is OrientShells with an injectable raw-surface constructor.
func orientWith(raw *mesh.RawSurface, build rawSurfaceFn) (*mesh.RawSurface, OrientReport, error) {
	if raw == nil {
		return nil, OrientReport{}, fmt.Errorf("repair: raw surface is nil")
	}
	pts := raw.Positions()
	tris := raw.Triangles()
	comps := raw.Components()

	type edgeUse struct {
		tri int
		fwd bool
	}
	edgeMap := make(map[edgeKey][]edgeUse, len(tris)*3/2)
	for ti, t := range tris {
		for k := range 3 {
			u, v := t[k], t[(k+1)%3]
			edgeMap[makeEdgeKey(u, v)] = append(edgeMap[makeEdgeKey(u, v)], edgeUse{tri: ti, fwd: u < v})
		}
	}

	flipped := make([]bool, len(tris))
	visited := make([]bool, len(tris))
	manifoldEdges := 0
	conflicts := 0

	for _, comp := range comps {
		queue := []int{comp[0]}
		visited[comp[0]] = true
		for len(queue) > 0 {
			cur := queue[0]
			queue = queue[1:]
			t := tris[cur]
			for k := range 3 {
				u, v := t[k], t[(k+1)%3]
				ek := makeEdgeKey(u, v)
				uses := edgeMap[ek]
				if len(uses) != 2 {
					continue
				}
				var selfFwd bool
				var other edgeUse
				if uses[0].tri == cur {
					selfFwd, other = uses[0].fwd, uses[1]
				} else {
					selfFwd, other = uses[1].fwd, uses[0]
				}
				if flipped[cur] {
					selfFwd = !selfFwd
				}
				wantOtherFlip := other.fwd == selfFwd
				if !visited[other.tri] {
					visited[other.tri] = true
					flipped[other.tri] = wantOtherFlip
					queue = append(queue, other.tri)
				}
			}
		}
		// Check whether component is closed and compute its signed volume after orientation.
		closed := true
		var vol6 float64
		for _, ti := range comp {
			t := tris[ti]
			if flipped[ti] {
				t[1], t[2] = t[2], t[1]
			}
			a, b, c := pts[t[0]], pts[t[1]], pts[t[2]]
			vol6 += a.Dot(b.Cross(c))
			for k := range 3 {
				if len(edgeMap[makeEdgeKey(t[k], t[(k+1)%3])]) != 2 {
					closed = false
				}
			}
		}
		if closed && vol6 < 0 {
			for _, ti := range comp {
				flipped[ti] = !flipped[ti]
			}
		}
	}

	// Count remaining manifold edge conflicts after orientation.
	flipCount := 0
	for ti := range tris {
		if flipped[ti] {
			tris[ti][1], tris[ti][2] = tris[ti][2], tris[ti][1]
			flipCount++
		}
	}
	for _, uses := range edgeMap {
		if len(uses) != 2 {
			continue
		}
		manifoldEdges++
		f0, f1 := uses[0].fwd, uses[1].fwd
		if flipped[uses[0].tri] {
			f0 = !f0
		}
		if flipped[uses[1].tri] {
			f1 = !f1
		}
		if f0 == f1 {
			conflicts++
		}
	}
	var frac float64
	if manifoldEdges > 0 {
		frac = float64(conflicts) / float64(manifoldEdges)
	}
	rebuilt, err := build(pts, tris, mesh.RawSurfaceOptions{
		Normals:    raw.Normals(),
		Colours:    raw.Colours(),
		Confidence: raw.Confidence(),
		Inferred:   raw.Inferred(),
	})
	if err != nil {
		return nil, OrientReport{}, err
	}
	return rebuilt, OrientReport{
		Components:       len(comps),
		FlippedTriangles: flipCount,
		ConflictingEdges: conflicts,
		ConflictFraction: frac,
	}, nil
}

// orientationConflictFraction computes the fraction of 2-face edges whose
// incident triangles run the shared edge in the same direction on raw.
func orientationConflictFraction(raw *mesh.RawSurface) float64 {
	type rec struct{ count, fwd, rev int }
	edges := make(map[edgeKey]rec)
	for _, t := range raw.Triangles() {
		for k := range 3 {
			u, v := t[k], t[(k+1)%3]
			ek := makeEdgeKey(u, v)
			r := edges[ek]
			r.count++
			if u < v {
				r.fwd++
			} else {
				r.rev++
			}
			edges[ek] = r
		}
	}
	manifold, conflicts := 0, 0
	for _, r := range edges {
		if r.count == 2 {
			manifold++
			if r.fwd != 1 || r.rev != 1 {
				conflicts++
			}
		}
	}
	if manifold == 0 {
		return 0
	}
	return float64(conflicts) / float64(manifold)
}
