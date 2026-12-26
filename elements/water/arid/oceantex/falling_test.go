package oceantex

import (
	"math"
	"slices"
	"testing"
)

// fallenAt is a time at which a sea's falling is looked at, and fallenSeed the
// sea's seed.
const fallenAt, fallenSeed = 5.25, 3

// fallenBand is the band looked at: its waves are four to thirty-two metres
// long, and its square 512 metres a side.
const fallenBand = 1

// everyWave counts all of every wave.
func everyWave(_, _ float64) float64 { return 1 }

// fallingOf is the falling of the band looked at of a sea.
func fallingOf(t *testing.T, sea Sea,
	counts func(length, along float64) float64) *Falling {
	t.Helper()
	falling, err := NewFalling(sea, fallenSeed, fallenBand, counts)
	if err != nil {
		t.Fatal(err)
	}
	return falling
}

// fallsAt is how hard the surface falls at some times, each kept.
func fallsAt(falling *Falling, on float64, times ...float64) [][]float32 {
	made := make([][]float32, len(times))
	falling.Each(times, on, func(index int, falls []float32) {
		made[index] = slices.Clone(falls)
	})
	return made
}

// apartOf is how far one grid is from another, as a share of how strong that
// is, root mean squares both. A grid of nought is as strong as one.
func apartOf[Number float32 | float64](one []float32, other []Number) float64 {
	var apart, strong float64
	for at, value := range one {
		off := float64(value) - float64(other[at])
		apart += off * off
		strong += float64(other[at]) * float64(other[at])
	}
	if strong == 0 {
		strong = float64(len(one))
	}
	return math.Sqrt(apart / strong)
}

// TestTheSurfaceFallsAsItsHeightChanges
//
//	tests: NewFalling, Falling.Each, Falling.Extent, Falling.Samples
//	behaviour: it is how fast the height's own change turns down, over gravity, at each time asked
//	anti-test of: TestAWaveThatCountsForNothingDoesNotFall
//	added: 2026-12-24
func TestTheSurfaceFallsAsItsHeightChanges(t *testing.T) {
	sea := Sea{Wind: 8, Fetch: 100000, Toward: 0.4}
	falling := fallingOf(t, sea, everyWave)
	band, err := bandOf(sea, fallenSeed, fallenBand)
	if err != nil {
		t.Fatal(err)
	}
	if falling.Extent() != 512 || falling.Samples() != 1024 {
		t.Fatalf("a square of %g metres, %d samples a side", falling.Extent(),
			falling.Samples())
	}
	// an odd number of times, so that one goes through a transform alone
	times := []float64{fallenAt, fallenAt + 3, fallenAt + 7}
	const step = 0.02
	for index, got := range fallsAt(falling, 0, times...) {
		before, now, after := band.At(times[index]-step).Height,
			band.At(times[index]).Height, band.At(times[index]+step).Height
		want := make([]float64, len(now))
		for at := range want {
			want[at] = (2*now[at] - before[at] - after[at]) /
				(step * step * gravity)
		}
		if apart := apartOf(got, want); apart > 0.002 {
			t.Errorf("at %g s it is off by %.3g of itself", times[index],
				apart)
		}
	}
}

// TestAWaveThatCountsForNothingDoesNotFall
//
//	tests: NewFalling, Falling.Each, Falling.Spread, Falling.Often
//	behaviour: nor does a calm sea; and a band there is not, or no such sea, is refused
//	anti-test of: TestTheSurfaceFallsAsItsHeightChanges
//	added: 2026-12-24
func TestAWaveThatCountsForNothingDoesNotFall(t *testing.T) {
	still := func(_, _ float64) float64 { return 0 }
	for _, falling := range []*Falling{
		fallingOf(t, Sea{Wind: 8, Fetch: 100000}, still),
		fallingOf(t, Sea{Fetch: 100000}, everyWave)} {
		if falling.Spread() != 0 || falling.Often() != 0 {
			t.Errorf("it falls by %g as a rule, and %g times a second",
				falling.Spread(), falling.Often())
		}
		falls := fallsAt(falling, 0, fallenAt)[0]
		if apart := apartOf(falls, make([]float64, len(falls))); apart != 0 {
			t.Errorf("it falls by %g", apart)
		}
	}
	for _, band := range []int{-1, len(cascadeExtents)} {
		if _, err := NewFalling(Sea{Wind: 8, Fetch: 100000}, fallenSeed, band,
			everyWave); err == nil {
			t.Errorf("a sea has a band %d", band)
		}
	}
	if _, err := NewFalling(Sea{Wind: -1}, fallenSeed, 0,
		everyWave); err == nil {
		t.Error("a sea of no wind that could be falls")
	}
}

// sixteen counts only the one wave sixteen metres long that goes with a wind
// that blows east. A thirty-second of the way round, in time, it has gone a
// sample of its band.
func sixteen(length, along float64) float64 {
	if math.Abs(length-16) < 1e-6 && along > 0.999999 {
		return 1
	}
	return 0
}

// shifted is a square grid with every row moved so many samples along.
func shifted(grid []float32, wide, by int) []float32 {
	made := make([]float32, len(grid))
	for at := range made {
		row, column := at/wide, at%wide
		made[at] = grid[row*wide+wrapped(column-by, wide)]
	}
	return made
}

// TestAWaveGoesItsOwnWay
//
//	tests: NewFalling, Falling.Each
//	behaviour: one that goes with the wind goes on down it as far as its speed takes it
//	anti-test of: TestAWaveTakenFurtherOnLiesAhead
//	added: 2026-12-24
func TestAWaveGoesItsOwnWay(t *testing.T) {
	falling := fallingOf(t, Sea{Wind: 8, Fetch: 100000}, sixteen)
	round := 2 * math.Pi / math.Sqrt(gravity*2*math.Pi/16)
	falls := fallsAt(falling, 0, fallenAt, fallenAt+round/4)
	if apart := apartOf(falls[1], shifted(falls[0], 1024, 8)); apart > 1e-4 {
		t.Errorf("a quarter of the way round it is off by %.3g", apart)
	}
	if apart := apartOf(falls[1], falls[0]); apart < 1 {
		t.Errorf("it has gone %.3g of itself in a quarter of its time", apart)
	}
}

// TestAWaveTakenFurtherOnLiesAhead
//
//	tests: Falling.Each
//	behaviour: an eighth of a turn on, a wave lies an eighth of its length down its way
//	anti-test of: TestAWaveGoesItsOwnWay
//	added: 2026-12-24
func TestAWaveTakenFurtherOnLiesAhead(t *testing.T) {
	falling := fallingOf(t, Sea{Wind: 8, Fetch: 100000}, sixteen)
	now := fallsAt(falling, 0, fallenAt)[0]
	on := fallsAt(falling, math.Pi/4, fallenAt)[0]
	if apart := apartOf(on, shifted(now, 1024, 4)); apart > 1e-4 {
		t.Errorf("it is off by %.3g of itself", apart)
	}
}

// TestASeaFallsAsHardAndAsOftenAsItSays
//
//	tests: Falling.Spread, Falling.Often
//	behaviour: over a wide sea its root mean square is the spread, and it comes up as often as said
//	anti-test of: TestAWaveThatCountsForHalfFallsHalfAsHard
//	added: 2026-12-24
func TestASeaFallsAsHardAndAsOftenAsItSays(t *testing.T) {
	falling := fallingOf(t, Sea{Wind: 8, Fetch: 100000}, everyWave)
	const step = 0.05
	falls := fallsAt(falling, 0, fallenAt, fallenAt+step)
	var square, through, high float64
	for at, now := range falls[0] {
		one, other := float64(now), float64(falls[1][at])
		square += one * one
		if one < 0 && other >= 0 {
			through++
		}
		if two := 2 * falling.Spread(); one < two && other >= two {
			high++
		}
	}
	places := float64(len(falls[0]))
	for _, each := range []struct {
		name      string
		got, want float64
	}{{"hard", math.Sqrt(square / places), falling.Spread()},
		{"often through nought", through / places / step, falling.Often()},
		{"often through two spreads", high / places / step,
			falling.Often() * math.Exp(-2)}} {
		if math.Abs(each.got/each.want-1) > 0.06 {
			t.Errorf("as %s as %.4g, not %.4g", each.name, each.got, each.want)
		}
	}
}

// TestAWaveThatCountsForHalfFallsHalfAsHard
//
//	tests: NewFalling, Falling.Spread, Falling.Often
//	behaviour: where all count for half it falls half as hard, just as often, everywhere
//	anti-test of: TestASeaFallsAsHardAndAsOftenAsItSays
//	added: 2026-12-24
func TestAWaveThatCountsForHalfFallsHalfAsHard(t *testing.T) {
	sea := Sea{Wind: 8, Fetch: 100000}
	whole := fallingOf(t, sea, everyWave)
	half := fallingOf(t, sea, func(_, _ float64) float64 { return 0.5 })
	if math.Abs(half.Spread()/whole.Spread()-0.5) > 1e-12 ||
		math.Abs(half.Often()/whole.Often()-1) > 1e-12 {
		t.Errorf("it falls by %g %g times a second, and whole by %g %g times",
			half.Spread(), half.Often(), whole.Spread(), whole.Often())
	}
	falls := fallsAt(half, 0, fallenAt)[0]
	for at := range falls {
		falls[at] *= 2
	}
	if apart := apartOf(falls,
		fallsAt(whole, 0, fallenAt)[0]); apart > 1e-6 {
		t.Errorf("twice it is off by %.3g of the whole", apart)
	}
}
