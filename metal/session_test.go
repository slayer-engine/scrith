//go:build draw && darwin

package metal

import (
	"errors"
	"testing"
)

// two kernels, one adding a buffer into another, one doubling it, in
// one batch, in order
const twoSteps = `
#include <metal_stdlib>
using namespace metal;
kernel void add(device float *into [[buffer(0)]],
                device const float *from [[buffer(1)]],
                uint at [[thread_position_in_grid]]) {
	into[at] += from[at];
}
kernel void twice(device float *into [[buffer(0)]],
                  uint at [[thread_position_in_grid]]) {
	into[at] *= 2;
}
kernel void rowsum(device float *into [[buffer(0)]],
                   device const float *from [[buffer(1)]],
                   uint row [[threadgroup_position_in_grid]],
                   uint at [[thread_position_in_threadgroup]],
                   uint wide [[threads_per_threadgroup]]) {
	threadgroup float held[64];
	held[at] = from[row * wide + at];
	threadgroup_barrier(mem_flags::mem_threadgroup);
	if (at == 0) {
		float sum = 0;
		for (uint k = 0; k < wide; k++) { sum += held[k]; }
		into[row] = sum;
	}
}
`

// session opens the test's session, or skips with no gpu.
func session(t *testing.T) *Session {
	t.Helper()
	made, err := OpenSession(twoSteps, "add", "twice", "rowsum")
	if errors.Is(err, ErrNoDevice) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(made.Close)
	return made
}

// TestASessionKeepsItsBuffersAcrossBatches
//
//	tests: Session.Dispatch, Session.Commit, Session.Buffer
//	behaviour: dispatches run in order; a buffer keeps what the last batch left and what Go wrote between
//	added: 2026-11-01
func TestASessionKeepsItsBuffersAcrossBatches(t *testing.T) {
	made := session(t)
	into, err := made.Buffer(8)
	if err != nil {
		t.Fatal(err)
	}
	from, err := made.Buffer(8)
	if err != nil {
		t.Fatal(err)
	}
	for k := range from.Numbers() {
		from.Numbers()[k] = float32(k)
	}
	for range 2 {
		if err := made.Dispatch("add", 8, 1, nil, into, from); err != nil {
			t.Fatal(err)
		}
		if err := made.Dispatch("twice", 8, 1, nil, into); err != nil {
			t.Fatal(err)
		}
		if err := made.Commit(); err != nil {
			t.Fatal(err)
		}
	}
	for k, got := range into.Numbers() {
		if want := float32(6 * k); got != want {
			t.Errorf("number %d: %g, want %g", k, got, want)
		}
	}
}

// TestAGroupIsARow
//
//	tests: Session.Grouped
//	behaviour: a grouped dispatch makes each group a row of threads sharing memory, so each row sums to its width
//	added: 2026-11-01
func TestAGroupIsARow(t *testing.T) {
	made := session(t)
	into, _ := made.Buffer(3)
	from, _ := made.Buffer(3 * 16)
	for k := range from.Numbers() {
		from.Numbers()[k] = 1
	}
	if err := made.Grouped("rowsum", 16, 3, nil, into, from); err != nil {
		t.Fatal(err)
	}
	if err := made.Commit(); err != nil {
		t.Fatal(err)
	}
	for row, got := range into.Numbers() {
		if got != 16 {
			t.Errorf("row %d sums to %g, want 16", row, got)
		}
	}
}

// TestAnUnknownKernelIsRefused
//
//	tests: Session.Dispatch
//	behaviour: a kernel the source does not hold is refused at the dispatch
//	anti-test of: TestASessionKeepsItsBuffersAcrossBatches
//	added: 2026-11-01
func TestAnUnknownKernelIsRefused(t *testing.T) {
	made := session(t)
	if err := made.Dispatch("none", 1, 1, nil); err == nil {
		t.Error("a kernel that is not there was dispatched")
	}
}

// TestAnUnknownKernelIsRefusedWhenGrouped
//
//	tests: Session.Grouped
//	behaviour: a missing kernel is refused at a grouped dispatch, where a kernel the source holds is dispatched
//	anti-test of: TestAGroupIsARow
//	added: 2026-12-10
func TestAnUnknownKernelIsRefusedWhenGrouped(t *testing.T) {
	made := session(t)
	into, _ := made.Buffer(1)
	from, _ := made.Buffer(16)
	if err := made.Grouped("none", 16, 1, nil, into, from); err == nil {
		t.Error("a kernel that is not there was dispatched in groups")
	}
	if err := made.Grouped("rowsum", 16, 1, nil, into, from); err != nil {
		t.Errorf("a kernel that is there was refused in groups: %v", err)
	}
}

// TestSessionReusesBindings
//
//	tests: Session.Dispatch, Session.Commit
//	behaviour: a repeated dispatch keeps both buffers and a changed input replaces only its slot
//	added: 2026-12-26
func TestSessionReusesBindings(t *testing.T) {
	s := session(t)
	a, b := bindingPair(t, s)
	c, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	c.Numbers()[0] = 4
	for _, from := range []Buffer{b, b, c} {
		if err := s.Dispatch("add", 1, 1, nil, a, from); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := a.Numbers()[0]; got != 8 {
		t.Fatalf("got %g, want 8", got)
	}
}

// bindingPair starts the accumulator at zero and its input at two.
func bindingPair(t *testing.T, s *Session) (Buffer, Buffer) {
	t.Helper()
	a, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	b.Numbers()[0] = 2
	return a, b
}

// TestSessionRestoresBufferAfterParameters
//
//	tests: Session.Dispatch, Session.Commit
//	behaviour: inline parameters displace a buffer even if the next call uses the same buffer again
//	anti-test of: TestSessionReusesBindings
//	added: 2026-12-26
func TestSessionRestoresBufferAfterParameters(t *testing.T) {
	s := session(t)
	a, b := bindingPair(t, s)
	for _, from := range [][]Buffer{{a, b}, {a}, {a, b}} {
		var params []byte
		if len(from) == 1 {
			params = []byte{0, 0, 128, 63} // float32(1)
		}
		if err := s.Dispatch("add", 1, 1, params, from...); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := a.Numbers()[0]; got != 5 {
		t.Fatalf("got %g, want 5", got)
	}
}
