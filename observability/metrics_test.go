package observability

import (
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCollectorCanBeRemoved
//
//	tests: RegisterCollector
//	behaviour: a collector's samples are exported until its remover is called
//	added: 2026-11-18
func TestCollectorCanBeRemoved(t *testing.T) {
	remove := RegisterCollector(func() []Sample { return []Sample{{Name: "test_removable_gauge", Value: 1}} })
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if !strings.Contains(response.Body.String(), "test_removable_gauge 1") {
		t.Fatal("collector missing")
	}
	remove()
	response = httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if strings.Contains(response.Body.String(), "test_removable_gauge") {
		t.Fatal("removed collector still exported")
	}
}

// TestProcessFootprintScrapeUsesAvailability
//
//	tests: Handler
//	behaviour: a scrape says whether each footprint is available and gives its bytes only where it is
//	added: 2026-11-18
func TestProcessFootprintScrapeUsesAvailability(t *testing.T) {
	_, currentOK, _, peakOK := processFootprint()
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	text := response.Body.String()
	for _, sample := range []struct {
		name      string
		available bool
	}{
		{"process_physical_footprint", currentOK},
		{"process_peak_physical_footprint", peakOK},
	} {
		flag := "0"
		if sample.available {
			flag = "1"
		}
		if !strings.Contains(text, sample.name+"_available "+flag+"\n") {
			t.Fatalf("missing availability for %s: %s", sample.name, text)
		}
		if strings.Contains(text, sample.name+"_bytes ") != sample.available {
			t.Fatalf("incorrect footprint value for %s: %s", sample.name, text)
		}
	}
}

// TestMetricNamesHaveOneType
//
//	tests: Set, Add, Observe, RegisterCollector, Handler
//	behaviour: a name shared by a gauge, a counter, a histogram and a collector is exported as one type, the first
//	added: 2026-11-18
func TestMetricNamesHaveOneType(t *testing.T) {
	Set("test_type_collision", 7)
	Add("test_type_collision", 5)
	Observe("test_type_collision", 2)
	Observe("test_long_render_seconds", 1200)
	Set("test_long_render_seconds_count", 999)
	remove := RegisterCollector(func() []Sample {
		return []Sample{{Name: "test_type_collision", Value: 42}, {Name: "test_long_render_seconds_count", Value: 999}}
	})
	defer remove()
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	text := response.Body.String()
	if strings.Count(text, "# TYPE test_type_collision ") != 1 || !strings.Contains(text, "test_type_collision 7\n") {
		t.Fatalf("conflicting types: %s", text)
	}
	if !strings.Contains(text, "test_long_render_seconds_bucket{le=\"1200\"} 1\n") || strings.Count(text, "test_long_render_seconds_count ") != 1 {
		t.Fatalf("histogram collision: %s", text)
	}
}

// TestProfilerListenerAndFailedStartCleanup
//
//	tests: Start
//	behaviour: a loopback profiler is served, a second start on its address is refused, and stop frees the address
//	added: 2026-11-18
func TestProfilerListenerAndFailedStartCleanup(t *testing.T) {
	profileAddress := freeAddress(t)
	stop, err := Start(readerGiving(t, "", profileAddress), "test")
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.Get("http://" + profileAddress + "/debug/pprof/")
	if err != nil {
		stop()
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusOK {
		stop()
		t.Fatalf("profiler status %d", response.StatusCode)
	}
	if _, err := Start(readerGiving(t, "", profileAddress), "test"); err == nil {
		stop()
		t.Fatal("accepted overlapping start")
	}
	stop()
	stop()
	probe, err := net.Listen("tcp", profileAddress)
	if err != nil {
		t.Fatalf("stop leaked profiler listener: %v", err)
	}
	probe.Close()
}

// TestListenersServeAndStop
//
//	tests: Start
//	behaviour: a metrics listener marks observations on and serves a scrape; stop closes it and marks them off
//	added: 2026-11-18
func TestListenersServeAndStop(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	stop, err := Start(readerGiving(t, address, ""), "test")
	if err != nil {
		t.Fatal(err)
	}
	if !Enabled() {
		t.Fatal("listener not marked enabled")
	}
	response, err := http.Get("http://" + address + "/metrics")
	if err != nil {
		stop()
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || !strings.Contains(string(body), "test_observability_up 1") {
		stop()
		t.Fatalf("bad scrape: %s (%v)", body, err)
	}
	stop()
	if Enabled() {
		t.Fatal("listener still marked enabled")
	}
	if response, err = http.Get("http://" + address + "/metrics"); err == nil {
		response.Body.Close()
		t.Fatal("listener still serving")
	}
}

// TestMetricsExposeValuesAndHistogram
//
//	tests: Set, Add, Observe, Handler
//	behaviour: a scrape shows the gauge, counter, histogram and collector samples and Go's own, not the profiler
//	added: 2026-11-18
func TestMetricsExposeValuesAndHistogram(t *testing.T) {
	Set("test_queue_depth", 3)
	Add("test_completed_total", 2)
	Observe("test_frame_seconds", 0.02)
	Observe("test_frame_seconds", 0.2)
	RegisterCollector(func() []Sample { return []Sample{{Name: "test_host_available", Value: 1}} })
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status %d", w.Code)
	}
	for _, want := range []string{
		"test_queue_depth 3\n", "test_completed_total 2\n",
		"test_frame_seconds_bucket{le=\"0.05\"} 1\n",
		"test_frame_seconds_bucket{le=\"+Inf\"} 2\n",
		"test_frame_seconds_count 2\n", "test_host_available 1\n",
		"go_goroutines ", "go_gomaxprocs ", "go_memstats_heap_alloc_bytes ",
	} {
		if !strings.Contains(w.Body.String(), want) {
			t.Errorf("missing %q in %s", want, w.Body.String())
		}
	}
	w = httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/debug/pprof/", nil))
	if w.Code != http.StatusNotFound {
		t.Fatalf("pprof exposed on metrics endpoint: %d", w.Code)
	}
}

// TestInvalidNamesAndValuesAreNotExported
//
//	tests: Set, Add, RegisterCollector, Handler
//	behaviour: a name with a space or a newline never reaches the scrape, from a metric or a collector
//	anti-test of: TestMetricsExposeValuesAndHistogram
//	added: 2026-11-18
func TestInvalidNamesAndValuesAreNotExported(t *testing.T) {
	Set("bad name", 1)
	Add("bad\nname", 1)
	RegisterCollector(func() []Sample { return []Sample{{Name: "bad name", Value: 2}} })
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if strings.Contains(w.Body.String(), "bad name") || strings.Contains(w.Body.String(), "bad\nname") {
		t.Fatal("invalid metric reached output")
	}
}
