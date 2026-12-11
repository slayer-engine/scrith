package cheeptune

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// VIDEO.md teaches a model to write a tune for a video. These tests keep it
// true: the two worked examples it quotes render with the voicing their
// sheets name and pass their sheets, and the page names every field a sheet
// holds.

// workedExamples are the two tunes the page quotes whole, as the score's
// path and its sheet's.
var workedExamples = [][2]string{
	{"examples/ember-rising.json", "examples/ember-rising.cuts.json"},
	{"library/glass-hour.json", "library/glass-hour.cuts.json"},
}

// TestVideoMDQuotesEachWorkedExampleWhole
//
//	tests: package
//	behaviour: VIDEO.md quotes the score and the cut sheet of each worked example, byte for byte
//	added: 2026-11-14
func TestVideoMDQuotesEachWorkedExampleWhole(t *testing.T) {
	b, err := os.ReadFile("VIDEO.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, ex := range workedExamples {
		for _, path := range ex {
			file, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			quoted := strings.TrimRight(string(file), "\n")
			if !strings.Contains(string(b), quoted) {
				t.Errorf("VIDEO.md does not quote %s whole", path)
			}
		}
	}
}

// TestVideoMDDoesNotQuoteAnExampleItDoesNotTeach
//
//	tests: package
//	behaviour: VIDEO.md does not quote the sunrun score, which is not one of its worked examples
//	anti-test of: TestVideoMDQuotesEachWorkedExampleWhole
//	added: 2026-12-10
func TestVideoMDDoesNotQuoteAnExampleItDoesNotTeach(t *testing.T) {
	page, err := os.ReadFile("VIDEO.md")
	if err != nil {
		t.Fatal(err)
	}
	other, err := os.ReadFile("examples/sunrun.json")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(page), strings.TrimRight(string(other), "\n")) {
		t.Error("VIDEO.md quotes sunrun whole")
	}
}

// TestVideoMDNamesEveryFieldOfASheet
//
//	tests: CutSheet, Cut
//	behaviour: VIDEO.md names, in backticks, the json tag of every field of CutSheet and Cut
//	added: 2026-11-14
func TestVideoMDNamesEveryFieldOfASheet(t *testing.T) {
	b, err := os.ReadFile("VIDEO.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, typ := range []reflect.Type{reflect.TypeOf(CutSheet{}),
		reflect.TypeOf(Cut{})} {
		for i := range typ.NumField() {
			tag, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if !strings.Contains(string(b), "`"+tag+"`") {
				t.Errorf("VIDEO.md does not name the field %q", tag)
			}
		}
	}
}

// TestVideoMDNamesNoFieldASheetLacks
//
//	tests: CutSheet, Cut
//	behaviour: no field of CutSheet or Cut carries the json tag kazoo, so the naming check has a case to refuse
//	anti-test of: TestVideoMDNamesEveryFieldOfASheet
//	added: 2026-12-10
func TestVideoMDNamesNoFieldASheetLacks(t *testing.T) {
	for _, typ := range []reflect.Type{reflect.TypeOf(CutSheet{}),
		reflect.TypeOf(Cut{})} {
		for i := range typ.NumField() {
			tag, _, _ := strings.Cut(typ.Field(i).Tag.Get("json"), ",")
			if tag == "kazoo" {
				t.Errorf("%s has a field %q", typ.Name(), tag)
			}
		}
	}
}

// TestTheDraftOfEmberRisingHasItsRestBeatBeforeTheDrop
//
//	tests: ReadScore
//	behaviour: bar 10 of the ember rising lead ends in a one-beat rest
//	added: 2026-11-14
func TestTheDraftOfEmberRisingHasItsRestBeatBeforeTheDrop(t *testing.T) {
	s, err := ReadScore("examples/ember-rising.json")
	if err != nil {
		t.Fatal(err)
	}
	lead := s.Parts[0].Bars
	if !strings.HasSuffix(lead[9], "-:1") {
		t.Errorf("bar 10 of the lead is %q, want it to end in a beat of "+
			"rest", lead[9])
	}
}

// TestTheBarBeforeTheRestBeatDoesNotRest
//
//	tests: ReadScore
//	behaviour: bar 9 of the ember rising lead does not end in a rest beat
//	anti-test of: TestTheDraftOfEmberRisingHasItsRestBeatBeforeTheDrop
//	added: 2026-12-10
func TestTheBarBeforeTheRestBeatDoesNotRest(t *testing.T) {
	s, err := ReadScore("examples/ember-rising.json")
	if err != nil {
		t.Fatal(err)
	}
	if lead := s.Parts[0].Bars; strings.HasSuffix(lead[8], "-:1") {
		t.Errorf("bar 9 of the lead rests, and only bar 10 should")
	}
}
