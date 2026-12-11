package sky

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

var g = Gradient{Horizon: maths.Grey(0.9), Zenith: maths.RGB(0.3, 0.5, 0.9),
	Ground: maths.Grey(0.2)}

// TestGradient
//
//	tests: Gradient.Light
//	behaviour: level is the horizon, straight up the zenith, and below the horizon the ground
//	added: 2026-11-01
func TestGradient(t *testing.T) {
	if got := g.Light(maths.V(1, 0, 0)); got != g.Horizon {
		t.Errorf("level is %v", got)
	}
	if got := g.Light(maths.V(0, 5, 0)); got != g.Zenith {
		t.Errorf("up is %v", got)
	}
	if got := g.Light(maths.V(0, -1, 1)); got != g.Ground {
		t.Errorf("down is %v", got)
	}
}

// TestUpCanMove
//
//	tests: Gradient.Light
//	behaviour: with up turned to x, the zenith's colour is along x
//	added: 2026-11-01
//
// Up can be anywhere: a sky tipped on its side is the zenith's colour
// along the new up.
func TestUpCanMove(t *testing.T) {
	tipped := g
	tipped.Up = maths.V(1, 0, 0)
	if got := tipped.Light(maths.V(3, 0, 0)); got != g.Zenith {
		t.Errorf("along the new up it is %v", got)
	}
}
