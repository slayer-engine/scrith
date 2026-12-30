//go:build draw && darwin

package metal

import (
	"errors"
	"testing"
)

// firstNumber is a points kernel that reads no parameters: it gives back each
// point's first number
const firstNumber = `
#include <metal_stdlib>
using namespace metal;
kernel void first(device const float *points [[buffer(0)]],
                  device float *out [[buffer(1)]],
                  uint at [[thread_position_in_grid]]) {
	out[at] = points[at * 3];
}
`

// TestAKernelWithNoParamsRunsOverPoints
//
//	tests: Kernel.Points
//	behaviour: a points kernel that reads no parameters gives back the first number of each point
//	added: 2026-11-01
func TestAKernelWithNoParamsRunsOverPoints(t *testing.T) {
	kernel, err := Open(firstNumber, "first")
	if errors.Is(err, ErrNoDevice) {
		t.Skip("no gpu here")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer kernel.Close()
	points := [][3]float32{{1, 9, 9}, {2, 9, 9}, {3, 9, 9}}
	out, err := kernel.Points(points, nil)
	if err != nil {
		t.Fatal(err)
	}
	for index, point := range points {
		if out[index] != point[0] {
			t.Fatalf("point %d gave %v, want %v", index, out[index],
				point[0])
		}
	}
}
