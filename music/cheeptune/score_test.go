package cheeptune

import (
	"strconv"
	"strings"
	"testing"
)

// score is a small score around the given parts, as a document.
func score(meter int, loop bool, parts string) []byte {
	l := "false"
	if loop {
		l = "true"
	}
	return []byte(`{"name": "t", "tempo": 120, "meter": ` +
		strconv.Itoa(meter) + `, "loop": ` + l + `, "parts": [` + parts + `]}`)
}

func wantErr(t *testing.T, err error, parts ...string) {
	t.Helper()
	if err == nil {
		t.Fatalf("no error; wanted one saying %q", parts)
	}
	for _, p := range parts {
		if !strings.Contains(err.Error(), p) {
			t.Errorf("error does not say %q:\n%v", p, err)
		}
	}
}

// TestAScoreShapedWrongIsRefusedNamingWhere
//
//	tests: ParseScore
//	behaviour: a short bar, an unknown field and parts of different lengths are each refused, by name
//	anti-test of: TestAPartSaysWhatItSounds
//	added: 2026-11-14
func TestAScoreShapedWrongIsRefusedNamingWhere(t *testing.T) {
	cases := []struct {
		what string
		doc  []byte
		want string
	}{
		{"a bar that does not add up", score(4, false,
			`{"role": "lead", "bars": ["c4 d4 e4 f4", "e5 d5 c5"]}`),
			"lead bar 2: holds 3 beats and the meter is 4"},
		{"an unknown field",
			[]byte(`{"name": "t", "tempoo": 120}`), "tempoo"},
		{"parts of different lengths", score(4, false,
			`{"role": "lead", "bars": ["c4:4", "c4:4"]},
			 {"role": "bass", "bars": ["c3:4"]}`),
			"bass has 1 bars and lead has 2"},
	}
	for _, c := range cases {
		_, err := ParseScore(c.doc)
		if err == nil {
			t.Errorf("%s was accepted", c.what)
			continue
		}
		wantErr(t, err, c.want)
	}
}

// TestTripletsAddUpExactly
//
//	tests: ParseScore
//	behaviour: three thirds of a beat and a held three put the fourth note at beat 1 of the next group
//	added: 2026-11-14
func TestTripletsAddUpExactly(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:1/3 d4:1/3 e4:1/3 f4:3"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Parts[0].events[3].at; got != (frac{1, 1}) {
		t.Errorf("f4 starts at %s, want 1", got)
	}
}

// TestEveryProblemIsReportedNotJustTheFirst
//
//	tests: ParseScore
//	behaviour: a short bar, a bad token and an unknown role in one score are all reported
//	anti-test of: TestTripletsAddUpExactly
//	added: 2026-11-14
func TestEveryProblemIsReportedNotJustTheFirst(t *testing.T) {
	_, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4", "x4:0 c4:3"]},
		 {"role": "lute", "bars": ["c4:4"]}`))
	wantErr(t, err, "lead bar 1: holds 1 beats", "lead bar 2: token 1",
		`unknown role "lute"`)
}

// TestATieExtendsTheNoteAcrossTheBar
//
//	tests: ParseScore
//	behaviour: c4 tied across the bar line is one event starting at beat 3 for 2 beats, the next note at 5
//	added: 2026-11-14
func TestATieExtendsTheNoteAcrossTheBar(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:3 c4~", "c4 d4:3"]}`))
	if err != nil {
		t.Fatal(err)
	}
	ev := s.Parts[0].events
	if len(ev) != 3 {
		t.Fatalf("%d events, want 3: c4, c4 tied, d4", len(ev))
	}
	if ev[1].at != (frac{3, 1}) || ev[1].len != (frac{2, 1}) {
		t.Errorf("tied c4 at %s for %s, want at 3 for 2",
			ev[1].at, ev[1].len)
	}
	if ev[2].at != (frac{5, 1}) {
		t.Errorf("d4 at %s, want 5", ev[2].at)
	}
}

// TestATieToAnotherPitchIsRefused
//
//	tests: ParseScore
//	behaviour: a tie to a note of another pitch is refused
//	anti-test of: TestATieExtendsTheNoteAcrossTheBar
//	added: 2026-11-14
func TestATieToAnotherPitchIsRefused(t *testing.T) {
	_, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:3 c4~", "d4:4"]}`))
	wantErr(t, err, "the tie from bar 1 lands on \"d4:4\"")
}

// TestPitchIsScientific
//
//	tests: pitch
//	behaviour: a4, c4, bb3 and c#5 read as the midi numbers 69, 60, 58 and 73
//	added: 2026-11-14
func TestPitchIsScientific(t *testing.T) {
	for name, want := range map[string]int{
		"a4": 69, "c4": 60, "bb3": 58, "c#5": 73,
	} {
		got, err := pitch(name)
		if err != nil || got != want {
			t.Errorf("%s = %d (%v), want %d", name, got, err, want)
		}
	}
}

// TestANegativeOctaveIsNotAPitch
//
//	tests: pitch
//	behaviour: c-1 is refused, negative octaves not being notes
//	anti-test of: TestPitchIsScientific
//	added: 2026-12-10
func TestANegativeOctaveIsNotAPitch(t *testing.T) {
	if got, err := pitch("c-1"); err == nil {
		t.Errorf("c-1 parsed as %d", got)
	}
}

// TestCommentsGoAndStringsStay
//
//	tests: stripComments
//	behaviour: a // comment is removed, and a // inside a string, even after an escaped quote, stays
//	added: 2026-11-14
func TestCommentsGoAndStringsStay(t *testing.T) {
	b := []byte("{\"name\": \"a // b\", // gone\n\"x\": 1}")
	got := string(stripComments(b))
	want := "{\"name\": \"a // b\", \n\"x\": 1}"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	// a quote inside a string does not end it, so a // after it is text
	// and the backslash before it is kept.
	b = []byte("{\"s\": \"say \\\"hi\\\" // text\", \"x\": 1 // gone\n}")
	got = string(stripComments(b))
	want = "{\"s\": \"say \\\"hi\\\" // text\", \"x\": 1 \n}"
	if got != want {
		t.Errorf("an escaped quote: got %q, want %q", got, want)
	}
}

// TestATextWithNoCommentIsLeftAlone
//
//	tests: stripComments
//	behaviour: text with no comment comes back byte for byte
//	anti-test of: TestCommentsGoAndStringsStay
//	added: 2026-12-10
func TestATextWithNoCommentIsLeftAlone(t *testing.T) {
	b := []byte("{\"name\": \"a / b\", \"x\": 1}")
	if got := string(stripComments(b)); got != string(b) {
		t.Errorf("got %q, want %q", got, b)
	}
}

// TestKindReadsKeysNotText
//
//	tests: kind
//	behaviour: a score whose comment mentions channels is a score, and a document with a channels key is a voicing
//	added: 2026-11-14
func TestKindReadsKeysNotText(t *testing.T) {
	sc := []byte("{\n// no channels here\n\"parts\": []}")
	if k, err := kind(sc); k != "score" {
		t.Errorf("a score mentioning channels in a comment is %q (%v)",
			k, err)
	}
	if k, _ := kind([]byte(`{"channels": []}`)); k != "voicing" {
		t.Errorf("voicing read as %q", k)
	}
}

// TestADocumentOfNeitherKindIsRefusedNamingItsKeys
//
//	tests: kind
//	behaviour: a document with only a layers key is neither a score nor a voicing, and the error names layers
//	anti-test of: TestKindReadsKeysNotText
//	added: 2026-12-10
func TestADocumentOfNeitherKindIsRefusedNamingItsKeys(t *testing.T) {
	_, err := kind([]byte(`{"layers": []}`))
	wantErr(t, err, "neither a score", "layers")
}

// TestAPartSaysWhatItSounds
//
//	tests: ParseScore, Part.Events
//	behaviour: a part's events carry beat, length, notes and bar for a note, a chord and a note
//	added: 2026-11-14
func TestAPartSaysWhatItSounds(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:2 -:1 (e4 g4):1", "d4:4"]}`))
	if err != nil {
		t.Fatal(err)
	}
	ev := s.Parts[0].Events()
	if len(ev) != 3 {
		t.Fatalf("%d events, want three: a note, a chord, a note", len(ev))
	}
	if ev[0].Beats != 0 || ev[0].Length != 2 || len(ev[0].Notes) != 1 {
		t.Errorf("first event %+v", ev[0])
	}
	if ev[1].Beats != 3 || len(ev[1].Notes) != 2 || ev[1].Bar != 1 {
		t.Errorf("the chord is %+v", ev[1])
	}
	if ev[2].Beats != 4 || ev[2].Bar != 2 {
		t.Errorf("the second bar's note is %+v", ev[2])
	}
}

// TestEventsAreACopyOfTheScore
//
//	tests: Part.Events
//	behaviour: changing the notes of an event handed out does not change the score's own pitches
//	anti-test of: TestAPartSaysWhatItSounds
//	added: 2026-12-10
func TestEventsAreACopyOfTheScore(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:2 -:1 (e4 g4):1", "d4:4"]}`))
	if err != nil {
		t.Fatal(err)
	}
	ev := s.Parts[0].Events()
	ev[0].Notes[0] = 0
	if s.Parts[0].events[0].pitches[0] == 0 {
		t.Error("Events handed out the score's own pitches")
	}
}
