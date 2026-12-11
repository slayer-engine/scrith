//go:build draw && darwin

package metal

import (
	"encoding/binary"
	"errors"
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// abandonedChild marks the child process of a test that abandons a
// command on purpose.
const abandonedChild = "SLAYER_METAL_ABANDONED_CHILD"

// inAChild runs the calling test again in its own child process and says
// whether it did, so the test returns at once. When an abandoned command
// ends, the driver autoreleases objects with no pool, and the child's exit
// takes that with it, so the watched run of
// TestNothingIsAutoreleasedWithNoPool judges only our own calls. Inside the
// child it returns false and the test runs.
func inAChild(t *testing.T) bool {
	t.Helper()
	if os.Getenv(abandonedChild) != "" {
		return false
	}
	args := []string{"-test.run=^" + t.Name() + "$", "-test.v"}
	if dir := flag.Lookup("test.gocoverdir"); testing.CoverMode() != "" &&
		dir != nil && dir.Value.String() != "" {
		args = append(args, "-test.gocoverdir="+dir.Value.String())
	}
	child := exec.Command(os.Args[0], args...)
	child.Env = append(os.Environ(), abandonedChild+"=YES")
	out, err := child.CombinedOutput()
	if err != nil {
		t.Fatalf("in its own process: %v\n%s", err, out)
	}
	if strings.Contains(string(out), "--- SKIP") {
		t.Skip("no gpu here")
	}
	return true
}

// spinning is a kernel that adds to a number as many times as the
// params say, so a test sets how long one command runs on the device.
const spinning = `
#include <metal_stdlib>
using namespace metal;
kernel void spin(device const float *in [[buffer(0)]],
                 device float *out [[buffer(1)]],
                 constant uint &times [[buffer(2)]],
                 uint at [[thread_position_in_grid]]) {
	float held = in[at];
	for (uint k = 0; k < times; k++) {
		held = sin(held) + cos(held);
	}
	out[at] = held;
}
kernel void spun(device float *into [[buffer(0)]],
                 constant uint &times [[buffer(1)]],
                 uint at [[thread_position_in_grid]]) {
	float held = into[at];
	for (uint k = 0; k < times; k++) {
		held = sin(held) + cos(held);
	}
	into[at] = held;
}
`

// brief is a few trips round the loop, over at once; long is trips enough
// to keep the device busy for seconds, measured with
// `go test -run TestALongCommand -v ./metal/`.
const (
	brief = 1000
	long  = 60000000
)

// trips is the params bytes for a number of trips round the loop.
func trips(count uint32) []byte {
	return binary.LittleEndian.AppendUint32(nil, count)
}

// idleWait is the longest a test waits for the device to finish what an
// earlier test left running; chosen: far past the seconds a long command
// takes, so a device that never drains is the failure.
const idleWait = 2 * time.Minute

// waitForIdleDevice returns when the device has run everything queued
// before it. A command that outruns its limit is abandoned by the kernel
// but not stopped, since Metal cannot cancel a command in flight, and the
// device runs the queues of every kernel in the process one after another.
// So the long command one timeout test abandons (and the band a cancelled
// wait leaves) makes the next test's brief command wait behind it, past a
// limit of 0.3 s, when the whole package runs and not when a test runs
// alone. A test with a tight limit calls this first.
func waitForIdleDevice(t *testing.T) {
	t.Helper()
	made, err := OpenSession(spinning, "spun")
	requireDevice(t, err)
	defer made.Close()
	made.SetLimit(idleWait)
	into, err := made.Buffer(64)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.Dispatch("spun", 64, 1, trips(brief), into); err != nil {
		t.Fatal(err)
	}
	begun := time.Now()
	if err := made.Commit(); err != nil {
		t.Fatalf("the device did not go idle within %v: %v", idleWait, err)
	}
	t.Logf("the device was idle after %v", time.Since(begun))
}

// spinKernel opens the spinning kernel with a limit, or skips with no gpu.
func spinKernel(t *testing.T, limit time.Duration) *Kernel {
	t.Helper()
	waitForIdleDevice(t)
	kernel, err := Open(spinning, "spin")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(limit)
	return kernel
}

// TestACommandOverTheLimitIsAnErrorNearTheLimit
//
//	tests: Kernel.Points, Kernel.SetLimit
//	behaviour: a command past the limit is an error naming the kernel and the limit, about when it is up
//	anti-test of: TestACommandInsideTheLimitIsUnaffected
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-11-14
//
// The kernel is not used again after the error. It runs in its own process,
// since the abandoned command's end makes the driver autorelease with no
// pool, and the sentinel must judge only our calls.
func TestACommandOverTheLimitIsAnErrorNearTheLimit(t *testing.T) {
	if inAChild(t) {
		return
	}
	limit := 300 * time.Millisecond
	kernel := spinKernel(t, limit)
	begun := time.Now()
	_, err := kernel.Points(make([][3]float32, 64), trips(long))
	waited := time.Since(begun)
	if err == nil {
		t.Fatalf("a command of %d trips finished in %v under a limit of %v; want a timeout error",
			long, waited, limit)
	}
	for _, want := range []string{`kernel "spin"`, "did not complete", "0.3 s", "busy"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the timeout error is %q; want it to say %q", err, want)
		}
	}
	if waited < limit || waited > limit+time.Second {
		t.Errorf("the timeout came after %v; want about %v", waited, limit)
	}
	_, again := kernel.Points(make([][3]float32, 64), trips(brief))
	if again == nil || !strings.Contains(again.Error(), "do not reuse") {
		t.Errorf("a kernel after a timeout gave %v; want a refusal saying not to reuse it", again)
	}
}

// TestACommandInsideTheLimitIsUnaffected
//
//	tests: Kernel.Points
//	behaviour: a command well inside the default limit is unaffected, and gives a finite number for every point
//	added: 2026-11-14
//
// A command well inside the limit is not changed by it, and the default
// limit is not a small one.
func TestACommandInsideTheLimitIsUnaffected(t *testing.T) {
	kernel := spinKernel(t, defaultLimit)
	points := make([][3]float32, 64)
	for k := range points {
		points[k][0] = float32(k)
	}
	got, err := kernel.Points(points, trips(brief))
	if err != nil {
		t.Fatalf("a brief command under the default limit of %v: %v", defaultLimit, err)
	}
	if len(got) != len(points) {
		t.Fatalf("got %d numbers; want %d", len(got), len(points))
	}
	for k := range got {
		// each trip sets the number to sin plus cos of it, which is never
		// outside plus or minus the square root of two
		if !(got[k] >= -1.5 && got[k] <= 1.5) {
			t.Errorf("number %d is %v; want within 1.5", k, got[k])
		}
	}
}

// banded is a grid kernel that spins once in the first band, and as many
// times as its one input says in every band after it.
const banded = `
#include <metal_stdlib>
using namespace metal;
kernel void banded(device const uint *times [[buffer(0)]],
                   device float4 *out [[buffer(1)]],
                   constant uint2 &origin [[buffer(2)]],
                   uint2 at [[thread_position_in_grid]],
                   uint2 grid [[threads_per_grid]]) {
	float held = float(at.x);
	uint count = origin.y > 0 ? times[0] : 1;
	for (uint k = 0; k < count; k++) {
		held = sin(held) + cos(held);
	}
	out[at.y * grid.x + at.x] = float4(held, at.y + origin.y, 0, 0);
}
`

// TestABandInsideTheLimitDraws
//
//	tests: Kernel.Grid, Kernel.SetLimit
//	behaviour: a brief band under a tight limit is drawn with no error, every pixel a finite number
//	added: 2026-12-10
func TestABandInsideTheLimitDraws(t *testing.T) {
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	kernel, err := Open(banded, "banded")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(limit)
	kernel.FixBands(4)
	got, err := kernel.Grid(64, 8, 4, 4, [][]byte{trips(brief)})
	if err != nil {
		t.Fatalf("a brief band under a limit of %v: %v", limit, err)
	}
	if len(got) != 64*8*4 {
		t.Fatalf("the picture has %d numbers, want %d", len(got), 64*8*4)
	}
}

// TestABandOverTheLimitNamesItsRows
//
//	tests: Kernel.Grid, Kernel.SetLimit
//	behaviour: a grid band past the limit is an error naming the kernel and its rows, about when the limit is up
//	anti-test of: TestABandInsideTheLimitDraws
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-11-14
//
// The first band is quick and the second is long, so the second is the one
// named. It runs in its own process, as the abandoning tests all do.
func TestABandOverTheLimitNamesItsRows(t *testing.T) {
	if inAChild(t) {
		return
	}
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	kernel, err := Open(banded, "banded")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(limit)
	// the bands are fixed at four rows, so the long one is rows 4 to 7
	kernel.FixBands(4)
	begun := time.Now()
	_, err = kernel.Grid(64, 8, 4, 4, [][]byte{trips(long)})
	waited := time.Since(begun)
	if err == nil {
		t.Fatalf("a band of %d trips finished in %v under a limit of %v; want a timeout error",
			long, waited, limit)
	}
	for _, want := range []string{`kernel "banded"`, "rows 4 to 7", "did not complete", "busy"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the band timeout error is %q; want it to say %q", err, want)
		}
	}
	if waited < limit || waited > limit+time.Second {
		t.Errorf("the band timeout came after %v; want about %v", waited, limit)
	}
}

// TestASessionBatchInsideTheLimitCommits
//
//	tests: Session.Commit, Session.SetLimit
//	behaviour: a brief session batch under a tight limit commits, and the session takes another dispatch after it
//	added: 2026-12-10
func TestASessionBatchInsideTheLimitCommits(t *testing.T) {
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	made, err := OpenSession(spinning, "spun")
	requireDevice(t, err)
	t.Cleanup(made.Close)
	made.SetLimit(limit)
	into, err := made.Buffer(64)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.Dispatch("spun", 64, 1, trips(brief), into); err != nil {
		t.Fatal(err)
	}
	if err := made.Commit(); err != nil {
		t.Fatalf("a brief batch under a limit of %v: %v", limit, err)
	}
	if err := made.Dispatch("spun", 64, 1, trips(brief), into); err != nil {
		t.Errorf("a session after a brief batch refused a dispatch: %v", err)
	}
}

// TestASessionBatchOverTheLimitIsAnError
//
//	tests: Session.Commit, Session.SetLimit
//	behaviour: a session batch past the limit is an error saying so, about when it is up; no dispatch after
//	anti-test of: TestASessionBatchInsideTheLimitCommits
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-11-14
//
// The session is not used again after the error. It runs in its own
// process, as the abandoning tests all do.
func TestASessionBatchOverTheLimitIsAnError(t *testing.T) {
	if inAChild(t) {
		return
	}
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	made, err := OpenSession(spinning, "spun")
	requireDevice(t, err)
	t.Cleanup(made.Close)
	made.SetLimit(limit)
	into, err := made.Buffer(64)
	if err != nil {
		t.Fatal(err)
	}
	if err := made.Dispatch("spun", 64, 1, trips(long), into); err != nil {
		t.Fatal(err)
	}
	begun := time.Now()
	err = made.Commit()
	waited := time.Since(begun)
	if err == nil {
		t.Fatalf("a batch of %d trips finished in %v under a limit of %v; want a timeout error",
			long, waited, limit)
	}
	for _, want := range []string{"session batch", "did not complete", "busy"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the session timeout error is %q; want it to say %q", err, want)
		}
	}
	if waited > limit+time.Second {
		t.Errorf("the session timeout came after %v; want about %v", waited, limit)
	}
	again := made.Dispatch("spun", 64, 1, trips(brief), into)
	if again == nil || !strings.Contains(again.Error(), "do not reuse") {
		t.Errorf("a session after a timeout took a dispatch (%v); want a refusal saying not to reuse it", again)
	}
}

// TestABandDrawnAheadInsideTheLimitIsNotAnError
//
//	tests: GridStream.DrawBands, Kernel.SetLimit
//	behaviour: a brief band ahead, left in flight by a stopping consumer, gives only the consumer's error
//	added: 2026-12-10
//
// The consumer stops after the first band.
func TestABandDrawnAheadInsideTheLimitIsNotAnError(t *testing.T) {
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	kernel, err := Open(banded, "banded")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(limit)
	kernel.FixBands(4)
	stream, err := kernel.OpenGrid(64, 8, 4, 4, [][]byte{trips(brief)})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	stop := errors.New("stop after the first band")
	err = stream.DrawBands(func(int, int, []float32) error { return stop })
	if !errors.Is(err, stop) || strings.Contains(err.Error(), "did not complete") {
		t.Fatalf("the first band came back as %v; want the consumer's own error alone", err)
	}
}

// TestABandDrawnAheadThatTimesOutIsReported
//
//	tests: GridStream.DrawBands, Kernel.SetLimit
//	behaviour: a band ahead past the limit is an error naming its rows, from the drawing that left it in flight
//	anti-test of: TestABandDrawnAheadInsideTheLimitIsNotAnError
//	regression of: the autorelease flake, scratch/scrith-metal-flake.md
//	added: 2026-11-14
//
// The error comes beside the consumer's own, and is not a silence. It runs
// in its own process, as the abandoning tests all do.
func TestABandDrawnAheadThatTimesOutIsReported(t *testing.T) {
	if inAChild(t) {
		return
	}
	limit := 300 * time.Millisecond
	waitForIdleDevice(t)
	kernel, err := Open(banded, "banded")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	kernel.SetLimit(limit)
	// the bands are fixed at four rows, so the one drawn ahead is rows 4
	// to 7
	kernel.FixBands(4)
	stream, err := kernel.OpenGrid(64, 8, 4, 4, [][]byte{trips(long)})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	stop := errors.New("stop after the first band")
	first := func(int, int, []float32) error { return stop }
	err = stream.DrawBands(first)
	if !errors.Is(err, stop) {
		t.Fatalf("the first band came back as %v; want the consumer's own error", err)
	}
	for _, want := range []string{"rows 4 to 7", "did not complete"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("the drawing's error is %q; want it to say %q", err, want)
		}
	}
}
