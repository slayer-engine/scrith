package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/printcheck"
	"github.com/slayer-engine/scrith/scene/drawable"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// This is the lamp once more, for doc/warp-on-gpu.md: what the graphics card will draw of it, and
// how to have the triangles yourself.

// byFace is a paint that goes by the names of a solid's faces.
type byFace struct {
	solid warp.Solid
	named map[warp.Feature]maths.Light
	rest  maths.Light // for a face with no colour of its own
}

// At is the colour of the face that's nearest to a place.
func (paint byFace) At(place maths.Vec) maths.Light {
	if colour, found := paint.named[paint.solid.Surface(place).Feature]; found {
		return colour
	}
	return paint.rest
}

// shades is four things that a shade could be made of.
func shades(shade warp.Solid) []*thing.Material {
	cream := map[warp.Feature]maths.Light{warp.FeatureInner: maths.RGB(0.80, 0.76, 0.66)}
	return []*thing.Material{
		{Name: "enamel", Gloss: 1, Texture: byFace{shade, cream, maths.RGB(0.55, 0.05, 0.03)}},
		{Name: "glass", Colour: maths.RGB(0.75, 0.95, 0.85), Gloss: 1, Through: 0.95, Index: 1.5},
		{Name: "paper", Colour: maths.RGB(0.75, 0.68, 0.52), Sheet: maths.RGB(0.40, 0.28, 0.14)},
		{Name: "old mirror", Colour: maths.Grey(0.9), Gloss: 1, Bumps: 0.1},
	}
}

// Example_card asks what the lamp's shade can be made of, if the graphics card is to draw it.
func Example_card() {
	lamp, err := wholeLamp(true)
	if err != nil {
		log.Fatal(err)
	}
	shade, _ := lamp.Part("shade")
	for _, look := range shades(shade.Solid) {
		placed := thing.Thing{Shape: shade.Solid, Material: look, Motion: thing.Still(shade.Space)}
		if err := drawable.Check(&placed); err != nil {
			fmt.Println("no:", err)
			continue
		}
		fmt.Println("yes:", look.Name)
	}
	// Output:
	// brass there before: true
	// brass there now: false
	// room for the button: true
	// on top of the shade: outer
	// yes: enamel
	// yes: glass
	// yes: paper
	// no: "old mirror": CPU-only rough mirror (leave Bumps at nought, and spread the highlight with Satin)
}

// triangles is the surface of a solid as triangles, found in cells so wide, and stood with z up as
// a printer wants it.
func triangles(solid warp.Solid, cell float64) (*mesh.RawSurface, error) {
	box := solid.Bounds()
	size := box.Max.Sub(box.Min)
	cells := func(long float64) float64 { return math.Ceil(long/cell) + 2 }
	grid, err := voxel.New(maths.V(cells(size.X), cells(size.Z), cells(size.Y)), cell)
	if err != nil {
		return nil, err
	}
	field, err := warp.SurfaceField(solid, func(warp.Feature) voxel.Voxel { return 1 }, 1)
	if err != nil {
		return nil, err
	}
	upright := maths.NewSubspace(box.Min.Add(box.Max).Scale(0.5), maths.Rotation(maths.XAxis, -90*maths.Degree), 1)
	made, err := grid.FieldSurfacePainted(func(place maths.Vec) (float64, voxel.Voxel) {
		return field(upright.Out(place))
	}, voxel.FieldFinish{})
	if err != nil {
		return nil, err
	}
	return made.Surface(), nil
}

// Example_triangles finds the triangles of a hoop with a wall two millimetres thick, and asks if
// they would print: first in cells as wide as that, and then in cells of half the width.
func Example_triangles() {
	hoop, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0, 0), End: maths.V(0, 0.030, 0), Up: maths.ZAxis,
		StartRadius: 0.020, InnerStartRadius: 0.018, Ends: warp.OpenEnds,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, cell := range []float64{0.002, 0.001} {
		surface, err := triangles(hoop, cell)
		if err != nil {
			log.Fatal(err)
		}
		report, err := printcheck.CheckRaw(surface, printcheck.Options{
			Profile: printcheck.FDM04PLA(), ScaleToMM: 1000, SinglePiece: true,
		})
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("in cells of %v mm: %s\n", 1000*cell, report.Findings()[0].Message)
	}
	// Output:
	// in cells of 2 mm: 8 disconnected exterior solid shells found
	// in cells of 1 mm: 0.3% of surface area exceeds 45 deg overhang threshold
}
