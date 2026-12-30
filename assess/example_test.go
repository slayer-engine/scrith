package assess_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"context"
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// Somebody has put a cup down so hard that it's in the table. Be told what's wrong and what
// you could do about it, lift the cup, and ask whether that's any better.
func ExampleReport_Delta() {
	overlap := must(warp.SeamOverlapCriterion(0.0001, assess.SeverityViolation))
	suite := must(assess.NewSuite("does anything run into anything", overlap))
	here := must(warp.IdentityMate("room"))
	disc := func(radius, low, high float64) warp.Solid {
		return must(warp.NewTube(warp.TubeSpec{
			Start: maths.V(0, low, 0), End: maths.V(0, high, 0), Up: maths.XAxis,
			StartRadius: radius, Ends: warp.ClosedEnds,
		}))
	}
	look := func(height float64) assess.Report {
		room := must(warp.NewSolidGroup(warp.SolidGroupSpec{Name: "room", Parts: []warp.PartSpec{
			{Name: "table", Mate: here, Solid: disc(0.40, 0.70, 0.73)},
			{Name: "cup", Mate: here, Solid: disc(0.04, height, height+0.09)},
		}}))
		return must(room.Assess(context.Background(), suite))
	}

	before := look(0.72)
	fmt.Println(before.Findings()[0].Message)
	fmt.Println(before.Findings()[0].Hint)
	after := look(0.73)
	fmt.Println("better:", after.Delta(before).Improved())
	// Output:
	// parts "table" and "cup" interpenetrate by 10.00 mm (limit 0.10 mm), which is how thick the piece they share is: only a face of each is inside the other
	// move "cup" 10.00 mm towards (0.00, 1.00, 0.00), trim with Difference or SmoothDifference, or fuse with SmoothUnion
	// better: true
}

// must is what was made, or the end of the example.
func must[Made any](made Made, err error) Made {
	if err != nil {
		log.Fatal(err)
	}
	return made
}
