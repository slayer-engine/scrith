package mesh

import (
	"fmt"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// SolidShells represents a validated closed exterior solid together with zero
// or more validated enclosed void boundaries.
//
// Each void is stored as an outward-oriented closed *Mesh so every shell
// satisfies New independently. ToRawSurface emits void triangles with reversed
// winding so 3MF/STL exporters and raw print checks observe inward cavities.
type SolidShells struct {
	outer *Mesh
	voids []*Mesh
}

// NewSolidShells validates that outer is closed and that every void is closed
// and strictly contained inside outer without overlapping another void.
func NewSolidShells(outer *Mesh, voids ...*Mesh) (SolidShells, error) {
	if outer == nil || !outer.Closed() {
		return SolidShells{}, fmt.Errorf("%w: solid outer shell must be non-nil and closed", errMesh)
	}
	for i, v := range voids {
		if v == nil || !v.Closed() {
			return SolidShells{}, fmt.Errorf("%w: void shell %d must be non-nil and closed", errMesh, i)
		}
		if !boxContains(outer.Bounds(), v.Bounds()) {
			return SolidShells{}, fmt.Errorf("%w: void shell %d extends outside outer bounds", errMesh, i)
		}
		for _, pt := range v.points {
			if outer.Distance(pt) >= 0 {
				return SolidShells{}, fmt.Errorf("%w: void shell %d is not strictly inside outer shell", errMesh, i)
			}
		}
		for j := range i {
			other := voids[j]
			if other.Distance(v.points[0]) <= 0 || v.Distance(other.points[0]) <= 0 {
				return SolidShells{}, fmt.Errorf("%w: void shells %d and %d overlap", errMesh, j, i)
			}
		}
	}
	return SolidShells{outer: outer, voids: slices.Clone(voids)}, nil
}

// boxContains reports whether inner lies strictly within or on outer.
func boxContains(outer, inner maths.Box) bool {
	return inner.Min.X >= outer.Min.X && inner.Max.X <= outer.Max.X &&
		inner.Min.Y >= outer.Min.Y && inner.Max.Y <= outer.Max.Y &&
		inner.Min.Z >= outer.Min.Z && inner.Max.Z <= outer.Max.Z
}

// Outer returns the exterior closed shell.
func (s SolidShells) Outer() *Mesh { return s.outer }

// Voids returns a defensive copy of the enclosed void shells.
func (s SolidShells) Voids() []*Mesh { return slices.Clone(s.voids) }

// Bounds returns the exterior bounding box.
func (s SolidShells) Bounds() maths.Box {
	if s.outer == nil {
		return maths.Box{}
	}
	return s.outer.Bounds()
}

// NetVolume returns the outer signed volume minus the volume of all voids.
func (s SolidShells) NetVolume() float64 {
	if s.outer == nil {
		return 0
	}
	vol := meshSignedVolume(s.outer)
	for _, v := range s.voids {
		vol -= meshSignedVolume(v)
	}
	return vol
}

// meshSignedVolume computes the exact signed volume of a mesh.
func meshSignedVolume(m *Mesh) float64 {
	var sum float64
	for i := range m.faces {
		a, b, c := m.Corners(i)
		sum += a.Dot(b.Cross(c))
	}
	return sum / 6
}

// ToRawSurface packs outer and all inward-reversed voids into one RawSurface
// suitable for readback testing, manufacturing inspection, and 3MF/STL export.
func (s SolidShells) ToRawSurface() (*RawSurface, error) {
	if s.outer == nil {
		return nil, fmt.Errorf("%w: empty solid shells", errMesh)
	}
	totalPos := len(s.outer.points)
	totalTri := len(s.outer.faces)
	for _, v := range s.voids {
		totalPos += len(v.points)
		totalTri += len(v.faces)
	}
	positions := make([]maths.Vec, 0, totalPos)
	triangles := make([][3]uint32, 0, totalTri)
	appendShell := func(m *Mesh, flip bool) {
		base := uint32(len(positions))
		positions = append(positions, m.points...)
		for _, f := range m.faces {
			if flip {
				triangles = append(triangles, [3]uint32{base + uint32(f[0]), base + uint32(f[2]), base + uint32(f[1])})
			} else {
				triangles = append(triangles, [3]uint32{base + uint32(f[0]), base + uint32(f[1]), base + uint32(f[2])})
			}
		}
	}
	appendShell(s.outer, false)
	for _, v := range s.voids {
		appendShell(v, true)
	}
	return NewRawSurface(positions, triangles, RawSurfaceOptions{})
}
