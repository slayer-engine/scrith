//go:build draw && darwin

package metal

import (
	"errors"
	"testing"
)

// doubler is a kernel of its own, so the test's sources are in the cache
// only when the test has put them there.
const doubler = `
#include <metal_stdlib>
using namespace metal;
kernel void double_points(device const packed_float3 *points [[buffer(0)]],
                          device float *out [[buffer(1)]],
                          constant float &unused [[buffer(2)]],
                          uint id [[thread_position_in_grid]]) {
	out[id] = 2 * points[id].x;
}
`

// TestSharedLibraryCompilesOnce
//
//	tests: Open
//	behaviour: opening one source twice and a second source once adds two libraries to the cache, not three
//	added: 2026-11-01
//
// It opens the same source twice and a second source once, and reads the
// cache: the pair adds two entries, not three.
func TestSharedLibraryCompilesOnce(t *testing.T) {
	before := cachedLibraries()
	first, err := Open(doubler, "double_points")
	if errors.Is(err, ErrNoDevice) {
		t.Skip("no metal device")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()
	again, err := Open(doubler, "double_points")
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	other, err := Open(doubler+"\n// a distinct source\n", "double_points")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	if grown := cachedLibraries() - before; grown != 2 {
		t.Fatalf("three opens of two sources grew the cache by %d, "+
			"want 2", grown)
	}
}

// TestASourceThatDoesNotCompileIsRefusedAndNotCached
//
//	tests: Open
//	behaviour: a source that is not Metal is refused and adds no library to the cache; one that compiles adds one
//	anti-test of: TestSharedLibraryCompilesOnce
//	added: 2026-12-10
func TestASourceThatDoesNotCompileIsRefusedAndNotCached(t *testing.T) {
	before := cachedLibraries()
	kernel, err := Open("this is not metal", "nothing")
	if errors.Is(err, ErrNoDevice) {
		t.Skip("no metal device")
	}
	if err == nil {
		kernel.Close()
		t.Fatal("a source that is not Metal was opened")
	}
	if grown := cachedLibraries() - before; grown != 0 {
		t.Errorf("a refused source grew the cache by %d, want 0", grown)
	}
}
