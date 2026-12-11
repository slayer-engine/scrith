package voxel

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/shapemock"
	"github.com/slayer-engine/scrith/scene/voxel/voxelmock"
)

// facedShape is a shape that also has faces: the two generated mocks, one
// for what a shape is and one for the faces a part made of them has.
type facedShape struct {
	*shapemock.MockShape
	*voxelmock.Mockfaced
}

// facedPart is a part of the unit box, with one face of the corners given.
func facedPart(t *testing.T, a, b, c maths.Vec) Part {
	t.Helper()
	ctrl := gomock.NewController(t)
	box := shapemock.NewMockShape(ctrl)
	box.EXPECT().Bounds().Return(unitBox()).AnyTimes()
	faces := voxelmock.NewMockfaced(ctrl)
	faces.EXPECT().FaceCount().Return(1).AnyTimes()
	faces.EXPECT().Corners(0).Return(a, b, c).AnyTimes()
	return Part{Shape: facedShape{box, faces}, At: maths.Local(), Colour: maths.Grey(1)}
}

// TestAFaceThatIsNotAFiniteTriangleRefusesTheCast
//
//	tests: Casting.Cast
//	behaviour: a part whose box is finite but whose face has a corner that is no number is refused, naming the face
//	added: 2026-12-10
func TestAFaceThatIsNotAFiniteTriangleRefusesTheCast(t *testing.T) {
	part := facedPart(t, maths.V(-1, -1, 0), maths.V(1, -1, 0),
		maths.V(0, math.NaN(), 0))
	if _, _, err := Cast([]Part{part}, 4); err == nil {
		t.Error("a cast of a face with a corner that is no number was made")
	}
}

// TestAFiniteFaceOfAPartIsCast
//
//	tests: Casting.Cast
//	behaviour: the same part with a finite face fills the voxels the face touches
//	anti-test of: TestAFaceThatIsNotAFiniteTriangleRefusesTheCast
//	added: 2026-12-10
func TestAFiniteFaceOfAPartIsCast(t *testing.T) {
	part := facedPart(t, maths.V(-1, -1, 0), maths.V(1, -1, 0), maths.V(0, 1, 0))
	g, _, err := Cast([]Part{part}, 4)
	if err != nil || !g.Uses(1) {
		t.Errorf("a cast of a finite face: %v", err)
	}
}
