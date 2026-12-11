package optics

import (
	"math"
	"testing"
)

// TestNewRefusesSamplesWhoseSpectrumOverflows
//
//	tests: New
//	behaviour: finite samples whose transform passes the largest float64 give no field
//	anti-test of: TestAtZeroReturnsExactIndependentCopy
//	added: 2026-12-10
//
// Two samples of three quarters of the largest float64 add past it.
func TestNewRefusesSamplesWhoseSpectrumOverflows(test *testing.T) {
	cfg := config(2, 2, 1, 1, 0.5)
	large := 0.75 * math.MaxFloat64
	samples := []complex128{complex(large, 0), complex(large, 0), 0, 0}
	if field, err := New(cfg, samples); err == nil || field != nil {
		test.Fatalf("New returned (%v, %v), want no field and an error",
			field, err)
	}
}
