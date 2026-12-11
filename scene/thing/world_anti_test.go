package thing

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
)

// TestTheSunIsAFullWidthNotAHalfWidth
//
//	tests: Sun
//	behaviour: the sun lamp is a full width, not the half-angle alone
//	anti-test of: TestSunIsAsWideAsTheSunLooks
//	added: 2026-12-10
//
// The sun looks twice the arctangent of its radius over its distance
// wide, because the arctangent is only the angle from its middle to its
// edge; the half-width, 0.266 degrees, is out by far more than the
// tolerance the full width is held to.
func TestTheSunIsAFullWidthNotAHalfWidth(t *testing.T) {
	radius := picked(t, "world_adds-sun-radius-km")
	distance := picked(t, "world_adds-astronomical-unit-km")
	half := math.Atan(radius / distance)
	sun, ok := Sun(maths.Up, maths.Grey(unity)).(film.Sun)
	if !ok {
		t.Fatal("Sun gave no film sun")
	}
	tolerance := picked(t, "world_adds-sun-width-tolerance-degrees")
	if out := math.Abs(sun.Size-half) / maths.Degree; out <= tolerance {
		t.Errorf("the sun is %v radians wide, only %v degrees from its half",
			sun.Size, out)
	}
}

// TestAWorldNeverToldAnAuthorHasNoneAndKeepsNoLampsWhenTold
//
//	tests: World
//	behaviour: no author recorded is none; keeping no lamp leaves no author
//	anti-test of: TestWorldCarriesAuthorshipWhenLampsAreFiltered
//	added: 2026-12-10
//
// Authorship follows what it was recorded for: a surface or a lamp never
// given an author has none; and when no lamp is kept, no lamp is left
// and the author of the one that was removed is gone with it.
func TestAWorldNeverToldAnAuthorHasNoneAndKeepsNoLampsWhenTold(
	t *testing.T) {
	world := NewWorld()
	surface := world.Add(Thing{})
	if got, ok := world.AuthorOf(surface); ok || got != (AuthorRef{}) {
		t.Errorf("a surface never given an author has %v, %t", got, ok)
	}
	world.Lamp(Sun(maths.Up, maths.Grey(unity)))
	if got := world.LampAuthor(nought); got != (AuthorRef{}) {
		t.Errorf("a lamp never given an author has %v", got)
	}
	tag := AuthorRef{Collection: "lamps", Name: "dropped"}
	world.AuthoredLamp(Sun(maths.XAxis, maths.Grey(unity)), tag)
	world.KeepLamps(func(int) bool { return false })
	if len(world.Lamps) != nought || world.LampAuthor(unity) != (AuthorRef{}) {
		t.Errorf("keeping no lamp left %d lamps, the second authored %v",
			len(world.Lamps), world.LampAuthor(unity))
	}
}
