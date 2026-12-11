package footprint_test

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

// TestADisplacementFarBeyondTheBoxIsLimitedNotRefused
//
//	tests: Perspective.Assess
//	behaviour: a displacement of 1e290 metres is visible and limited at the largest pixel bound, not an error
//	anti-test of: TestAModestDisplacementIsNotLimited
//	added: 2026-12-10
func TestADisplacementFarBeyondTheBoxIsLimitedNotRefused(t *testing.T) {
	view := checkedView(t, readPinhole(t), 1, maths.Local())
	got, err := view.Assess(pointBox(maths.V(0, 0, -100)), measure.Metres(1e290))
	if err != nil || !got.Visible || !got.Limited || got.Pixels != math.MaxFloat64 {
		t.Errorf("1e290 metres gave %v, %v", got, err)
	}
}
