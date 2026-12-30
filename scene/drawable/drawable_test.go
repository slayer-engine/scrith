package drawable_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/water/arid"
	"github.com/slayer-engine/scrith/materials/fibre"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/drawable"
	"github.com/slayer-engine/scrith/scene/drawable/mocks"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/globe"
	"github.com/slayer-engine/scrith/scene/shape/shapemock"
	warpmocks "github.com/slayer-engine/scrith/scene/shape/warp/mocks"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// corners is one triangle's corners.
func corners() []maths.Vec {
	return []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0), maths.V(0, 1, 0)}
}

// flat is a mesh of one flat face.
func flat(t *testing.T) *shape.Mesh {
	t.Helper()
	made, err := shape.NewMesh(corners(), [][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// posed is a mesh of one face that carries rest points.
func posed(t *testing.T) *mesh.Mesh {
	t.Helper()
	made, err := mesh.NewWithRestPoints(corners(), corners(),
		[][3]int{{0, 1, 2}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// grouped is a group of a posed mesh and a flat one, and the flat one.
func grouped(t *testing.T) (*shape.MeshGroup, *shape.Mesh) {
	t.Helper()
	member := flat(t)
	group, err := shape.NewMeshGroup([]shape.MeshMember{
		{Mesh: posed(t), Space: maths.Local()},
		{Mesh: member, Space: maths.Local()}})
	if err != nil {
		t.Fatal(err)
	}
	return group, member
}

// cover is a ground cover.
func cover() texture.Cover { return texture.NewCover(maths.Grey(.5), 0) }

// paint is a texture that is no cover.
func paint() texture.Texture { return &texture.Picture{} }

// foam is wake foam that is valid and covers something.
func foam() *thing.WakeFoamResponse {
	return &thing.WakeFoamResponse{HalfWidth: 1, Length: 4, Wavelength: 2,
		Coverage: .5, Band: .5, Reflectance: maths.Grey(.5), Satin: .5}
}

// pane is a clear sheet's material.
func pane() *thing.Material {
	return &thing.Material{Name: "glazing", Pane: true, Through: .9}
}

// reason is why a thing is refused, or nothing where it is drawn.
func reason(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		return ""
	}
	var refused *drawable.Refusal
	if !errors.As(err, &refused) {
		t.Fatalf("%v is not a Refusal", err)
	}
	return refused.Reason
}

// TestAMaterialTheCardCannotDrawIsRefused
//
//	tests: Check, Refusal.Error
//	behaviour: each thing a material can ask that the card can't do is refused
//	added: 2026-12-27
func TestAMaterialTheCardCannotDrawIsRefused(t *testing.T) {
	t.Parallel()
	broken := foam()
	broken.Length = math.Inf(1)
	for want, made := range map[string]thing.Material{
		"independent surface emission": {IndependentEmission: true},
		"fibre scattering":             {Fibre: &fibre.Model{}},
		"procedural surface finish":    {Finish: cover()},
		"rough mirror":                 {Bumps: .1},
		"ground cover and textured":    {Texture: cover(), Shine: paint()},
		"wake foam on a painted":       {WakeFoam: foam(), Texture: paint()},
		"wake foam on a painted, shin": {WakeFoam: foam(), Shine: paint()},
		"shining or emissive":          {WakeFoam: foam(), Glow: maths.Grey(1)},
		"wake foam with invalid":       {WakeFoam: broken},
	} {
		err := drawable.Check(&thing.Thing{Shape: flat(t), Material: &made})
		if got := reason(t, err); !strings.Contains(got, want) {
			t.Errorf("%s: %q", want, got)
		}
	}
}

// TestAMaterialAsTheRefusalAdvisesIsDrawn
//
//	tests: Check, ForwardSheet, KernelRelief
//	behaviour: what a refusal says to do instead is drawn
//	anti-test of: TestAMaterialTheCardCannotDrawIsRefused
//	added: 2026-12-27
func TestAMaterialAsTheRefusalAdvisesIsDrawn(t *testing.T) {
	t.Parallel()
	control := gomock.NewController(t)
	sheet, pores := mocks.NewMockForwardSheet(control), mocks.NewMockKernelRelief(control)
	soft, err := thing.NewSubsurface(thing.SubsurfaceProfile{
		Radius: [3]float64{.01, .01, .01}, Share: .5})
	if err != nil {
		t.Fatal(err)
	}
	empty := foam()
	empty.Coverage = 0
	for name, made := range map[string]*thing.Material{
		"no material":        nil,
		"satin and glow":     {Satin: .085, Glow: maths.Grey(1), Gloss: 1},
		"a painted one":      {Texture: paint(), Shine: paint()},
		"a cover":            {Texture: cover()},
		"a cover's relief":   {Texture: cover(), Finish: cover()},
		"a forward sheet":    {Finish: sheet},
		"pores or a weave":   {Finish: pores},
		"light under a skin": {Subsurface: soft},
		"foam alone":         {WakeFoam: foam()},
		"foam of nothing":    {WakeFoam: empty, Glow: maths.Grey(1)},
		"a shine, no cover":  {Shine: cover()},
	} {
		err := drawable.Check(&thing.Thing{Shape: flat(t), Material: made})
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAShapeTheCardCannotDrawIsRefused
//
//	tests: Check, Pane
//	behaviour: each shape, pane and covered pose the card can't draw is refused
//	added: 2026-12-27
func TestAShapeTheCardCannotDrawIsRefused(t *testing.T) {
	t.Parallel()
	short := flat(t)
	short.Smooth, short.Normals = true, []maths.Vec{maths.V(0, 0, 1)}
	group, member := grouped(t)
	member.Smooth, member.Normals = true, corners()
	unknown := shapemock.NewMockShape(gomock.NewController(t))
	for want, placed := range map[string]thing.Thing{
		"a voxel grid":              {Shape: &voxel.Grid{}},
		"*shapemock.MockShape":      {Shape: unknown},
		"a shape of kind <nil>":     {},
		"without a normal":          {Shape: short},
		"smooth reference mesh":     {Shape: group},
		"pane that is shape.Sphere": {Shape: shape.Sphere{Radius: 1}, Material: pane()},
		"cover on a posed mesh": {Shape: posed(t),
			Material: &thing.Material{Texture: cover()}},
	} {
		if got := reason(t, drawable.Check(&placed)); !strings.Contains(got, want) {
			t.Errorf("%s: %q", want, got)
		}
	}
}

// TestEveryShapeTheCardDrawsIsLetThrough
//
//	tests: Check, Pane
//	behaviour: every shape the card draws is let through, and so is a hidden thing
//	anti-test of: TestAShapeTheCardCannotDrawIsRefused
//	added: 2026-12-27
func TestEveryShapeTheCardDrawsIsLetThrough(t *testing.T) {
	t.Parallel()
	smooth := flat(t)
	smooth.Smooth, smooth.Normals = true, corners()
	group, _ := grouped(t)
	for name, placed := range map[string]thing.Thing{
		"plane":        {Shape: shape.Plane{}},
		"sphere":       {Shape: shape.Sphere{Radius: 1}},
		"globe":        {Shape: globe.Globe{}},
		"smooth mesh":  {Shape: smooth},
		"painted pose": {Shape: posed(t), Material: &thing.Material{Shine: paint()}},
		"plain pose":   {Shape: posed(t)},
		"tube":         {Shape: shape.Tube{}},
		"group":        {Shape: group},
		"height field": {Shape: &shape.HeightField{}},
		"sea":          {Shape: &arid.Sea{}},
		"warp solid":   {Shape: warpmocks.NewMockSolid(gomock.NewController(t))},
		"far ocean":    {Shape: &arid.InfiniteMeanContinuation{}},
		"mesh pane":    {Shape: flat(t), Material: pane()},
		"posed pane":   {Shape: posed(t), Material: pane()},
		"group pane":   {Shape: group, Material: pane()},
		"clear pane": {Shape: shape.Sphere{}, Material: pane(),
			Attrs: thing.Attrs{Clear: true}},
		"hidden": {Shape: &voxel.Grid{}, Attrs: thing.Attrs{Hidden: true}},
	} {
		if err := drawable.Check(&placed); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestARefusalNamesTheMaterial
//
//	tests: Check, Refusal.Error
//	behaviour: a refusal of a named material says the name, for a shape too
//	added: 2026-12-27
func TestARefusalNamesTheMaterial(t *testing.T) {
	t.Parallel()
	for _, placed := range []thing.Thing{
		{Shape: flat(t), Material: &thing.Material{Name: "nose", Bumps: 1}},
		{Shape: &voxel.Grid{}, Material: &thing.Material{Name: "nose"}},
	} {
		err := drawable.Check(&placed)
		if err == nil || !strings.HasPrefix(err.Error(), `"nose": `) {
			t.Errorf("%v", err)
		}
	}
}

// TestARefusalWithNoNameGivesTheReasonAlone
//
//	tests: Refusal.Error
//	behaviour: where there is no name the error is the reason and nothing else
//	anti-test of: TestARefusalNamesTheMaterial
//	added: 2026-12-27
func TestARefusalWithNoNameGivesTheReasonAlone(t *testing.T) {
	t.Parallel()
	err := drawable.Check(&thing.Thing{Shape: flat(t),
		Material: &thing.Material{Bumps: 1}})
	if got := reason(t, err); got == "" || err.Error() != got {
		t.Errorf("%v", err)
	}
}

// TestACheckerLooksAtEachMaterialAndGroupOnce
//
//	tests: Checker.Check
//	behaviour: a material or group already looked at is not looked at again
//	added: 2026-12-27
func TestACheckerLooksAtEachMaterialAndGroupOnce(t *testing.T) {
	t.Parallel()
	var checker drawable.Checker
	group, member := grouped(t)
	worn := &thing.Material{Name: "nose"}
	placed := &thing.Thing{Shape: group, Material: worn}
	if err := checker.Check(placed); err != nil {
		t.Fatal(err)
	}
	worn.Bumps = 1
	member.Smooth, member.Normals = true, corners()
	if err := checker.Check(placed); err != nil {
		t.Errorf("looked again: %v", err)
	}
}

// TestANewCheckerLooksAfresh
//
//	tests: Checker.Check, Check
//	behaviour: what was refused stays refused, asked again or by a new checker
//	anti-test of: TestACheckerLooksAtEachMaterialAndGroupOnce
//	added: 2026-12-27
func TestANewCheckerLooksAfresh(t *testing.T) {
	t.Parallel()
	group, member := grouped(t)
	member.Smooth, member.Normals = true, corners()
	worn := &thing.Material{Name: "nose", Bumps: 1}
	var checker drawable.Checker
	for _, placed := range []*thing.Thing{{Shape: flat(t), Material: worn},
		{Shape: group}} {
		first := checker.Check(placed)
		again := checker.Check(placed)
		if first == nil || again == nil || first.Error() != again.Error() {
			t.Errorf("%v, then %v", first, again)
		}
		if drawable.Check(placed) == nil {
			t.Error("a new checker let it through")
		}
	}
}
