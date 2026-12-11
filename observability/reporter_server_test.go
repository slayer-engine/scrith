package observability

import (
	"context"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// waitUntil is whether the condition came true within two seconds.
func waitUntil(condition func() bool) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if condition() {
			return true
		}
		time.Sleep(time.Millisecond)
	}
	return condition()
}

// TestAReporterGivenNoLimitsUsesTheDefaults
//
//	tests: StartBoundedReporter
//	behaviour: with no parent context, interval or wait the initial and final callbacks run and a tick has not yet
//	added: 2026-12-10
func TestAReporterGivenNoLimitsUsesTheDefaults(t *testing.T) {
	var initial, ticks, final atomic.Int32
	var noParent context.Context
	stop := StartBoundedReporter(noParent, 0, 0,
		func(context.Context) { initial.Add(1) },
		func(context.Context) { ticks.Add(1) },
		func(context.Context) { final.Add(1) })
	stop()
	if initial.Load() != 1 || final.Load() != 1 || ticks.Load() != 0 {
		t.Errorf("initial %d, ticks %d, final %d; want 1, 0 and 1",
			initial.Load(), ticks.Load(), final.Load())
	}
}

// TestAReporterGivenAShortIntervalTicks
//
//	tests: StartBoundedReporter
//	behaviour: a reporter with a millisecond interval ticks while it runs
//	anti-test of: TestAReporterGivenNoLimitsUsesTheDefaults
//	added: 2026-12-10
func TestAReporterGivenAShortIntervalTicks(t *testing.T) {
	var ticks atomic.Int32
	stop := StartBoundedReporter(context.Background(), time.Millisecond,
		time.Second, nil, func(context.Context) { ticks.Add(1) }, nil)
	defer stop()
	if !waitUntil(func() bool { return ticks.Load() > 0 }) {
		t.Error("a reporter with a short interval did not tick")
	}
}

// TestAReporterStopsWhenItsParentIsCancelledWhileRunning
//
//	tests: StartExclusiveReporter
//	behaviour: cancelling the parent while the reporter waits ends it with no final callback and frees its gate
//	anti-test of: TestBoundedReporterAllowsNormalFinal
//	added: 2026-12-10
func TestAReporterStopsWhenItsParentIsCancelledWhileRunning(t *testing.T) {
	var gate atomic.Bool
	var final atomic.Int32
	ticked := make(chan struct{}, 1)
	parent, cancel := context.WithCancel(context.Background())
	stop, ok := StartExclusiveReporter(&gate, parent, time.Millisecond,
		time.Second, nil, func(context.Context) {
			select {
			case ticked <- struct{}{}:
			default:
			}
		}, func(context.Context) { final.Add(1) })
	if !ok {
		t.Fatal("the reporter was refused")
	}
	<-ticked
	cancel()
	if !waitUntil(func() bool { return !gate.Load() }) {
		t.Fatal("the cancelled reporter did not free its gate")
	}
	stop()
	if final.Load() != 0 {
		t.Error("a final callback ran after the parent was cancelled")
	}
}

// TestAnExclusiveReporterWithNoGateIsRefused
//
//	tests: StartExclusiveReporter
//	behaviour: with no gate the reporter is refused and its stop does nothing
//	anti-test of: TestExclusiveReporterDoesNotAccumulateStuckWorkers
//	added: 2026-12-10
func TestAnExclusiveReporterWithNoGateIsRefused(t *testing.T) {
	var started atomic.Int32
	stop, ok := StartExclusiveReporter(nil, context.Background(), time.Hour,
		time.Second, func(context.Context) { started.Add(1) }, nil, nil)
	stop()
	if ok || started.Load() != 0 {
		t.Errorf("a reporter with no gate ran: %v, %d callbacks", ok,
			started.Load())
	}
}

// TestStartRefusesAProfilingAddressTheReaderCannotGive
//
//	tests: Start
//	behaviour: a reader that refuses the profiling address is an error that names the cause, and nothing is started
//	anti-test of: TestStartServesTheAddressTheReaderGives
//	added: 2026-12-10
func TestStartRefusesAProfilingAddressTheReaderCannotGive(t *testing.T) {
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_METRICS_ADDR").Return("", nil)
	reader.EXPECT().Lookup("SLAYER_PPROF_ADDR").
		Return("", errors.New("config:3: bogus-pprof"))
	stop, err := Start(reader, "test")
	if err == nil || !strings.Contains(err.Error(), "bogus-pprof") || stop != nil {
		t.Errorf("a refusing reader gave %v; want its error and no stop", err)
	}
}

// TestAMetricsAddressInUseIsAnErrorAndLeavesNothingStarted
//
//	tests: Start
//	behaviour: a metrics address already listened on is an error, and a start at a free address after it works
//	anti-test of: TestListenersServeAndStop
//	added: 2026-12-10
func TestAMetricsAddressInUseIsAnErrorAndLeavesNothingStarted(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	_, err = Start(readerGiving(t, busy.Addr().String(), ""), "test")
	if err == nil || !strings.Contains(err.Error(), "metrics listener") {
		t.Fatalf("a busy metrics address gave %v", err)
	}
	stop, err := Start(readerGiving(t, freeAddress(t), ""), "test")
	if err != nil {
		t.Fatalf("a start after the refusal failed: %v", err)
	}
	stop()
}

// TestAProfilingAddressInUseIsAnErrorAndClosesTheMetricsListener
//
//	tests: Start
//	behaviour: a profiling address already in use is an error, the metrics listener opened before it is closed
//	anti-test of: TestListenersServeAndStop
//	added: 2026-12-10
//
// A later start works.
func TestAProfilingAddressInUseIsAnErrorAndClosesTheMetricsListener(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	metrics := freeAddress(t)
	_, err = Start(readerGiving(t, metrics, busy.Addr().String()), "test")
	if err == nil || !strings.Contains(err.Error(), "profiling listener") {
		t.Fatalf("a busy profiling address gave %v", err)
	}
	probe, err := net.Listen("tcp", metrics)
	if err != nil {
		t.Fatalf("the metrics listener was left open: %v", err)
	}
	probe.Close()
	stop, err := Start(readerGiving(t, metrics, ""), "test")
	if err != nil {
		t.Fatalf("a start after the refusal failed: %v", err)
	}
	stop()
}

// TestMemoryStagesAreOnWhenTheVariableIsSet
//
//	tests: MemoryStagesEnabled
//	behaviour: memory stages are enabled when SLAYER_MEMORY_STAGES holds any value
//	added: 2026-12-10
func TestMemoryStagesAreOnWhenTheVariableIsSet(t *testing.T) {
	t.Setenv(MemoryStagesVariable, "1")
	if !MemoryStagesEnabled() {
		t.Error("memory stages were off with the variable set")
	}
}

// TestMemoryStagesAreOffWhenTheVariableIsEmpty
//
//	tests: MemoryStagesEnabled
//	behaviour: memory stages are off when SLAYER_MEMORY_STAGES is empty
//	anti-test of: TestMemoryStagesAreOnWhenTheVariableIsSet
//	added: 2026-12-10
func TestMemoryStagesAreOffWhenTheVariableIsEmpty(t *testing.T) {
	t.Setenv(MemoryStagesVariable, "")
	if MemoryStagesEnabled() {
		t.Error("memory stages were on with the variable empty")
	}
}
