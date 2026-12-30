// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package warp

import (
	"context"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestAnEnvelopeFindingSaysItIsViolated
//
//	tests: EnvelopeCriterion
//	behaviour: a part past its envelope by less than the margin has a measurement that is violated
//	added: 2026-12-28
//
//	ft:id=warp.envelope.finding_agrees_with_itself
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnEnvelopeFindingSaysItIsViolated(t *testing.T) {
	t.Parallel()
	ball, err := FromShape(shape.Sphere{Radius: 0.1}, "ball")
	if err != nil {
		t.Fatal(err)
	}
	here, err := IdentityMate("here")
	if err != nil {
		t.Fatal(err)
	}
	// 20 mm proud of the host, with 15 mm allowed: 5 mm too far.
	there, err := NewMateFrame("there", maths.V(0.02, 0, 0), maths.ZAxis, maths.Up, 0)
	if err != nil {
		t.Fatal(err)
	}
	group, err := NewSolidGroup(SolidGroupSpec{Name: "g", Parts: []PartSpec{
		{Name: "host", Mate: here, Solid: ball}, {Name: "child", Mate: there, Solid: ball}}})
	if err != nil {
		t.Fatal(err)
	}
	criterion, err := EnvelopeCriterion("host", "child", 0.015)
	if err != nil {
		t.Fatal(err)
	}
	found, err := criterion.Assess(context.Background(), group.Subject())
	if err != nil || len(found) != 1 {
		t.Fatalf("findings %v, error %v", found, err)
	}
	got := found[0]
	if got.Severity != assess.SeverityViolation || !got.Measurement.Violated() {
		t.Errorf("a %v finding whose measurement %+v is not violated", got.Severity, got.Measurement)
	}
	if over := got.Measurement.Measured - got.Measurement.Limit; math.Abs(over-0.005) > 1e-12 {
		t.Errorf("the measurement is %g past its limit, want 0.005", over)
	}
}
