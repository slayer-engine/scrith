//go:build draw

package cheeptune

import (
	"testing"
)

// TestAPairThatFitsIsNotRefused
//
//	tests: Open
//	behaviour: crypt with the voicing it was written for opens
//	added: 2026-11-14
func TestAPairThatFitsIsNotRefused(t *testing.T) {
	if _, err := Open("@crypt", "@crypt-dmg"); err != nil {
		t.Errorf("the pair crypt was voiced for does not render: %v",
			err)
	}
}

// TestAPairThatClipsIsRefused
//
//	tests: Open
//	behaviour: crypt with the dmg echo voicing clips and is refused
//	anti-test of: TestAPairThatFitsIsNotRefused
//	added: 2026-11-14
func TestAPairThatClipsIsRefused(t *testing.T) {
	_, err := Open("@crypt", "@dmg-echo")
	wantErr(t, err, "clips")
}
