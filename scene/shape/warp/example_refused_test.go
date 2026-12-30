package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// A line that sets off straight up can't be told that up is up: any other way will do.
func ExampleNewCurve_upAlongTheLine() {
	knots := []warp.Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.50, 0)},
		{Point: maths.V(0.09, 0.40, 0), Tangent: maths.V(0.25, 0, 0)},
	}
	_, err := warp.NewCurve(knots, maths.YAxis)
	fmt.Println(err)
	_, err = warp.NewCurve(knots, maths.ZAxis)
	fmt.Println(err)
	// Output:
	// warp: invalid initial up direction: up is nearly collinear with start tangent
	// <nil>
}

// A pipe can't go round a bend that is tighter than the pipe is wide. This one has a radius of
// five centimetres, and the bend has four. It's told what sort of a bend would do.
func ExampleNewSweep_tooThick() {
	line, err := warp.NewCurve([]warp.Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 0.50, 0)},
		{Point: maths.V(0.09, 0.40, 0), Tangent: maths.V(0.25, 0, 0)},
		{Point: maths.V(0.18, 0.31, 0), Tangent: maths.V(0, -0.14, 0)},
	}, maths.ZAxis)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("the tightest bend: %.3f\n", 1/line.MaxCurvature())
	_, err = warp.NewSweep(warp.SweepSpec{
		Curve: line, OuterRadius: 0.05, InnerRadius: 0.0485, Ends: warp.OpenEnds,
	})
	fmt.Println(err)
	// Output:
	// the tightest bend: 0.041
	// warp: bend radius pinches sweep wall: kappa*R = 1.2240 reaches limit 0.95 (increase bend radius above 0.05263m or reduce outer radius)
}

// Tangents six times as long as the gap tie a line in a loop. A line can do that. A pipe can't,
// for it would run into itself.
func ExampleNewSweep_loop() {
	loop, err := warp.NewCurve([]warp.Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(0, 1.02, 0)},
		{Point: maths.V(0.12, 0.12, 0), Tangent: maths.V(1.02, 0, 0)},
	}, maths.ZAxis)
	if err != nil {
		log.Fatal(err)
	}
	_, err = warp.NewSweep(warp.SweepSpec{
		Curve: loop, OuterRadius: 0.006, InnerRadius: 0.0045, Ends: warp.OpenEnds,
	})
	fmt.Println(err)
	// Output:
	// warp: sweep overlaps itself: non-adjacent curve spans within 0.012 m
}

// Four lines that a skin is stretched between have to meet at the corners. Here the west side
// sets off half a centimetre from where the south end did.
func ExampleNewCoonsShell_cornersApart() {
	south, err := arch(0.12)
	if err != nil {
		log.Fatal(err)
	}
	north, err := arch(-0.12)
	if err != nil {
		log.Fatal(err)
	}
	west, err := side(-0.060, -0.04)
	if err != nil {
		log.Fatal(err)
	}
	east, err := side(0.065, 0.04)
	if err != nil {
		log.Fatal(err)
	}
	_, err = warp.NewCoonsShell(warp.CoonsShellSpec{
		South: south, North: north, West: west, East: east,
		Thickness: 0.003, Direction: warp.ShellInward,
	})
	fmt.Println(err)
	// Output:
	// warp: Coons boundary curves do not meet at corners at SW (0,0): gap 5.000 mm exceeds 0.100 mm
}

// The further out the melting begins, the more it fills in. Once it reaches past the end of
// the smaller part, that swells up too, and nobody says so.
func ExampleNewSmoothUnion_tooMuch() {
	plate, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0, 0), End: maths.V(0, 0.014, 0),
		StartRadius: 0.075, EndRadius: 0.070, Ends: warp.ClosedEnds, Up: maths.ZAxis,
	})
	if err != nil {
		log.Fatal(err)
	}
	neck, err := warp.NewTube(warp.TubeSpec{
		Start: maths.V(0, 0.008, 0), End: maths.V(0, 0.060, 0),
		StartRadius: 0.026, EndRadius: 0.011, Ends: warp.ClosedEnds, Up: maths.ZAxis,
	})
	if err != nil {
		log.Fatal(err)
	}
	for _, far := range []float64{0.04, 0.08, 0.12} {
		foot, err := warp.NewSmoothUnion(plate, neck, far)
		if err != nil {
			log.Fatal(err)
		}
		top := maths.V(0, 0.2, 0) // in the air, and then down onto it
		for range 100 {
			top.Y -= foot.Distance(top)
		}
		fmt.Printf("melted by %.2f, the foot is %.0f mm tall\n", far, 1000*top.Y)
	}
	// Output:
	// melted by 0.04, the foot is 60 mm tall
	// melted by 0.08, the foot is 64 mm tall
	// melted by 0.12, the foot is 71 mm tall
}
