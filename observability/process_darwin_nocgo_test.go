//go:build darwin && !cgo

package observability

import "testing"

// TestNoCGOMemoryIsGoneOnceItsSamplerStops
//
//	tests: processUsage, processFootprint
//	behaviour: once the registered sampler is stopped the resident size and footprints are unavailable again
//	anti-test of: TestNoCGOProcessCPUAndOptionalMemory
//	added: 2026-12-10
func TestNoCGOMemoryIsGoneOnceItsSamplerStops(t *testing.T) {
	stop := RegisterProcessMemorySampler(func() ProcessMemory {
		return ProcessMemory{ResidentBytes: 12, ResidentAvailable: true,
			FootprintBytes: 24, FootprintAvailable: true}
	})
	stop()
	_, rssOK, _, _ := processUsage()
	_, currentOK, _, _ := processFootprint()
	if rssOK || currentOK {
		t.Errorf("a stopped sampler still gave memory: %v %v", rssOK, currentOK)
	}
}

// TestNoCGOProcessCPUAndOptionalMemory
//
//	tests: processUsage, processFootprint
//	behaviour: without cgo the CPU time is read, and memory is given only while a sampler is registered
//	added: 2026-11-18
func TestNoCGOProcessCPUAndOptionalMemory(t *testing.T) {
	_, rssOK, cpu, cpuOK := processUsage()
	if rssOK || !cpuOK || cpu < 0 {
		t.Fatalf("unregistered process reading: RSS available %v, CPU %v (%v)", rssOK, cpu, cpuOK)
	}
	stop := RegisterProcessMemorySampler(func() ProcessMemory {
		return ProcessMemory{ResidentBytes: 12, ResidentAvailable: true,
			FootprintBytes: 24, FootprintAvailable: true, PeakFootprintBytes: 40, PeakFootprintAvailable: true}
	})
	defer stop()
	rss, rssOK, _, _ := processUsage()
	current, currentOK, peak, peakOK := processFootprint()
	if !rssOK || rss != 12 || !currentOK || current != 24 || !peakOK || peak != 40 {
		t.Fatalf("registered memory: %d %v %d %v %d %v", rss, rssOK, current, currentOK, peak, peakOK)
	}
}
