package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"math"

	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// Example_engines makes the block of an aeroplane's engine, four stars of seven cylinders one
// behind another, and asks it where the first cylinder's head goes on.
func Example_engines() {
	const bore, stroke, rod, deck, wall = 0.146, 0.152, 0.28, 0.45, 0.008 // in metres
	star, err := warp.NewRadialBlock(4, 7, 0.20, bore, stroke, rod, deck, wall)
	if err != nil {
		log.Fatal(err)
	}
	head := star.Frames()["bank-r1-c1-deck"] // with its z pointing out of the cylinder
	cylinders := len(star.Spec().Banks)      // in a star, each one is a bank of its own
	litres := float64(cylinders) * math.Pi / 4 * bore * bore * stroke * 1000
	fmt.Printf("%d cylinders, %.0f litres\n", cylinders, litres)
	fmt.Printf("the first head goes on %.2f metres above the crank\n", head.Origin.Y)
	// Output:
	// 28 cylinders, 71 litres
	// the first head goes on 0.45 metres above the crank
}
