package assembly_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"time"

	"github.com/slayer-engine/scrith/scene/assembly"
)

// Will the wheel go on the axle? The axle is twenty millimetres through, and somebody has
// drilled the wheel a fifth of a millimetre too small.
func ExampleCheckReference() {
	pin := assembly.Cylinder{Role: assembly.Pin, RadiusM: 0.0100, SpanM: [2]float64{0, 0.030}}
	hole := assembly.Cylinder{Role: assembly.Bore, RadiusM: 0.0099, SpanM: [2]float64{0, 0.025}}
	cart := &assembly.Assembly{
		Name: "cart",
		Children: []*assembly.Assembly{
			{Name: "axle", Mounts: map[string]assembly.Mount{"end": {Cylinder: &pin}}},
			{Name: "wheel", Mounts: map[string]assembly.Mount{"hub": {Cylinder: &hole}}},
		},
		Mates: []assembly.Mate{{
			Name:        "wheel on axle",
			A:           assembly.MountRef{Child: "axle", Name: "end"},
			B:           assembly.MountRef{Child: "wheel", Name: "hub"},
			EngagementM: 0.020, // how much of the axle has to be in the wheel
		}},
	}
	fmt.Println(assembly.CheckReference(cart).FirstViolation())
	hole.RadiusM = 0.0101
	fmt.Println("with a bigger drill, it goes on:", !assembly.CheckReference(cart).HasViolation())
	// Output:
	// cart/wheel on axle: radial-clearance outside tolerance: -0.1 mm, at least 0 mm, 0.1 mm short
	// with a bigger drill, it goes on: true
}

// How far down has a piston gone when the crank is a quarter of the way round? You'd say
// half way. It's further than that, for the rod between them has to lean.
func ExampleSliderCrank() {
	engine := assembly.SliderCrank{
		Drive:  assembly.Drive{Hertz: 1}, // once round in a second
		ThrowM: 0.043, LengthM: 0.143,
	}
	height := func(t time.Duration) float64 {
		_, piston := engine.Pins(t)
		return piston.Y
	}
	top, now, bottom := height(0), height(250*time.Millisecond), height(500*time.Millisecond)
	fmt.Printf("%.0f%% of the way\n", 100*(top-now)/(top-bottom))
	// Output:
	// 58% of the way
}
