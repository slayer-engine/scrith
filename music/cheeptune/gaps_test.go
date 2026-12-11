package cheeptune

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These tests cover what a caller reaches only on a bad day: a path that
// cannot be written, a file that is not there, a document that is not a
// document. Each has the near miss beside it.

// TestAnArpIsWrittenBackAsItWasRead
//
//	tests: arp.UnmarshalJSON, arp.MarshalJSON, arp.String
//	behaviour: an arp of 3 ticks or "1/8" is written back as read, and 2 and "1/4" print as ticks and beats
//	added: 2026-11-14
func TestAnArpIsWrittenBackAsItWasRead(t *testing.T) {
	for _, in := range []string{`3`, `"1/8"`} {
		var a arp
		if err := json.Unmarshal([]byte(in), &a); err != nil {
			t.Fatalf("%s: %v", in, err)
		}
		out, err := json.Marshal(a)
		if err != nil {
			t.Fatal(err)
		}
		if string(out) != in {
			t.Errorf("%s came back as %s", in, out)
		}
	}
	for in, want := range map[string]string{
		`2`: "2 ticks", `"1/4"`: "1/4 beats"} {
		var a arp
		if err := json.Unmarshal([]byte(in), &a); err != nil {
			t.Fatal(err)
		}
		if a.String() != want {
			t.Errorf("%s reads %q, want %q", in, a.String(), want)
		}
	}
}

// TestAnArpNotSetIsWrittenAsNullAndPrintsItsDefault
//
//	tests: arp.MarshalJSON, arp.String
//	behaviour: an arp that is not set is written as null and prints as 3 ticks, its default
//	added: 2026-11-14
func TestAnArpNotSetIsWrittenAsNullAndPrintsItsDefault(t *testing.T) {
	var a arp
	out, err := json.Marshal(a)
	if err != nil || string(out) != "null" {
		t.Errorf("an unset arp is %s, %v", out, err)
	}
	if a.String() != "3 ticks (default)" {
		t.Errorf("an unset arp reads %q", a.String())
	}
}

// TestAnArpThatIsSetIsNotWrittenAsNullNorItsDefault
//
//	tests: arp.MarshalJSON, arp.String
//	behaviour: an arp of 3 ticks that was read is written as 3 and prints without the word default
//	anti-test of: TestAnArpNotSetIsWrittenAsNullAndPrintsItsDefault
//	added: 2026-12-10
func TestAnArpThatIsSetIsNotWrittenAsNullNorItsDefault(t *testing.T) {
	var a arp
	if err := json.Unmarshal([]byte(`3`), &a); err != nil {
		t.Fatal(err)
	}
	out, err := json.Marshal(a)
	if err != nil || string(out) != "3" {
		t.Errorf("a set arp is %s, %v", out, err)
	}
	if a.String() != "3 ticks" {
		t.Errorf("a set arp reads %q", a.String())
	}
}

// TestAnArpThatIsNeitherTicksNorBeatsIsRefused
//
//	tests: arp.UnmarshalJSON
//	behaviour: an arp that is neither ticks nor beats is refused
//	anti-test of: TestAnArpIsWrittenBackAsItWasRead
//	added: 2026-11-14
func TestAnArpThatIsNeitherTicksNorBeatsIsRefused(t *testing.T) {
	for _, in := range []string{`0`, `61`, `2.5`, `true`, `"x"`, `"0"`} {
		var a arp
		if err := json.Unmarshal([]byte(in), &a); err == nil {
			t.Errorf("%s was accepted", in)
		}
	}
}

// TestFractionsAreExactAndAboveNought
//
//	tests: mkfrac, abs64, frac.String
//	behaviour: a fraction keeps its sign on the top, 0/0 is nought over one, abs64 takes magnitudes, prints n/d
//	added: 2026-11-14
//
// A fraction prints as n/d, or as n when whole.
func TestFractionsAreExactAndAboveNought(t *testing.T) {
	if got := mkfrac(2, -4); got != (frac{-1, 2}) {
		t.Errorf("2/-4 is %v", got)
	}
	if got := mkfrac(0, 0); got != (frac{0, 1}) {
		t.Errorf("0/0 is %v", got)
	}
	if abs64(-3) != 3 || abs64(3) != 3 {
		t.Error("abs64")
	}
	if s := (frac{3, 4}).String(); s != "3/4" {
		t.Errorf("string %q", s)
	}
	if s := (frac{3, 1}).String(); s != "3" {
		t.Errorf("string %q", s)
	}
}

// TestAFractionOfNoNumberOrNoughtIsRefused
//
//	tests: parseFrac
//	behaviour: an empty string, a word, a zero denominator, a negative and a nought are each refused as a fraction
//	anti-test of: TestFractionsAreExactAndAboveNought
//	added: 2026-12-10
func TestAFractionOfNoNumberOrNoughtIsRefused(t *testing.T) {
	for _, bad := range []string{"", "x", "1/0", "1/x", "-1", "0", "0/3"} {
		if _, err := parseFrac(bad); err == nil {
			t.Errorf("%q was accepted", bad)
		}
	}
}

// TestAMissingFileIsNamedNotGuessedAt
//
//	tests: ReadScore, ReadVoicing, Open, ReadDoc
//	behaviour: a file that is not there is refused as a score, a voicing, either side of a pair, and a document
//	added: 2026-11-14
func TestAMissingFileIsNamedNotGuessedAt(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone.json")
	if _, err := ReadScore(gone); err == nil {
		t.Error("a missing score was read")
	}
	if _, err := ReadVoicing(gone); err == nil {
		t.Error("a missing voicing was read")
	}
	if _, err := Open(gone, "@dmg-pad"); err == nil {
		t.Error("a missing score was opened")
	}
	if _, err := Open("@dusk", gone); err == nil {
		t.Error("a missing voicing was opened")
	}
	if _, err := ReadDoc(gone); err == nil {
		t.Error("a missing document was read")
	}
}

// TestAFilePresentIsReadAsWhatItIs
//
//	tests: ReadScore, ReadVoicing, Open, ReadDoc
//	behaviour: the built-in dusk and dmg pad read as a score and a voicing, open as a pair, and read as documents
//	anti-test of: TestAMissingFileIsNamedNotGuessedAt
//	added: 2026-12-10
func TestAFilePresentIsReadAsWhatItIs(t *testing.T) {
	if _, err := ReadScore("@dusk"); err != nil {
		t.Errorf("dusk as a score: %v", err)
	}
	if _, err := ReadVoicing("@dmg-pad"); err != nil {
		t.Errorf("dmg pad as a voicing: %v", err)
	}
	if _, err := Open("@dusk", "@dmg-pad"); err != nil {
		t.Errorf("the pair: %v", err)
	}
	if b, err := ReadDoc("@dusk"); err != nil || len(b) == 0 {
		t.Errorf("dusk as a document: %d bytes, %v", len(b), err)
	}
}

// TestAScoreAndAVoicingAreKnownForWhatTheyAre
//
//	tests: kind, ParseScore, ParseVoicing
//	behaviour: a document with parts is a score and one with channels is a voicing, and each parses as its own
//	anti-test of: TestAnythingThatIsNotADocumentIsRefusedByName
//	added: 2026-12-10
func TestAScoreAndAVoicingAreKnownForWhatTheyAre(t *testing.T) {
	score, voicing := []byte(`{"parts": []}`), []byte(`{"channels": []}`)
	if k, err := kind(score); err != nil || k != "score" {
		t.Errorf("parts are %q, %v", k, err)
	}
	if k, err := kind(voicing); err != nil || k != "voicing" {
		t.Errorf("channels are %q, %v", k, err)
	}
	b, err := ReadDoc("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseScore(b); err != nil {
		t.Errorf("a built-in score: %v", err)
	}
	b, err = ReadDoc("@dmg-pad")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseVoicing(b); err != nil {
		t.Errorf("a built-in voicing: %v", err)
	}
}

// TestAnythingThatIsNotADocumentIsRefusedByName
//
//	tests: kind, ParseScore, ParseVoicing
//	behaviour: an empty list, a word, a bare name, channelled parts, trailing text or half a document is refused
//	added: 2026-11-14
//
// A score with no parts is refused too.
func TestAnythingThatIsNotADocumentIsRefusedByName(t *testing.T) {
	for _, in := range []string{`[]`, `nope`, `{"name":"x"}`,
		`{"parts":[],"channels":[]}`} {
		if k, err := kind([]byte(in)); err == nil {
			t.Errorf("%s is %q", in, k)
		}
	}
	if _, err := ParseScore([]byte(`{"name":"x"} {}`)); err == nil ||
		!strings.Contains(err.Error(), "more after the document ends") {
		t.Errorf("trailing text: %v", err)
	}
	if _, err := ParseVoicing([]byte(`{`)); err == nil {
		t.Error("half a document was read")
	}
	if _, err := ParseScore([]byte(`{"name":"x"}`)); err == nil {
		t.Error("a score with no parts was read")
	}
}

// TestCheckReportsAFileThatIsNotThereAndAJunkOne
//
//	tests: Check
//	behaviour: checking a missing file and a junk one reports both, and a clean pair reports nothing wrong
//	anti-test of: TestCheckSaysWhatThePairHolds
//	added: 2026-11-14
func TestCheckReportsAFileThatIsNotThereAndAJunkOne(t *testing.T) {
	dir := t.TempDir()
	junk := filepath.Join(dir, "junk.json")
	if err := os.WriteFile(junk, []byte(`{"x":1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	err := Check(&out, filepath.Join(dir, "gone.json"), junk)
	if err == nil {
		t.Fatal("want an error")
	}
	if n := strings.Count(out.String(), "problem:"); n != 2 {
		t.Errorf("want one problem for each, got %d:\n%s", n, out.String())
	}
	var clean bytes.Buffer
	if err := Check(&clean, "@dusk", "@dmg-pad"); err != nil {
		t.Errorf("a clean pair: %v\n%s", err, clean.String())
	}
	if strings.Contains(clean.String(), "problem:") {
		t.Errorf("a clean pair has problems:\n%s", clean.String())
	}
}

// TestAnUnpitchedKindHasNoRangeAndARampIsFlatPastItsEnds
//
//	tests: rangeOf, ramp.at
//	behaviour: the noise kind's range is 0 to 127, an empty ramp is nought, a ramp is flat past its ends
//	added: 2026-11-14
//
// A ramp is straight between its ends.
func TestAnUnpitchedKindHasNoRangeAndARampIsFlatPastItsEnds(t *testing.T) {
	if lo, hi := rangeOf("noise"); lo != 0 || hi != 127 {
		t.Errorf("an unpitched kind has no range: %d %d", lo, hi)
	}
	if got := (ramp{}).at(1); got != 0 {
		t.Errorf("an empty ramp is %v", got)
	}
	r := ramp{{0, 0}, {1, 1}}
	if r.at(-1) != 0 || r.at(2) != 1 || r.at(0.5) != 0.5 {
		t.Error("a ramp is flat past its ends and straight between them")
	}
}

// TestAPitchedKindHasARangeItsRegisterReaches
//
//	tests: rangeOf
//	behaviour: the pulse range is c2 to c8 and the wave range c1 to c7, narrower than the unpitched 0 to 127
//	anti-test of: TestAnUnpitchedKindHasNoRangeAndARampIsFlatPastItsEnds
//	added: 2026-12-10
func TestAPitchedKindHasARangeItsRegisterReaches(t *testing.T) {
	for name, want := range map[string][2]int{"pulse": {36, 108},
		"wave": {24, 96}} {
		if lo, hi := rangeOf(name); lo != want[0] || hi != want[1] {
			t.Errorf("%s ranges %d to %d, want %d to %d", name, lo, hi,
				want[0], want[1])
		}
	}
}

// TestTheBuiltInsAreListedEvenWhenNothingIsRead
//
//	tests: Builtin
//	behaviour: the built-ins list five scores and fifteen voicings without any file being read
//	added: 2026-11-14
func TestTheBuiltInsAreListedEvenWhenNothingIsRead(t *testing.T) {
	scores, voicings := Builtin()
	if len(scores) != 5 || len(voicings) != 15 {
		t.Errorf("%d scores, %d voicings", len(scores), len(voicings))
	}
}

// TestAnUnknownBuiltInIsRefusedListingTheRealOnes
//
//	tests: ReadDoc
//	behaviour: an unknown built-in name is refused, and the error lists the real ones, @crypt among them
//	anti-test of: TestTheBuiltInsAreListedEvenWhenNothingIsRead
//	added: 2026-12-10
func TestAnUnknownBuiltInIsRefusedListingTheRealOnes(t *testing.T) {
	if _, err := ReadDoc("@nope"); err == nil ||
		!strings.Contains(err.Error(), "@crypt") {
		t.Errorf("an unknown built-in should list the real ones: %v", err)
	}
}

// voicingWith is a one-channel voicing around the channel text given.
func voicingWith(channel string, extra string) []byte {
	return []byte(`{"name":"v","machine":"gameboy","channels":[` +
		channel + `]` + extra + `}`)
}

// TestEveryRuleAChannelKeepsRefusesItsNearMiss
//
//	tests: ParseVoicing, channel.check, Voicing.check
//	behaviour: each of twenty-six channel faults and two drop faults is refused with its own words
//	added: 2026-11-14
func TestEveryRuleAChannelKeepsRefusesItsNearMiss(t *testing.T) {
	cases := []struct{ doc, fragment string }{
		{`{"kind":"flute","role":"lead"}`, "unknown kind"},
		{`{"kind":"pulse","role":"vocal","duty":0.5}`, "unknown role"},
		{`{"kind":"pulse","echo":"vocal","delay":"1","gain":0.5,"duty":0.5}`,
			"echoes unknown role"},
		{`{"kind":"pulse","role":"lead","echo":"pad","duty":0.5}`,
			"a channel does one"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"delay":"1"}`,
			"delay is only for an echo"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"gain":0.5}`,
			"gain is only for an echo"},
		{`{"kind":"pulse","echo":"lead","delay":"x","gain":0.5,"duty":0.5}`,
			"delay:"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"pan":"up"}`,
			"pans are left, right, both"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"detune":150}`,
			"is past a semitone"},
		{`{"kind":"wave","role":"bass","table":"saw","duty":0.5}`,
			"duty is only for a pulse"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"table":"saw"}`,
			"table is only for a wave"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"hits":{}}`,
			"hits are only for noise"},
		{`{"kind":"pulse","role":"lead"}`, "a pulse needs a duty"},
		{`{"kind":"wave","role":"bass"}`, "a wave needs a table"},
		{`{"kind":"wave","role":"bass","table":"abc"}`,
			"is not triangle, saw, square or 32 hex digits"},
		{`{"kind":"wave","role":"bass","table":"zzzzzzzzzzzzzzzzzzzzzzzzzzzzzzzz"}`,
			"is not hex"},
		{`{"kind":"noise","role":"perc","hits":{"k1":{"decay":0.1}}}`,
			"a hit is a lowercase word"},
		{`{"kind":"noise","role":"perc","hits":{"k":{"decay":0.1,"shift":14}}}`,
			"shift 14 is outside 0 to 13"},
		{`{"kind":"noise","role":"perc","hits":{"k":{"decay":0.1,"divisor":8}}}`,
			"divisor 8 is outside 0 to 7"},
		{`{"kind":"noise","role":"perc","hits":{"k":{"decay":9}}}`,
			"decay 9 s is outside 0 to 4"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"envelope":{"attack":-1}}`,
			"envelope times are not below nought"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"envelope":{"sustain":2}}`,
			"sustain 2 is outside 0 to 1"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"vibrato":{"rate":30}}`,
			"vibrato rate"},
		{`{"kind":"pulse","role":"lead","duty":0.5,"vibrato":{"rate":5,"depth":200}}`,
			"vibrato depth"},
		{`{"kind":"pulse","duty":0.5}`, "neither plays a role nor echoes"},
		{``, "voicing has no channels"},
	}
	for _, c := range cases {
		_, err := ParseVoicing(voicingWith(c.doc, ""))
		if err == nil || !strings.Contains(err.Error(), c.fragment) {
			t.Errorf("%s: want %q, got %v", c.doc, c.fragment, err)
		}
	}
	pulse := `{"kind":"pulse","role":"lead","duty":0.5}`
	for extra, fragment := range map[string]string{
		`,"drop":["vocal"]`: "drop: unknown role",
		`,"drop":["lead"]`:  "is dropped and also played",
	} {
		_, err := ParseVoicing(voicingWith(pulse, extra))
		if err == nil || !strings.Contains(err.Error(), fragment) {
			t.Errorf("%s: want %q, got %v", extra, fragment, err)
		}
	}
}

// TestAChannelWithinEveryRuleIsRead
//
//	tests: ParseVoicing, channel.check, Voicing.check
//	behaviour: a wave table of thirty-two hex digits and a drop of a role nothing plays are read
//	anti-test of: TestEveryRuleAChannelKeepsRefusesItsNearMiss
//	added: 2026-12-10
func TestAChannelWithinEveryRuleIsRead(t *testing.T) {
	good := `{"kind":"wave","role":"bass","table":"0123456789abcdef0123456789abcdef"}`
	if _, err := ParseVoicing(voicingWith(good, "")); err != nil {
		t.Errorf("a table of 32 hex digits: %v", err)
	}
	pulse := `{"kind":"pulse","role":"lead","duty":0.5}`
	if _, err := ParseVoicing(voicingWith(pulse, `,"drop":["pad"]`)); err != nil {
		t.Errorf("dropping a role nothing plays: %v", err)
	}
}
