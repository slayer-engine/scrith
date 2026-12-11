package observability

import (
	"strings"
	"testing"
)

// TestSummaryShowsThePaintPhases
//
//	tests: applicationSummary
//	behaviour: slayer's summary names the paint capture and prepare phases once observed, and still fits its budget
//	added: 2026-12-07
func TestSummaryShowsThePaintPhases(t *testing.T) {
	Observe("slayer_paint_capture_seconds", 0.25)
	Observe("slayer_paint_prepare_seconds", 0.5)
	message := applicationSummary("slayer")
	for _, want := range []string{"paint capture ", "prepare "} {
		if !strings.Contains(message, want) {
			t.Fatalf("summary lacks %q: %s", want, message)
		}
	}
	if strings.Contains(message, "paint capture ?") || strings.Contains(message, "prepare ?") {
		t.Fatalf("observed phases show as unknown: %s", message)
	}
	if len(message) > 190 || !strings.Contains(message, "CPU time ") {
		t.Fatalf("summary lost its tail (%d bytes): %s", len(message), message)
	}
}
