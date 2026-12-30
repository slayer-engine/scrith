package thing_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"time"

	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// A thing is a shape, what it's made of, and where it is: a ring of titanium that turns
// round once a minute.
func ExampleThing() {
	titanium, err := materials.ByName("titanium")
	if err != nil {
		log.Fatal(err)
	}
	satin, err := thing.FinishOf("satin")
	if err != nil {
		log.Fatal(err)
	}
	look, err := thing.Made(titanium, satin)
	if err != nil {
		log.Fatal(err)
	}
	ring := thing.Thing{
		Shape:    shape.Tube{Radius: 1, Thick: 0.05, Height: 0.3},
		Material: look,
		Motion:   thing.Spin{In: maths.Local(), Axis: maths.YAxis, Period: time.Minute},
	}
	// where a scratch on the front of it has got to, a quarter of a minute later
	scratch := ring.At(15 * time.Second).Out(maths.V(0, 0, 1))
	fmt.Printf("%s: %.0f %.0f %.0f\n", ring.Material.Name, scratch.X, scratch.Y, scratch.Z)
	// Output:
	// titanium: 1 0 0
}
