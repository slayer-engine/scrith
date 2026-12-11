package film_test

import (
	"testing"

	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/trace/extant"
)

// TestCarriedLampKeepsIndependentStateAndNativeEmitter
//
//	tests: Carry, Carried
//	behaviour: a carried lamp keeps its own copy of its emitter, gives it back, and lights as it does
//	added: 2026-12-06
//
// It gives back the emitter it wraps, and lights as that emitter does.
func TestCarriedLampKeepsIndependentStateAndNativeEmitter(t *testing.T) {
	kind := extant.Voxel
	name := "oil"
	spot := film.Spot{At: maths.Up, Aim: maths.Up.Neg(), Cone: .8, Soft: .2, Strength: maths.Grey(4)}
	lamp := film.Carry(spot, film.Carries{Hand: &name, Extant: &kind, Reach: film.ReachBounced, Stack: extant.StackReplace})
	name = "ink"
	kind = extant.Sextants
	base, c, ok := film.Carried(lamp)
	if !ok || base != spot || *c.Hand != "oil" || *c.Extant != extant.Voxel || c.Stack != extant.StackReplace || c.Reach != film.ReachBounced {
		t.Fatalf("carrier data %+v", c)
	}
	*c.Hand = "changed"
	_, again, _ := film.Carried(lamp)
	if *again.Hand != "oil" {
		t.Fatal("carried hand aliased returned value")
	}
	p := maths.V(.5, 0, 0)
	w, d, l := lamp.Light(p, maths.Up)
	want, far, light := spot.Light(p, maths.Up)
	if w != want || d != far || l != light {
		t.Fatal("emission changed")
	}
}
