package observability

import (
	"sync"
	"testing"
)

// TestOptionalProcessMemorySamplerRegistration
//
//	tests: RegisterProcessMemorySampler
//	behaviour: with no sampler there is no reading, the first registered is kept, stopping twice is harmless
//	added: 2026-11-18
func TestOptionalProcessMemorySamplerRegistration(t *testing.T) {
	if got := registeredProcessMemory(); got.ResidentAvailable {
		t.Fatal("unregistered sampler reported a value")
	}
	stop := RegisterProcessMemorySampler(func() ProcessMemory {
		return ProcessMemory{ResidentBytes: 123, ResidentAvailable: true}
	})
	other := RegisterProcessMemorySampler(func() ProcessMemory {
		return ProcessMemory{ResidentBytes: 999, ResidentAvailable: true}
	})
	other()
	if got := registeredProcessMemory(); !got.ResidentAvailable || got.ResidentBytes != 123 {
		t.Fatalf("duplicate registration displaced sampler: %+v", got)
	}
	stop()
	stop()
	if got := registeredProcessMemory(); got.ResidentAvailable {
		t.Fatalf("unregistered sampler remained active: %+v", got)
	}
}

// TestProcessMemorySamplerConcurrentReadsAndUnregister
//
//	tests: RegisterProcessMemorySampler
//	behaviour: readers on many goroutines and a sampler registered and stopped over and over do not race
//	added: 2026-11-18
func TestProcessMemorySamplerConcurrentReadsAndUnregister(t *testing.T) {
	var workers sync.WaitGroup
	for range 4 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 500 {
				_ = registeredProcessMemory()
			}
		}()
	}
	for range 100 {
		stop := RegisterProcessMemorySampler(func() ProcessMemory {
			return ProcessMemory{ResidentBytes: 123, ResidentAvailable: true}
		})
		stop()
	}
	workers.Wait()
}
