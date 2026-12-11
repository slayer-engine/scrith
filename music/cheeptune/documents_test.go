package cheeptune

import (
	"bytes"
	"errors"
	"testing"
)

// This file holds the tests of a library tune whose documents are bad, and
// of a voicing the instrument sheet cannot draw, both read from a place the
// test chooses. Each has its anti-test.

// libraryReader is a read function for openTune that serves docs and
// refuses the rest.
func libraryReader(docs map[string][]byte) func(string) ([]byte, error) {
	return func(name string) ([]byte, error) {
		if b, ok := docs[name]; ok {
			return b, nil
		}
		return nil, errors.New("absent")
	}
}

// TestALibraryTuneWithBadDocumentsIsRefusedNamingTheFault
//
//	tests: openTune
//	behaviour: a tune whose score does not read, that has no cut sheet, or whose sheet does not read is refused
//	added: 2026-12-10
func TestALibraryTuneWithBadDocumentsIsRefusedNamingTheFault(t *testing.T) {
	name := Library()[0]
	score, cuts := libraryDocs[name], libraryDocs[name+cutsSuffix]
	cases := []struct {
		what string
		docs map[string][]byte
		want string
	}{
		{"a score that does not read",
			map[string][]byte{name: []byte("not json"), name + cutsSuffix: cuts},
			name + ":"},
		{"no cut sheet",
			map[string][]byte{name: score},
			"has no cut sheet"},
		{"a cut sheet that does not read",
			map[string][]byte{name: score, name + cutsSuffix: []byte("not json")},
			name + cutsSuffix + ":"},
	}
	for _, c := range cases {
		_, _, err := openTune(name, libraryReader(c.docs))
		if err == nil {
			t.Errorf("%s was accepted", c.what)
			continue
		}
		wantErr(t, err, c.want)
	}
}

// TestALibraryTuneWithItsDocumentsIsOpenedWithItsSheet
//
//	tests: openTune
//	behaviour: a tune whose score and cut sheet are both served is opened and its sheet returned
//	anti-test of: TestALibraryTuneWithBadDocumentsIsRefusedNamingTheFault
//	added: 2026-12-10
func TestALibraryTuneWithItsDocumentsIsOpenedWithItsSheet(t *testing.T) {
	name := Library()[0]
	docs := map[string][]byte{name: libraryDocs[name],
		name + cutsSuffix: libraryDocs[name+cutsSuffix]}
	p, sheet, err := openTune(name, libraryReader(docs))
	if err != nil || p == nil || sheet == nil {
		t.Errorf("%s with its documents: %v %v %v", name, p, sheet, err)
	}
}

// oddVoicing is a built-in voicing with its first channel's role changed
// from lead to perc, written to a file of its own and its path said. A
// pitched channel on perc passes the voicing's own check; only the sheet,
// which has no note of that role to show it playing, cannot draw it.
func oddVoicing(t *testing.T, role string) string {
	t.Helper()
	doc, err := ReadDoc("@night-pad")
	if err != nil {
		t.Fatal(err)
	}
	doc = bytes.Replace(doc, []byte(`"role": "lead"`),
		[]byte(`"role": "`+role+`"`), 1)
	return writeDoc(t, "odd.json", string(doc))
}

// TestTheSheetNamesTheVoicingAndChannelItCannotDraw
//
//	tests: InstrumentSheet, panels
//	behaviour: a studio voicing with a pitched channel on perc is refused naming the voicing and channel
//	added: 2026-12-10
func TestTheSheetNamesTheVoicingAndChannelItCannotDraw(t *testing.T) {
	path := oddVoicing(t, "perc")
	_, err := InstrumentSheet([]string{path})
	wantErr(t, err, path+" channel 1:")
}

// TestTheSheetDrawsTheSameVoicingWhenItsRoleIsRight
//
//	tests: InstrumentSheet, panels
//	behaviour: the same voicing with its lead channel on lead is drawn
//	anti-test of: TestTheSheetNamesTheVoicingAndChannelItCannotDraw
//	added: 2026-12-10
func TestTheSheetDrawsTheSameVoicingWhenItsRoleIsRight(t *testing.T) {
	img, err := InstrumentSheet([]string{oddVoicing(t, "lead")})
	if err != nil || img.Bounds().Empty() {
		t.Errorf("the voicing with its role right: %v", err)
	}
}
