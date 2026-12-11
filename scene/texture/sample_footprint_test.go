package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/texture/mocks"
	"go.uber.org/mock/gomock"
)

// awareAlone and awareWithin are what a mock footprinted texture paints
// when it is asked by itself and when it is told the pixel's footprint, so
// a test can see which it was asked.
var awareAlone, awareWithin = maths.Grey(0.25), maths.Grey(0.75)

// TestSampleUsesTheFootprintOnlyWhenThereIsOne
//
//	tests: Sample
//	behaviour: a footprinted texture is asked by its footprint when over zero, by the point alone otherwise
//	anti-test of: TestSampleOfAPlainTextureIgnoresTheFootprint
//	added: 2026-11-01
//
// Sample asks a footprinted texture by footprint only when the footprint is
// more than zero: zero is a lone ray, and a footprint below zero is none
// either. The mock fails the test if it is asked the other way.
func TestSampleUsesTheFootprintOnlyWhenThereIsOne(t *testing.T) {
	p := maths.V(1, 2, 3)
	for _, c := range []struct {
		footprint float64
		want      maths.Light
	}{
		{0.5, awareWithin},
		{1, awareWithin},
		{3, awareWithin},
		{0, awareAlone},
		{-0.5, awareAlone},
	} {
		aware := mocks.NewMockFootprinted(gomock.NewController(t))
		if c.footprint > 0 {
			aware.EXPECT().Within(p, c.footprint).Return(awareWithin).Times(1)
		} else {
			aware.EXPECT().At(p).Return(awareAlone).Times(1)
		}
		if got := Sample(aware, p, c.footprint); got != c.want {
			t.Errorf("a footprint of %v gave %v, want %v", c.footprint, got, c.want)
		}
	}
}

// TestSampleOfAPlainTextureIgnoresTheFootprint
//
//	tests: Sample
//	behaviour: a texture that cannot paint by footprint is painted as it always is, whatever the footprint
//	anti-test of: TestSampleUsesTheFootprintOnlyWhenThereIsOne
//	added: 2026-11-01
func TestSampleOfAPlainTextureIgnoresTheFootprint(t *testing.T) {
	c := Checker(1, a, b)
	p := maths.V(1, 0, 0)
	for _, footprint := range []float64{-1, 0, 0.5, 4} {
		if got := Sample(c, p, footprint); got != c.At(p) {
			t.Errorf("a footprint of %v moved a plain texture: %v", footprint, got)
		}
	}
}
