package mesh

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAChordNearTheRimOfABallIsShorterThanItsDiameter
//
//	tests: Mesh.InteriorChord
//	behaviour: from a hit a ninth of a radius from the ball's rim, a straight chord is short, under the diameter
//	anti-test of: TestInteriorChordsAcrossABallAreItsChords
//	added: 2026-12-10
func TestAChordNearTheRimOfABallIsShorterThanItsDiameter(t *testing.T) {
	made, _, _ := ball(t, 2)
	across := maths.V(-1, 0, 0)
	met := metOn(t, made, maths.V(3, .9, .05), across)
	chord, ok := made.InteriorChord(ChordQuery{From: met, Toward: across, Limit: 10})
	if !ok {
		t.Fatal("no chord near the ball's rim")
	}
	length := chord.End.Sub(chord.Start).Len()
	want := 2 * math.Sqrt(1-.9*.9-.05*.05)
	if math.Abs(length-want) > .1 {
		t.Errorf("the chord is %v long; the ball's is %v there", length, want)
	}
}
