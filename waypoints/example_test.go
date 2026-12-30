package waypoints_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// New York is a long way south of London. Which way does the aeroplane set off? North of
// west, for that's the short way round a ball.
func ExampleRoute() {
	over := func(name string, north, east float64) waypoints.Waypoint {
		place, err := waypoints.On(frame.Earth(), name, frame.Geodetic{
			Latitude: north * maths.Degree, Longitude: east * maths.Degree, Height: 11_000,
		})
		if err != nil {
			log.Fatal(err)
		}
		return place
	}
	flight, err := waypoints.Route{
		Name:   "the morning flight",
		Points: []waypoints.Waypoint{over("London", 51.5, -0.5), over("New York", 40.6, -73.8)},
		Legs:   []waypoints.Regime{waypoints.Air{Speed: 250}}, // metres a second
	}.Track()
	if err != nil {
		log.Fatal(err)
	}
	there := flight.End()
	fmt.Printf("it sets off heading %.0f degrees\n", flight.HeadingDegrees(0))
	fmt.Printf("%.1f hours later it's there, heading %.0f\n", there.Hours(), flight.HeadingDegrees(there))
	// Output:
	// it sets off heading 288 degrees
	// 6.2 hours later it's there, heading 231
}
