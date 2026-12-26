package whitecap

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/foam"
)

// gale is a sea with whitecaps enough to count, the seed and a time it is
// looked at. Its second band breaks, and its first does too.
var gale = oceantex.Sea{Wind: 16, Fetch: 200000, Toward: 0.5}

const galeSeed, galeAt = 4, 31.3

// capsOf is the whitecaps of a sea, as many as were counted at sea.
func capsOf(t *testing.T, sea oceantex.Sea) *Whitecaps {
	t.Helper()
	caps, err := New(sea, galeSeed, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	return caps
}

// whiteOf is the share of the sea some caps cover, from looks strewn over it.
func whiteOf(caps *Caps) (white float64) {
	const looks = 60000
	for look := range looks {
		east := 4096 * math.Mod(float64(look)*0.7548776662, 1)
		south := 4096 * math.Mod(float64(look)*0.5698402910, 1)
		lies := caps.Lying(0, east, south, 0.01).
			Plus(caps.Lying(1, east, south, 0.01))
		white += foam.Cover(lies.Layers()) / looks
	}
	return white
}

// TestTheSeaIsAsWhiteAsWasCounted
//
//	tests: New, Whitecaps.At, Caps.Lying, newBreaker
//	behaviour: on the mean over some moments as much is white as the wind whitens, or twice if asked
//	anti-test of: TestACalmSeaHasNoWhitecaps
//	added: 2026-12-24
func TestTheSeaIsAsWhiteAsWasCounted(t *testing.T) {
	const moments = 3
	for _, amount := range []float64{1, 2} {
		caps, err := New(gale, galeSeed, amount, 1)
		if err != nil {
			t.Fatal(err)
		}
		var white float64
		for moment := range moments {
			white += whiteOf(caps.At(galeAt+20*float64(moment))) / moments
		}
		want := amount * oceantex.Whitecaps(gale.Wind)
		if math.Abs(white/want-1) > 0.25 {
			t.Errorf("%.4f of the sea is white, not %.4f", white, want)
		}
	}
}

// TestACalmSeaHasNoWhitecaps
//
//	tests: New, newBreaker, Caps.Lying
//	behaviour: calm, disabled and empty bands produce no visible whitecaps
//	anti-test of: TestTheSeaIsAsWhiteAsWasCounted
//	added: 2026-12-24
func TestACalmSeaHasNoWhitecaps(t *testing.T) {
	calm, err := New(oceantex.Sea{Fetch: 200000}, galeSeed, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	bare, err := New(gale, galeSeed, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	still, clean := calm.At(galeAt), bare.At(galeAt)
	for _, caps := range []*Caps{still, clean, {}, nil} {
		if white := whiteOf(caps); white != 0 {
			t.Errorf("%g of it is white", white)
		}
	}
	for _, sheet := range slices.Concat(still.Sheets, clean.Sheets) {
		if sheet != nil {
			t.Error("a band that breaks nowhere has a sheet of foam")
		}
	}
	if _, err := New(oceantex.Sea{Wind: -1}, 1, 1, 1); err == nil {
		t.Error("a sea of no wind that could be has whitecaps")
	}
}

// askedOf is how much of the gale's sea each of its bands is asked to whiten
// where so many times as much is asked for as was counted, and the breakers it
// is asked of. It is worked back from how high the water has to come up to
// break: how often it does (Rice 1945), and for how long a place is white then.
func askedOf(t *testing.T, amount float64) ([]float64, []*breaker) {
	t.Helper()
	caps, err := New(gale, galeSeed, amount, 1)
	if err != nil {
		t.Fatal(err)
	}
	var asked []float64
	for _, one := range caps.breakers {
		asked = append(asked, whitens*one.falls.Often()*
			math.Exp(-one.over*one.over/2))
	}
	return asked, caps.breakers
}

// TestTheBandsWhitenWhatTheWindDoes
//
//	tests: New, newBreaker
//	behaviour: band shares follow the requested total and squared breaking strength
//	anti-test of: TestNoSeaIsAskedToBeMoreThanHalfWhite
//	added: 2026-12-24
func TestTheBandsWhitenWhatTheWindDoes(t *testing.T) {
	for _, amount := range []float64{1, 0.5} {
		asked, bands := askedOf(t, amount)
		want := amount * oceantex.Whitecaps(gale.Wind)
		if all := asked[0] + asked[1]; math.Abs(all/want-1) > 1e-9 {
			t.Errorf("they are asked for %.9f, not %.9f", all, want)
		}
		harder := bands[0].falls.Spread() / bands[1].falls.Spread()
		if more := asked[0] / asked[1]; math.Abs(
			more/(harder*harder)-1) > 1e-9 {
			t.Errorf("the first falls %.9f times as hard as the second, and "+
				"is asked for %.9f times as much", harder, more)
		}
	}
}

// TestNoSeaIsAskedToBeMoreThanHalfWhite
//
//	tests: New
//	behaviour: however much is asked for, the bands between them are asked for half the sea
//	anti-test of: TestTheBandsWhitenWhatTheWindDoes
//	added: 2026-12-24
func TestNoSeaIsAskedToBeMoreThanHalfWhite(t *testing.T) {
	for _, amount := range []float64{100, 10000} {
		asked, _ := askedOf(t, amount)
		if all := asked[0] + asked[1]; math.Abs(all-0.5) > 1e-9 {
			t.Errorf("asked for %g times as much, %.9f of it is to be white",
				amount, all)
		}
	}
}

// TestWhitecapsRideOnCrests
//
//	tests: Whitecaps.At, breaker.breaking
//	behaviour: fresh foam lies where the waves stand high, on the side the crest goes to
//	anti-test of: TestFoamIsLeftWhereItsWaterIs
//	added: 2026-12-24
func TestWhitecapsRideOnCrests(t *testing.T) {
	sheet := capsOf(t, gale).At(galeAt).Sheets[1]
	heights := func(seconds float64) []float64 {
		cascades, err := oceantex.WaveCascades(gale, seconds, galeSeed)
		if err != nil {
			t.Fatal(err)
		}
		return cascades[1].Field.Height
	}
	const soon = 0.1
	now, next := heights(galeAt), heights(galeAt+soon)
	var fresh, high, rising, square float64
	for at, word := range sheet.Levels[0] {
		square += now[at] * now[at] / float64(len(now))
		if foam.FromWord(word).Brief > 0.9*foam.Fullest {
			fresh, high = fresh+1, high+now[at]
			rising += next[at] - now[at]
		}
	}
	if fresh < 100 {
		t.Fatalf("only %g samples are breaking", fresh)
	}
	if stands := high / fresh / math.Sqrt(square); stands < 1 {
		t.Errorf("it stands %.3g of the waves' height up", stands)
	}
	if !(rising > 0) {
		t.Errorf("the water under it rises %.3g metres a second",
			rising/fresh/soon)
	}
}

// TestFoamIsLeftWhereItsWaterIs
//
//	tests: breaker.sheet, lay
//	behaviour: two seconds on, less lies in the same water, and none has gone altogether
//	anti-test of: TestWhitecapsRideOnCrests
//	added: 2026-12-24
func TestFoamIsLeftWhereItsWaterIs(t *testing.T) {
	caps := capsOf(t, gale)
	// one of the moments that are looked back on, so that all that is white
	// then is there to be found
	const then = 250.0 / rate
	before, after := caps.At(then).Sheets[1], caps.At(then + 2).Sheets[1]
	fresh, less := 0, 0
	for at, word := range before.Levels[0] {
		was := foam.FromWord(word)
		if was.Brief < 0.9*foam.Fullest {
			continue
		}
		fresh++
		is := foam.FromWord(after.Levels[0][at])
		if !(is.Layers() > 0.1*was.Layers()) {
			t.Fatalf("of %v at sample %d %v is left", was, at, is)
		}
		if is.Layers() < 0.5*was.Layers() {
			less++
		}
	}
	if less*10 < fresh*9 {
		t.Errorf("of %d samples only %d have half as much left", fresh, less)
	}
}

// TestAFrameAloneHasTheFilmsWhitecaps
//
//	tests: Whitecaps.At, breaker.look, breaker.sheet
//	behaviour: shuffled frames reproduce isolated foam exactly and retain only the current time window
//	anti-test of: TestAnotherMomentHasOtherWhitecaps
//	added: 2026-12-24
func TestAFrameAloneHasTheFilmsWhitecaps(t *testing.T) {
	film := capsOf(t, gale)
	for _, before := range []float64{galeAt - 30, galeAt - 1.0/24, galeAt + 30, galeAt + 3} {
		film.At(before)
	}
	alone, among := capsOf(t, gale).At(galeAt), film.At(galeAt)
	for band := range alone.Sheets {
		for level, words := range alone.Sheets[band].Levels {
			if !slices.Equal(words, among.Sheets[band].Levels[level]) {
				t.Errorf("band %d is other foam at level %d", band, level)
			}
		}
	}
	for _, one := range film.breakers {
		kept := len(one.broke)
		if kept != gone*rate {
			t.Errorf("%d moments are kept", kept)
		}
	}
}

// TestAnotherMomentHasOtherWhitecaps
//
//	tests: Whitecaps.At
//	behaviour: a frame on, some has changed and most has not; half a minute on all is other
//	anti-test of: TestAFrameAloneHasTheFilmsWhitecaps
//	added: 2026-12-24
func TestAnotherMomentHasOtherWhitecaps(t *testing.T) {
	caps := capsOf(t, gale)
	level := func(seconds float64) []uint32 {
		return caps.At(seconds).Sheets[1].Levels[0]
	}
	// alike is how much of the foam at one moment is there at another
	alike := func(one, other []uint32) float64 {
		var both, all float64
		for at := range one {
			first := foam.FromWord(one[at]).Layers()
			second := foam.FromWord(other[at]).Layers()
			both, all = both+math.Min(first, second), all+first
		}
		return both / all
	}
	now := level(galeAt)
	if soon := alike(now, level(galeAt+1.0/24)); !(soon > 0.8 && soon < 1) {
		t.Errorf("a frame on %.4f of it is the same", soon)
	}
	if later := alike(now, level(galeAt+30)); later > 0.2 {
		t.Errorf("half a minute on %.4f of it is the same", later)
	}
}

// TestFoamGoesAsItAges
//
//	tests: left
//	behaviour: it is all white, a third of that in a second or two, and none is left past its time
//	anti-test of: TestFoamAskedToLastGoesSlower
//	added: 2026-12-24
func TestFoamGoesAsItAges(t *testing.T) {
	fresh := left(0, 1)
	if layers := fresh.Layers(); math.Abs(layers-foam.Fullest) > 1e-12 {
		t.Errorf("at once %g layers lie there", layers)
	}
	before := fresh.Layers()
	for age := 0.25; age < gone; age += 0.25 {
		now := left(age, 1).Layers()
		if !(now < before && now > 0) {
			t.Errorf("after %g s %g layers lie there, and %g before", age,
				now, before)
		}
		before = now
	}
	if last := left(gone, 1); last.Layers() > 1e-12 {
		t.Errorf("after %d s %v is left", gone, last)
	}
	if two := left(2, 1).Layers(); two > 0.35*foam.Fullest || two < 0.1 {
		t.Errorf("after two seconds %g layers are left", two)
	}
}

// TestFoamAskedToLastGoesSlower
//
//	tests: left, New
//	behaviour: tripling lifetime preserves foam evolution at triple the elapsed time
//	anti-test of: TestFoamGoesAsItAges
//	added: 2026-12-24
func TestFoamAskedToLastGoesSlower(t *testing.T) {
	for age := 1.0; age < 3*gone; age += 4 {
		long, short := left(age, 3), left(age, 1)
		if !(long.Layers() > short.Layers()) {
			t.Errorf("after %g s %v is left of foam that lasts, and %v of "+
				"other foam", age, long, short)
		}
		third := left(age/3, 1).Lasting
		if math.Abs(long.Lasting-third) > 1e-12 {
			t.Errorf("after %g s %g of it stays, and of other foam %g after "+
				"a third of that", age, long.Lasting, third)
		}
	}
	lasting, err := New(gale, galeSeed, 1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if long, short := whiteOf(lasting.At(galeAt)),
		whiteOf(capsOf(t, gale).At(galeAt)); !(long > 1.4*short) {
		t.Errorf("%.4f of the sea is white, and %.4f where foam goes", long,
			short)
	}
}

// TestLongWavesDownTheWindBreak
//
//	tests: counted
//	behaviour: long downwind waves contribute more than short or crosswind waves
//	anti-test of: TestWavesAgainstTheWindDoNotBreak
//	added: 2026-12-24
func TestLongWavesDownTheWindBreak(t *testing.T) {
	counts := counted(100)
	for _, each := range []struct{ length, along, want float64 }{
		{8, 1, 0.5}, {16, 1, 0.8}, {32, 1, 16.0 / 17},
		{16, 0.7, 0.8 * 0.117649}, {65, 1, 0.5 * 4225 / 4289}} {
		got := counts(each.length, each.along)
		if math.Abs(got-each.want) > 1e-12 {
			t.Errorf("one of %g m that goes %g with the wind counts for "+
				"%g, not %g", each.length, each.along, got, each.want)
		}
	}
}

// TestWavesAgainstTheWindDoNotBreak
//
//	tests: counted
//	behaviour: nor does one across it, nor one near as long as the peak, nor any on a sea with none
//	anti-test of: TestLongWavesDownTheWindBreak
//	added: 2026-12-24
func TestWavesAgainstTheWindDoNotBreak(t *testing.T) {
	for _, each := range []struct{ peak, length, along float64 }{
		{100, 30, -1}, {100, 30, 0}, {100, 95, 1}, {0, 30, 1}} {
		if counts := counted(each.peak)(each.length,
			each.along); counts != 0 {
			t.Errorf("%v counts for %g", each, counts)
		}
	}
}

// TestNoBreakersEdgeIsSmooth
//
//	tests: roughness, roughen
//	behaviour: water breaks sooner here than there, within its bounds, and evenly on the mean
//	anti-test of: TestARoughSquareMeetsItself
//	added: 2026-12-24
func TestNoBreakersEdgeIsSmooth(t *testing.T) {
	made := roughness(256, 128)
	var mean, square float64
	for _, one := range made {
		if math.Abs(float64(one)) > 1.5*ragged {
			t.Fatalf("one sample is off by %g spreads", one)
		}
		mean += float64(one) / float64(len(made))
		square += float64(one) * float64(one) / float64(len(made))
	}
	if math.Abs(mean) > 0.02 || !(math.Sqrt(square) > 0.3*ragged) {
		t.Errorf("it is %g on the mean and uneven by %g", mean,
			math.Sqrt(square))
	}
}

// TestARoughSquareMeetsItself
//
//	tests: roughness, roughen
//	behaviour: from its last sample to its first is no more of a step than between any others
//	anti-test of: TestNoBreakersEdgeIsSmooth
//	added: 2026-12-24
func TestARoughSquareMeetsItself(t *testing.T) {
	const wide = 256
	made := roughness(wide, 128)
	var within, over float64
	for row := range wide {
		for column := range wide {
			next := made[row*wide+(column+1)%wide]
			step := math.Abs(float64(next - made[row*wide+column]))
			if column == wide-1 {
				over = math.Max(over, step)
			} else {
				within = math.Max(within, step)
			}
		}
	}
	if over > within || over == 0 {
		t.Errorf("it steps by %g over its edge, and by %g at the most within",
			over, within)
	}
}
