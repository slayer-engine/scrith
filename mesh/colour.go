package mesh

import (
	"fmt"
	"math"
	"slices"
)

// ColourSpace identifies the chromaticity and transfer function of vertex
// colour samples.
type ColourSpace uint8

const (
	// ColourUnspecified is the zero value and is refused whenever vertex
	// colours are constructed.
	ColourUnspecified ColourSpace = iota
	// ColourSRGB denotes non-linear sRGB values in [0, 1].
	ColourSRGB
	// ColourLinearSRGB denotes linear-light sRGB values in [0, 1].
	ColourLinearSRGB
)

// String names the colour space.
func (s ColourSpace) String() string {
	switch s {
	case ColourSRGB:
		return "srgb"
	case ColourLinearSRGB:
		return "linear-srgb"
	default:
		return "unspecified"
	}
}

// ColourSemantics states whether RGB values represent observed radiance from a
// capture or authored surface reflectance.
type ColourSemantics uint8

const (
	// ColourObservedRadiance marks captured RGB carrying scene illumination
	// and shadows; consumers must not treat it as diffuse albedo.
	ColourObservedRadiance ColourSemantics = iota
	// ColourAuthoredAlbedo marks authored reflectance values.
	ColourAuthoredAlbedo
)

// String names the colour semantics.
func (s ColourSemantics) String() string {
	switch s {
	case ColourObservedRadiance:
		return "observed-radiance"
	case ColourAuthoredAlbedo:
		return "authored-albedo"
	default:
		return "unknown"
	}
}

// VertexColour is an immutable per-vertex RGB attribute stream with explicit
// colour space and semantics.
type VertexColour struct {
	space     ColourSpace
	semantics ColourSemantics
	rgb       [][3]float32
}

// NewVertexColour validates and copies a per-vertex RGB stream. Every channel
// must be finite and within [0, 1], and space must be explicitly declared.
func NewVertexColour(space ColourSpace, semantics ColourSemantics,
	rgb [][3]float32,
) (*VertexColour, error) {
	if space != ColourSRGB && space != ColourLinearSRGB {
		return nil, fmt.Errorf("%w: vertex colour requires an explicit colour space", errMesh)
	}
	if semantics != ColourObservedRadiance && semantics != ColourAuthoredAlbedo {
		return nil, fmt.Errorf("%w: unknown vertex colour semantics %d", errMesh, semantics)
	}
	if len(rgb) == 0 {
		return nil, fmt.Errorf("%w: vertex colour stream is empty", errMesh)
	}
	for i, sample := range rgb {
		for ch, v := range sample {
			fv := float64(v)
			if math.IsNaN(fv) || math.IsInf(fv, 0) || fv < 0 || fv > 1 {
				return nil, fmt.Errorf("%w: vertex colour %d channel %d out of [0,1]",
					errMesh, i, ch)
			}
		}
	}
	return &VertexColour{
		space:     space,
		semantics: semantics,
		rgb:       slices.Clone(rgb),
	}, nil
}

// Space returns the colour space and transfer function of the stream.
func (c *VertexColour) Space() ColourSpace {
	if c == nil {
		return ColourUnspecified
	}
	return c.space
}

// Semantics returns whether samples are observed radiance or authored albedo.
func (c *VertexColour) Semantics() ColourSemantics {
	if c == nil {
		return ColourObservedRadiance
	}
	return c.semantics
}

// Len returns the number of vertex colour samples.
func (c *VertexColour) Len() int {
	if c == nil {
		return 0
	}
	return len(c.rgb)
}

// At returns the RGB sample at vertex index i.
func (c *VertexColour) At(i int) [3]float32 { return c.rgb[i] }

// RGB returns a defensive copy of all per-vertex RGB samples.
func (c *VertexColour) RGB() [][3]float32 {
	if c == nil {
		return nil
	}
	return slices.Clone(c.rgb)
}

// Colours returns the optional immutable per-vertex colour stream attached to
// the mesh, or nil when none was supplied.
func (made *Mesh) Colours() *VertexColour {
	if made == nil {
		return nil
	}
	return made.colours
}

// WithColours returns a copy of the mesh carrying the validated per-vertex
// colour stream. The original mesh is unchanged.
func (made *Mesh) WithColours(c *VertexColour) (*Mesh, error) {
	if made == nil {
		return nil, fmt.Errorf("%w: nil mesh cannot carry colours", errMesh)
	}
	if c == nil {
		return nil, fmt.Errorf("%w: vertex colour stream is nil", errMesh)
	}
	if c.Len() != len(made.points) {
		return nil, fmt.Errorf("%w: %d vertex colours for %d corners",
			errMesh, c.Len(), len(made.points))
	}
	copied := &Mesh{
		fibres:  made.fibres,
		colours: c,
		rest:    slices.Clone(made.rest),
		points:  slices.Clone(made.points),
		faces:   slices.Clone(made.faces),
		normals: slices.Clone(made.normals),
		smooth:  made.smooth,
		closed:  made.closed,
		welds:   made.origin().welds,
		box:     made.box,
	}
	return copied, nil
}
