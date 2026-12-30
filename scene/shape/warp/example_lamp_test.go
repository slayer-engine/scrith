package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"context"
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/drawable"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/thing"
)

// This is the lamp of doc/warp-authoring.md. Each function is one step of the page, and the
// page shows pieces of them.

// armLine is step 1: the line that the lamp's arm follows.
func armLine() (*warp.Curve, error) {
	line, err := warp.NewCurve([]warp.Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.50, 0)},        // the foot, going up
		{Point: maths.V(0.09, 0.40, 0), Tangent: maths.V(0.25, 0, 0)},  // the top, going over
		{Point: maths.V(0.18, 0.31, 0), Tangent: maths.V(0, -0.14, 0)}, // the tip, going down
	}, maths.ZAxis)
	return line, err
}

// armPipe is step 2: a brass pipe along the line.
func armPipe(line *warp.Curve) (*warp.Sweep, error) {
	pipe, err := warp.NewSweep(warp.SweepSpec{
		Curve: line, OuterRadius: 0.006, InnerRadius: 0.0045, Ends: warp.OpenEnds,
	})
	return pipe, err
}

// drilledArm is step 3: a hole in the back of the pipe, for the flex to go in by. It says
// whether the drill went through.
func drilledArm(line *warp.Curve, pipe *warp.Sweep) (*warp.Difference, error) {
	place, err := line.AtLength(0.065) // six and a half centimetres up the arm
	if err != nil {
		return nil, err
	}
	drill, err := warp.NewTube(warp.TubeSpec{
		Start: place.Origin, End: place.Origin.Add(maths.V(-0.02, 0, 0)),
		StartRadius: 0.003, Ends: warp.ClosedEnds, Up: maths.YAxis,
	})
	if err != nil {
		return nil, err
	}
	arm, err := warp.NewDifference(pipe, drill, "flex-hole")
	if err != nil {
		return nil, err
	}

	wall := place.Origin.Add(maths.V(-0.00525, 0, 0)) // the middle of the wall, at the back
	fmt.Println("brass there before:", pipe.Distance(wall) < 0)
	fmt.Println("brass there now:", arm.Distance(wall) < 0)
	return arm, nil
}

// arch is an end of the shade, from left to right over the top, at a place along z.
func arch(z float64) (*warp.Curve, error) {
	return warp.NewCurve([]warp.Knot{
		{Point: maths.V(-0.065, -0.055, z), Tangent: maths.V(0.01, 0.10, 0)},
		{Point: maths.V(0, 0, z), Tangent: maths.V(0.10, 0, 0)},
		{Point: maths.V(0.065, -0.055, z), Tangent: maths.V(0.01, -0.10, 0)},
	}, maths.ZAxis)
}

// side is a long edge of the shade, from near to far, at a place along x. It bows out by about
// a quarter of bow.
func side(x, bow float64) (*warp.Curve, error) {
	return warp.NewCurve([]warp.Knot{
		{Point: maths.V(x, -0.055, 0.12), Tangent: maths.V(bow, 0, -0.24)},
		{Point: maths.V(x, -0.055, -0.12), Tangent: maths.V(-bow, 0, -0.24)},
	}, maths.YAxis)
}

// shadeSkin is step 4: a skin stretched between four lines. Its top is at zero.
func shadeSkin() (*warp.CoonsShell, error) {
	south, err := arch(0.12)
	if err != nil {
		return nil, err
	}
	north, err := arch(-0.12)
	if err != nil {
		return nil, err
	}
	west, err := side(-0.065, -0.04)
	if err != nil {
		return nil, err
	}
	east, err := side(0.065, 0.04)
	if err != nil {
		return nil, err
	}
	shade, err := warp.NewCoonsShell(warp.CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.003, Direction: warp.ShellInward,
	})
	if err != nil {
		return nil, err
	}

	fmt.Println("on top of the shade:", shade.Surface(maths.V(0, 0.01, 0)).Feature)
	return shade, nil
}

// foot is step 5: a plate and a neck, melted into one.
func foot() (*warp.SmoothUnion, error) {
	plate, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0, 0), End: maths.V(0, 0.014, 0),
		StartRadius: 0.075, EndRadius: 0.070, Ends: warp.ClosedEnds, Up: maths.ZAxis,
	})
	if err != nil {
		return nil, err
	}
	neck, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0.008, 0), End: maths.V(0, 0.060, 0),
		StartRadius: 0.026, EndRadius: 0.011, Ends: warp.ClosedEnds, Up: maths.ZAxis,
	})
	if err != nil {
		return nil, err
	}
	melted, err := warp.NewSmoothUnion(plate, neck, 0.04)
	return melted, err
}

// bored is step 3 again, as a function: a solid with a round hole from one place to another.
func bored(solid warp.Solid, from, to maths.Vec, radius float64,
	name warp.Feature) (warp.Solid, error) {
	up := maths.ZAxis
	if to.Sub(from).Cross(up).Len() < 0.001 {
		up = maths.YAxis // the drill goes along z
	}
	drill, err := warp.NewTube(warp.TubeSpec{
		Start: from, End: to, StartRadius: radius, Ends: warp.ClosedEnds, Up: up,
	})
	if err != nil {
		return nil, err
	}
	return warp.NewDifference(solid, drill, name)
}

// buttoned is step 6: a hole in the sloping top of the foot, a button to go in it, and the mate
// that both of them are put by. It says whether there's room.
func buttoned(stand warp.Solid) (warp.Solid, *warp.Tube, warp.MateFrame, error) {
	none := warp.MateFrame{}
	top := maths.V(0, 0.1, 0.052) // in the air, over the front of the foot
	for range 40 {
		top.Y -= stand.Distance(top) // down, by as far as there's nothing in the way
	}
	well, err := warp.NewMateFrame("well", top, stand.Surface(top).Normal, maths.ZAxis, 0)
	if err != nil {
		return nil, nil, none, err
	}

	stand, err = bored(stand, well.ToWorld(maths.V(0, 0, -0.008)), well.ToWorld(maths.V(0, 0, 0.02)), 0.0093, "well")
	if err != nil {
		return nil, nil, none, err
	}
	button, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0, -0.006), End: maths.V(0, 0, 0.004),
		StartRadius: 0.009, EndRadius: 0.008, Ends: warp.ClosedEnds, Up: maths.YAxis,
	})
	if err != nil {
		return nil, nil, none, err
	}

	seat := warp.ProbeSeat(stand, well, 0.012, 0.008)
	fmt.Println("room for the button:", seat.OK())
	return stand, button, well, nil
}

// flex is the cable: a rod along a line, from the hole in the arm down to the floor.
func flex(from maths.Vec) (*warp.Sweep, error) {
	line, err := warp.NewCurve([]warp.Knot{
		{Point: from, Tangent: maths.V(-0.09, 0, 0)},
		{Point: maths.V(-0.115, 0.0025, 0.01), Tangent: maths.V(-0.06, 0, 0.03)},
		{Point: maths.V(-0.21, 0.0025, -0.015), Tangent: maths.V(-0.12, 0, -0.10)},
		{Point: maths.V(-0.33, 0.0025, -0.10), Tangent: maths.V(-0.20, 0, 0.02)},
		{Point: maths.V(-0.70, 0.0025, -0.02), Tangent: maths.V(-0.35, 0, 0.10)},
	}, maths.YAxis)
	if err != nil {
		return nil, err
	}
	return warp.NewSweep(warp.SweepSpec{Curve: line, OuterRadius: 0.002, Ends: warp.ClosedEnds})
}

// wholeLamp is step 7: the parts of the lamp, each where it goes. Without a socket, nobody has
// drilled the foot for the arm to stand in.
func wholeLamp(socketed bool) (*warp.SolidGroup, error) {
	line, err := armLine()
	if err != nil {
		return nil, err
	}
	pipe, err := armPipe(line)
	if err != nil {
		return nil, err
	}
	arm, err := drilledArm(line, pipe)
	if err != nil {
		return nil, err
	}
	melted, err := foot()
	if err != nil {
		return nil, err
	}
	stand, button, well, err := buttoned(melted)
	if err != nil {
		return nil, err
	}
	skin, err := shadeSkin()
	if err != nil {
		return nil, err
	}
	shade, err := bored(skin, maths.V(0, -0.02, 0), maths.V(0, 0.02, 0), 0.0063, "arm-hole")
	if err != nil {
		return nil, err
	}

	socket, err := warp.NewMateFrame("socket", maths.V(0, 0.012, 0), maths.ZAxis, maths.YAxis, 0)
	if err != nil {
		return nil, err
	}
	if socketed {
		stand, err = bored(stand, socket.Origin, maths.V(0, 0.10, 0), 0.0065, "socket")
		if err != nil {
			return nil, err
		}
	}
	end, err := line.AtLength(line.Length())
	if err != nil {
		return nil, err
	}
	hang := socket.ToWorld(end.Origin).Add(maths.V(0, 0.004, 0)) // the end of the arm goes in
	tip, err := warp.NewMateFrame("tip", hang, maths.ZAxis, maths.YAxis, 0)
	if err != nil {
		return nil, err
	}
	hole, err := line.AtLength(0.065)
	if err != nil {
		return nil, err
	}
	cable, err := flex(socket.ToWorld(hole.Origin))
	if err != nil {
		return nil, err
	}
	table, err := warp.IdentityMate("table")
	if err != nil {
		return nil, err
	}

	lamp, err := warp.NewSolidGroup(warp.SolidGroupSpec{Name: "lamp", Parts: []warp.PartSpec{
		{Name: "foot", Mate: table, Solid: stand},
		{Name: "arm", Mate: socket, Solid: arm},
		{Name: "shade", Mate: tip, Solid: shade},
		{Name: "button", Mate: well, Solid: button},
		{Name: "flex", Mate: table, Solid: cable},
	}})
	return lamp, err
}

// fits asks whether any part of the lamp runs into another, and says which.
func fits(lamp *warp.SolidGroup) error {
	overlap, err := warp.SeamOverlapCriterion(0.0001, assess.SeverityViolation)
	if err != nil {
		return err
	}
	suite, err := assess.NewSuite("does it fit", overlap)
	if err != nil {
		return err
	}
	report, err := lamp.Assess(context.Background(), suite)
	if err != nil {
		return err
	}
	for _, found := range report.Findings() {
		fmt.Println(found.Message)
		fmt.Println(found.Hint)
	}
	fmt.Println("it fits:", report.OK())
	return nil
}

// staged is step 8: the lamp's parts in a world, each with something to be made of.
func staged(lamp *warp.SolidGroup, looks map[string]*thing.Material) (*thing.World, error) {
	world := thing.NewWorld()
	for _, part := range lamp.Parts() {
		placed := thing.Thing{
			Shape: part.Solid, Material: looks[part.Path], Motion: thing.Still(part.Space),
		}
		if err := drawable.Check(&placed); err != nil {
			return nil, err // the graphics card can't draw this one, and it says why
		}
		world.Add(placed)
	}
	return world, nil
}

// looksOfLamp is what each part of the lamp is made of, by the part's name.
func looksOfLamp() (map[string]*thing.Material, error) {
	metal, err := materials.ByName("brass-c36000")
	if err != nil {
		return nil, err
	}
	satin, err := thing.FinishOf("satin")
	if err != nil {
		return nil, err
	}
	brass, err := thing.Made(metal, satin)
	if err != nil {
		return nil, err
	}
	return map[string]*thing.Material{
		"foot": brass, "arm": brass,
		"shade": {
			Name: "green glass", Colour: maths.RGB(0.02, 0.20, 0.10), Gloss: 1,
			Sheet: maths.RGB(0.008, 0.10, 0.038), // how much of the light comes through it
		},
		"button": {Name: "bakelite", Colour: maths.RGB(0.78, 0.74, 0.70), Gloss: 0.5},
		"flex":   {Name: "cloth", Colour: maths.RGB(0.02, 0.02, 0.03)},
	}, nil
}

// Example_lamp makes a desk lamp a step at a time: first with no hole in the foot for the arm
// to stand in, and then with one.
func Example_lamp() {
	for _, socketed := range []bool{false, true} {
		lamp, err := wholeLamp(socketed)
		if err != nil {
			log.Fatal(err)
		}
		if err := fits(lamp); err != nil {
			log.Fatal(err)
		}
		if !socketed {
			continue
		}
		looks, err := looksOfLamp()
		if err != nil {
			log.Fatal(err)
		}
		world, err := staged(lamp, looks)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(len(world.Things), "things for a picture")
	}
	// Output:
	// brass there before: true
	// brass there now: false
	// room for the button: true
	// on top of the shade: outer
	// parts "foot" and "arm" interpenetrate by 38.01 mm (limit 0.10 mm), which is how far one must move to be clear: "arm" has all 1.50 mm of its thickness inside "foot"
	// move "arm" 38.01 mm towards (0.93, 0.28, 0.26), trim with Difference or SmoothDifference, or fuse with SmoothUnion
	// it fits: false
	// brass there before: true
	// brass there now: false
	// room for the button: true
	// on top of the shade: outer
	// it fits: true
	// 5 things for a picture
}
