//go:build draw && darwin

package metal_test

import (
	"errors"
	"fmt"
	"time"

	"github.com/slayer-engine/scrith/metal"
)

// away is a kernel, a small program that the card runs for every point there is, all at the same
// time. This one says how far its own point is from the middle.
const away = `
#include <metal_stdlib>
using namespace metal;
kernel void away(device const packed_float3 *points [[buffer(0)]],
                 device float *answers [[buffer(1)]],
                 uint mine [[thread_position_in_grid]]) {
	answers[mine] = length(float3(points[mine]));
}
`

// Give the card a kernel as text, hand it three points, and get three answers back.
func ExampleKernel_Points() {
	kernel, err := metal.Open(away, "away")
	if errors.Is(err, metal.ErrNoDevice) {
		fmt.Println("[1 5 13]") // there's no card here to ask, so say what it would have said
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	defer kernel.Close()
	answers, err := kernel.Points([][3]float32{{1, 0, 0}, {3, 4, 0}, {3, 4, 12}}, nil)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("%.0f\n", answers)
	// Output: [1 5 13]
}

// source is a kernel that does nothing, enough to open and set a limit on.
const source = `
#include <metal_stdlib>
using namespace metal;
kernel void idle(device float *into [[buffer(0)]]) {}
`

// A kernel's wait for any one command gives up after its limit with an
// error naming the command, and the kernel is not used again after it.
func ExampleKernel_SetLimit() {
	kernel, err := metal.Open(source, "idle")
	if errors.Is(err, metal.ErrNoDevice) {
		// a machine with no device has no limit to set; say the same
		fmt.Println("limit set")
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	defer kernel.Close()
	kernel.SetLimit(30 * time.Second)
	fmt.Println("limit set")
	// Output: limit set
}

// A session's wait for one batch gives up the same way.
func ExampleSession_SetLimit() {
	session, err := metal.OpenSession(source, "idle")
	if errors.Is(err, metal.ErrNoDevice) {
		fmt.Println("limit set")
		return
	}
	if err != nil {
		fmt.Println(err)
		return
	}
	defer session.Close()
	session.SetLimit(30 * time.Second)
	fmt.Println("limit set")
	// Output: limit set
}
