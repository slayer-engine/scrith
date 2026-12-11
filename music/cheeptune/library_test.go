package cheeptune

import (
	"slices"
	"strings"
	"testing"
)

// Every tune in the library loads with its sheet, renders without clipping
// with the voicing its sheet names, and runs 30 to 90 seconds. This renders
// each tune: about a third of a second for each, so the library takes around
// ten seconds.

// TestEveryLibraryTuneHasAFinishThatIsNotALoop
//
//	tests: Library, ReadScore
//	behaviour: every library tune reads as a score that does not loop
//	added: 2026-11-14
func TestEveryLibraryTuneHasAFinishThatIsNotALoop(t *testing.T) {
	for _, name := range Library() {
		s, err := ReadScore("@" + name)
		if err != nil {
			t.Fatal(err)
		}
		if s.Loop {
			t.Errorf("%s loops; a tune for a video ends", name)
		}
	}
}

// TestABuiltInScoreLoopsWhereALibraryTuneDoesNot
//
//	tests: ReadScore
//	behaviour: the built-in dusk reads as a score that loops, so a library tune's end is a visible difference
//	anti-test of: TestEveryLibraryTuneHasAFinishThatIsNotALoop
//	added: 2026-12-10
func TestABuiltInScoreLoopsWhereALibraryTuneDoesNot(t *testing.T) {
	s, err := ReadScore("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Loop {
		t.Error("dusk does not loop")
	}
}

// TestNoLibraryTuneTakesABuiltInsName
//
//	tests: Library, Builtin
//	behaviour: no library tune is named as a built-in is, and each is a plain lowercase name, no trailing number
//	added: 2026-11-14
func TestNoLibraryTuneTakesABuiltInsName(t *testing.T) {
	scores, voicings := Builtin()
	for _, name := range Library() {
		if slices.Contains(scores, "@"+name) ||
			slices.Contains(voicings, "@"+name) {
			t.Errorf("%s is also a built-in", name)
		}
		if strings.Contains(name, ".") || name != strings.ToLower(name) ||
			strings.ContainsAny(name[len(name)-1:], "0123456789") {
			t.Errorf("%q is not a plain lowercase name with no number "+
				"at the end", name)
		}
	}
}

// TestABuiltInsNameIsNotInTheLibrary
//
//	tests: Library
//	behaviour: the built-in names crypt and dusk are not listed by the library
//	anti-test of: TestNoLibraryTuneTakesABuiltInsName
//	added: 2026-12-10
func TestABuiltInsNameIsNotInTheLibrary(t *testing.T) {
	for _, name := range []string{"crypt", "dusk"} {
		if slices.Contains(Library(), name) {
			t.Errorf("the library lists the built-in %s", name)
		}
	}
}

// TestAnUnknownLibraryTuneIsRefusedWithTheNamesThatExist
//
//	tests: OpenTune
//	behaviour: an unknown library tune is refused, listing the names that exist
//	anti-test of: TestEveryLibraryTuneLoadsRendersAndIsTheRightLength
//	added: 2026-11-14
func TestAnUnknownLibraryTuneIsRefusedWithTheNamesThatExist(t *testing.T) {
	_, _, err := OpenTune("no-such-tune")
	if err == nil || !strings.Contains(err.Error(), Library()[0]) {
		t.Errorf("an unknown tune gave %v, want the names listed", err)
	}
}

// TestEveryListedLibraryVoicingIsOne
//
//	tests: LibraryVoicings, libraryVoicing
//	behaviour: the library lists some voicings, and each listed one is taken for a voicing
//	added: 2026-12-10
func TestEveryListedLibraryVoicingIsOne(t *testing.T) {
	listed := LibraryVoicings()
	if len(listed) == 0 {
		t.Fatal("the library lists no voicings")
	}
	for _, name := range listed {
		if !libraryVoicing(strings.TrimPrefix(name, "@")) {
			t.Errorf("%q is listed and not taken for a voicing", name)
		}
	}
}

// TestATuneASheetAndAMissingFileAreNotLibraryVoicings
//
//	tests: libraryVoicing, LibraryVoicings
//	behaviour: a tune, a sheet and a missing file are not library voicings, and a tune is not listed as one
//	anti-test of: TestEveryListedLibraryVoicingIsOne
//	added: 2026-11-14
func TestATuneASheetAndAMissingFileAreNotLibraryVoicings(t *testing.T) {
	for _, name := range []string{"glass-hour", "glass-hour.cuts",
		"no-such-file"} {
		if libraryVoicing(name) {
			t.Errorf("%q is taken for a voicing", name)
		}
	}
	if slices.Contains(LibraryVoicings(), "@glass-hour") {
		t.Error("a tune is listed as a voicing")
	}
}
