package over

import (
	"math"
	"strings"
	"testing"
)

// TestAReceiptOfASeenGroundSaysWhatTheEyeAsked
//
//	tests: Receipt.String
//	behaviour: cells laid as an eye sees them add a line of them
//	added: 2026-12-10
func TestAReceiptOfASeenGroundSaysWhatTheEyeAsked(t *testing.T) {
	said := Receipt{Cells: 12, Doubled: 2, Scaling: 0.75}.String()
	if !strings.Contains(said, "12 cells laid as the eye sees them") ||
		!strings.Contains(said, "doubled 2 times") ||
		!strings.Contains(said, "power 0.75") {
		t.Errorf("the receipt reads %q", said)
	}
}

// TestAReceiptOfAStretchSaysNothingOfAnEye
//
//	tests: Receipt.String
//	behaviour: with no cells laid as an eye sees them there is no such line
//	anti-test of: TestAReceiptOfASeenGroundSaysWhatTheEyeAsked
//	added: 2026-12-10
func TestAReceiptOfAStretchSaysNothingOfAnEye(t *testing.T) {
	said := Receipt{Surveyed: 9, Made: 4, Faces: 8}.String()
	if !strings.Contains(said, "9 corners surveyed, 4 made") ||
		strings.Contains(said, "the eye") {
		t.Errorf("the receipt reads %q", said)
	}
}

// TestAMapOfOneColumnHasNoCells
//
//	tests: Lay, Seen
//	behaviour: a map a sample wide is refused by both ways of laying
//	anti-test of: TestRefusals
//	added: 2026-12-10
func TestAMapOfOneColumnHasNoCells(t *testing.T) {
	thin := gridMap{across: 1, down: 6, step: 4,
		height: func(int, int) float64 { return 0 }}
	if _, _, err := Lay(thin, 0, within(), everything()); err == nil {
		t.Error("a map one sample wide was laid over a stretch")
	}
	if _, _, err := Seen(thin, 0, wanting(1), seeing()); err == nil {
		t.Error("a map one sample wide was laid as an eye sees it")
	}
}

// TestAMapWithAHeightThatIsNotANumberIsRefusedByTheMesh
//
//	tests: Lay, Seen
//	behaviour: a mesh cannot be built over a corner that is not a number
//	anti-test of: TestSeenUnseenIsTheMap
//	added: 2026-12-10
func TestAMapWithAHeightThatIsNotANumberIsRefusedByTheMesh(t *testing.T) {
	holed := gridMap{across: levelSide, down: levelSide, step: 4,
		height: func(column, row int) float64 {
			if column == 0 && row == 0 {
				return math.NaN()
			}
			return 0.8 * float64(column+row)
		}}
	if _, _, err := Seen(holed, 0, wanting(1e9), seeing()); err == nil {
		t.Error("a corner of NaN was laid as an eye sees it")
	}
	if _, _, err := Lay(holed, 0, within(), everything()); err == nil {
		t.Error("a corner of NaN was laid over a stretch")
	}
}
