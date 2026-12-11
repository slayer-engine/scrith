package observability

import (
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// scraped is what the metrics handler serves now.
func scraped(t *testing.T) string {
	t.Helper()
	response := httptest.NewRecorder()
	Handler().ServeHTTP(response, httptest.NewRequest(http.MethodGet,
		"/metrics", nil))
	return response.Body.String()
}

// TestAMetricStaysTheKindThatNamedItFirst
//
//	tests: Set, Add, Observe
//	behaviour: a name taken as a counter, a histogram or a gauge is not taken again as another kind
//	added: 2026-12-10
//
// A name is not taken again as a part of a histogram either.
func TestAMetricStaysTheKindThatNamedItFirst(t *testing.T) {
	Add("kinds_counter", 1)
	Set("kinds_counter", 9)
	Observe("kinds_counter", 1)
	Observe("kinds_hist", 1)
	Set("kinds_hist", 9)
	Add("kinds_hist", 9)
	Add("kinds_hist_count", 5)
	Observe("kinds_hist_sum", 1)
	Set("kinds_gauge", 3)
	Observe("kinds_gauge", 1)
	Set("kinds_gauge_with_part_bucket", 1)
	Observe("kinds_gauge_with_part", 1)
	Add("kinds_counter_with_part_sum", 1)
	Observe("kinds_counter_with_part", 1)
	Observe("kinds_histogram_part_count", 1)
	Observe("kinds_histogram_part", 1)
	text := scraped(t)
	for _, want := range []string{
		"# TYPE kinds_counter counter\nkinds_counter 1\n",
		"# TYPE kinds_hist histogram\n",
		"kinds_hist_count 1\n",
		"kinds_hist_sum 1\n",
		"# TYPE kinds_gauge gauge\nkinds_gauge 3\n",
		"# TYPE kinds_histogram_part_count histogram\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the scrape lacks %q", want)
		}
	}
	for _, unwanted := range []string{
		"# TYPE kinds_counter histogram", "# TYPE kinds_hist gauge",
		"# TYPE kinds_hist counter", "# TYPE kinds_gauge histogram",
		"# TYPE kinds_gauge_with_part histogram",
		"# TYPE kinds_counter_with_part histogram",
		"# TYPE kinds_histogram_part histogram",
	} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the scrape has %q", unwanted)
		}
	}
}

// TestEachKindOfMetricHasItsOwnNames
//
//	tests: Set, Add, Observe
//	behaviour: a gauge, a counter and a histogram on three different names are each exported as its own kind
//	anti-test of: TestAMetricStaysTheKindThatNamedItFirst
//	added: 2026-12-10
func TestEachKindOfMetricHasItsOwnNames(t *testing.T) {
	Set("kinds_own_gauge", 2)
	Add("kinds_own_counter", 3)
	Observe("kinds_own_hist", 0.2)
	text := scraped(t)
	for _, want := range []string{
		"# TYPE kinds_own_gauge gauge\nkinds_own_gauge 2\n",
		"# TYPE kinds_own_counter counter\nkinds_own_counter 3\n",
		"# TYPE kinds_own_hist histogram\n", "kinds_own_hist_count 1\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the scrape lacks %q", want)
		}
	}
}

// TestARefusedMetricIsNotExported
//
//	tests: Set, Add, Observe
//	behaviour: a reserved prefix, a value not finite, or a negative counter or histogram amount is not recorded
//	anti-test of: TestEachKindOfMetricHasItsOwnNames
//	added: 2026-12-10
func TestARefusedMetricIsNotExported(t *testing.T) {
	for _, each := range []struct {
		name  string
		value float64
	}{
		{"", 1},
		{"go_kinds_refused", 1},
		{"process_kinds_refused", 1},
		{"observability_summary_failures_total", 1},
		{"observability_summary_log_dropped_total", 1},
		{"kinds_refused_nan", math.NaN()},
		{"kinds_refused_inf", math.Inf(1)},
		{"kinds_refused_negative", -1},
	} {
		Set(each.name, each.value)
		Add(each.name, each.value)
		Observe(each.name, each.value)
	}
	Set("kinds_refused_negative_gauge", -1)
	text := scraped(t)
	for _, unwanted := range []string{
		"go_kinds_refused", "process_kinds_refused", "kinds_refused_nan",
		"kinds_refused_inf", "# TYPE kinds_refused_negative counter",
		"# TYPE kinds_refused_negative histogram",
		"observability_summary_failures_total -", "# TYPE  ",
	} {
		if strings.Contains(text, unwanted) {
			t.Errorf("the scrape has %q", unwanted)
		}
	}
	if !strings.Contains(text, "kinds_refused_negative_gauge -1\n") {
		t.Error("a negative gauge was refused; a gauge may be negative")
	}
}

// TestANilCollectorRegistersNothing
//
//	tests: RegisterCollector
//	behaviour: registering no collector adds none, and its remover does nothing
//	anti-test of: TestCollectorCanBeRemoved
//	added: 2026-12-10
func TestANilCollectorRegistersNothing(t *testing.T) {
	registry.RLock()
	before := len(registry.collectors)
	registry.RUnlock()
	remove := RegisterCollector(nil)
	remove()
	registry.RLock()
	after := len(registry.collectors)
	registry.RUnlock()
	if before != after {
		t.Errorf("a nil collector changed the count from %d to %d", before,
			after)
	}
}
