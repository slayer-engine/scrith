package thing

import (
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/shape/shapemock"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing/mocks"
)

// motionMock is a generated mock Motion that places a subspace by the
// function of the time it is asked at.
func motionMock(t *testing.T,
	place func(time.Duration) maths.Subspace) Motion {
	t.Helper()
	motion := mocks.NewMockMotion(gomock.NewController(t))
	motion.EXPECT().At(gomock.Any()).DoAndReturn(place).AnyTimes()
	return motion
}

// paintedBy is a generated mock Texture that gives the light the function
// makes of the point it is asked at.
func paintedBy(t *testing.T,
	paint func(maths.Vec) maths.Light) texture.Texture {
	t.Helper()
	painted := mocks.NewMockTexture(gomock.NewController(t))
	painted.EXPECT().At(gomock.Any()).DoAndReturn(paint).AnyTimes()
	return painted
}

// unaccountedShape is a generated mock Shape that is none of the shapes
// Storage knows how to count: a box of no size, and always on the surface.
func unaccountedShape(t *testing.T) shape.Shape {
	t.Helper()
	origin := maths.V(nought, nought, nought)
	unknown := shapemock.NewMockShape(gomock.NewController(t))
	unknown.EXPECT().Bounds().Return(maths.NewBox(origin, origin)).AnyTimes()
	unknown.EXPECT().Distance(gomock.Any()).Return(float64(nought)).AnyTimes()
	return unknown
}
