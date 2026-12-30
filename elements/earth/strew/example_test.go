package strew_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/elements/earth/strew"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/mesh/cast"
)

// hillside is ground that climbs one metre in four, as far as anybody can see.
type hillside struct{}

// Under is the ground under a place, and which way it faces.
func (hillside) Under(x, z float64) (point, normal maths.Vec, found bool) {
	return maths.V(x, -z/4, z), maths.V(0, 4, 1).Unit(), true
}

// Seen is whether anybody could see a place from where they stand.
func (hillside) Seen(x, z float64) bool { return true }

// What does a hillside of loose stones cost to keep? One stone. Each of the others is that
// one again, at another size and turned another way.
func ExampleLay() {
	stone, _, err := cast.Mesh(hexes.Sphere{Splits: 4}, func(p maths.Vec) maths.Vec {
		return maths.V(0.5*p.X, 0.3*p.Y, 0.4*p.Z) // a metre long, and flatter than a ball
	}, nil, false)
	if err != nil {
		log.Fatal(err)
	}
	laid, err := strew.Lay(strew.Strew{
		Density: 4, Smallest: 0.05, Largest: 1, Power: 2, // four to a square metre, mostly small
		Flat: 0.1, SteepFrom: 0.1, SteepUntil: 0.6, Uphill: 2, // and fewer where it's level
		SinkLeast: 0.2, SinkMost: 0.4, Reach: 100, Colours: 1, Seed: 7,
	}, []*mesh.Mesh{stone}, hillside{}, maths.V(0, 1.7, 0))
	if err != nil {
		log.Fatal(err)
	}
	grey := laid.Groups[0] // the only colour
	fmt.Printf("%d stones to look at, of %d triangles\n", laid.Count(), grey.FaceCount())
	fmt.Printf("%d triangles to keep\n", grey.StoredFaces())
	// Output:
	// 679 stones to look at, of 217280 triangles
	// 320 triangles to keep
}
