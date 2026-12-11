//go:build draw

package cheeptune

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

// lengthFewest and lengthMost are the length a tune for a video has, in
// seconds. Defined 2026-11-12: 30 to 90 seconds.
const (
	lengthFewest = 30.0
	lengthMost   = 90.0
)

// identFewest and identMost are the length of an ident, the few seconds
// at the head of every short, in seconds. Defined by the composer's
// brief, 2026-11-12: "two to four seconds".
const (
	identFewest = 2.0
	identMost   = 4.0
)

// shortForms are the library's tunes that are idents and not tunes for
// the length of a video. A tune is one or the other by name here, not by
// how long it happens to be, so a tune that came out short is still
// refused.
var shortForms = map[string]bool{
	"zappy-ident":         true,
	"zappy-ident-falling": true,
}

// TestAShortTuneThatIsNotAnIdentIsNotExcused
//
//	tests: Library, OpenTune
//	behaviour: a library tune under thirty seconds not listed as an ident fails; every listed ident is in it
//	anti-test of: TestEveryLibraryTuneLoadsRendersAndIsTheRightLength
//	added: 2026-11-14
func TestAShortTuneThatIsNotAnIdentIsNotExcused(t *testing.T) {
	for _, name := range Library() {
		if shortForms[name] {
			continue
		}
		_, sheet, err := OpenTune(name)
		if err == nil && sheet.Seconds < lengthFewest {
			t.Errorf("%s is %.1f s and is not listed as an ident", name,
				sheet.Seconds)
		}
	}
	for name := range shortForms {
		if !slices.Contains(Library(), name) {
			t.Errorf("%s is listed as an ident and is not in the library",
				name)
		}
	}
}

// TestEveryLibraryTuneLoadsRendersAndIsTheRightLength
//
//	tests: Library, OpenTune
//	behaviour: every library tune opens, is in its length range, does not clip and is named for itself
//	added: 2026-11-14
//
// The length range is two to four seconds for an ident.
func TestEveryLibraryTuneLoadsRendersAndIsTheRightLength(t *testing.T) {
	names := Library()
	if len(names) == 0 {
		t.Fatal("the library is empty")
	}
	for _, name := range names {
		p, sheet, err := OpenTune(name)
		if err != nil {
			t.Errorf("%s: %v", name, err)
			continue
		}
		fewest, most := lengthFewest, lengthMost
		if shortForms[name] {
			fewest, most = identFewest, identMost
		}
		if sheet.Seconds < fewest || sheet.Seconds > most {
			t.Errorf("%s is %.1f s; it should be %v to %v", name,
				sheet.Seconds, fewest, most)
		}
		if p.Peak >= 1 {
			t.Errorf("%s clips: peak %v", name, p.Peak)
		}
		if p.Score.Name != name {
			t.Errorf("%s is named %q inside", name, p.Score.Name)
		}
	}
}

// TestALibraryTuneIsNamedWithAnAtLikeABuiltIn
//
//	tests: Open, OpenTune
//	behaviour: the first library tune opens under its name with an at sign, with the voicing its sheet names
//	added: 2026-11-14
func TestALibraryTuneIsNamedWithAnAtLikeABuiltIn(t *testing.T) {
	name := Library()[0]
	_, sheet, err := OpenTune(name)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open("@"+name, sheet.Voicing); err != nil {
		t.Errorf("@%s does not open: %v", name, err)
	}
}

// TestAnUnknownTuneNameIsNotOpenedWithAnAt
//
//	tests: Open
//	behaviour: an at sign and a name that is not in the library is refused as no built-in
//	anti-test of: TestALibraryTuneIsNamedWithAnAtLikeABuiltIn
//	added: 2026-12-10
func TestAnUnknownTuneNameIsNotOpenedWithAnAt(t *testing.T) {
	_, sheet, err := OpenTune(Library()[0])
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open("@no-such-tune", sheet.Voicing); err == nil ||
		!strings.Contains(err.Error(), "no built-in") {
		t.Errorf("an unknown name gave %v", err)
	}
}

// TestALibrarySheetWithItsOwnVoicingOpens
//
//	tests: openTune
//	behaviour: the first library tune read as it is, with the voicing its sheet names, opens
//	added: 2026-12-10
func TestALibrarySheetWithItsOwnVoicingOpens(t *testing.T) {
	name := Library()[0]
	if _, _, err := openTune(name, libraryDoc); err != nil {
		t.Errorf("%s: %v", name, err)
	}
}

// TestASheetWhoseVoicingIsNotThereNamesTheTuneAndTheVoicing
//
//	tests: openTune
//	behaviour: a library sheet whose voicing is missing is refused naming the tune and the voicing
//	anti-test of: TestALibrarySheetWithItsOwnVoicingOpens
//	added: 2026-11-14
func TestASheetWhoseVoicingIsNotThereNamesTheTuneAndTheVoicing(t *testing.T) {
	name := Library()[0]
	read := func(doc string) ([]byte, error) {
		b, err := libraryDoc(doc)
		if err == nil && strings.HasSuffix(doc, cutsSuffix) {
			var sheet CutSheet
			if err := decodeStrict(b, &sheet); err != nil {
				return nil, err
			}
			sheet.Voicing = "@no-such-voicing"
			return json.Marshal(sheet)
		}
		return b, err
	}
	_, _, err := openTune(name, read)
	if err == nil || !strings.Contains(err.Error(), name) ||
		!strings.Contains(err.Error(), "@no-such-voicing") {
		t.Errorf("a missing voicing gave %v, want the tune and the voicing",
			err)
	}
}

// TestALibraryTuneGivenAsTheVoicingIsRefused
//
//	tests: Open, LibraryVoicings
//	behaviour: a library tune named where a voicing belongs is refused as a score
//	anti-test of: TestALibraryVoicingIsNamedWithAnAtAndIsNotATune
//	added: 2026-12-10
func TestALibraryTuneGivenAsTheVoicingIsRefused(t *testing.T) {
	_, err := Open("@glass-acid", "@"+Library()[0])
	if err == nil || !strings.Contains(err.Error(), "is a score") {
		t.Errorf("a tune where a voicing belongs gave %v", err)
	}
}

// TestALibraryVoicingIsNamedWithAnAtAndIsNotATune
//
//	tests: LibraryVoicings, Open
//	behaviour: the library lists @acid-draft among its voicings, none as a tune, and each opens as a voicing
//	added: 2026-11-14
func TestALibraryVoicingIsNamedWithAnAtAndIsNotATune(t *testing.T) {
	voicings := LibraryVoicings()
	if !slices.Contains(voicings, "@acid-draft") {
		t.Fatalf("the library's voicings are %v, want @acid-draft", voicings)
	}
	for _, name := range voicings {
		if slices.Contains(Library(), strings.TrimPrefix(name, "@")) {
			t.Errorf("%s is a voicing and is listed as a tune", name)
		}
		if _, err := Open("@glass-acid", name); err != nil &&
			!strings.Contains(err.Error(), "clips") {
			t.Errorf("%s does not open as a voicing: %v", name, err)
		}
	}
}
