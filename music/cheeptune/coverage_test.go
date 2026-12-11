package cheeptune

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// This file holds the tests written to cover what the older tests left out:
// the refusals, and the quiet and long cases of the machine. Each one has
// its anti-test beside it.

// stillLead is a score of one held note, a tiny piece to cook and play.
const stillLead = `{"role": "lead", "bars": ["c4:4"]}`

// pieceOf renders the given parts through a one-channel game boy voicing.
func pieceOf(t *testing.T, meter int, parts string) *Piece {
	t.Helper()
	s, err := ParseScore(score(meter, false, parts))
	if err != nil {
		t.Fatal(err)
	}
	v, err := ParseVoicing(voicing(lead, ""))
	if err != nil {
		t.Fatal(err)
	}
	p, err := Render(s, v)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// writeDoc writes a document into a folder of its own and says where.
func writeDoc(t *testing.T, name, text string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// TestOpenRefusesADocumentThatIsWrongInItsPlace
//
//	tests: Open
//	behaviour: a pair with a document of the wrong kind, no kind, or a fault is refused naming it
//	added: 2026-12-10
func TestOpenRefusesADocumentThatIsWrongInItsPlace(t *testing.T) {
	junk := writeDoc(t, "junk.json", `{"x": 1}`)
	badScore := writeDoc(t, "bad.json", `{"name": "x", "tempo": 120,
		"meter": 4, "parts": [{"role": "lead", "bars": ["c4"]}]}`)
	badVoicing := writeDoc(t, "badv.json", `{"name": "v",
		"machine": "gameboy", "channels": [{"kind": "flute", "role": "lead"}]}`)
	cases := []struct {
		score, voicing string
		want           string
	}{
		{"@dusk", "@dusk", "is a score, and a voicing belongs here"},
		{junk, "@dmg-pad", "neither a score"},
		{"@dusk", junk, "neither a score"},
		{badScore, "@dmg-pad", "holds 1 beats"},
		{"@dusk", badVoicing, "unknown kind"},
	}
	for _, c := range cases {
		_, err := Open(c.score, c.voicing)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("Open(%q, %q): want %q, got %v",
				c.score, c.voicing, c.want, err)
		}
	}
}

// TestOpenTakesEachDocumentInItsPlace
//
//	tests: Open
//	behaviour: a score and a voicing, each in its place, open to a piece
//	anti-test of: TestOpenRefusesADocumentThatIsWrongInItsPlace
//	added: 2026-12-10
func TestOpenTakesEachDocumentInItsPlace(t *testing.T) {
	p, err := Open("@dusk", "@dmg-pad")
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Left) == 0 {
		t.Error("the pair opened to a piece with no sound")
	}
}

// TestCookSaysWhyItCannotWrite
//
//	tests: Piece.Cook
//	behaviour: a folder that cannot be made or written to is an error, not a path
//	added: 2026-12-10
func TestCookSaysWhyItCannotWrite(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("a superuser can write anywhere")
	}
	p := pieceOf(t, 4, stillLead)
	locked := filepath.Join(t.TempDir(), "locked")
	if err := os.Mkdir(locked, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o700) })
	if path, err := p.Cook(locked); err == nil {
		t.Errorf("cooked into a folder it cannot write: %s", path)
	}
	file := writeDoc(t, "file", "not a folder")
	if path, err := p.Cook(filepath.Join(file, "under")); err == nil {
		t.Errorf("cooked under a file: %s", path)
	}
}

// TestCookWritesOnceAndFindsTheFileAgain
//
//	tests: Piece.Cook
//	behaviour: a piece cooked twice is written once and gives the same path
//	anti-test of: TestCookSaysWhyItCannotWrite
//	added: 2026-12-10
func TestCookWritesOnceAndFindsTheFileAgain(t *testing.T) {
	p := pieceOf(t, 4, stillLead)
	dir := t.TempDir()
	first, err := p.Cook(dir)
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(first)
	if err != nil {
		t.Fatal(err)
	}
	second, err := p.Cook(dir)
	if err != nil || second != first {
		t.Fatalf("second cook gave %q, %v; want %q", second, err, first)
	}
	after, _ := os.Stat(second)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("the file was written again")
	}
}

// TestCheckNamesABadVoicingAndAPartThatPlaysNothing
//
//	tests: Check
//	behaviour: check names a voicing that does not parse and calls a part of rests silent
//	added: 2026-12-10
func TestCheckNamesABadVoicingAndAPartThatPlaysNothing(t *testing.T) {
	bad := writeDoc(t, "bad.json", `{"name": "v", "machine": "gameboy",
		"channels": [{"kind": "flute", "role": "lead"}]}`)
	var out strings.Builder
	if err := Check(&out, bad); err == nil {
		t.Fatalf("a bad voicing checked clean:\n%s", out.String())
	}
	for _, want := range []string{"voicing " + bad, "problem:", "unknown kind"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("check does not say %q:\n%s", want, out.String())
		}
	}
	rests := writeDoc(t, "rests.json", string(score(4, false,
		`{"role": "lead", "bars": ["-:4"]}`)))
	out.Reset()
	if err := Check(&out, rests); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "lead  silent") {
		t.Errorf("check does not call a part of rests silent:\n%s",
			out.String())
	}
}

// TestCheckDoesNotCallASoundingPartSilent
//
//	tests: Check
//	behaviour: a part with a note is described by its range and a good voicing has no problem
//	anti-test of: TestCheckNamesABadVoicingAndAPartThatPlaysNothing
//	added: 2026-12-10
func TestCheckDoesNotCallASoundingPartSilent(t *testing.T) {
	path := writeDoc(t, "note.json", string(score(4, false, stillLead)))
	var out strings.Builder
	alone := writeDoc(t, "alone.json", string(voicing(lead, "")))
	if err := Check(&out, path, alone); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if strings.Contains(out.String(), "silent") ||
		strings.Contains(out.String(), "problem:") {
		t.Errorf("a sounding part was called silent or a problem:\n%s",
			out.String())
	}
	if !strings.Contains(out.String(), "c4 to c4") {
		t.Errorf("check does not give the part's range:\n%s", out.String())
	}
}

// scoreNearMisses are bars of a score that are one mistake from a good one,
// each with the bar mended and the words the mistake is refused with.
var scoreNearMisses = []struct{ bars, mended, want string }{
	{``, `"c4:4"`, "lead has no bars"},
	{`"((c4 e4) g4):4"`, `"(c4 e4):2 g4:2"`, "a chord inside a chord"},
	{`"c4 d4 e4 f4)"`, `"c4 d4 e4 f4"`, "a ) with no ("},
	{`"(c4 e4:4"`, `"(c4 e4):4"`, "a ( with no )"},
	{`"(c4 e4):4~"`, `"(c4 e4):4"`, "only a single note ties"},
	{`"(c4 h9):4"`, `"(c4 b9):4"`, `"h9" is not a note`},
	{`"k:4~"`, `"k:4"`, "a hit does not tie"},
	{`"c#:4"`, `"c#4:4"`, "not a note"},
}

// TestAScoreRefusesWhatItCannotReadByName
//
//	tests: ParseScore
//	behaviour: a part with no bars, a broken chord, a tied chord or hit, or half a note is refused by name
//	added: 2026-12-10
func TestAScoreRefusesWhatItCannotReadByName(t *testing.T) {
	for _, c := range scoreNearMisses {
		_, err := ParseScore(score(4, false,
			`{"role": "lead", "bars": [`+c.bars+`]}`))
		wantErr(t, err, c.want)
	}
}

// TestAScoreReadsEachNearMissOnceMended
//
//	tests: ParseScore
//	behaviour: every near miss of a score is read once its one mistake is mended
//	anti-test of: TestAScoreRefusesWhatItCannotReadByName
//	added: 2026-12-10
func TestAScoreReadsEachNearMissOnceMended(t *testing.T) {
	for _, c := range scoreNearMisses {
		_, err := ParseScore(score(4, false,
			`{"role": "lead", "bars": [`+c.mended+`]}`))
		if err != nil {
			t.Errorf("%s mended to %s: %v", c.bars, c.mended, err)
		}
	}
}

// TestAScoreWithNoPartsHasNoBars
//
//	tests: Score.Bars
//	behaviour: a score with no parts holds no bars
//	added: 2026-12-10
func TestAScoreWithNoPartsHasNoBars(t *testing.T) {
	if got := (&Score{}).Bars(); got != 0 {
		t.Errorf("a score with no parts holds %d bars", got)
	}
}

// TestAScoreCountsTheBarsOfItsFirstPart
//
//	tests: Score.Bars
//	behaviour: a score holds as many bars as its first part
//	anti-test of: TestAScoreWithNoPartsHasNoBars
//	added: 2026-12-10
func TestAScoreCountsTheBarsOfItsFirstPart(t *testing.T) {
	s, err := ParseScore(score(4, false,
		`{"role": "lead", "bars": ["c4:4", "d4:4", "e4:4"]}`))
	if err != nil {
		t.Fatal(err)
	}
	if got := s.Bars(); got != 3 {
		t.Errorf("three bars counted as %d", got)
	}
}

// TestTheMachineHasOneWaveAndNoMore
//
//	tests: ParseVoicing
//	behaviour: a second wave channel is refused saying the machine has 1 wave channel
//	added: 2026-12-10
func TestTheMachineHasOneWaveAndNoMore(t *testing.T) {
	_, err := ParseVoicing(voicing(`{"kind": "wave", "role": "bass",
		"table": "triangle"},
		{"kind": "wave", "role": "pad", "table": "saw"}`, ""))
	wantErr(t, err, "channel 2 (wave): the gameboy has 1 wave channel and")
}

// TestTheMachineTakesItsFullLineUp
//
//	tests: ParseVoicing
//	behaviour: two pulses, a wave and a noise channel are read, each kind at its limit
//	anti-test of: TestTheMachineHasOneWaveAndNoMore
//	added: 2026-12-10
func TestTheMachineTakesItsFullLineUp(t *testing.T) {
	_, err := ParseVoicing(voicing(lead+`,
		{"kind": "pulse", "role": "bass", "duty": 0.5},
		{"kind": "wave", "role": "pad", "table": "triangle"},
		{"kind": "noise", "role": "perc",
		 "hits": {"k": {"shift": 1, "divisor": 1, "decay": 0.1}}}`, ""))
	if err != nil {
		t.Errorf("a full game boy line up: %v", err)
	}
}

// TestAnEnvelopeWithNoReleaseEndsWithTheGate
//
//	tests: envelopeAt
//	behaviour: an envelope with no release is silent the moment the gate ends
//	added: 2026-12-10
func TestAnEnvelopeWithNoReleaseEndsWithTheGate(t *testing.T) {
	e := &envelope{Attack: 0.1, Decay: 0.1, Sustain: 0.5}
	if got := envelopeAt(e, 0.25, 0.3); got != 0.5 {
		t.Errorf("held at sustain, the level is %v, want 0.5", got)
	}
	if got := envelopeAt(e, 0.4, 0.3); got != 0 {
		t.Errorf("after the gate the level is %v, want nought", got)
	}
}

// TestAnEnvelopeWithAReleaseFallsAwayAfterTheGate
//
//	tests: envelopeAt
//	behaviour: an envelope with a release falls in a straight line from its level at the gate
//	anti-test of: TestAnEnvelopeWithNoReleaseEndsWithTheGate
//	added: 2026-12-10
func TestAnEnvelopeWithAReleaseFallsAwayAfterTheGate(t *testing.T) {
	e := &envelope{Attack: 0.1, Decay: 0.1, Sustain: 0.5, Release: 0.2}
	if got := envelopeAt(e, 0.4, 0.3); got < 0.249 || got > 0.251 {
		t.Errorf("halfway through the release the level is %v, want 0.25",
			got)
	}
}

// TestASilentPieceHasNothingToMeasureLoudnessAgainst
//
//	tests: Piece.At
//	behaviour: a piece of rests is still at its place in time and has level nought
//	added: 2026-12-10
func TestASilentPieceHasNothingToMeasureLoudnessAgainst(t *testing.T) {
	p := pieceOf(t, 4, `{"role": "lead", "bars": ["-:4"]}`)
	_, _, _, level, ok := p.At(time.Second)
	if !ok || level != 0 {
		t.Errorf("a silent piece at one second: level %v, ok %v", level, ok)
	}
}

// TestASoundingPieceHasALevel
//
//	tests: Piece.At
//	behaviour: a piece with a note has a level above nought where the note sounds
//	anti-test of: TestASilentPieceHasNothingToMeasureLoudnessAgainst
//	added: 2026-12-10
func TestASoundingPieceHasALevel(t *testing.T) {
	p := pieceOf(t, 4, stillLead)
	_, _, _, level, ok := p.At(time.Second)
	if !ok || level <= 0 {
		t.Errorf("a held note at one second: level %v, ok %v", level, ok)
	}
}

// longParts is a part of the given number of bars of one held note.
func longParts(bars int) string {
	return `{"role": "lead", "bars": [` +
		strings.Repeat(`"c4:4", `, bars-1) + `"c4:4"]}`
}

// TestALongPiecesRollIsNarrowedToStayOpenable
//
//	tests: Piece.roll
//	behaviour: a piece past 4000 pixels at sixty a second is drawn no wider than 4000
//	added: 2026-12-10
func TestALongPiecesRollIsNarrowedToStayOpenable(t *testing.T) {
	const bars = 40 // two seconds a bar at 120: eighty seconds, 4800 pixels
	img := pieceOf(t, 4, longParts(bars)).roll()
	if got := img.Bounds().Dx(); got > rollLeft+4000+rollRight {
		t.Errorf("an eighty second roll is %d pixels wide", got)
	}
}

// TestAShorterPiecesRollIsDrawnAtSixtyPixelsASecond
//
//	tests: Piece.roll
//	behaviour: a piece under the limit is drawn at sixty pixels a second, not narrowed
//	anti-test of: TestALongPiecesRollIsNarrowedToStayOpenable
//	added: 2026-12-10
func TestAShorterPiecesRollIsDrawnAtSixtyPixelsASecond(t *testing.T) {
	const bars = 15 // thirty seconds, 1800 pixels
	img := pieceOf(t, 4, longParts(bars)).roll()
	if got := img.Bounds().Dx(); got < rollLeft+1800+rollRight {
		t.Errorf("a thirty second roll is %d pixels wide, under 1800 and "+
			"the margins", got)
	}
}

// TestTheInstrumentSheetRefusesNothingToDraw
//
//	tests: InstrumentSheet
//	behaviour: no voicings named is refused, saying there are none to draw
//	added: 2026-12-10
func TestTheInstrumentSheetRefusesNothingToDraw(t *testing.T) {
	_, err := InstrumentSheet(nil)
	wantErr(t, err, "no studio voicings to draw")
}

// TestTheInstrumentSheetDrawsAVoicingItIsGiven
//
//	tests: InstrumentSheet
//	behaviour: a studio voicing named is drawn as a picture with some size
//	anti-test of: TestTheInstrumentSheetRefusesNothingToDraw
//	added: 2026-12-10
func TestTheInstrumentSheetDrawsAVoicingItIsGiven(t *testing.T) {
	img, err := InstrumentSheet([]string{"@night-pad"})
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Empty() {
		t.Error("the sheet has no size")
	}
}
