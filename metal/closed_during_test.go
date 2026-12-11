//go:build draw && darwin

package metal

import (
	"errors"
	"flag"
	"os"
	"os/exec"
	"slices"
	"testing"
)

// scribbled marks the child of the closing test, run with the allocator
// overwriting what it frees.
const scribbled = "SLAYER_METAL_SCRIBBLED_CHILD"

// closedDuringRows is the height of the bands the closing checks draw: small,
// so that a band is always in flight behind the one consumed.
const closedDuringRows = 8

// TestAKernelClosedInItsOwnConsumerLeavesTheNextKernelUsable
//
//	tests: Kernel.GridBands, Kernel.Close, bandDrawing.draw
//	behaviour: closing a kernel in its own band consumer is the closed-during error; the next kernel draws alike
//	regression of: a closed kernel's context freed under a stream still holding it, so the band ahead was waited out on freed memory and the next kernel was told a command timed out earlier
//	added: 2026-12-10
func TestAKernelClosedInItsOwnConsumerLeavesTheNextKernelUsable(t *testing.T) {
	if os.Getenv(scribbled) == "" {
		// freed memory keeps what it held until something else takes
		// it, so a use after the free is seen only when the allocator
		// is told to overwrite what it frees
		args := []string{"-test.run=" +
			"^TestAKernelClosedInItsOwnConsumerLeavesTheNextKernelUsable$"}
		if dir := flag.Lookup("test.gocoverdir"); testing.CoverMode() != "" &&
			dir != nil && dir.Value.String() != "" {
			args = append(args, "-test.gocoverdir="+dir.Value.String())
		}
		child := exec.Command(os.Args[0], args...)
		child.Env = append(os.Environ(), scribbled+"=YES",
			"MallocScribble=1")
		if out, err := child.CombinedOutput(); err != nil {
			t.Fatalf("with freed memory overwritten: %v\n%s", err, out)
		}
		return
	}
	want := drawnWith(t, yieldKernel(t), closedDuringRows)
	first := yieldKernel(t)
	first.FixBands(closedDuringRows)
	err := first.GridBands(yieldWidth, yieldHeight, yieldMost, 4,
		yieldGiven(), func(int, int, []float32) error {
			first.Close()
			return nil
		})
	if !errors.Is(err, errClosedDuring) {
		t.Fatalf("closed in its consumer, got %v", err)
	}
	next := yieldKernel(t)
	got := drawnWith(t, next, closedDuringRows)
	if !slices.Equal(got, want) {
		t.Error("the kernel opened after a closed one drew another picture")
	}
}

// TestAKernelClosedAfterItsDrawingLeavesTheNextKernelUsable
//
//	tests: Kernel.GridBands, Kernel.Close
//	behaviour: a kernel closed after its drawing is not an error, and the next kernel draws the same picture
//	anti-test of: TestAKernelClosedInItsOwnConsumerLeavesTheNextKernelUsable
//	added: 2026-12-10
func TestAKernelClosedAfterItsDrawingLeavesTheNextKernelUsable(t *testing.T) {
	want := drawnWith(t, yieldKernel(t), closedDuringRows)
	first := yieldKernel(t)
	first.FixBands(closedDuringRows)
	err := first.GridBands(yieldWidth, yieldHeight, yieldMost, 4,
		yieldGiven(), ignore)
	first.Close()
	if err != nil {
		t.Fatalf("an undisturbed drawing: %v", err)
	}
	got := drawnWith(t, yieldKernel(t), closedDuringRows)
	if !slices.Equal(got, want) {
		t.Error("the kernel opened after a closed one drew another picture")
	}
}
