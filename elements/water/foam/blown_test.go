package foam

import (
	"math"
	"testing"
)

// evenSheet is a sheet of so many layers of brief foam all over, whose samples
// are half a metre apart.
func evenSheet(layers float64) *Sheet {
	lies := make([]Foam, 32*32)
	for at := range lies {
		lies[at] = Foam{Brief: layers}
	}
	return NewSheet(16, lies)
}

// blowing is the way the wind blows in these tests: toward the north of east.
var blowing = Wind{Sin: 0.6, Cos: 0.8}

// TestBlownFoamIsAsMuchOnTheMean
//
//	tests: Sheet.Seen, torn, unevenly
//	behaviour: over a wide water there is as much as was laid, of both kinds alike
//	anti-test of: TestBlownFoamLiesInStreaksDownTheWind
//	added: 2026-12-24
func TestBlownFoamIsAsMuchOnTheMean(t *testing.T) {
	const count = 250
	sheet := NewSheet(16, []Foam{{Brief: 0.8, Lasting: 0.2}})
	var brief, lasting float64
	strolled(count, func(east, south float64) {
		// far enough apart to go over many patches of sea
		lies := sheet.Seen(23*east, 23*south, blowing, 0.01)
		brief += lies.Brief / count / count
		lasting += lies.Lasting / count / count
	})
	near(t, "the brief kind", brief, 0.8, 0.03)
	near(t, "the lasting kind", lasting, 0.2, 0.008)
}

// TestBlownFoamLiesInStreaksDownTheWind
//
//	tests: Sheet.Seen, torn
//	behaviour: a metre down the wind it is much the same, and a metre across it is not
//	anti-test of: TestBlownFoamIsAsMuchOnTheMean
//	added: 2026-12-24
func TestBlownFoamLiesInStreaksDownTheWind(t *testing.T) {
	const count = 80
	sheet := evenSheet(0.3)
	var along, across float64
	strolled(count, func(east, south float64) {
		here := sheet.Seen(east, south, blowing, 0.01).Brief
		down := sheet.Seen(east+blowing.Cos, south-blowing.Sin, blowing,
			0.01).Brief
		aside := sheet.Seen(east+blowing.Sin, south+blowing.Cos, blowing,
			0.01).Brief
		along += (down - here) * (down - here)
		across += (aside - here) * (aside - here)
	})
	if !(across > 4*along) {
		t.Errorf("it changes by %.3g down the wind and %.3g across it",
			math.Sqrt(along)/count, math.Sqrt(across)/count)
	}
}

// TestThickFoamIsNotTorn
//
//	tests: torn, shownOf
//	behaviour: nor is any for a pixel wider than a streak, and thin foam is the most torn
//	anti-test of: TestThinFoamIsTorn
//	added: 2026-12-24
func TestThickFoamIsNotTorn(t *testing.T) {
	strolled(20, func(east, south float64) {
		if times := torn(east, south, blowing, 0.01, Fullest); times != 1 {
			t.Fatalf("the thickest is torn to %g of itself", times)
		}
		if times := torn(east, south, blowing, 5, 0.1); times != 1 {
			t.Fatalf("a wide pixel sees it torn to %g", times)
		}
	})
}

// TestThinFoamIsTorn
//
//	tests: torn
//	behaviour: thin foam is nearly gone in one place in ten and more, and doubled in another
//	anti-test of: TestThickFoamIsNotTorn
//	added: 2026-12-24
func TestThinFoamIsTorn(t *testing.T) {
	const count = 100
	gone, doubled := 0, 0
	strolled(count, func(east, south float64) {
		switch times := torn(east, south, blowing, 0.01, 0.05); {
		case times < 0.25:
			gone++
		case times > 2:
			doubled++
		}
	})
	if gone < count*count/10 || doubled < count*count/20 {
		t.Errorf("of %d places %d are nearly bare and %d doubled",
			count*count, gone, doubled)
	}
}

// TestASheetIsReadALittleAside
//
//	tests: Sheet.aside, Blown
//	behaviour: by some of a sample, never two, and in no one way
//	anti-test of: TestAPixelWiderThanASampleReadsWhereItIs
//	added: 2026-12-24
func TestASheetIsReadALittleAside(t *testing.T) {
	const count, each = 60, 0.5
	sheet := evenSheet(1)
	numbers := Blown()
	var east, south, square float64
	strolled(count, func(x, z float64) {
		overEast, overSouth := sheet.aside(x, z, 0.001)
		most := 1.5 * numbers.Aside * each
		if math.Abs(overEast) > most || math.Abs(overSouth) > most {
			t.Fatalf("at %g, %g it is read %g and %g aside", x, z, overEast,
				overSouth)
		}
		east, south = east+overEast/count/count, south+overSouth/count/count
		square += (overEast*overEast + overSouth*overSouth) / count / count
	})
	near(t, "the mean to the east", east, 0, 0.02*each)
	near(t, "the mean to the south", south, 0, 0.02*each)
	if far := math.Sqrt(square) / each; !(far > 0.2 && far < 0.8) {
		t.Errorf("it is read %.3g of a sample aside as a rule", far)
	}
}

// TestAPixelWiderThanASampleReadsWhereItIs
//
//	tests: Sheet.aside, Sheet.Seen
//	behaviour: a wide pixel reads nothing aside, and where nothing lies it sees nothing
//	anti-test of: TestASheetIsReadALittleAside
//	added: 2026-12-24
func TestAPixelWiderThanASampleReadsWhereItIs(t *testing.T) {
	sheet := evenSheet(1)
	east, south := sheet.aside(3.3, -4.4, 0.4)
	if east != 0 || south != 0 {
		t.Errorf("it reads %g and %g aside", east, south)
	}
	bare := NewSheet(16, make([]Foam, 32*32))
	for _, width := range []float64{0.01, 0.6, 40} {
		if lies := bare.Seen(3.3, -4.4, blowing, width); lies != (Foam{}) {
			t.Errorf("%v lies on bare water", lies)
		}
	}
	// four thousandths of the way from bare water to the least a word holds
	hint := NewSheet(16, append([]Foam{{Brief: word}},
		make([]Foam, 32*32-1)...))
	if lies := hint.Seen(-8+0.996*0.5, 8, blowing, 0.4); lies != (Foam{}) {
		t.Errorf("%v is seen of what no eye sees", lies)
	}
}
