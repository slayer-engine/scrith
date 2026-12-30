// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp_test

import (
	"context"
	"testing"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/shape/warp/mocks"
	"go.uber.org/mock/gomock"
)

// TestAPartThatIsNowhereInsideOverlapsNothing
//
//	tests: SeamOverlapCriterion
//	behaviour: a part whose distance is level and above nought is walked at and reported clear
//	anti-test of: TestAnOverlapSaysHowThickItIsAndHowFarToMove
//	added: 2026-12-28
//
//	ft:id=warp.seam.level_distance_is_clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPartThatIsNowhereInsideOverlapsNothing(t *testing.T) {
	t.Parallel()
	ctrl := gomock.NewController(t)
	level := mocks.NewMockSolid(ctrl)
	level.EXPECT().Bounds().Return(maths.Box{Min: maths.V(-0.1, -0.1, -0.1),
		Max: maths.V(0.1, 0.1, 0.1)}).AnyTimes()
	level.EXPECT().Distance(gomock.Any()).Return(0.001).AnyTimes()
	here, err := warp.IdentityMate("here")
	if err != nil {
		t.Fatal(err)
	}
	group, err := warp.NewSolidGroup(warp.SolidGroupSpec{Name: "g", Parts: []warp.PartSpec{
		{Name: "a", Mate: here, Solid: mockSphereSolid(ctrl, maths.V(0, 0, 0), 0.1)},
		{Name: "b", Mate: here, Solid: level}}})
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := warp.SeamOverlapCriterion(0, assess.SeverityViolation)
	if err != nil {
		t.Fatal(err)
	}
	if found, err := criterion.Assess(context.Background(), group.Subject()); err != nil ||
		len(found) != 0 {
		t.Fatalf("findings %v, error %v", found, err)
	}
}
