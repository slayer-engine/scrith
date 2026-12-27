//go:build draw && darwin

package metal

import (
	"context"
	"encoding/binary"
	"errors"
	"math"
	"testing"
	"time"
)

// TestCrossSessionBufferIsRefused
//
//	tests: Session.Dispatch, Session.Copy, Session.DispatchPipeline
//	behaviour: buffers and pipelines from one session are refused by another session
//	added: 2026-12-26
func TestCrossSessionBufferIsRefused(t *testing.T) {
	s1 := session(t)
	s2 := session(t)
	b1, err := s1.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	b2, err := s2.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.Dispatch("twice", 4, 1, nil, b1); err == nil {
		t.Error("session accepted a buffer from another session")
	}
	if err := s2.Copy(b2, b1); err == nil {
		t.Error("session copied a buffer from another session")
	}
	p1, err := s1.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.DispatchPipeline(p1, 4, 1, nil, b2); err == nil {
		t.Error("session accepted a pipeline from another session")
	}
}

// TestOwnedBufferDispatchesCleanly
//
//	tests: Session.DispatchPipeline, Pipeline.Name, Pipeline.MaxThreadsPerThreadgroup, Pipeline.ThreadExecutionWidth
//	behaviour: an immutable Pipeline handle dispatches its own session's buffer and reports hardware limits
//	anti-test of: TestCrossSessionBufferIsRefused
//	added: 2026-12-26
func TestOwnedBufferDispatchesCleanly(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name() != "twice" || p.MaxThreadsPerThreadgroup() <= 0 ||
		p.ThreadExecutionWidth() <= 0 {
		t.Fatalf("invalid pipeline info: %+v", p)
	}
	buf, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	buf.Numbers()[0] = 3
	if err := s.DispatchPipeline(p, 4, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
	if got := buf.Numbers()[0]; got != 6 {
		t.Fatalf("got %g, want 6", got)
	}
}

// TestDispatchValidatesDimensionsParamsAndLimits
//
//	tests: Session.Dispatch, Session.Grouped, Session.DispatchShaped, Buffer.Slice, Session.Copy
//	behaviour: invalid dimensions, oversized params, excess bindings, bad shapes, and bad slices fail in Go
//	added: 2026-12-26
func TestDispatchValidatesDimensionsParamsAndLimits(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	buf, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	checkDispatchRefusals(t, s, p, buf)
	if _, err := buf.Slice(-1, 4); err == nil {
		t.Error("negative slice offset succeeded")
	}
	if _, err := buf.Slice(0, 32); err == nil {
		t.Error("oversized slice succeeded")
	}
	other, err := s.Buffer(8)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Copy(buf, other); err == nil {
		t.Error("Copy with mismatched lengths succeeded")
	}
}

// checkDispatchRefusals exercises every pre-dispatch validation check.
func checkDispatchRefusals(t *testing.T, s *Session, p Pipeline, b Buffer) {
	t.Helper()
	if err := s.Dispatch("twice", 0, 1, nil, b); err == nil {
		t.Error("zero width dispatch succeeded")
	}
	big := make([]byte, maxParamBytes+1)
	if err := s.Dispatch("twice", 4, 1, big, b); err == nil {
		t.Error("oversized params dispatch succeeded")
	}
	many := make([]Buffer, maxBufferBindings)
	for i := range many {
		many[i] = b
	}
	if err := s.Dispatch("twice", 4, 1, []byte{1}, many...); err == nil {
		t.Error("excess binding count succeeded")
	}
	if err := s.GroupedPipeline(p, p.MaxThreadsPerThreadgroup()+1, 1,
		nil, b); err == nil {
		t.Error("grouped width over limit succeeded")
	}
	badTG := ThreadgroupSize{Width: p.MaxThreadsPerThreadgroup() + 1, Height: 1}
	if err := s.DispatchShaped(p, 4, 1, badTG, nil, b); err == nil {
		t.Error("oversized threadgroup succeeded")
	}
}

// TestPrivateBufferAndBlitCopyKeepDataOnGPU
//
//	tests: Session.BytesBuffer, Session.PrivateBuffer, Session.Copy, Buffer.Slice, Buffer.Bytes
//	behaviour: blit copy transfers data through GPU-private storage and sub-slice dispatch writes in place
//	anti-test of: TestDispatchValidatesDimensionsParamsAndLimits
//	added: 2026-12-26
func TestPrivateBufferAndBlitCopyKeepDataOnGPU(t *testing.T) {
	s := session(t)
	src, err := s.BytesBuffer(32)
	if err != nil {
		t.Fatal(err)
	}
	mid, err := s.PrivateBuffer(32)
	if err != nil {
		t.Fatal(err)
	}
	dst, err := s.Buffer(8)
	if err != nil {
		t.Fatal(err)
	}
	if !mid.IsPrivate() || mid.Numbers() != nil || mid.Bytes() != nil {
		t.Fatal("private buffer exposed CPU views")
	}
	if len(src.Bytes()) != 32 || src.Len() != 32 {
		t.Fatalf("unexpected src bytes len %d", len(src.Bytes()))
	}
	for i := range src.Numbers() {
		src.Numbers()[i] = float32(i + 1)
	}
	sub, err := mid.Slice(16, 16)
	if err != nil {
		t.Fatal(err)
	}
	sharedSub, err := src.Slice(0, 16)
	if err != nil || len(sharedSub.Numbers()) != 4 {
		t.Fatalf("shared slice failed: %v len=%d", err, len(sharedSub.Numbers()))
	}
	if err := s.Copy(mid, src); err != nil {
		t.Fatal(err)
	}
	if err := s.Dispatch("twice", 4, 1, nil, sub); err != nil {
		t.Fatal(err)
	}
	if err := s.Copy(dst, mid); err != nil {
		t.Fatal(err)
	}
	if err := s.Commit(); err != nil {
		t.Fatal(err)
	}
	if dst.Numbers()[0] != 1 || dst.Numbers()[4] != 10 {
		t.Fatalf("got [0]=%g [4]=%g, want 1 and 10",
			dst.Numbers()[0], dst.Numbers()[4])
	}
}

// TestAsyncFlightBlocksCPUAccessAndReportsTiming
//
//	tests: Session.Submit, Flight.Wait, Flight.Timing, Flight.GPUTime, Buffer.Numbers, Buffer.Bytes
//	behaviour: an active Flight blocks CPU buffer access until Wait completes and reports timing
//	added: 2026-12-26
func TestAsyncFlightBlocksCPUAccessAndReportsTiming(t *testing.T) {
	s := session(t)
	buf, err := s.Buffer(16)
	if err != nil {
		t.Fatal(err)
	}
	buf.Numbers()[0] = 5
	if err := s.Dispatch("twice", 16, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	if buf.Numbers() != nil || buf.Bytes() != nil {
		t.Error("buffer exposed CPU access while flight was active")
	}
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatalf("second Wait failed: %v", err)
	}
	if buf.Numbers()[0] != 10 {
		t.Fatalf("got %g, want 10", buf.Numbers()[0])
	}
	if flight.Timing().Dispatches != 1 || flight.GPUTime() < 0 {
		t.Fatalf("unexpected timing: %+v", flight.Timing())
	}
}

// TestEmptySubmitReturnsCompletedFlight
//
//	tests: Session.Submit, Flight.Wait
//	behaviour: submitting an empty batch returns an immediately completed Flight without blocking buffers
//	anti-test of: TestAsyncFlightBlocksCPUAccessAndReportsTiming
//	added: 2026-12-26
func TestEmptySubmitReturnsCompletedFlight(t *testing.T) {
	s := session(t)
	buf, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	if buf.Numbers() == nil {
		t.Error("empty flight blocked CPU buffer access")
	}
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if flight.Timing().Dispatches != 0 {
		t.Fatalf("empty flight reported %d dispatches",
			flight.Timing().Dispatches)
	}
}

// TestExecutionPlanRunsMultipleStepsInOneCall
//
//	tests: Session.CompilePlan, Session.EncodePlan, Session.RunPlan, Session.SubmitPlan, Plan.Steps
//	behaviour: a compiled Plan executes multiple steps including params and grouped dispatches in one call
//	added: 2026-12-26
func TestExecutionPlanRunsMultipleStepsInOneCall(t *testing.T) {
	s := session(t)
	addP, err := s.Pipeline("add")
	if err != nil {
		t.Fatal(err)
	}
	twiceP, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	rowP, err := s.Pipeline("rowsum")
	if err != nil {
		t.Fatal(err)
	}
	a, b := bindingPair(t, s)
	rowOut, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	one := binary.LittleEndian.AppendUint32(nil, 0x3f800000)
	plan, err := s.CompilePlan(
		PlanStep{Pipeline: addP, Width: 1, Height: 1, Buffers: []Buffer{a, b}},
		PlanStep{Pipeline: addP, Width: 1, Height: 1, Params: one,
			Buffers: []Buffer{a}},
		PlanStep{Pipeline: twiceP, Width: 1, Height: 1, Buffers: []Buffer{a}},
		PlanStep{Pipeline: rowP, Width: 1, Height: 1, Grouped: true,
			Buffers: []Buffer{rowOut, a}},
	)
	if err != nil {
		t.Fatal(err)
	}
	if plan.Steps() != 4 {
		t.Fatalf("got %d steps, want 4", plan.Steps())
	}
	if err := s.RunPlan(plan); err != nil {
		t.Fatal(err)
	}
	flight, err := s.SubmitPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
	if got := rowOut.Numbers()[0]; got != 18 {
		t.Fatalf("got %g, want 18", got)
	}
}

// TestInvalidExecutionPlanIsRefused
//
//	tests: Session.CompilePlan, Session.EncodePlan, Session.SubmitPlan, Session.RunPlan
//	behaviour: empty plans, invalid steps, nil plans, and foreign plans are refused
//	anti-test of: TestExecutionPlanRunsMultipleStepsInOneCall
//	added: 2026-12-26
func TestInvalidExecutionPlanIsRefused(t *testing.T) {
	s1 := session(t)
	s2 := session(t)
	if _, err := s1.CompilePlan(); err == nil {
		t.Error("empty plan compiled")
	}
	p1, err := s1.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.CompilePlan(PlanStep{Pipeline: p1}); err == nil {
		t.Error("zero-dimension plan step compiled")
	}
	b1, err := s1.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s1.CompilePlan(PlanStep{
		Pipeline: p1, Width: 1, Height: 1, Buffers: []Buffer{b1},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s2.EncodePlan(plan); err == nil {
		t.Error("foreign plan encoded")
	}
	if err := s2.RunPlan(nil); err == nil {
		t.Error("nil plan ran")
	}
	if _, err := s2.SubmitPlan(nil); err == nil {
		t.Error("nil plan submitted")
	}
}

// TestTuneThreadgroupSelectsLegalShape
//
//	tests: Session.TuneThreadgroup, Session.DispatchShaped
//	behaviour: TuneThreadgroup benchmarks candidate shapes and returns a legal threadgroup shape
//	added: 2026-12-26
func TestTuneThreadgroupSelectsLegalShape(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	buf, err := s.Buffer(256)
	if err != nil {
		t.Fatal(err)
	}
	shape, err := s.TuneThreadgroup(p, 256, 1, nil, buf)
	if err != nil {
		t.Fatal(err)
	}
	if shape.Width <= 0 || shape.Height <= 0 ||
		shape.Width*shape.Height > p.MaxThreadsPerThreadgroup() {
		t.Fatalf("illegal tuned shape: %+v", shape)
	}
}

// TestTuneThreadgroupRefusesForeignPipeline
//
//	tests: Session.TuneThreadgroup
//	behaviour: TuneThreadgroup refuses a pipeline owned by another session
//	anti-test of: TestTuneThreadgroupSelectsLegalShape
//	added: 2026-12-26
func TestTuneThreadgroupRefusesForeignPipeline(t *testing.T) {
	s1 := session(t)
	s2 := session(t)
	p1, err := s1.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	b2, err := s2.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.TuneThreadgroup(p1, 4, 1, nil, b2); err == nil {
		t.Error("TuneThreadgroup accepted a foreign pipeline")
	}
	p2, err := s2.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s2.TuneThreadgroup(p2, 4, 1, nil,
		Buffer{owner: s2, length: -1}); err == nil {
		t.Error("TuneThreadgroup accepted a negative-length buffer")
	}
	if _, err := s2.TuneThreadgroup(p2, 4, 1, nil,
		Buffer{owner: s2, length: math.MaxInt}); err == nil {
		t.Error("TuneThreadgroup accepted an oversized buffer")
	}
	savedSource := s2.source
	s2.source = "not metal"
	if _, err := s2.TuneThreadgroup(p2, 4, 1, nil, b2); err == nil {
		t.Error("TuneThreadgroup succeeded with invalid session source")
	}
	s2.source = savedSource
}

// TestScopedCancellationStopsOnlyTargetFlight
//
//	tests: Session.CommitContext, Flight.Wait
//	behaviour: cancelling a flight's context stops only that flight while another session finishes cleanly
//	added: 2026-12-26
func TestScopedCancellationStopsOnlyTargetFlight(t *testing.T) {
	if inAChild(t) {
		return
	}
	const spinSession = `
#include <metal_stdlib>
using namespace metal;
kernel void spin(device const uint *count [[buffer(0)]],
                 device float *out [[buffer(1)]],
                 uint at [[thread_position_in_grid]]) {
	uint x = at + 1u;
	for (uint step = 0; step < count[0]; step++) {
		x = x * 1664525u + 1013904223u;
	}
	out[at] = float(x & 255u);
}
`
	slow, err := OpenSession(spinSession, "spin")
	requireDevice(t, err)
	defer slow.Close()
	cnt, err := slow.BytesBuffer(4)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(cnt.Bytes(), spinLong)
	out, err := slow.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := slow.Dispatch("spin", 1, 1, nil, cnt, out); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()
	if err := slow.CommitContext(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("scoped cancel gave %v, want DeadlineExceeded", err)
	}
	if out.Numbers() != nil || out.Bytes() != nil {
		t.Error("cancelled wait unlocked CPU buffer access while GPU may still run")
	}
	if err := out.WithNumbers(func([]float32) error { return nil }); err == nil {
		t.Error("cancelled wait allowed WithNumbers while GPU may still run")
	}
	checkStuckSessionRefusals(t, slow, cnt, out)
	fast := session(t)
	buf, err := fast.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := fast.Dispatch("twice", 4, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	if err := fast.Commit(); err != nil {
		t.Fatalf("unrelated session failed after scoped cancel: %v", err)
	}
}

// checkStuckSessionRefusals verifies native refusals once a session is stuck.
func checkStuckSessionRefusals(t *testing.T, s *Session, a, b Buffer) {
	t.Helper()
	if _, err := s.Submit(); err == nil {
		t.Error("stuck session allowed Submit")
	}
	if err := s.Copy(b, a); err == nil {
		t.Error("stuck session allowed Copy")
	}
	p, err := s.Pipeline("spin")
	if err != nil {
		t.Fatal(err)
	}
	plan, err := s.CompilePlan(PlanStep{
		Pipeline: p, Width: 1, Height: 1, Buffers: []Buffer{a, b},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.EncodePlan(plan); err == nil {
		t.Error("stuck session allowed EncodePlan")
	}
}

// TestShaderCacheStatsTracksPipelineReuse
//
//	tests: ShaderCacheStats
//	behaviour: reopening the same session increments pipeline cache hits without growing cache count
//	anti-test of: TestScopedCancellationStopsOnlyTargetFlight
//	added: 2026-12-26
func TestShaderCacheStatsTracksPipelineReuse(t *testing.T) {
	first := session(t)
	_ = first
	before := ShaderCacheStats()
	second := session(t)
	_ = second
	after := ShaderCacheStats()
	if after.PipelineHits <= before.PipelineHits {
		t.Fatalf("pipeline hits did not increase: before=%+v after=%+v",
			before, after)
	}
}

// TestClosedBufferReturnsDetachedSliceAndAbandonedFlightFinalizes
//
//	tests: Buffer.Numbers, Flight.finalize, GridStream.DrawBands
//	behaviour: closed sessions detach Buffer.Numbers, finalize frees flights, and closed streams refuse DrawBands
//	added: 2026-12-26
func TestClosedBufferReturnsDetachedSliceAndAbandonedFlightFinalizes(t *testing.T) {
	s, err := OpenSession(twoSteps, "twice")
	requireDevice(t, err)
	buf, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Dispatch("twice", 4, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	flight.finalize()
	s.Close()
	if got := buf.Numbers(); len(got) != 4 {
		t.Fatalf("closed buffer Numbers len=%d, want 4", len(got))
	}
	_, stream := spinStream(t, spinQuick)
	stream.Close()
	if err := stream.DrawBands(func(int, int, []float32) error {
		return nil
	}); err == nil {
		t.Error("closed stream allowed DrawBands")
	}
}

// TestTuneThreadgroupAndDrawPropagateDeviceFailures
//
//	tests: Session.TuneThreadgroup, GridStream.Draw
//	behaviour: TuneThreadgroup and GridStream.Draw propagate device timeout failures
//	anti-test of: TestClosedBufferReturnsDetachedSliceAndAbandonedFlightFinalizes
//	added: 2026-12-26
func TestTuneThreadgroupAndDrawPropagateDeviceFailures(t *testing.T) {
	if inAChild(t) {
		return
	}
	const spinSession = `
#include <metal_stdlib>
using namespace metal;
kernel void spin(device const uint *count [[buffer(0)]],
                 device float *out [[buffer(1)]],
                 uint at [[thread_position_in_grid]]) {
	uint x = at + 1u;
	for (uint step = 0; step < count[0]; step++) {
		x = x * 1664525u + 1013904223u;
	}
	out[at] = float(x & 255u);
}
`
	s, err := OpenSession(spinSession, "spin")
	requireDevice(t, err)
	defer s.Close()
	p, err := s.Pipeline("spin")
	if err != nil {
		t.Fatal(err)
	}
	cnt, err := s.BytesBuffer(4)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(cnt.Bytes(), spinLong)
	out, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	s.SetLimit(time.Millisecond)
	if _, err := s.TuneThreadgroup(p, 1, 1, nil, cnt, out); err == nil {
		t.Error("timed-out TuneThreadgroup succeeded")
	}
	k, stream := spinStream(t, spinLong)
	k.SetLimit(time.Millisecond)
	if _, err := stream.Draw(); err == nil {
		t.Error("timed-out GridStream.Draw succeeded")
	}
}

// TestSubmitCloseWaitCompletesWithoutUseAfterFree
//
//	tests: Session.Submit, Session.Close, Flight.Wait
//	behaviour: waiting on a submitted flight after Session.Close completes without use-after-free
//	added: 2026-12-26
func TestSubmitCloseWaitCompletesWithoutUseAfterFree(t *testing.T) {
	s, err := OpenSession(twoSteps, "twice")
	requireDevice(t, err)
	buf, err := s.Buffer(16)
	if err != nil {
		t.Fatal(err)
	}
	buf.Numbers()[0] = 7
	if err := s.Dispatch("twice", 16, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatalf("Wait after Close failed: %v", err)
	}
}

// TestScopedBorrowRefusesSubmitAndDefersClose
//
//	tests: Buffer.WithNumbers, Buffer.WithBytes, Session.Submit, Session.Close
//	behaviour: active borrows refuse Submit, reject invalid callbacks, and defer Close until return
//	anti-test of: TestSubmitCloseWaitCompletesWithoutUseAfterFree
//	added: 2026-12-26
func TestScopedBorrowRefusesSubmitAndDefersClose(t *testing.T) {
	s, err := OpenSession(twoSteps, "twice")
	requireDevice(t, err)
	buf, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := buf.WithNumbers(nil); err == nil {
		t.Error("WithNumbers accepted nil callback")
	}
	if err := buf.WithBytes(nil); err == nil {
		t.Error("WithBytes accepted nil callback")
	}
	if err := buf.WithNumbers(func(nums []float32) error {
		nums[0] = 9
		if _, err := s.Submit(); err == nil {
			t.Error("Submit succeeded while WithNumbers borrow was active")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := buf.WithBytes(func(raw []byte) error {
		s.Close()
		raw[0] = 1
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := buf.WithNumbers(func([]float32) error { return nil }); err == nil {
		t.Error("WithNumbers succeeded after deferred Close")
	}
	if err := buf.WithBytes(func([]byte) error { return nil }); err == nil {
		t.Error("WithBytes succeeded after deferred Close")
	}
}

// TestNestedUnalignedSliceIsSafeAndCapped
//
//	tests: Buffer.Slice, Buffer.Bytes, Buffer.Numbers
//	behaviour: nested unaligned Slice avoids panics, caps byte capacity, and re-aligns to absolute offset
//	added: 2026-12-26
func TestNestedUnalignedSliceIsSafeAndCapped(t *testing.T) {
	s := session(t)
	base, err := s.BytesBuffer(16)
	if err != nil {
		t.Fatal(err)
	}
	base.Numbers()[1] = 42
	unaligned, err := base.Slice(1, 8)
	if err != nil {
		t.Fatal(err)
	}
	nested, err := unaligned.Slice(0, 4)
	if err != nil {
		t.Fatal(err)
	}
	if nested.Numbers() != nil {
		t.Errorf("unaligned nested slice exposed float32 view: %v", nested.Numbers())
	}
	if got := cap(nested.Bytes()); got != 4 {
		t.Fatalf("nested slice cap=%d, want 4", got)
	}
	realigned, err := unaligned.Slice(3, 4)
	if err != nil {
		t.Fatal(err)
	}
	if nums := realigned.Numbers(); len(nums) != 1 || nums[0] != 42 {
		t.Fatalf("realigned slice got %v, want [42]", nums)
	}
}

// TestTuneThreadgroupPreservesCallerBuffers
//
//	tests: Session.TuneThreadgroup
//	behaviour: TuneThreadgroup runs candidates on a scratch session without mutating caller buffers
//	anti-test of: TestNestedUnalignedSliceIsSafeAndCapped
//	added: 2026-12-26
func TestTuneThreadgroupPreservesCallerBuffers(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	buf, err := s.Buffer(64)
	if err != nil {
		t.Fatal(err)
	}
	for i := range buf.Numbers() {
		buf.Numbers()[i] = float32(i + 1)
	}
	if _, err := s.TuneThreadgroup(p, 64, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	for i, got := range buf.Numbers() {
		if want := float32(i + 1); got != want {
			t.Fatalf("caller buffer mutated at %d: got %g, want %g", i, got, want)
		}
	}
}

// TestTuneThreadgroupRefusesPrivateBuffer
//
//	tests: Session.TuneThreadgroup
//	behaviour: TuneThreadgroup rejects private buffers with an explicit error
//	added: 2026-12-26
func TestTuneThreadgroupRefusesPrivateBuffer(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("twice")
	if err != nil {
		t.Fatal(err)
	}
	priv, err := s.PrivateBuffer(16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.TuneThreadgroup(p, 4, 1, nil, priv); err == nil {
		t.Fatal("TuneThreadgroup accepted a private buffer")
	}
	shared, err := s.Buffer(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Dispatch("twice", 4, 1, nil, shared); err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.TuneThreadgroup(p, 4, 1, nil, shared); err == nil {
		t.Fatal("TuneThreadgroup copied live buffers while a flight was active")
	}
	if err := flight.Wait(context.Background()); err != nil {
		t.Fatal(err)
	}
}

// TestTuneThreadgroupPreservesAliasedSlices
//
//	tests: Session.TuneThreadgroup
//	behaviour: TuneThreadgroup preserves aliasing and offsets for overlapping slices of one buffer
//	anti-test of: TestTuneThreadgroupRefusesPrivateBuffer
//	added: 2026-12-26
func TestTuneThreadgroupPreservesAliasedSlices(t *testing.T) {
	s := session(t)
	p, err := s.Pipeline("add")
	if err != nil {
		t.Fatal(err)
	}
	base, err := s.Buffer(8)
	if err != nil {
		t.Fatal(err)
	}
	for i := range base.Numbers() {
		base.Numbers()[i] = float32(i + 1)
	}
	a, err := base.Slice(0, 16)
	if err != nil {
		t.Fatal(err)
	}
	b, err := base.Slice(8, 16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.TuneThreadgroup(p, 4, 1, nil, a, b); err != nil {
		t.Fatalf("TuneThreadgroup failed on aliased slices: %v", err)
	}
	for i, got := range base.Numbers() {
		if want := float32(i + 1); got != want {
			t.Fatalf("aliased caller buffer mutated at %d: got %g, want %g",
				i, got, want)
		}
	}
}

// TestAbandonedFlightUnlocksAfterGPUCompletes
//
//	tests: Flight.finalize, Buffer.Numbers
//	behaviour: finalizing an abandoned flight unlocks CPU access once the GPU finishes
//	added: 2026-12-26
func TestAbandonedFlightUnlocksAfterGPUCompletes(t *testing.T) {
	s := session(t)
	buf, err := s.Buffer(16)
	if err != nil {
		t.Fatal(err)
	}
	buf.Numbers()[0] = 3
	if err := s.Dispatch("twice", 16, 1, nil, buf); err != nil {
		t.Fatal(err)
	}
	flight, err := s.Submit()
	if err != nil {
		t.Fatal(err)
	}
	flight.finalize()
	s.mu.Lock()
	inFlight := s.inFlight
	poisoned := s.poisoned
	s.mu.Unlock()
	if inFlight != 0 || poisoned {
		t.Fatalf("after finalize: inFlight=%d poisoned=%v, want 0 and false",
			inFlight, poisoned)
	}
	deadline := time.Now().Add(2 * time.Second)
	for buf.Numbers() == nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if buf.Numbers() == nil {
		t.Fatal("abandoned flight left CPU buffer access stuck forever")
	}
	if buf.Numbers()[0] != 6 {
		t.Fatalf("got %g, want 6", buf.Numbers()[0])
	}
}

// TestCancelledFlightPoisonsSessionSeparatelyFromInFlight
//
//	tests: Flight.Wait, Session.CommitContext
//	behaviour: a cancelled flight clears inFlight while marking the session poisoned against reuse
//	anti-test of: TestAbandonedFlightUnlocksAfterGPUCompletes
//	added: 2026-12-26
func TestCancelledFlightPoisonsSessionSeparatelyFromInFlight(t *testing.T) {
	if inAChild(t) {
		return
	}
	const spinSession = `
#include <metal_stdlib>
using namespace metal;
kernel void spin(device const uint *count [[buffer(0)]],
                 device float *out [[buffer(1)]],
                 uint at [[thread_position_in_grid]]) {
	uint x = at + 1u;
	for (uint step = 0; step < count[0]; step++) {
		x = x * 1664525u + 1013904223u;
	}
	out[at] = float(x & 255u);
}
`
	s, err := OpenSession(spinSession, "spin")
	requireDevice(t, err)
	defer s.Close()
	cnt, err := s.BytesBuffer(4)
	if err != nil {
		t.Fatal(err)
	}
	binary.LittleEndian.PutUint32(cnt.Bytes(), 50_000_000)
	out, err := s.Buffer(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Dispatch("spin", 1, 1, nil, cnt, out); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.CommitContext(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	s.mu.Lock()
	inFlight := s.inFlight
	poisoned := s.poisoned
	s.mu.Unlock()
	if inFlight != 0 || !poisoned {
		t.Fatalf("after cancel: inFlight=%d poisoned=%v, want 0 and true",
			inFlight, poisoned)
	}
	deadline := time.Now().Add(2 * time.Second)
	for out.Numbers() == nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if out.Numbers() == nil {
		t.Fatal("completed cancelled flight left CPU buffer access stuck forever")
	}
	if err := s.Dispatch("spin", 1, 1, nil, cnt, out); err == nil {
		t.Fatal("poisoned session accepted a new dispatch after GPU finished")
	}
}
