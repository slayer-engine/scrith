package medium_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
	"github.com/slayer-engine/scrith/scene/medium/mediummock"
	"go.uber.org/mock/gomock"
)

// leakingMedium is a generated mock of a medium whose box is the unit cube
// and whose gas is everywhere, outside the box too.
func leakingMedium(t *testing.T) *mediummock.MockMedium {
	t.Helper()
	cube := maths.Box{Min: maths.V(nought, nought, nought),
		Max: maths.V(unity, unity, unity)}
	mock := mediummock.NewMockMedium(gomock.NewController(t))
	mock.EXPECT().Bounds().Return(cube).AnyTimes()
	mock.EXPECT().Density(gomock.Any()).Return(float64(unity)).AnyTimes()
	return mock
}

// TestTheOutsideCheckFindsAMediumThatLeaks
//
//	tests: package
//	behaviour: a medium with gas outside its box is found to leak, so the recorded check is not vacuous
//	anti-test of: TestEveryMediumIsZeroOutsideItsBounds
//	added: 2026-11-18
func TestTheOutsideCheckFindsAMediumThatLeaks(t *testing.T) {
	if _, found := medium.Leak(t, leakingMedium(t)); !found {
		t.Error("a medium with gas everywhere was not found to leak")
	}
}

// TestTheOutsideCheckPassesAMediumThatDoesNotLeak
//
//	tests: package
//	behaviour: a puff, which has no gas outside its box, is not found to leak, so the check is not blind
//	anti-test of: TestTheOutsideCheckFindsAMediumThatLeaks
//	added: 2026-12-10
//
// The check does not accuse every medium.
func TestTheOutsideCheckPassesAMediumThatDoesNotLeak(t *testing.T) {
	puff := medium.Puff{Radius: picked(t, "bounds-contract-puff-radius"),
		Thick: unity}
	if at, found := medium.Leak(t, puff); found {
		t.Errorf("a puff leaks at %v", at)
	}
}
