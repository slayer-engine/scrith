//go:build draw

package cheeptune

import "testing"

// TestAPiecesNotesAreItsRoles
//
//	tests: Piece.Notes
//	behaviour: sunrun's perc notes are hits and its lead notes run forward inside the score
//	added: 2026-11-14
func TestAPiecesNotesAreItsRoles(t *testing.T) {
	piece, err := Open("examples/sunrun.json", "@leap-dmg")
	if err != nil {
		t.Fatal(err)
	}
	drums := piece.Notes("perc")
	if len(drums) == 0 || drums[0].Hit == "" {
		t.Fatalf("sunrun's drums are %v", drums)
	}
	for _, one := range piece.Notes("lead") {
		if !(one.Off > one.On) || one.On < 0 ||
			one.On > piece.Score.Seconds() {
			t.Errorf("a lead note runs %v to %v", one.On, one.Off)
		}
	}
}

// TestARoleAPieceHasNotHasNoNotes
//
//	tests: Piece.Notes
//	behaviour: asking sunrun for a kazoo role returns no notes
//	anti-test of: TestAPiecesNotesAreItsRoles
//	added: 2026-12-10
func TestARoleAPieceHasNotHasNoNotes(t *testing.T) {
	piece, err := Open("examples/sunrun.json", "@leap-dmg")
	if err != nil {
		t.Fatal(err)
	}
	if len(piece.Notes("kazoo")) != 0 {
		t.Error("sunrun has a kazoo")
	}
}
