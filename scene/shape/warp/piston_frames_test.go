// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestCrankFramesLieOnTheBlocksOutsideFaces
//
//	tests: NewRadialBlock, NewPolygonOpposedBlock, PistonBlock.Frames
//	behaviour: each crank's front and rear frame is on the block's surface, on the crank's line
//	added: 2026-12-28
//
//	ft:id=warp.piston.crank_frames_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestCrankFramesLieOnTheBlocksOutsideFaces(t *testing.T) {
	t.Parallel()
	radial, err := NewRadialBlock(2, 5, 0.1, 0.08, 0.08, 0.14, 0.2, 0.006)
	if err != nil {
		t.Fatal(err)
	}
	deltic, err := NewPolygonOpposedBlock(3, 4, 0.3, 0.08, 0.08, 0.14, 0.1, 0.006)
	if err != nil {
		t.Fatal(err)
	}
	for _, block := range []*PistonBlock{radial, deltic} {
		frames := block.Frames()
		for _, crank := range block.Spec().Cranks {
			for end, outward := range map[string]float64{"front": -1, "rear": 1} {
				name := "crank-" + crank.Name + "-" + end
				at := frames[name].Out(maths.Vec{})
				if at.X != crank.Origin[0] || at.Y != crank.Origin[1] {
					t.Errorf("%s at %v is off its crank's line", name, at)
				}
				if d := block.Distance(at); math.Abs(d) > 1e-12 {
					t.Errorf("%s at %v is %+.1f mm from the surface", name, at, d*1000)
				}
				beyond := at.Add(maths.V(0, 0, outward*0.001))
				if d := block.Distance(beyond); !(d > 0) {
					t.Errorf("%s: 1 mm further out is not outside, %g", name, d)
				}
			}
		}
	}
}
