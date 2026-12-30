// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// bladedWheel is a ten bladed wheel with its blades swept back.
func bladedWheel(t testing.TB) *Impeller {
	t.Helper()
	wheel, err := NewImpeller(ImpellerSpec{HubRadius: 0.018, TipRadius: 0.048,
		AxialWidth: 0.028, BladeCount: 10, BladeThickness: 0.0025, SweepAngle: 0.55})
	if err != nil {
		t.Fatal(err)
	}
	return wheel
}

// TestImpellerBladesHaveAnInside
//
//	tests: Impeller.Distance, Impeller.Surface
//	behaviour: a ring through the blades is inside them for about their share of it, and no more
//	added: 2026-12-28
//
//	ft:id=warp.impeller.blades_have_an_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestImpellerBladesHaveAnInside(t *testing.T) {
	t.Parallel()
	wheel := bladedWheel(t)
	const places, radius = 2000, 0.035
	inside := 0
	for i := range places {
		sin, cos := math.Sincos(2 * math.Pi * float64(i) / places)
		at := maths.V(radius*cos, radius*sin, -0.005)
		if wheel.Distance(at) < 0 {
			inside++
			if got := wheel.Surface(at).Feature; got != FeatureBlade {
				t.Fatalf("inside at %v is %q, not a blade", at, got)
			}
		}
	}
	spec := wheel.Spec()
	want := float64(spec.BladeCount) * spec.BladeThickness / (2 * math.Pi * radius)
	if share := float64(inside) / places; math.Abs(share-want) > 0.01 {
		t.Fatalf("%d of %d places are inside a blade, want a share near %.3f", inside, places, want)
	}
}
