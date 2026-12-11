//go:build draw && darwin

package weather

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// TestAStillStreamStepsAsLongAsAllowed
//
//	tests: device.stepFor
//	behaviour: a device that has found no stream, so no wind, takes the longest step
//	added: 2026-12-10
func TestAStillStreamStepsAsLongAsAllowed(t *testing.T) {
	made := stirred(t)
	on, err := made.onDevice()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer on.session.Close()
	if got := on.stepFor(made); got != longest {
		t.Errorf("step %g with no wind, longest %g", got, longest)
	}
}

// TestAStirredStreamStepsShorter
//
//	tests: device.stepFor
//	behaviour: once the device has found the stream of stirred weather, the step is under the longest
//	anti-test of: TestAStillStreamStepsAsLongAsAllowed
//	added: 2026-12-10
func TestAStirredStreamStepsShorter(t *testing.T) {
	made := stirred(t)
	on, err := made.onDevice()
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer on.session.Close()
	on.load(made)
	if err := on.stepOn(made, made.stepFor()); err != nil {
		t.Fatal(err)
	}
	if got := on.stepFor(made); !(got > 0 && got < longest) {
		t.Errorf("step %g in wind, longest %g", got, longest)
	}
}
