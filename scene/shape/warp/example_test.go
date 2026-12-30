package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// Bend a pipe, and drill a window in the side of it.
func ExampleDifference() {
	bend, err := warp.NewCurve([]warp.Knot{
		{Point: maths.V(0, 0, 0), Tangent: maths.V(2, 0, 0)},
		{Point: maths.V(1, 1, 0), Tangent: maths.V(0, 2, 0)},
	}, maths.V(0, 0, 1))
	if err != nil {
		log.Fatal(err)
	}
	pipe, err := warp.NewSweep(warp.SweepSpec{
		Curve: bend, OuterRadius: 0.10, InnerRadius: 0.09, Ends: warp.OpenEnds,
	})
	if err != nil {
		log.Fatal(err)
	}
	middle, err := bend.AtLength(bend.Length() / 2)
	if err != nil {
		log.Fatal(err)
	}
	drill, err := warp.NewTube(warp.TubeSpec{
		Start: middle.Origin, End: middle.Origin.Add(maths.V(0, 0, 0.2)), StartRadius: 0.04, Up: maths.V(0, 1, 0), Ends: warp.ClosedEnds,
	})
	if err != nil {
		log.Fatal(err)
	}
	window, err := warp.NewDifference(pipe, drill, "window")
	if err != nil {
		log.Fatal(err)
	}
	// halfway round the bend, in the middle of the wall: metal before, and air after
	wall := middle.Origin.Add(maths.V(0, 0, 0.095))
	fmt.Printf("%.2f metres of pipe\n", bend.Length())
	fmt.Println(pipe.Distance(wall) < 0, window.Distance(wall) < 0)
	// Output:
	// 1.62 metres of pipe
	// true false
}
