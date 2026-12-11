//go:build !darwin

package observability

import "testing"

// TestUnavailableProcessUsageDoesNotClaimMeasurements
//
//	tests: processUsage
//	behaviour: where the platform gives no process usage none is reported
//	anti-test of: TestCurrentProcessUsageReportsResidentAndCumulativeCPU
//	added: 2026-11-18
func TestUnavailableProcessUsageDoesNotClaimMeasurements(t *testing.T) {
	rss, rssOK, cpu, cpuOK := processUsage()
	if rss != 0 || rssOK || cpu != 0 || cpuOK {
		t.Fatalf("unsupported process usage reported a value: %d %v %v %v", rss, rssOK, cpu, cpuOK)
	}
}

// TestUnavailableFootprintDoesNotClaimMeasurements
//
//	tests: processFootprint
//	behaviour: where the platform gives no footprint none is reported
//	anti-test of: TestPhysicalFootprintCurrentAndLifetimePeak
//	added: 2026-11-18
func TestUnavailableFootprintDoesNotClaimMeasurements(t *testing.T) {
	current, currentOK, peak, peakOK := processFootprint()
	if current != 0 || currentOK || peak != 0 || peakOK {
		t.Fatalf("unsupported footprint reported a value: %d %v %d %v", current, currentOK, peak, peakOK)
	}
}
