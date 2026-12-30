// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp_test

import (
	"context"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape/warp"
)

// armInFoot is what is found of the lamp's arm, a pipe with a wall of 1.5 mm, 48 mm deep in its
// brass foot: with a socket there for it, or without one.
func armInFoot(t *testing.T, socketed bool, limit float64) []assess.Finding {
	t.Helper()
	line, err := armLine()
	if err != nil {
		t.Fatal(err)
	}
	arm, err := armPipe(line)
	if err != nil {
		t.Fatal(err)
	}
	melted, err := foot()
	if err != nil {
		t.Fatal(err)
	}
	socket, err := warp.NewMateFrame("socket", maths.V(0, 0.012, 0), maths.ZAxis, maths.YAxis, 0)
	if err != nil {
		t.Fatal(err)
	}
	var stand warp.Solid = melted
	if socketed {
		if stand, err = bored(stand, socket.Origin, maths.V(0, 0.10, 0), 0.0065, "socket"); err != nil {
			t.Fatal(err)
		}
	}
	table, err := warp.IdentityMate("table")
	if err != nil {
		t.Fatal(err)
	}
	lamp, err := warp.NewSolidGroup(warp.SolidGroupSpec{Name: "lamp", Parts: []warp.PartSpec{
		{Name: "foot", Mate: table, Solid: stand}, {Name: "arm", Mate: socket, Solid: arm}}})
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := warp.SeamOverlapCriterion(limit, assess.SeverityViolation)
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), lamp.Subject())
	if err != nil {
		t.Fatal(err)
	}
	return found
}

// TestALampsArmSunkInBrassIsFoundHoweverThinItsWall
//
//	tests: SeamOverlapCriterion
//	behaviour: a pipe 48 mm deep in brass is found at a limit its wall of 1.5 mm would pass
//	added: 2026-12-28
//
//	ft:id=warp.seam.lamp_arm_in_brass
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampsArmSunkInBrassIsFoundHoweverThinItsWall(t *testing.T) {
	t.Parallel()
	for _, limit := range []float64{0.0001, 0.0014, 0.0016, 0.01} {
		found := armInFoot(t, false, limit)
		if len(found) != 1 {
			t.Fatalf("at a limit of %g mm: %d findings, want 1", limit*1000, len(found))
		}
		// Out through the side of the neck it is 38 mm.
		if held := found[0].Measurement; held.Quantity != "move-to-clear" ||
			math.Abs(held.Measured-0.038) > 0.001 || held.Limit != limit {
			t.Errorf("at a limit of %g mm it is held to %+v", limit*1000, held)
		}
		if !strings.HasSuffix(found[0].Message,
			`: "arm" has all 1.50 mm of its thickness inside "foot"`) {
			t.Errorf("at a limit of %g mm it is told: %s", limit*1000, found[0].Message)
		}
	}
}

// TestALampsArmInItsSocketIsNotFound
//
//	tests: SeamOverlapCriterion
//	behaviour: the same pipe, as deep in a socket half a millimetre wider, is clear at any limit
//	anti-test of: TestALampsArmSunkInBrassIsFoundHoweverThinItsWall
//	added: 2026-12-28
//
//	ft:id=warp.seam.lamp_arm_in_socket
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestALampsArmInItsSocketIsNotFound(t *testing.T) {
	t.Parallel()
	for _, limit := range []float64{0, 0.0001, 0.0016} {
		if found := armInFoot(t, true, limit); len(found) != 0 {
			t.Errorf("at a limit of %g mm: %s", limit*1000, found[0].Message)
		}
	}
}
