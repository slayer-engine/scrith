// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package film_test

import (
	"testing"

	"github.com/slayer-engine/scrith/film"
)

// TestAPixelsFacesAreSpreadEvenly
//
//	tests: film.OnFace
//	behaviour: a pixel's samples fill the square of the two numbers, alone and against a lamp's
//	added: 2026-12-28
//
//	ft:id=film.face.a_pixels_faces_are_spread_evenly
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPixelsFacesAreSpreadEvenly(t *testing.T) {
	t.Parallel()
	const samples = 256
	for _, turn := range [][2]float64{{0, 0}, {.31, .77}, {.9, .05}} {
		// the four numbers of a sample, two a face and two a lamp, each
		// cut in four: every one of 256 boxes should have about its one
		var boxes [4][4]int
		var across [4][4][4][4]bool
		for sample := range samples {
			a, b := film.OnFace(sample, turn[0], turn[1])
			c, d := film.OnLamp(sample, samples, 0, turn[0], turn[1])
			boxes[int(a*4)][int(b*4)]++
			across[int(a*4)][int(b*4)][int(c*4)][int(d*4)] = true
		}
		for _, row := range boxes {
			for _, held := range row {
				if held < samples/16-4 || held > samples/16+4 {
					t.Errorf("turned %v: a box of sixteen holds %d", turn, held)
				}
			}
		}
		var reached int
		for _, one := range across {
			for _, two := range one {
				for _, three := range two {
					for _, full := range three {
						if full {
							reached++
						}
					}
				}
			}
		}
		// drawn at random they would reach 162 of the 256
		if reached < 130 {
			t.Errorf("turned %v: face and lamp together reach %d of 256 "+
				"boxes", turn, reached)
		}
	}
}
