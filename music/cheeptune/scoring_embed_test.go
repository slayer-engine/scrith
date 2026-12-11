package cheeptune

import (
	"bytes"
	"os"
	"testing"
)

// TestScoringBytesAreTheFile
//
//	tests: Scoring
//	behaviour: Scoring is SCORING.md as it is on disk
//	added: 2026-11-14
func TestScoringBytesAreTheFile(t *testing.T) {
	raw, err := os.ReadFile("SCORING.md")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(Scoring(), raw) {
		t.Error("Scoring is not SCORING.md")
	}
}

// TestScoringBytesAreACopy
//
//	tests: Scoring
//	behaviour: a caller that changes what it was given does not change what the next caller gets
//	anti-test of: TestScoringBytesAreTheFile
//	added: 2026-11-14
func TestScoringBytesAreACopy(t *testing.T) {
	given := Scoring()
	given[0] = 'X'
	if Scoring()[0] == 'X' {
		t.Error("Scoring gave its own bytes to be changed")
	}
}
