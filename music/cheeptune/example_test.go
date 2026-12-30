package cheeptune_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"time"

	"github.com/slayer-engine/scrith/music/cheeptune"
)

// A tune is a score and a machine to play it on. This machine is a Game Boy.
func ExampleOpen() {
	tune, err := cheeptune.Open("@crypt", "@crypt-dmg")
	if err != nil {
		log.Fatal(err)
	}
	_, _, beats, _, _ := tune.At(5 * time.Second)
	fmt.Printf("%.0f seconds of it, at %d samples a second\n", tune.Duration().Seconds(), tune.Rate)
	fmt.Printf("five seconds in, it has played %.1f beats\n", beats)
	// Output:
	// 15 seconds of it, at 44100 samples a second
	// five seconds in, it has played 10.8 beats
}
