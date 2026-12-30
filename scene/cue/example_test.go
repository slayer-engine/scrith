package cue_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/slayer-engine/scrith/scene/cue"
)

// Why can't you hear the dragon? The sheet says when it roars, but somebody wrote "call"
// for "calls". A sheet with a word in it that means nothing isn't read at all, so you find
// out now and not when you're watching the film.
func ExampleRead() {
	const written = `{"version": 1, "seconds": 6, "makers": [
		{"who": "the gate", "sounds": [{"at": 1, "what": "portcullis"}]},
		{"who": "the dragon", "kind": "dragon", "call": [{"at": 4.2, "for": 1.5, "say": "roar"}]}
	]}`
	// Go's JSON error picks "cannot" or "unable to" at random, so check what the refusal
	// is and that it names the word, not the sentence around them.
	_, err := cue.Read(strings.NewReader(written))
	if !errors.Is(err, cue.ErrSheet) ||
		!strings.Contains(err.Error(), `unknown object member name "call"`) {
		log.Fatal("the misspelt word was not refused by name: ", err)
	}
	fmt.Println("the sheet is refused, and names the word it does not know")

	sheet, err := cue.Read(strings.NewReader(strings.Replace(written, `"call"`, `"calls"`, 1)))
	if err != nil {
		log.Fatal(err)
	}
	dragon := sheet.Makers[1]
	fmt.Printf("%s: %s, at %v seconds\n", dragon.Who, dragon.Calls[0].Say, dragon.Calls[0].At)
	// Output:
	// the sheet is refused, and names the word it does not know
	// the dragon: roar, at 4.2 seconds
}
