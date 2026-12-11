//go:build draw && darwin

package fuelbed

import (
	"errors"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// TestAnotherGridRequestsAnotherSizeOfState
//
//	tests: newDevice
//	behaviour: a solver of 2 by 2 cells asks the session for two buffers of 8 words, not the 30 of a 3 by 5 grid
//	anti-test of: TestRetainedStateAllocationsMatchPackedCells
//	added: 2026-12-10
func TestAnotherGridRequestsAnotherSizeOfState(t *testing.T) {
	real := openFailureSession(t)
	session := &stateAllocationSession{Session: real.Session}
	s := quietBoundarySpec()
	s.Width, s.Depth = 2, 2
	s.Initial = make([]Cell, 4)
	device, err := newDevice(s, session)
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	if len(session.counts) != 2 || session.counts[0] != 8 || session.counts[1] != 8 {
		t.Fatalf("packed heat/fuel states requested %v words; want [8 8]", session.counts)
	}
}

// TestOneCellSolversRefuseATimeTheyCannotReach
//
//	tests: New, NewMetal
//	behaviour: a one-cell solver refuses a time below nought, moves nothing short of a tick, then completes one
//	anti-test of: TestOneCellSolversFinish
//	added: 2026-12-10
//
// The cell cools, so a tick that ran shows as 50 where the cell began at 100.
func TestOneCellSolversRefuseATimeTheyCannotReach(t *testing.T) {
	spec := quietBoundarySpec()
	spec.Cooling = .5
	bed, err := New(spec)
	if err != nil {
		t.Fatal(err)
	}
	refuseThenFinish(t, "CPU", bed)
	device, err := NewMetal(spec)
	if errors.Is(err, metal.ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer device.Close()
	refuseThenFinish(t, "Metal", device)
}

// refuseThenFinish holds a solver of the cooling one-cell spec to a refused
// time, a time short of a tick, and the tick itself.
func refuseThenFinish(t *testing.T, name string, solver Evolution) {
	t.Helper()
	if _, err := solver.At(-1); err == nil {
		t.Errorf("the %s solver answered a time below nought", name)
	}
	short, err := solver.At(.4)
	if err != nil || len(short) != 1 || short[0] != (Cell{Excess: 100}) {
		t.Errorf("the %s solver moved short of a tick: %v %v", name, short, err)
	}
	done, err := solver.At(.5)
	if err != nil || len(done) != 1 || done[0] != (Cell{Excess: 50}) {
		t.Errorf("the %s solver after a refusal: %v %v", name, done, err)
	}
}
