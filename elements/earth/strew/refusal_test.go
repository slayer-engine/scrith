// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package strew

import (
	"errors"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestARefusedStrewIsToldTheOneThingItLacks
//
//	tests: Lay, Strew.refusal
//	behaviour: a strew short of one thing is told which one, what it is and what it should be
//	added: 2026-12-28
//
//	ft:id=earth.strew.refusal_names_the_one
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestARefusedStrewIsToldTheOneThingItLacks(t *testing.T) {
	t.Parallel()
	shapes := stoneShapes(t)
	for says, spoil := range map[string]func(*Strew){
		"Density is 0, and should be above nought":   func(s *Strew) { s.Density = 0 },
		"Smallest is 0, and should be above nought":  func(s *Strew) { s.Smallest = 0 },
		"and should be longer than Smallest":         func(s *Strew) { s.Largest = s.Smallest },
		"Power is -1, and should be above nought":    func(s *Strew) { s.Power = -1 },
		"Flat is 2, and should be from nought to 1":  func(s *Strew) { s.Flat = 2 },
		"and should be above SteepFrom":              func(s *Strew) { s.SteepUntil = s.SteepFrom },
		"Uphill is 0, and should be above nought":    func(s *Strew) { s.Uphill = 0 },
		"Reach is 0, and should be above nought":     func(s *Strew) { s.Reach = 0 },
		"SinkLeast is -1, and should be from nought": func(s *Strew) { s.SinkLeast = -1 },
		"SinkMost is 3, and should be from nought":   func(s *Strew) { s.SinkMost = 3 },
		"Colours is 0, and should be 1 or more":      func(s *Strew) { s.Colours = 0 },
	} {
		made := testStrew()
		spoil(&made)
		_, err := Lay(made, shapes, plane(t, 0), maths.Vec{})
		if !errors.Is(err, ErrStrew) || !strings.Contains(err.Error(), says) {
			t.Errorf("refused as %v, not saying %q", err, says)
		}
		if err != nil && strings.Contains(err.Error(), "walls of two corners") {
			t.Errorf("still lists everything: %v", err)
		}
	}
	_, err := Lay(testStrew(), nil, plane(t, 0), maths.Vec{})
	if !errors.Is(err, ErrStrew) || !strings.Contains(err.Error(),
		"there are 0 shapes, and should be 1 or more") {
		t.Errorf("with no shapes: %v", err)
	}
}
