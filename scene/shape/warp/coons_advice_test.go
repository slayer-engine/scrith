// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// domed is a shell over a patch that bulges, so it has a thickest it can be.
func domed(t testing.TB, thickness float64, direction ShellDirection) (*CoonsShell, error) {
	t.Helper()
	arch := func(a, b maths.Vec) *Curve {
		run := b.Sub(a)
		return lineThrough(t, maths.ZAxis,
			Knot{Point: a, Tangent: run.Add(maths.V(0, 0.8, 0))},
			Knot{Point: b, Tangent: run.Add(maths.V(0, -0.8, 0))})
	}
	line := func(a, b maths.Vec) *Curve {
		return lineThrough(t, maths.Up,
			Knot{Point: a, Tangent: b.Sub(a)}, Knot{Point: b, Tangent: b.Sub(a)})
	}
	return NewCoonsShell(CoonsShellSpec{
		South:     arch(maths.V(0, 0, 0), maths.V(1, 0, 0)),
		North:     arch(maths.V(0, 0, 1), maths.V(1, 0, 1)),
		West:      line(maths.V(0, 0, 0), maths.V(0, 0, 1)),
		East:      line(maths.V(1, 0, 0), maths.V(1, 0, 1)),
		Thickness: thickness,
		Direction: direction,
	})
}

// TestTheThicknessACoonsShellAsksForIsTaken
//
//	tests: NewCoonsShell
//	behaviour: the thickness its refusal names is accepted, and a hundredth more is refused
//	added: 2026-12-28
//
//	ft:id=warp.coons.refusal_names_a_thickness_that_works
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheThicknessACoonsShellAsksForIsTaken(t *testing.T) {
	t.Parallel()
	for _, direction := range []ShellDirection{ShellCentered, ShellInward, ShellOutward} {
		_, err := domed(t, 5, direction)
		if !errors.Is(err, ErrInvalidShell) {
			t.Fatalf("direction %d: a 5 m shell gave %v", direction, err)
		}
		_, after, found := strings.Cut(err.Error(), "thickness to ")
		number, _, ended := strings.Cut(after, "m or less")
		named, parsed := strconv.ParseFloat(number, 64)
		if !found || !ended || parsed != nil {
			t.Fatalf("direction %d: no thickness in %q", direction, err)
		}
		if _, err := domed(t, named, direction); err != nil {
			t.Errorf("direction %d: the %g m it asked for is refused: %v", direction, named, err)
		}
		if _, err := domed(t, named*1.01, direction); !errors.Is(err, ErrInvalidShell) {
			t.Errorf("direction %d: %g m is more than it asked and gave %v", direction,
				named*1.01, err)
		}
	}
}
