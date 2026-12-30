package drawable_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/drawable"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// Will the graphics card draw this? Ask before you wait for a picture of it. If the answer
// is no, you're told why, and what to do about it is in the brackets.
func ExampleCheck() {
	mirror := &thing.Material{Name: "an old mirror", Colour: maths.Grey(0.9), Gloss: 1, Bumps: 0.1}
	ball := &thing.Thing{Shape: shape.Sphere{Radius: 1}, Material: mirror}
	fmt.Println(drawable.Check(ball))

	mirror.Bumps, mirror.Satin = 0, 0.1
	fmt.Println("and now, will it?", drawable.Check(ball) == nil)
	// Output:
	// "an old mirror": CPU-only rough mirror (leave Bumps at nought, and spread the highlight with Satin)
	// and now, will it? true
}
