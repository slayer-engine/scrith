package oceantex

import (
	"math"
	"testing"
)

// glanced is a sea to glance at, its seed, a time it is glanced at, and how
// many places it is looked at, so many metres apart.
var glanced = Sea{Wind: 8, Fetch: 100000}

const glancedSeed, glancedAt, glancedPlaces, glancedStep = 3, 5.25, 400, 7.3

// carriedHeight is how high some crested bands stand at a place, each after the
// first read where the longer ones' water came from.
func carriedHeight(bands []*Field, x, y float64) (height float64) {
	for _, band := range bands {
		half := band.Extent / 2
		height += band.Smooth(band.Height, half+x, half+y)
		x, y = x-band.Smooth(band.PushX, half+x, half+y),
			y-band.Smooth(band.PushY, half+x, half+y)
	}
	return height
}

// glancedApart is how far a glance at the sea at some seconds is from what
// WaveCascades has at glancedAt, its water carried, as a share of how high the
// waves are: root mean squares over the places, both. It is told, too, how far
// the one lies over the other on the mean, in metres.
func glancedApart(t *testing.T, seconds float64) (apart, over float64) {
	t.Helper()
	cascades, err := WaveCascades(glanced, glancedAt, glancedSeed)
	if err != nil {
		t.Fatal(err)
	}
	var whole []*Field
	for _, cascade := range cascades[:len(cascades)-1] {
		whole = append(whole, cascade.Field.Crested())
	}
	glance, err := NewGlance(glanced, glancedSeed)
	if err != nil {
		t.Fatal(err)
	}
	stands := glance.At(seconds)
	var high float64
	for place := range glancedPlaces {
		x, y := float64(place)*glancedStep, float64(place%7)*glancedStep
		want := carriedHeight(whole, x, y)
		off := stands.Height(x, y) - want
		apart += off * off
		over += off / glancedPlaces
		high += want * want
	}
	return math.Sqrt(apart / high), over
}

// TestAGlanceSeesTheSeaThatIsThere
//
//	tests: NewGlance, Glance.At, Standing.Height, patch.middle, patch.standing
//	behaviour: its surface stands where the whole sea's does at the same time, and as high on the mean
//	anti-test of: TestAGlanceAtAnotherTimeSeesAnotherSea
//	added: 2026-12-23
func TestAGlanceSeesTheSeaThatIsThere(t *testing.T) {
	apart, over := glancedApart(t, glancedAt)
	if !(apart < 0.04) || math.Abs(over) > 0.006 {
		t.Errorf("a glance is off by %.3g of the waves' own height, and "+
			"%.4f metres over them", apart, over)
	}
}

// TestAGlanceAtAnotherTimeSeesAnotherSea
//
//	tests: NewGlance, Glance.At
//	behaviour: two seconds before is another surface; no such sea is refused
//	anti-test of: TestAGlanceSeesTheSeaThatIsThere
//	added: 2026-12-23
func TestAGlanceAtAnotherTimeSeesAnotherSea(t *testing.T) {
	if apart, _ := glancedApart(t, glancedAt-2); !(apart > 0.5) {
		t.Errorf("two seconds move the sea by %.3g of its height", apart)
	}
	if _, err := NewGlance(Sea{Wind: -1}, glancedSeed); err == nil {
		t.Error("a glance at a sea of no wind that could be")
	}
}
