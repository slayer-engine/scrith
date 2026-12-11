//go:build draw && darwin

package metal

import (
	"math"
	"testing"
)

// the most nodes and instances the signed native range and the host's
// staging products both allow
var (
	mostNodes     = min(math.MaxInt32, math.MaxInt/3)
	mostInstances = min(math.MaxInt32, math.MaxInt/12)
)

// TestAccelerationStagingAcceptsTheExactCapacities
//
//	tests: accelerationCounts
//	behaviour: the largest node and instance counts that the native range and staging products allow are accepted
//	added: 2026-11-09
//
// The native range is signed. These are integer representation boundaries, not large allocations or GPU jobs.
func TestAccelerationStagingAcceptsTheExactCapacities(test *testing.T) {
	if !accelerationCounts(mostNodes, mostInstances) {
		test.Fatal("the exact representable capacities were refused")
	}
}

// TestAccelerationStagingRefusesCountsPastTheRange
//
//	tests: accelerationCounts
//	behaviour: one node or one instance more than the capacity, and a negative count, are each refused
//	anti-test of: TestAccelerationStagingAcceptsTheExactCapacities
//	added: 2026-11-09
func TestAccelerationStagingRefusesCountsPastTheRange(test *testing.T) {
	nodes, instances := mostNodes, mostInstances
	for _, counts := range [][2]int{
		{nodes + 1, 0}, {0, instances + 1}, {-1, 0}, {0, -1},
	} {
		if accelerationCounts(counts[0], counts[1]) {
			test.Fatal("unrepresentable staging count accepted", counts)
		}
	}
}

// TestAccelerationNodeWordsAcceptTheSignedMaximum
//
//	tests: accelerationRange
//	behaviour: a node whose first and count words are the largest signed 32-bit number is accepted
//	added: 2026-11-09
func TestAccelerationNodeWordsAcceptTheSignedMaximum(test *testing.T) {
	if !accelerationRange(math.MaxInt32, math.MaxInt32) {
		test.Fatal("exact signed native words refused")
	}
}

// TestAccelerationNodeWordsAreCheckedBeforeNarrowing
//
//	tests: accelerationRange
//	behaviour: a first or count word one past the signed 32-bit maximum, or negative, is refused
//	anti-test of: TestAccelerationNodeWordsAcceptTheSignedMaximum
//	added: 2026-11-09
func TestAccelerationNodeWordsAreCheckedBeforeNarrowing(test *testing.T) {
	for _, words := range [][2]int{
		{math.MaxInt32 + 1, 0}, {0, math.MaxInt32 + 1},
		{-1, 0}, {0, -1},
	} {
		if accelerationRange(words[0], words[1]) {
			test.Fatal("node word would truncate at the C boundary", words)
		}
	}
}
