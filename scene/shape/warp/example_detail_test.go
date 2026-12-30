package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"context"
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// This is the lamp again, with the detail that doc/warp-refining-assets.md gives it.

// ribbed is a foot with a ribbed edge, so that it's easy to pick up.
func ribbed(foot warp.Solid) (warp.Solid, error) {
	for i := range 36 {
		round := maths.Rotation(maths.YAxis, float64(i)*10*maths.Degree)
		file, err := warp.NewTube(warp.TubeSpec{
			Start: round.Out(maths.V(0.078, -0.001, 0)), End: round.Out(maths.V(0.073, 0.015, 0)),
			StartRadius: 0.004, Ends: warp.ClosedEnds, Up: round.Out(maths.ZAxis),
		})
		if err != nil {
			return nil, err
		}
		foot, err = warp.NewDifference(foot, file, "rib")
		if err != nil {
			return nil, err
		}
	}
	return foot, nil
}

// slottedShade is the shade again with four slots across the top at each end of it, for the heat
// to get out by, and the hole in the middle that the arm goes through.
func slottedShade() (warp.Solid, error) {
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
	var slots []warp.Groove
	for _, first := range []float64{0.14, 0.68} {
		four, err := warp.SlotArray(warp.SlotArraySpec{
			StartU0: 0.36, StartU1: 0.64, // from left of the top to right of it
			StartV0: first, StartV1: first, StepV: 0.06, Count: 4, // and on toward the far end
			Width: 0.004, Depth: 0.004, Feature: "slot",
		})
		if err != nil {
			return nil, err
		}
		slots = append(slots, four...)
	}
	shade, err := warp.NewCoonsShell(warp.CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.003, Direction: warp.ShellInward, Grooves: slots,
	})
	if err != nil {
		return nil, err
	}
	return bored(shade, maths.V(0, -0.02, 0), maths.V(0, 0.02, 0), 0.0063, "arm-hole")
}

// ring is a collar for the arm to wear, just over the foot. Inside is the radius of the hole in it.
func ring(line *warp.Curve, inside float64) (*warp.Tube, error) {
	low, err := line.AtLength(0.050)
	if err != nil {
		return nil, err
	}
	high, err := line.AtLength(0.057)
	if err != nil {
		return nil, err
	}
	return warp.NewTube(warp.TubeSpec{
		Start: low.Origin, End: high.Origin, Up: maths.ZAxis,
		StartRadius: 0.0095, InnerStartRadius: inside, Ends: warp.OpenEnds,
	})
}

// cone is another shade: a straight one, with a lid that the arm goes through.
func cone() (warp.Solid, error) {
	round, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0, 0), End: maths.V(0, -0.095, 0), Up: maths.ZAxis,
		StartRadius: 0.030, EndRadius: 0.085,
		InnerStartRadius: 0.028, InnerEndRadius: 0.083, Ends: warp.OpenEnds,
	})
	if err != nil {
		return nil, err
	}
	lid, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, -0.003, 0), End: maths.V(0, 0, 0), Up: maths.ZAxis,
		StartRadius: 0.029, Ends: warp.ClosedEnds,
	})
	if err != nil {
		return nil, err
	}
	both, err := warp.NewUnion(round, lid)
	if err != nil {
		return nil, err
	}
	return bored(both, maths.V(0, -0.02, 0), maths.V(0, 0.02, 0), 0.0063, "arm-hole")
}

// swapped is a lamp with one of its parts changed for another, in the same place.
func swapped(lamp *warp.SolidGroup, name string, other warp.Solid) (*warp.SolidGroup, error) {
	var parts []warp.PartSpec
	for _, part := range lamp.Parts() {
		if part.Path == name {
			part.Solid = other
		}
		parts = append(parts, warp.PartSpec{Name: part.Path, Mate: part.Mate, Solid: part.Solid})
	}
	return warp.NewSolidGroup(warp.SolidGroupSpec{Name: lamp.Name(), Parts: parts})
}

// ringed is a lamp with a ring on its arm.
func ringed(lamp *warp.SolidGroup, inside float64) (*warp.SolidGroup, error) {
	line, err := armLine()
	if err != nil {
		return nil, err
	}
	collar, err := ring(line, inside)
	if err != nil {
		return nil, err
	}
	table, err := warp.IdentityMate("table")
	if err != nil {
		return nil, err
	}
	arm, _ := lamp.Part("arm")
	return warp.NewSolidGroup(warp.SolidGroupSpec{Name: "lamp", Parts: []warp.PartSpec{
		{Name: "lamp", Mate: table, Sub: lamp},
		{Name: "ring", Mate: arm.Mate, Solid: collar},
	}})
}

// looked is what assess has to say about how a lamp fits together.
func looked(lamp *warp.SolidGroup) (assess.Report, error) {
	overlap, err := warp.SeamOverlapCriterion(0.0001, assess.SeverityViolation)
	if err != nil {
		return assess.Report{}, err
	}
	suite, err := assess.NewSuite("does it fit", overlap)
	if err != nil {
		return assess.Report{}, err
	}
	return lamp.Assess(context.Background(), suite)
}

// Example_detail takes the lamp and gives it a ribbed foot, slots in its shade and a ring on its
// arm. The first ring is too tight.
func Example_detail() {
	lamp, err := wholeLamp(true)
	if err != nil {
		log.Fatal(err)
	}
	old, _ := lamp.Part("foot")
	foot, err := ribbed(old.Solid)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("as wide as it was:", foot.Bounds() == old.Solid.Bounds())
	lamp, err = swapped(lamp, "foot", foot)
	if err != nil {
		log.Fatal(err)
	}
	slotted, err := slottedShade()
	if err != nil {
		log.Fatal(err)
	}
	lamp, err = swapped(lamp, "shade", slotted)
	if err != nil {
		log.Fatal(err)
	}

	tight, err := ringed(lamp, 0.005)
	if err != nil {
		log.Fatal(err)
	}
	before, err := looked(tight)
	if err != nil {
		log.Fatal(err)
	}
	right, err := ringed(lamp, 0.0062)
	if err != nil {
		log.Fatal(err)
	}
	after, err := looked(right)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(before.Findings()[0].Message)
	fmt.Println(before.Findings()[0].Hint)
	fmt.Println("better:", after.Delta(before).Improved())

	red, err := cone()
	if err != nil {
		log.Fatal(err)
	}
	other, err := swapped(lamp, "shade", red)
	if err != nil {
		log.Fatal(err)
	}
	if err := fits(other); err != nil {
		log.Fatal(err)
	}
	// Output:
	// brass there before: true
	// brass there now: false
	// room for the button: true
	// on top of the shade: outer
	// as wide as it was: true
	// parts "lamp/arm" and "ring" interpenetrate by 1.00 mm (limit 0.10 mm), which is how thick the piece they share is: only a face of each is inside the other
	// make what goes inside thinner, or the hole wider, by 1.00 mm all round; or move "ring" 15.49 mm towards (-1.00, 0.00, 0.00), which takes it off
	// better: true
	// it fits: true
}
