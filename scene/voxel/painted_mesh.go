package voxel

import (
	"slices"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// PaintedMesh holds a contoured surface mesh together with its per-face voxel
// paint indices and palette without splitting shared edges across paints.
//
// Keeping paints on one surface does not guarantee a single connected shell;
// callers should inspect topology with scrith/printcheck or mesh.New.
type PaintedMesh struct {
	surface *mesh.RawSurface
	paints  []Voxel
	palette [256]maths.Light
}

// Surface returns the immutable contoured raw triangle surface in grid-local
// world units.
func (p PaintedMesh) Surface() *mesh.RawSurface { return p.surface }

// FacePaints returns a defensive copy of the per-triangle paint indices,
// aligned one-to-one with Surface().Triangles().
func (p PaintedMesh) FacePaints() []Voxel { return slices.Clone(p.paints) }

// Palette returns a copy of the grid palette mapping Voxel indices to linear
// light colours.
func (p PaintedMesh) Palette() [256]maths.Light { return p.palette }

// FieldSurfacePainted contours field into one unsplit surface mesh with
// per-face paint indices, stopping before dividePaint so shared edges across
// paint transitions remain intact.
func (g *Grid) FieldSurfacePainted(field SurfaceField, finish FieldFinish) (PaintedMesh, error) {
	return g.fieldSurfacePainted(field, finish, mesh.NewRawSurface)
}

// fieldSurfacePainted is FieldSurfacePainted with an injectable raw-surface
// constructor for refusal testing.
func (g *Grid) fieldSurfacePainted(field SurfaceField, finish FieldFinish,
	build func([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error),
) (PaintedMesh, error) {
	skin, err := g.prepareFieldSurface(field, finish)
	if err != nil {
		return PaintedMesh{}, err
	}
	count := skin.valence()
	if finish.Smooth != nil {
		if err := skin.customSmooth(count, finish.Smooth); err != nil {
			return PaintedMesh{}, err
		}
	}
	normals := skin.normals(count)
	origin := skin.grid.centre(0, 0, 0)
	positions := make([]maths.Vec, len(skin.points))
	for i, point := range skin.points {
		positions[i] = origin.Add(point.Scale(skin.grid.size))
	}
	triangles := make([][3]uint32, len(skin.faces))
	paints := make([]Voxel, len(skin.faces))
	for i, face := range skin.faces {
		triangles[i] = [3]uint32{
			uint32(face.corners[0]),
			uint32(face.corners[1]),
			uint32(face.corners[2]),
		}
		paints[i] = face.paint
	}
	raw, err := build(positions, triangles, mesh.RawSurfaceOptions{
		Normals: normals,
	})
	if err != nil {
		return PaintedMesh{}, err
	}
	return PaintedMesh{
		surface: raw,
		paints:  paints,
		palette: g.Palette,
	}, nil
}
