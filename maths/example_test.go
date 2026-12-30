package maths_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// The button is on the lamp, the lamp is on the desk, and somebody has turned the desk a
// quarter round to face the window. Can you put the light out without getting out of bed?
func ExampleSubspace() {
	desk := maths.NewSubspace(maths.V(1.4, 0.75, 0.3), maths.Rotation(maths.YAxis, 90*maths.Degree), 1)
	lamp := maths.NewSubspace(maths.V(0.6, 0, -0.2), maths.Identity, 1)
	button := maths.V(0, 0.02, 0.05) // from the middle of the lamp's foot

	at := lamp.Within(desk).Out(button) // from the middle of the room
	fmt.Printf("the button is at %.2f, %.2f, %.2f\n", at.X, at.Y, at.Z)

	shoulder, arm := maths.V(0.7, 0.6, -0.5), 0.7
	fmt.Println("in reach:", at.Sub(shoulder).Len() < arm)
	// Output:
	// the button is at 1.25, 0.77, -0.30
	// in reach: true
}

// Look straight into a shop window and you see the shop. Look along it and you see the
// street. The front of the glass gives back a twenty-fifth of the light that comes
// straight at it, and most of the light that only skims it.
func ExampleFresnel() {
	const glass = 1.52
	for _, degrees := range []float64{0, 45, 70, 85} {
		straight := math.Cos(degrees * maths.Degree)
		fmt.Printf("%.0f degrees: %.0f%%\n", degrees, 100*maths.Fresnel(straight, glass))
	}
	// Output:
	// 0 degrees: 4%
	// 45 degrees: 5%
	// 70 degrees: 17%
	// 85 degrees: 61%
}
