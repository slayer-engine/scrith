//go:build darwin

package metal

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// TestOverlappingStopOnKeepsRemainingCancelledContext
//
//	tests: StopOn, stoppedError
//	behaviour: releasing one overlapping StopOn keeps an active cancelled context stopped
//	added: 2026-12-26
func TestOverlappingStopOnKeepsRemainingCancelledContext(t *testing.T) {
	ctx1, cancel1 := context.WithCancel(context.Background())
	ctx2, cancel2 := context.WithCancel(context.Background())
	defer cancel2()
	rel1 := StopOn(ctx1)
	rel2 := StopOn(ctx2)
	cancel1()
	rel2()
	err := stoppedError("still stopped")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v, want context.Canceled", err)
	}
	rel1()
}

// TestOverlappingStopOnClearsWhenAllReleased
//
//	tests: StopOn, stoppedError
//	behaviour: releasing all overlapping StopOn registrations clears the active stop context
//	anti-test of: TestOverlappingStopOnKeepsRemainingCancelledContext
//	added: 2026-12-26
func TestOverlappingStopOnClearsWhenAllReleased(t *testing.T) {
	ctx1, cancel1 := context.WithCancel(context.Background())
	ctx2, cancel2 := context.WithCancel(context.Background())
	rel1 := StopOn(ctx1)
	rel2 := StopOn(ctx2)
	cancel1()
	cancel2()
	rel1()
	rel2()
	err := stoppedError("after release")
	if !errors.Is(err, errStoppedWait) {
		t.Fatalf("got %v, want errStoppedWait fallback", err)
	}
}

// TestShaderCacheStatsReturnsSnapshot
//
//	tests: ShaderCacheStats
//	behaviour: ShaderCacheStats returns a non-negative snapshot of library and pipeline counters
//	added: 2026-12-26
func TestShaderCacheStatsReturnsSnapshot(t *testing.T) {
	st := ShaderCacheStats()
	if st.Libraries < 0 || st.Pipelines < 0 || st.LibraryHits < 0 ||
		st.LibraryMisses < 0 || st.PipelineHits < 0 || st.PipelineMisses < 0 {
		t.Fatalf("unexpected negative cache stats: %+v", st)
	}
}

// TestUnownedBufferRefusesCPUAccessAndSlice
//
//	tests: Buffer.Numbers, Buffer.Bytes, Buffer.Len, Buffer.IsPrivate, Buffer.Slice
//	behaviour: a zero-value Buffer blocks CPU views and refuses slicing
//	anti-test of: TestShaderCacheStatsReturnsSnapshot
//	added: 2026-12-26
func TestUnownedBufferRefusesCPUAccessAndSlice(t *testing.T) {
	var zero Buffer
	if zero.Numbers() != nil || zero.Bytes() != nil {
		t.Fatal("zero Buffer exposed CPU memory")
	}
	if zero.Len() != 0 || zero.IsPrivate() {
		t.Fatalf("zero Buffer reported len=%d private=%v",
			zero.Len(), zero.IsPrivate())
	}
	if _, err := zero.Slice(0, 0); err == nil {
		t.Fatal("zero Buffer allowed Slice")
	}
	if err := zero.WithNumbers(func([]float32) error { return nil }); err == nil {
		t.Fatal("zero Buffer allowed WithNumbers")
	}
	if err := zero.WithBytes(func([]byte) error { return nil }); err == nil {
		t.Fatal("zero Buffer allowed WithBytes")
	}
}

// TestClosedSessionRefusesAllOperations
//
//	tests: Session.Pipeline, Session.BytesBuffer, Session.PrivateBuffer, Session.Copy, Session.Submit, Session.CompilePlan, Session.EncodePlan, Session.SubmitPlan, Session.RunPlan
//	behaviour: a closed Session refuses buffer allocation, pipeline lookup, copy, submit, and plans
//	added: 2026-12-26
func TestClosedSessionRefusesAllOperations(t *testing.T) {
	s := &Session{}
	if _, err := s.Pipeline("add"); err == nil {
		t.Error("closed session returned a pipeline")
	}
	if _, err := s.BytesBuffer(-1); err == nil {
		t.Error("negative BytesBuffer succeeded")
	}
	if _, err := s.BytesBuffer(4); err == nil {
		t.Error("closed session allocated BytesBuffer")
	}
	if _, err := s.PrivateBuffer(-1); err == nil {
		t.Error("negative PrivateBuffer succeeded")
	}
	if _, err := s.PrivateBuffer(4); err == nil {
		t.Error("closed session allocated PrivateBuffer")
	}
	if err := s.Copy(Buffer{}, Buffer{}); err == nil {
		t.Error("closed session allowed Copy")
	}
	checkClosedSessionExec(t, s)
}

// checkClosedSessionExec verifies dispatch, submit, and plan refusals.
func checkClosedSessionExec(t *testing.T, s *Session) {
	t.Helper()
	if _, err := s.Submit(); err == nil {
		t.Error("closed session allowed Submit")
	}
	if err := s.CommitContext(context.Background()); err == nil {
		t.Error("closed session allowed CommitContext")
	}
	if _, err := s.CompilePlan(); err == nil {
		t.Error("closed session allowed CompilePlan")
	}
	if err := s.EncodePlan(nil); err == nil {
		t.Error("closed session allowed EncodePlan")
	}
	if _, err := s.SubmitPlan(nil); err == nil {
		t.Error("closed session allowed SubmitPlan")
	}
	if err := s.RunPlan(nil); err == nil {
		t.Error("closed session allowed RunPlan")
	}
	if err := s.DispatchPipeline(Pipeline{}, 1, 1, nil); err == nil {
		t.Error("closed session allowed DispatchPipeline")
	}
}

// TestCandidateShapesRespectPipelineLimits
//
//	tests: candidateShapes
//	behaviour: candidateShapes generates 1D and 2D threadgroup shapes within pipeline limits
//	anti-test of: TestClosedSessionRefusesAllOperations
//	added: 2026-12-26
func TestCandidateShapesRespectPipelineLimits(t *testing.T) {
	p := Pipeline{execWidth: 32, maxThreads: 256}
	oneD := candidateShapes(p, 1)
	twoD := candidateShapes(p, 16)
	if len(oneD) == 0 || len(twoD) == 0 {
		t.Fatalf("empty candidates: 1d=%v 2d=%v", oneD, twoD)
	}
	for _, s := range append(oneD, twoD...) {
		if s.Width*s.Height > p.maxThreads || s.Width <= 0 || s.Height <= 0 {
			t.Errorf("illegal shape %+v for cap %d", s, p.maxThreads)
		}
	}
}

// TestFlightWaitErrorMapsCancellationAndFault
//
//	tests: flightWaitError, toTiming
//	behaviour: flightWaitError maps zero, scoped cancel, global stop, and GPU fault cleanly
//	added: 2026-12-26
func TestFlightWaitErrorMapsCancellationAndFault(t *testing.T) {
	if err := flightWaitError(0, nil, ""); err != nil {
		t.Fatalf("rc=0 gave %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := flightWaitError(waitStopped, ctx, "stopped"); !errors.Is(err,
		context.Canceled) {
		t.Fatalf("scoped cancel gave %v", err)
	}
	if err := flightWaitError(waitStopped, nil, "stopped"); !errors.Is(err,
		errStoppedWait) {
		t.Fatalf("global stop gave %v", err)
	}
	if err := flightWaitError(1, nil, "boom"); err == nil ||
		!strings.Contains(err.Error(), "boom") {
		t.Fatalf("fault gave %v", err)
	}
}

// TestFlightFinalizeIsSafeOnClearedHandle
//
//	tests: Flight.finalize
//	behaviour: calling finalize on a Flight with no native handle is a safe no-op
//	anti-test of: TestFlightWaitErrorMapsCancellationAndFault
//	added: 2026-12-26
func TestFlightFinalizeIsSafeOnClearedHandle(t *testing.T) {
	f := &Flight{}
	f.finalize()
	if f.GPUTime() != 0 || f.Timing().Dispatches != 0 {
		t.Fatalf("zero Flight reported non-zero timing: %+v", f.Timing())
	}
}
