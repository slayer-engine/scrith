package shape_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// A shape says where its surface is, and nothing else. Ask a ball where a ray meets it.
func ExampleSphere() {
	ball := shape.Sphere{Radius: 1}
	ray := maths.NewRay(maths.V(0, 0, 5), maths.V(0, 0, -1)) // five metres back, looking forward

	far, met := ball.Hit(ray, 0, math.Inf(1))
	fmt.Println(met, far)
	fmt.Println(ball.Distance(maths.V(0, 3, 0))) // two metres above the top of it
	// Output:
	// true 4
	// 2
}
