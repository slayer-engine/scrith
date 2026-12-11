//go:build draw

package cheeptune

import (
	"image"
	"math"
	"os"
	"strings"
	"testing"
)

// TestTheRollIsDrawnFromWhatPlayed
//
//	tests: Piece.roll, Piece.WriteRoll
//	behaviour: the roll of dusk is at least as wide as sixty pixels a second of the piece and its margins
//	added: 2026-11-14
func TestTheRollIsDrawnFromWhatPlayed(t *testing.T) {
	s, err := ReadScore("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	v, err := ReadVoicing("@dmg-echo")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Render(s, v)
	if err != nil {
		t.Fatal(err)
	}
	img := p.roll()
	secs := float64(len(p.Left)) / float64(p.Rate)
	if w := img.Bounds().Dx(); w < rollLeft+int(math.Ceil(secs*60))+rollRight {
		t.Errorf("width %d is short of %.2f s at sixty pixels a second",
			w, secs)
	}
	if os.Getenv("TUNE_KEEP") != "" {
		kept, err := os.Create("out/dusk-dmg-echo.png")
		if err != nil {
			t.Fatal(err)
		}
		defer kept.Close()
		if err := p.WriteRoll(kept); err != nil {
			t.Fatal(err)
		}
	}
}

// TestALongerPieceIsDrawnAWiderRoll
//
//	tests: Piece.roll
//	behaviour: a sixty second piece's roll is wider than a thirty second piece's
//	anti-test of: TestTheRollIsDrawnFromWhatPlayed
//	added: 2026-12-10
func TestALongerPieceIsDrawnAWiderRoll(t *testing.T) {
	shorter := pieceOf(t, 4, longParts(15)).roll().Bounds().Dx()
	longer := pieceOf(t, 4, longParts(30)).roll().Bounds().Dx()
	if longer <= shorter {
		t.Errorf("sixty seconds is %d pixels wide and thirty is %d",
			longer, shorter)
	}
}

// echoGap is how long after a lead's first mark its echo's first mark
// falls on the roll's ticks, for an echo delayed by the beats given.
func echoGap(t *testing.T, delay string) float64 {
	t.Helper()
	// one note, and its echo some beats later. the marks the roll draws
	// come from the ticks, so the echo's first mark has to be that late,
	// give or take the tick the driver started it on.
	p := render(t,
		score(4, false, `{"role": "lead", "bars": ["c5:1/2 -:7/2"]}`),
		voicing(lead+`, {"kind": "pulse", "echo": "lead",
			"delay": "`+delay+`", "gain": 0.5, "duty": 0.5}`, ""))
	first := func(i int) float64 {
		for _, tk := range p.Ticks[i] {
			if tk.Vol > 0 {
				return tk.At
			}
		}
		return -1
	}
	p.roll()
	return first(1) - first(0)
}

// TestTheRollPutsAnEchoWhereItSounded
//
//	tests: Piece.roll
//	behaviour: an echo three quarters of a beat late has its first mark three quarters of a beat after its lead's
//	added: 2026-11-14
func TestTheRollPutsAnEchoWhereItSounded(t *testing.T) {
	want := 0.75 * 60 / 120.0
	if got := echoGap(t, "3/4"); math.Abs(got-want) > 1/tickRate {
		t.Errorf("the echo's first mark is %.3f s after the lead's, "+
			"want %.3f", got, want)
	}
}

// TestTheRollPutsAnEchoOfAnotherDelayWhereThatSounded
//
//	tests: Piece.roll
//	behaviour: an echo a quarter beat late marks a quarter beat after its lead, not three quarters
//	anti-test of: TestTheRollPutsAnEchoWhereItSounded
//	added: 2026-12-10
func TestTheRollPutsAnEchoOfAnotherDelayWhereThatSounded(t *testing.T) {
	want := 0.25 * 60 / 120.0
	if got := echoGap(t, "1/4"); math.Abs(got-want) > 1/tickRate {
		t.Errorf("the echo's first mark is %.3f s after the lead's, "+
			"want %.3f", got, want)
	}
}

// TestAShortPieceKeepsItsWholeTitle
//
//	tests: Piece.roll
//	behaviour: a short piece keeps its whole title inside the roll's margin
//	added: 2026-11-14
func TestAShortPieceKeepsItsWholeTitle(t *testing.T) {
	// two seconds is 120 pixels of notes, far narrower than the title.
	// nothing may be drawn past the right edge, so the picture widens.
	p := render(t,
		score(4, false, `{"role": "lead", "bars": ["c4:4"]}`),
		voicing(lead, ""))
	img := p.roll()
	// the title sits in the top line; the right margin there must be
	// ground, not ink cut off mid-letter.
	if x, y, ok := inkInMargin(img, 0, rollLine); ok {
		t.Errorf("ink at %d,%d in the right margin: the title is cut", x, y)
	}
}

// TestAShortPieceKeepsItsWholeLegend
//
//	tests: Piece.roll
//	behaviour: a short piece keeps its whole legend inside the roll's margin
//	added: 2026-11-14
func TestAShortPieceKeepsItsWholeLegend(t *testing.T) {
	// four channels name themselves in the legend, which for a two-second
	// piece is wider than the notes and wider than the title.
	p := render(t,
		score(4, false, `{"role": "lead", "bars": ["c4:4"]},
			{"role": "bass", "bars": ["c3:4"]},
			{"role": "perc", "bars": ["k:4"]}`),
		voicing(lead+`,
			{"kind": "pulse", "echo": "lead", "delay": "3/4",
			 "gain": 0.5, "duty": 0.5},
			{"kind": "wave", "role": "bass", "table": "triangle"},
			{"kind": "noise", "role": "perc",
			 "hits": {"k": {"shift": 7, "divisor": 3, "decay": 0.12}}}`,
			""))
	img := p.roll()
	if x, y, ok := inkInMargin(img, rollLine, 2*rollLine); ok {
		t.Errorf("ink at %d,%d in the right margin: the legend is cut",
			x, y)
	}
}

// TestALongPieceIsNotWidenedForItsTitle
//
//	tests: Piece.roll
//	behaviour: a 30 s piece's roll is as wide as its notes and margins within two pixels, not widened for a title
//	anti-test of: TestAShortPieceKeepsItsWholeTitle
//	added: 2026-12-10
//
// The width holds to within two pixels.
func TestALongPieceIsNotWidenedForItsTitle(t *testing.T) {
	p := pieceOf(t, 4, longParts(15))
	secs := float64(len(p.Left)) / float64(p.Rate)
	want := rollLeft + int(math.Ceil(secs*60)) + rollRight
	if got := p.roll().Bounds().Dx(); got < want-2 || got > want+2 {
		t.Errorf("a %.1f s roll is %d pixels wide, want %d", secs, got,
			want)
	}
}

// TestALongPieceOfFourChannelsIsNotWidenedForItsLegend
//
//	tests: Piece.roll
//	behaviour: a 30 s piece of four channels has a roll as wide as its notes and margins, not widened for a legend
//	anti-test of: TestAShortPieceKeepsItsWholeLegend
//	added: 2026-12-10
//
// The width holds to within two pixels.
func TestALongPieceOfFourChannelsIsNotWidenedForItsLegend(t *testing.T) {
	bars := func(bar string) string {
		return strings.Repeat(`"`+bar+`", `, 14) + `"` + bar + `"`
	}
	p := render(t,
		score(4, false, `{"role": "lead", "bars": [`+bars("c4:4")+`]},
			{"role": "bass", "bars": [`+bars("c3:4")+`]},
			{"role": "perc", "bars": [`+bars("k:4")+`]}`),
		voicing(`{"kind": "pulse", "role": "lead", "duty": 0.5,
			 "volume": 0.4},
			{"kind": "pulse", "echo": "lead", "delay": "3/4",
			 "gain": 0.5, "duty": 0.5, "volume": 0.4},
			{"kind": "wave", "role": "bass", "table": "triangle",
			 "volume": 0.4},
			{"kind": "noise", "role": "perc", "volume": 0.4,
			 "hits": {"k": {"shift": 7, "divisor": 3, "decay": 0.12}}}`,
			""))
	secs := float64(len(p.Left)) / float64(p.Rate)
	want := rollLeft + int(math.Ceil(secs*60)) + rollRight
	if got := p.roll().Bounds().Dx(); got < want-2 || got > want+2 {
		t.Errorf("a %.1f s roll is %d pixels wide, want %d", secs, got,
			want)
	}
}

// inkInMargin finds the first pixel in the right margin, between rows y0 and
// y1, that is not the ground.
func inkInMargin(img *image.RGBA, y0, y1 int) (x, y int, found bool) {
	w := img.Bounds().Dx()
	for y := y0; y < y1; y++ {
		for x := w - rollRight; x < w; x++ {
			if img.RGBAAt(x, y) != rollGround {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}
