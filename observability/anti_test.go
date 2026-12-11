package observability

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// TestBoundedReporterWaitsForAnInitialThatReturns
//
//	tests: StartBoundedReporter
//	behaviour: an initial report that returns is waited for, and the final report is then delivered once
//	anti-test of: TestBoundedReporterDoesNotWaitForBlockedInitialOrSendLate
//	added: 2026-12-10
func TestBoundedReporterWaitsForAnInitialThatReturns(t *testing.T) {
	var initial, finals atomic.Int32
	stop := StartBoundedReporter(context.Background(), time.Hour, time.Second,
		func(context.Context) { initial.Add(1) }, nil,
		func(context.Context) { finals.Add(1) })
	if !waitUntil(func() bool { return initial.Load() == 1 }) {
		t.Fatal("the initial report did not run")
	}
	stop()
	if finals.Load() != 1 {
		t.Errorf("%d final reports, want one", finals.Load())
	}
}

// TestAReporterCallbackThatReturnsIsNotCounted
//
//	tests: reporterCallback
//	behaviour: a callback that returns is not counted as a failure
//	anti-test of: TestReporterCallbackPanicIsCountedAndDoesNotEscape
//	added: 2026-12-10
func TestAReporterCallbackThatReturnsIsNotCounted(t *testing.T) {
	before := SummaryFailures()
	reporterCallback(context.Background(), func(context.Context) {})
	if SummaryFailures() != before {
		t.Error("a callback that returned was counted as a failure")
	}
}

// TestAReporterThatDoesNotPanicLeavesNoFailure
//
//	tests: StartBoundedReporter
//	behaviour: a reporter whose callback returns runs and stops with no failure counted
//	anti-test of: TestReporterPanicDoesNotTerminateProcess
//	added: 2026-12-10
func TestAReporterThatDoesNotPanicLeavesNoFailure(t *testing.T) {
	before := SummaryFailures()
	ran := make(chan struct{})
	stop := StartBoundedReporter(context.Background(), time.Hour,
		time.Second, func(context.Context) { close(ran) }, nil, nil)
	<-ran
	stop()
	if SummaryFailures() != before {
		t.Error("a reporter that did not panic counted a failure")
	}
}

// TestAFreshCollectorSampleIsExported
//
//	tests: RegisterCollector, Handler
//	behaviour: a collector's sample under a name nothing else holds is exported
//	anti-test of: TestMetricNamesHaveOneType
//	added: 2026-12-10
func TestAFreshCollectorSampleIsExported(t *testing.T) {
	remove := RegisterCollector(func() []Sample {
		return []Sample{{Name: "test_fresh_collector_gauge", Value: 5}}
	})
	defer remove()
	if !strings.Contains(scraped(t), "test_fresh_collector_gauge 5\n") {
		t.Error("a sample under a fresh name was not exported")
	}
}

// TestARemoteProfilerIsRefusedAndNothingIsLeftListening
//
//	tests: Start
//	behaviour: a non-loopback profiler address is refused, and the metrics listener started before it is closed
//	anti-test of: TestProfilerListenerAndFailedStartCleanup
//	added: 2026-12-10
func TestARemoteProfilerIsRefusedAndNothingIsLeftListening(t *testing.T) {
	address := freeAddress(t)
	if _, err := Start(readerGiving(t, address, "0.0.0.0:1"), "test"); err == nil {
		t.Fatal("accepted non-loopback profiler")
	}
	probe, err := net.Listen("tcp", address)
	if err != nil {
		t.Fatalf("failed start leaked metrics listener: %v", err)
	}
	probe.Close()
}

// TestASamplerThatPanicsReportsNothing
//
//	tests: RegisterProcessMemorySampler
//	behaviour: a sampler that panics gives no reading, and invents none
//	anti-test of: TestOptionalProcessMemorySamplerRegistration
//	added: 2026-12-10
func TestASamplerThatPanicsReportsNothing(t *testing.T) {
	stop := RegisterProcessMemorySampler(func() ProcessMemory {
		panic("diagnostic failure")
	})
	defer stop()
	if got := registeredProcessMemory(); got.ResidentAvailable || got.FootprintAvailable {
		t.Errorf("failed sampler invented readings: %+v", got)
	}
}

// TestConcurrentReadsWithNoSamplerAreAlwaysUnavailable
//
//	tests: registeredProcessMemory
//	behaviour: with no sampler registered, readers on many goroutines all get no reading
//	anti-test of: TestProcessMemorySamplerConcurrentReadsAndUnregister
//	added: 2026-12-10
func TestConcurrentReadsWithNoSamplerAreAlwaysUnavailable(t *testing.T) {
	var readers sync.WaitGroup
	var invented atomic.Int32
	for range 4 {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for range 500 {
				if registeredProcessMemory().ResidentAvailable {
					invented.Add(1)
				}
			}
		}()
	}
	readers.Wait()
	if invented.Load() != 0 {
		t.Errorf("%d readings with no sampler registered", invented.Load())
	}
}

// TestAVendettaClientThatExitsCleanlyIsNotDelayed
//
//	tests: RunVendettaSummary
//	behaviour: a client that exits at once is no error, and not held for the pipe bound
//	anti-test of: TestVendettaClientWaitDelayBoundsInheritedPipe
//	added: 2026-12-10
func TestAVendettaClientThatExitsCleanlyIsNotDelayed(t *testing.T) {
	client := filepath.Join(t.TempDir(), "client")
	if err := os.WriteFile(client, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	err := RunVendettaSummary(context.Background(), client, "test", "test", "test")
	if err != nil || time.Since(start) > 10*time.Second {
		t.Errorf("a clean client gave %v after %v", err, time.Since(start))
	}
}

// TestSummaryBarkeepSaysWhenItIsNotCancelled
//
//	tests: summaryBarkeep.Send
//	behaviour: a Barkeep with nothing queued is sent the summary once when the context is live
//	anti-test of: TestSummaryBarkeepChecksCancellationBeforeSay
//	added: 2026-12-10
func TestSummaryBarkeepSaysWhenItIsNotCancelled(t *testing.T) {
	var posts atomic.Int32
	client := &http.Client{Transport: summaryRoundTrip(func(req *http.Request) (*http.Response, error) {
		if req.Method == http.MethodPost {
			posts.Add(1)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"queued":0}`))}, nil
	})}
	bar := summaryBarkeep{address: "http://127.0.0.1:1", kind: "test", client: client}
	sent, err := bar.Send(context.Background(), "text")
	if err != nil || !sent || posts.Load() != 1 {
		t.Errorf("sent %v, said %d times, error %v", sent, posts.Load(), err)
	}
}

// TestASummaryOfAnotherAppDoesNotLeadWithThisAppsName
//
//	tests: applicationSummary
//	behaviour: grissom's summary leads with grissom and not with slayer
//	anti-test of: TestSummariesFitVendettaAndLeadWithWork
//	added: 2026-12-10
func TestASummaryOfAnotherAppDoesNotLeadWithThisAppsName(t *testing.T) {
	message := applicationSummary("grissom")
	if strings.HasPrefix(message, "slayer: ") || !strings.HasPrefix(message, "grissom: ") {
		t.Errorf("grissom's summary leads with %q", message)
	}
}

// TestSummaryAcceptsALoopbackBarkeep
//
//	tests: validBarkeepAddress
//	behaviour: a plain http address on the loopback is a valid Barkeep
//	anti-test of: TestSummaryRejectsRemoteBarkeep
//	added: 2026-12-10
func TestSummaryAcceptsALoopbackBarkeep(t *testing.T) {
	if !validBarkeepAddress("http://127.0.0.1:1234") {
		t.Error("a loopback Barkeep was refused")
	}
}

// TestStoppingTheOnlySummaryDisablesObservations
//
//	tests: startSummary, Enabled
//	behaviour: observations are on while a summary runs and off once the only summary stops
//	anti-test of: TestSummaryRestartKeepsObservationsEnabled
//	added: 2026-12-10
func TestStoppingTheOnlySummaryDisablesObservations(t *testing.T) {
	barkeepAnswering(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"queued":0}`)
	})
	stop := startSummary("slayer", io.Discard, time.Hour, 0)
	if !Enabled() {
		stop()
		t.Fatal("a running summary left observations off")
	}
	stop()
	if Enabled() {
		t.Error("the only summary stopped and observations stayed on")
	}
}

// TestStoppingTheOnlyListenerDisablesObservations
//
//	tests: Start, Enabled
//	behaviour: observations are on while a listener runs and off once the only listener stops
//	anti-test of: TestListenerAndSummaryOwnIndependentObservations
//	added: 2026-12-10
func TestStoppingTheOnlyListenerDisablesObservations(t *testing.T) {
	stop, err := Start(readerGiving(t, freeAddress(t), ""), "slayer")
	if err != nil {
		t.Fatal(err)
	}
	if !Enabled() {
		stop()
		t.Fatal("a running listener left observations off")
	}
	stop()
	if Enabled() {
		t.Error("the only listener stopped and observations stayed on")
	}
}

// TestASummaryIsSentToALiveParent
//
//	tests: sendSummary
//	behaviour: a parent not cancelled is sent the summary, once, and the sink is stamped
//	anti-test of: TestASummaryIsNotSentToAParentAlreadyCancelled
//	added: 2026-12-10
func TestASummaryIsSentToALiveParent(t *testing.T) {
	var sent atomic.Int32
	stamps := make([]time.Time, 1)
	sendSummary(context.Background(), "slayer",
		[]summarySink{countingSink(t, &sent, nil)}, io.Discard, stamps, 0)
	if sent.Load() != 1 || stamps[0].IsZero() {
		t.Errorf("sent %d times, stamp %v; want once and stamped", sent.Load(),
			stamps[0])
	}
}

// TestASummaryIsSentAgainOnceItsSeparationHasPassed
//
//	tests: sendSummary
//	behaviour: a sink last sent to longer ago than the separation is sent to again
//	anti-test of: TestSummaryDoesNotRepeatImmediatelyAfterPeriodicSend
//	added: 2026-12-10
func TestASummaryIsSentAgainOnceItsSeparationHasPassed(t *testing.T) {
	var sent atomic.Int32
	stamps := []time.Time{time.Now().Add(-time.Hour)}
	sendSummary(context.Background(), "slayer",
		[]summarySink{countingSink(t, &sent, nil)}, io.Discard, stamps,
		time.Minute)
	if sent.Load() != 1 {
		t.Errorf("sent %d times after the separation passed, want once",
			sent.Load())
	}
}

// TestAnUnavailableReadingIsSaidUnavailableAndGivesNoBytes
//
//	tests: processReading.add
//	behaviour: a reading the platform did not give is flagged unavailable, with no bytes or CPU counter
//	anti-test of: TestProcessFootprintScrapeUsesAvailability
//	added: 2026-12-10
//
// It holds for each of the four readings.
func TestAnUnavailableReadingIsSaidUnavailableAndGivesNoBytes(t *testing.T) {
	gauges, counters := map[string]float64{}, map[string]float64{}
	processReading{}.add(gauges, counters)
	for _, name := range []string{"process_resident_memory", "process_physical_footprint",
		"process_peak_physical_footprint"} {
		if value, set := gauges[name+"_available"]; !set || value != 0 {
			t.Errorf("%s_available is %v, %v; want nought", name, value, set)
		}
		if _, set := gauges[name+"_bytes"]; set {
			t.Errorf("%s_bytes was given for an unavailable reading", name)
		}
	}
	if gauges["process_cpu_available"] != 0 || len(counters) != 0 {
		t.Errorf("cpu said %v with counters %v", gauges["process_cpu_available"], counters)
	}
}

// TestAnAvailableReadingIsSaidAvailableAndGivesItsBytes
//
//	tests: processReading.add
//	behaviour: a reading the platform gave is flagged available, with its bytes and CPU seconds
//	anti-test of: TestAnUnavailableReadingIsSaidUnavailableAndGivesNoBytes
//	added: 2026-12-10
//
// It holds for each of the four readings.
func TestAnAvailableReadingIsSaidAvailableAndGivesItsBytes(t *testing.T) {
	gauges, counters := map[string]float64{}, map[string]float64{}
	processReading{rss: 1, rssOK: true, cpuSeconds: 2, cpuOK: true, footprint: 3,
		footprintOK: true, peak: 4, peakOK: true}.add(gauges, counters)
	for name, want := range map[string]float64{"process_resident_memory": 1,
		"process_physical_footprint": 3, "process_peak_physical_footprint": 4} {
		if gauges[name+"_available"] != 1 || gauges[name+"_bytes"] != want {
			t.Errorf("%s: flag %v, bytes %v; want one and %v", name,
				gauges[name+"_available"], gauges[name+"_bytes"], want)
		}
	}
	if gauges["process_cpu_available"] != 1 || counters["process_cpu_seconds_total"] != 2 {
		t.Errorf("cpu said %v and %v", gauges["process_cpu_available"], counters)
	}
}

// TestAnotherAppsSummaryNamesNoPaintPhases
//
//	tests: applicationSummary
//	behaviour: with paint phases observed, only slayer's summary names them
//	anti-test of: TestSummaryShowsThePaintPhases
//	added: 2026-12-10
func TestAnotherAppsSummaryNamesNoPaintPhases(t *testing.T) {
	Observe("slayer_paint_capture_seconds", 0.25)
	if strings.Contains(applicationSummary("grissom"), "paint") {
		t.Error("grissom's summary names paint phases")
	}
}
