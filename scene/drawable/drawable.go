// Package drawable says whether the graphics card can draw a thing, and
// what is in the way where it can't. It needs no card and no cgo: it asks
// only what a thing says of itself, so whoever makes a thing can ask as it
// is made, and whoever packs a scene for the card asks the same list.
//
// What depends on a whole scene, as lamps, fields and face counts do, is
// not asked here.
package drawable

import (
	"fmt"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/globe"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// ForwardSheet is a finish that says how a sheet throws light on forward:
// the share of what passes that does, and how wide it spreads, in radians.
// The card knows one by this method, whatever its type, and draws it.
type ForwardSheet interface {
	texture.Finish
	ForwardSheet() (share, width float64)
}

// ReliefNumbers is how many numbers a relief is to the card: four each for
// pores, furrows and a weave, and one over nought where there is any.
const ReliefNumbers = 13

// KernelRelief is a finish whose pores, fine lines or weave the card can work
// out by itself, from its numbers. The card knows one by this method, whatever
// its type, and draws it.
type KernelRelief interface {
	texture.Finish
	KernelRelief() [ReliefNumbers]float64
}

// Refusal is why the card can't draw a thing.
type Refusal struct {
	// Material is the name of the thing's material, or nothing.
	Material string
	// Reason is what the card can't draw, then in brackets what to do.
	Reason string
}

// Error names the material, where it has a name, and gives the reason.
func (refused *Refusal) Error() string {
	if refused.Material == "" {
		return refused.Reason
	}
	return fmt.Sprintf("%q: %s", refused.Material, refused.Reason)
}

// Checker asks about many things and looks at each material and each mesh
// group once, however many things wear it. Its zero value is ready. It
// remembers by pointer, so don't change what it has seen, and it is not for
// use by two goroutines at once.
type Checker struct {
	materials map[*thing.Material]string
	groups    map[*shape.MeshGroup]string
}

// Check is nil where the card can draw the thing, and a *Refusal where it
// can't. A hidden thing is not drawn, and so is never refused.
func (checker *Checker) Check(placed *thing.Thing) error {
	if placed.Hidden() {
		return nil
	}
	reason := checker.material(placed.Material)
	if reason == "" {
		reason = paneShape(placed)
	}
	if reason == "" {
		reason = coveredPose(placed)
	}
	if reason == "" {
		reason = checker.shape(placed.Shape)
	}
	if reason == "" {
		return nil
	}
	refused := &Refusal{Reason: reason}
	if placed.Material != nil {
		refused.Material = placed.Material.Name
	}
	return refused
}

// Check is Checker.Check for one thing alone.
func Check(placed *thing.Thing) error {
	var checker Checker
	return checker.Check(placed)
}

// material is why the card can't draw a material, or nothing, from memory
// where it has been looked at.
func (checker *Checker) material(made *thing.Material) string {
	if made == nil {
		return ""
	}
	reason, seen := checker.materials[made]
	if !seen {
		reason = materialReason(made)
		if checker.materials == nil {
			checker.materials = map[*thing.Material]string{}
		}
		checker.materials[made] = reason
	}
	return reason
}

// materialReason is why the card can't draw a material, or nothing.
func materialReason(made *thing.Material) string {
	_, covered := made.Texture.(texture.Cover)
	_, coverRelief := made.Finish.(texture.Cover)
	_, forward := made.Finish.(ForwardSheet)
	_, relief := made.Finish.(KernelRelief)
	foam := made.WakeFoam
	switch {
	case made.IndependentEmission:
		return "independent surface emission is CPU-only (leave " +
			"IndependentEmission off: Glow alone is drawn)"
	case made.Fibre != nil:
		return "CPU-only fibre scattering (take Fibre away, and give " +
			"the material a Colour and a Satin)"
	case made.Finish != nil && !(covered && coverRelief) && !forward && !relief:
		return "CPU-only procedural surface finish (take Finish away: " +
			"say its satin in Satin and its marks in Texture)"
	case made.Bumps != 0:
		return "CPU-only rough mirror (leave Bumps at nought, and spread " +
			"the highlight with Satin)"
	case covered && made.Shine != nil:
		return "simultaneous ground cover and textured emission (take " +
			"Shine away, or paint with a texture that is no cover)"
	case foam != nil && foam.Coverage > 0 && (made.Texture != nil ||
		made.Shine != nil || made.Glow != (maths.Light{})):
		return "wake foam on a painted, shining or emissive material " +
			"(take Texture, Shine and Glow off the material with WakeFoam)"
	case foam != nil && !foam.Valid():
		return "wake foam with invalid or out-of-range parameters (give " +
			"finite ones: sizes, Band and Satin above nought, Speed not " +
			"under it, shares no more than one, Wavelength within Length)"
	}
	return ""
}

// Pane is whether a material is a pane to the card: a sheet with parallel
// faces that lets light straight through, and is no metal.
func Pane(made *thing.Material) bool {
	return made != nil && made.Pane && made.Through > 0 && made.Metal == nil
}

// paneShape is why the card can't draw a thing as a pane, or nothing. Only
// a mesh, or a group of meshes, lets a shadow ray through as a pane does;
// any other shape would shadow as a wall, unless it casts no shadow.
func paneShape(placed *thing.Thing) string {
	if !Pane(placed.Material) || placed.Clear() {
		return ""
	}
	switch placed.Shape.(type) {
	case *shape.Mesh, *mesh.Mesh, *shape.MeshGroup:
		return ""
	}
	return fmt.Sprintf("a pane that is %T, not a mesh, which is CPU-only: "+
		"only a mesh pane lets a shadow ray through (make it a mesh, take "+
		"Pane away, or set it Clear so it casts no shadow)", placed.Shape)
}

// coveredPose is why the card can't paint a posed mesh, or nothing: it
// paints a pose where each point lay at rest, and a ground cover can't be.
func coveredPose(placed *thing.Thing) string {
	skin, meshed := placed.Shape.(*mesh.Mesh)
	if !meshed || !skin.Posed() || placed.Material == nil {
		return ""
	}
	if _, covered := placed.Material.Texture.(texture.Cover); !covered {
		return ""
	}
	return "ground cover on a posed mesh (paint it with a texture that is " +
		"no cover)"
}

// shape is why the card can't draw a shape, or nothing. An ocean that goes
// on for ever is let through: whether it is drawn depends on the scene.
func (checker *Checker) shape(placed shape.Shape) string {
	switch made := placed.(type) {
	case shape.Plane, shape.Sphere, globe.Globe, *mesh.Mesh, shape.Tube,
		*shape.HeightField, *arid.Sea, warp.Solid,
		*arid.InfiniteMeanContinuation:
		return ""
	case *shape.Mesh:
		if made.Smooth && len(made.Normals) > 0 &&
			len(made.Normals) != len(made.Vertices) {
			return "a smooth mesh without a normal for every vertex (give " +
				"one a vertex, or turn Smooth off)"
		}
		return ""
	case *shape.MeshGroup:
		return checker.group(made)
	case *voxel.Grid:
		return "a voxel grid (the card walks no cubes: give it a mesh)"
	}
	return fmt.Sprintf("a shape of kind %T (give it a mesh)", placed)
}

// group is why the card can't draw a mesh group, or nothing, from memory
// where it has been looked at.
func (checker *Checker) group(made *shape.MeshGroup) string {
	reason, seen := checker.groups[made]
	if seen {
		return reason
	}
	for index := range made.MemberCount() {
		member, flat := made.Member(index).Mesh.(*shape.Mesh)
		if flat && member.Smooth && len(member.Normals) > 0 {
			reason = "a smooth reference mesh in a group (turn its Smooth " +
				"off, or group a *mesh.Mesh)"
			break
		}
	}
	if checker.groups == nil {
		checker.groups = map[*shape.MeshGroup]string{}
	}
	checker.groups[made] = reason
	return reason
}
