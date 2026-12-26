package foam

import (
	"math"
	"testing"
)

// word is how near a number of layers comes through a Word.
const word = Fullest / 65535.0

// strewnSheet is a sheet eight samples and four metres a side, with foam of
// both kinds here and there on it, and what was laid on it.
func strewnSheet() (*Sheet, []Foam) {
	lies := make([]Foam, 64)
	for at := range lies {
		if at%3 == 0 {
			lies[at] = Foam{Brief: 0.03 * float64(at), Lasting: 0.4}
		}
	}
	return NewSheet(4, lies), lies
}

// nearFoam fails a test where foam is not another within so many layers.
func nearFoam(t *testing.T, name string, got, want Foam, within float64) {
	t.Helper()
	near(t, name+", the brief kind", got.Brief, want.Brief, within)
	near(t, name+", the lasting kind", got.Lasting, want.Lasting, within)
}

// TestASheetHasWhatWasLaidOnIt
//
//	tests: NewSheet, Sheet.At, Sheet.Samples, Foam.Word, FromWord
//	behaviour: a narrow pixel sees it at each sample, and half way between two the half of each
//	anti-test of: TestASheetRepeats
//	added: 2026-12-24
func TestASheetHasWhatWasLaidOnIt(t *testing.T) {
	sheet, lies := strewnSheet()
	if sheet.Samples() != 8 {
		t.Fatalf("it has %d samples a side", sheet.Samples())
	}
	for at, want := range lies {
		x, y := float64(at%8)/2, float64(at/8)/2
		nearFoam(t, "a sample", sheet.At(x, y, 0.01), want, word)
		next := lies[at/8*8+(at+1)%8]
		nearFoam(t, "between two", sheet.At(x+0.25, y, 0.01),
			want.toward(next, 0.5), word)
	}
}

// TestASheetRepeats
//
//	tests: Sheet.At, wrapped
//	behaviour: a side further on, or back, a pixel of any width sees the same
//	anti-test of: TestASheetHasWhatWasLaidOnIt
//	added: 2026-12-24
func TestASheetRepeats(t *testing.T) {
	sheet, _ := strewnSheet()
	for _, width := range []float64{0.01, 0.8, 1.7, 20} {
		here := sheet.At(1.3, 2.9, width)
		if here.Layers() == 0 {
			t.Fatalf("a pixel %g m wide sees nothing to tell by", width)
		}
		nearFoam(t, "on to the right", sheet.At(5.3, 2.9, width), here, 1e-12)
		nearFoam(t, "back and down", sheet.At(-6.7, -1.1, width), here, 1e-12)
	}
}

// TestAWidePixelSeesAsMuchWhite
//
//	tests: NewSheet, Sheet.At, halved, evenly
//	behaviour: one as wide as the sheet sees the share of it that is covered, and of that what stays
//	anti-test of: TestFoamInOnePatchCoversLessThanStrewn
//	added: 2026-12-24
func TestAWidePixelSeesAsMuchWhite(t *testing.T) {
	sheet, lies := strewnSheet()
	var covered, stays float64
	for _, one := range lies {
		if layers := one.Layers(); layers > 0 {
			covered += Cover(layers) / 64
			stays += Cover(layers) * one.Lasting / layers / 64
		}
	}
	for _, width := range []float64{4, 9, 1000} {
		seen := sheet.At(0.7, 3.1, width)
		near(t, "the share that is white", Cover(seen.Layers()), covered,
			2*word)
		near(t, "the share of that which stays",
			seen.Lasting/seen.Layers(), stays/covered, 1e-3)
	}
}

// TestFoamInOnePatchCoversLessThanStrewn
//
//	tests: evenly
//	behaviour: four layers on a quarter of the water are not one all over it; no foam strews to none
//	anti-test of: TestAWidePixelSeesAsMuchWhite
//	added: 2026-12-24
func TestFoamInOnePatchCoversLessThanStrewn(t *testing.T) {
	one := evenly([4]Foam{{Brief: 4}})
	near(t, "the share covered", Cover(one.Layers()), Cover(4)/4, 1e-12)
	if !(one.Layers() < 0.3) || one.Lasting != 0 {
		t.Errorf("four layers on a quarter of the water strew to %v", one)
	}
	if none := evenly([4]Foam{}); none != (Foam{}) {
		t.Errorf("no foam strews to %v", none)
	}
}

// TestAPixelBetweenTwoLevelsSeesSomeOfEach
//
//	tests: Sheet.At, Sheet.read
//	behaviour: what it sees goes evenly from one level to the next as it widens
//	anti-test of: TestASampleOfACoarserLevelLiesAmongThoseUnderIt
//	added: 2026-12-24
func TestAPixelBetweenTwoLevelsSeesSomeOfEach(t *testing.T) {
	sheet, _ := strewnSheet()
	at := func(width float64) Foam { return sheet.At(1.3, 2.9, width) }
	half := 0.5 * math.Sqrt2
	nearFoam(t, "half way from the finest", at(half),
		at(0.5).toward(at(1), 0.5), 1e-9)
	nearFoam(t, "half way to the whole", at(4*half),
		at(2).toward(at(4), 0.5), 1e-9)
}

// TestASampleOfACoarserLevelLiesAmongThoseUnderIt
//
//	tests: Sheet.read, halved
//	behaviour: foam on four samples together is seen whole by a pixel two wide in their middle only
//	anti-test of: TestAPixelBetweenTwoLevelsSeesSomeOfEach
//	added: 2026-12-24
func TestASampleOfACoarserLevelLiesAmongThoseUnderIt(t *testing.T) {
	lies := make([]Foam, 64)
	for _, at := range []int{2*8 + 4, 2*8 + 5, 3*8 + 4, 3*8 + 5} {
		lies[at] = Foam{Brief: 1}
	}
	sheet := NewSheet(4, lies)
	middle := sheet.At(2.25, 1.25, 1)
	nearFoam(t, "in their middle", middle, Foam{Brief: 1}, 2*word)
	for _, off := range [][2]float64{{0.5, 0}, {-0.5, 0}, {0, 0.5},
		{0, -0.5}} {
		nearFoam(t, "half a sample off", sheet.At(2.25+off[0], 1.25+off[1],
			1), Foam{Brief: 0.5}, 2*word)
	}
}

// TestAWordHoldsBothKinds
//
//	tests: Foam.Word, FromWord, halfOf
//	behaviour: foam comes back out of its word to within a word's own steps
//	anti-test of: TestAWordHoldsNoMoreThanTheFullest
//	added: 2026-12-24
func TestAWordHoldsBothKinds(t *testing.T) {
	for _, lies := range []Foam{{}, {Brief: 1.25}, {Lasting: 0.02},
		{Brief: 3.1, Lasting: 0.7}, {Brief: Fullest}} {
		nearFoam(t, "foam", FromWord(lies.Word()), lies, word/2+1e-12)
	}
}

// TestAWordHoldsNoMoreThanTheFullest
//
//	tests: Foam.Word, halfOf
//	behaviour: more is held as the fullest, less than none as none, and neither spills over
//	anti-test of: TestAWordHoldsBothKinds
//	added: 2026-12-24
func TestAWordHoldsNoMoreThanTheFullest(t *testing.T) {
	if got := FromWord(Foam{Brief: 99, Lasting: -1}.Word()); got !=
		(Foam{Brief: Fullest}) {
		t.Errorf("far too much is held as %v", got)
	}
	if got := FromWord(Foam{Brief: -3, Lasting: 7}.Word()); got !=
		(Foam{Lasting: Fullest}) {
		t.Errorf("too much of the kind that stays is held as %v", got)
	}
}
