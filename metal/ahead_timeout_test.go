//go:build draw && darwin

package metal

import (
	"encoding/binary"
	"errors"
	"strings"
	"testing"
	"time"
)

// overSpin is a grid kernel that spins once in the first band, and as
// many times as the first word of its one input says in every band after,
// over a hierarchy, so a hierarchy built over that input can be rebuilt
// while a long band is drawn ahead.
const overSpin = `
#include <metal_stdlib>
#include <metal_raytracing>
using namespace metal;
using namespace metal::raytracing;
kernel void probe(device const uint *times [[buffer(0)]],
                  device float *out [[buffer(1)]],
                  constant uint2 &origin [[buffer(2)]],
                  acceleration_structure<instancing> scene [[buffer(3)]],
                  uint2 at [[thread_position_in_grid]],
                  uint2 grid [[threads_per_grid]]) {
	float held = float(at.x);
	uint count = origin.y > 0 ? times[0] : 1;
	for (uint k = 0; k < count; k++) {
		held = sin(held) + cos(held);
	}
	out[at.y * grid.x + at.x] = held;
}
`

// bandedLate is banded, but spins for the times its input says only from
// the ninth row on, so a picture of rows of four has two quick bands and
// then a long one.
const bandedLate = `
#include <metal_stdlib>
using namespace metal;
kernel void banded(device const uint *times [[buffer(0)]],
                   device float4 *out [[buffer(1)]],
                   constant uint2 &origin [[buffer(2)]],
                   uint2 at [[thread_position_in_grid]],
                   uint2 grid [[threads_per_grid]]) {
	float held = float(at.x);
	uint count = origin.y >= 8 ? times[0] : 1;
	for (uint k = 0; k < count; k++) {
		held = sin(held) + cos(held);
	}
	out[at.y * grid.x + at.x] = float4(held, at.y + origin.y, 0, 0);
}
`

// spinVertices is the test triangle with its first word set to a number
// of trips: a finite number, so the plan takes it as a vertex, and the
// number the overSpin kernel spins for when its input holds the vertices.
func spinVertices(trips uint32) []byte {
	vertices := triangleData()
	binary.LittleEndian.PutUint32(vertices, trips)
	return vertices
}

// rebuiltAheadOf opens the overSpin kernel under a tight limit, a stream
// of one input holding spinVertices(first), a hierarchy built over it, and
// draws the stream's two one-row bands: from the consumer of the first,
// while the second is in flight, it rebuilds the hierarchy over
// spinVertices(second), and says how many bytes that sent and its error.
func rebuiltAheadOf(t *testing.T, first, second uint32) (int64, error) {
	t.Helper()
	waitForIdleDevice(t)
	kernel, err := Open(overSpin, "probe")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(300 * time.Millisecond)
	kernel.FixBands(1)
	stream, err := kernel.OpenGrid(1, 2, 1, 1, [][]byte{spinVertices(first)})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	plan, root := overPlan(t, spinVertices(first))
	if _, err := kernel.RebuildOver(plan, root, stream, 0); err != nil {
		t.Fatal(err)
	}
	moved, movedRoot := overPlan(t, spinVertices(second))
	var sent int64
	var rebuilt error
	// the drawing is left without its band, which the rebuild waited out
	// itself, and its own error is not what is looked at
	_ = stream.DrawBands(func(row, _ int, _ []float32) error {
		if row == 0 {
			sent, rebuilt = kernel.RebuildOver(moved, movedRoot, stream, 0)
		}
		return nil
	})
	return sent, rebuilt
}

// TestARebuildOverAnInputWhileABandIsAheadSendsTheMovedBytes
//
//	tests: Kernel.RebuildOver, GridStream.Refresh
//	behaviour: a rebuild over an input with a band ahead waits that band out and sends the moved vertices
//	added: 2026-12-10
//
// The band drawn ahead is brief, and the moved vertices are sent whole.
func TestARebuildOverAnInputWhileABandIsAheadSendsTheMovedBytes(t *testing.T) {
	sent, err := rebuiltAheadOf(t, brief, brief+1)
	if err != nil || sent != int64(len(triangleData())) {
		t.Fatalf("the rebuild sent %d bytes (%v), want %d", sent, err,
			len(triangleData()))
	}
}

// TestARebuildOverAnInputWhileABandAheadTimesOutIsAnError
//
//	tests: Kernel.RebuildOver, GridStream.Refresh
//	behaviour: a rebuild over an input with a band ahead that outruns the limit is refused and sends nothing
//	anti-test of: TestARebuildOverAnInputWhileABandIsAheadSendsTheMovedBytes
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-12-10
//
// The refusal carries that band's timeout. It runs in its own process, as
// the abandoning tests all do.
func TestARebuildOverAnInputWhileABandAheadTimesOutIsAnError(t *testing.T) {
	if inAChild(t) {
		return
	}
	sent, err := rebuiltAheadOf(t, long, long+1)
	if err == nil || !strings.Contains(err.Error(), "did not complete") {
		t.Fatalf("the rebuild gave %v, want the band's timeout", err)
	}
	if sent != 0 {
		t.Errorf("a refused rebuild sent %d bytes", sent)
	}
}

// stoppedAheadOf draws a picture of three bands of four rows, the third
// spinning for trips, under a tight limit: from the consumer of the first
// it asks that the next wait be stopped for the display, which has the
// third, drawn ahead, waited out and dropped. It gives the drawing's error.
func stoppedAheadOf(t *testing.T, trips uint32) error {
	t.Helper()
	waitForIdleDevice(t)
	kernel, err := Open(bandedLate, "banded")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(300 * time.Millisecond)
	kernel.FixBands(4)
	given := binary.LittleEndian.AppendUint32(nil, trips)
	stream, err := kernel.OpenGrid(64, 12, 4, 4, [][]byte{given})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	return stream.DrawBands(func(row, _ int, _ []float32) error {
		if row == 0 {
			kernel.pretendStops = 1
		}
		return nil
	})
}

// TestAStopThenABandAheadThatCompletesDrawsOn
//
//	tests: Kernel.GridBands, bandDrawing.await
//	behaviour: a wait stopped for the display, with a brief band ahead, waits it out and draws every row
//	added: 2026-12-10
//
// The stopped rows are sent again, and there is no error.
func TestAStopThenABandAheadThatCompletesDrawsOn(t *testing.T) {
	if err := stoppedAheadOf(t, brief); err != nil {
		t.Fatalf("a stop with a brief band ahead gave %v", err)
	}
}

// TestAStopThenABandAheadThatTimesOutFailsTheDrawing
//
//	tests: Kernel.GridBands, bandDrawing.await
//	behaviour: a wait stopped for the display, with a band ahead over the limit, fails the drawing
//	anti-test of: TestAStopThenABandAheadThatCompletesDrawsOn
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-12-10
//
// The failure is that band's timeout, and it names the band's rows. It runs
// in its own process, as the abandoning tests all do.
func TestAStopThenABandAheadThatTimesOutFailsTheDrawing(t *testing.T) {
	if inAChild(t) {
		return
	}
	err := stoppedAheadOf(t, long)
	if err == nil || errors.Is(err, errPretendStop) {
		t.Fatalf("a stop with a long band ahead gave %v, want its timeout", err)
	}
	for _, want := range []string{"rows 8 to 11", "did not complete"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the error is %q; want it to say %q", err, want)
		}
	}
}
