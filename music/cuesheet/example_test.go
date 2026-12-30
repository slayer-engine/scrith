package cuesheet_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"fmt"
	"log"
	"time"

	"github.com/slayer-engine/scrith/music/cuesheet"
)

// How bright is the lamp just now? The sheet says what the lamp does with the music, by the
// bar and the beat. This one jumps on every beat, and from the third bar it comes up slowly.
func ExampleSheet_At() {
	clock, err := cuesheet.Fixed(120, 4, 8, nil) // 120 beats a minute, four to a bar, eight bars
	if err != nil {
		log.Fatal(err)
	}
	lamp := cuesheet.Channel{Name: "lamp", Least: 0, Most: 1, Rest: 0.1}
	sheet, err := cuesheet.Read([]byte(`cues:
  - {at: "1", pulse: "x...x...x...x...", flash: {lamp: 1}, decay: 0.5}
  - {at: "3", quiet: [lamp], lamp: 0.6, until: "4"}
`), []cuesheet.Channel{lamp}, clock)
	if err != nil {
		log.Fatal(err)
	}
	for _, at := range []time.Duration{0, 400, 500, 4000, 5000, 6000} {
		now := at * time.Millisecond
		fmt.Printf("%v: %.2f\n", now, sheet.At(now)["lamp"])
	}
	// Output:
	// 0s: 1.00
	// 400ms: 0.28
	// 500ms: 1.00
	// 4s: 0.10
	// 5s: 0.35
	// 6s: 0.60
}
