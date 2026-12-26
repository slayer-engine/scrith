package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/foam"
)

// stepped is how far apart a test's samples of foam are, in metres.
const stepped = 0.05

// latherAt is how many layers of foam lie at a place at a time, of some spots.
func latherAt(spots []Spot, now, ahead, across float64, water Water) float64 {
	var lies foam.Foam
	for _, each := range Lather(spots, stepped, now, water) {
		lies = lies.Plus(each.White(ahead, across))
	}
	return lies.Layers()
}

// TestASpotOfFoamShowsSpreadsAndGoes
//
//	tests: Lather, Spot.lying, windowRound, sideRound, Window.takes, Water.Lathers
//	behaviour: it is where it was made, thins as it reaches further out, stays longer where foam does, and goes
//	anti-test of: TestFoamThatIsNotThereLiesNowhere
//	added: 2026-12-24
func TestASpotOfFoamShowsSpreadsAndGoes(t *testing.T) {
	spots := []Spot{{Ahead: 0.5, Across: -0.3, When: 1, Layers: 2,
		Wide: 0.4}}
	sea := Seawater(0)
	soon, later := latherAt(spots, 1+shows, 0.5, -0.3, sea),
		latherAt(spots, 5, 0.5, -0.3, sea)
	if soon < 1 || soon > 2 || later > soon/2 || later == 0 {
		t.Errorf("it is %.2f layers thick and then %.2f", soon, later)
	}
	if latherAt(spots, 1+shows, 0.5, 0.2, sea) > 0 ||
		latherAt(spots, 5, 0.5, 0.2, sea) == 0 {
		t.Error("it is as wide at first as later")
	}
	stays := sea
	stays.Lasts = 2
	if longer := latherAt(spots, 5, 0.5, -0.3, stays); longer < 1.2*later {
		t.Errorf("where foam stays twice as long it is %.2f layers thick",
			longer)
	}
	last := 1 + sea.Lathers() - 0.01
	if left := latherAt(spots, last, 0.5, -0.3, sea); left > 1e-3 {
		t.Errorf("%.4f layers of it are let go of at once", left)
	}
	stays.Lasts = 10
	if stays.Lathers() != longestLathers {
		t.Errorf("foam is followed for %v seconds", stays.Lathers())
	}
}

// TestFoamThatIsNotThereLiesNowhere
//
//	tests: Lather, Spot.lying
//	behaviour: none before it is made, none past its time or beside it, and none on water that takes no foam
//	anti-test of: TestASpotOfFoamShowsSpreadsAndGoes
//	added: 2026-12-24
func TestFoamThatIsNotThereLiesNowhere(t *testing.T) {
	spots, sea := []Spot{{When: 1, Layers: 2, Wide: 0.4}}, Seawater(0)
	bare := sea
	bare.Foams = 0
	for name, lies := range map[string]float64{
		"before it is made":   latherAt(spots, 0.9, 0, 0, sea),
		"as it is made":       latherAt(spots, 1, 0, 0, sea),
		"past its time":       latherAt(spots, 1+lathers, 0, 0, sea),
		"beside it":           latherAt(spots, 1.2, 0, 0.6, sea),
		"where none is taken": latherAt(spots, 1.2, 0, 0, bare),
		"of no spots":         latherAt(nil, 1.2, 0, 0, sea),
	} {
		if lies > 0 {
			t.Errorf("%s there are %v layers", name, lies)
		}
	}
}

// strewnAbout is some spots of foam strewn over a piece of sea forty metres
// long, most of them alone and some on others, none too thick to be summed.
func strewnAbout() (spots []Spot) {
	const count = 60
	for index := range count {
		part := float64(index) / count
		spots = append(spots, Spot{Ahead: 40*part - 20,
			Across: 6 * math.Sin(40*part), Layers: 0.3 + part,
			Wide: 0.2 + part})
	}
	return spots
}

// TestFoamLiesTheSameHoweverItFalls
//
//	tests: Lather, windowRound, sideRound, Window.takes
//	behaviour: strewn over many windows it is, at every place, the sum of what each spot is by itself
//	anti-test of: TestFoamAloneRaisesNothing
//	added: 2026-12-24
func TestFoamLiesTheSameHoweverItFalls(t *testing.T) {
	spots, sea := strewnAbout(), Seawater(0)
	const now = 0.5
	if count := len(Lather(spots, stepped, now, sea)); count < 4 {
		t.Fatalf("they fall into %d windows", count)
	}
	for _, at := range spots {
		ahead, across := at.Ahead+0.07, at.Across-0.11
		var alone float64
		for _, one := range spots {
			alone += latherAt([]Spot{one}, now, ahead, across, sea)
		}
		if all := latherAt(spots, now, ahead, across, sea); math.Abs(
			all-alone) > 1e-5 {
			t.Fatalf("at %.2f and %.2f there are %.5f layers, not %.5f",
				ahead, across, all, alone)
		}
	}
}

// TestFoamAloneRaisesNothing
//
//	tests: Lather, Raised.Flat, Raised.Seen, Raised.Whitens
//	behaviour: its water is flat, in windows no larger than what lies in them asks, and white there
//	anti-test of: TestFoamLiesTheSameHoweverItFalls
//	added: 2026-12-24
func TestFoamAloneRaisesNothing(t *testing.T) {
	var white float64
	for _, each := range Lather(strewnAbout(), stepped, 0.5, Seawater(0)) {
		only := each.Windows()[0]
		// a square of the sea, what reaches over its edge, and the border
		if most := int(1.5*plot) + 40; only.Ahead > most ||
			only.Across > most {
			t.Errorf("a window is %d by %d", only.Ahead, only.Across)
		}
		middle := each.At(only.Aft+only.Step*float64(only.Ahead/2),
			only.Port+only.Step*float64(only.Across/2))
		if !each.Flat() || each.Steepest() > 0 || middle != (Rise{}) {
			t.Errorf("its water goes %v from the mean, and %+v in the middle",
				each.Reach(), middle)
		}
		white += each.Whitens()
	}
	if white < 5 {
		t.Errorf("%.2f square metres of it are white", white)
	}
}
