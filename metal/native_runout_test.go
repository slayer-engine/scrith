//go:build draw && darwin

package metal

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// the environment the run-out child is told its case by, and the fixture's
// own count of what it lets through before it refuses (testdata/
// boundary_faults.m)
const (
	runOutCase    = "SLAYER_METAL_RUNOUT_CASE"
	runOutAllowed = "SLAYER_METAL_BOUNDARY_ALLOW"
	faultSwitch   = "SLAYER_METAL_BOUNDARY_FAULT"
)

// runOut is one call that meets a device run out of buffers or command
// buffers part way: the fixture mode and how many it lets through first,
// what the call says when it fails, and the call.
type runOut struct {
	name  string
	mode  string
	allow int
	want  string
	call  func(t *testing.T) error
}

// runOutCases are the native failures a stream or a drawing can meet at
// each step, the allowance counted from the first: a stream takes two
// buffers for its bands and one for each input; a drawing takes a command
// buffer for each band it commits.
var runOutCases = []runOut{
	{name: "an input buffer", mode: "buffers-run-out", allow: 2,
		want: "streamed input buffer", call: drawWithAnInput},
	{name: "an update's buffer", mode: "buffers-run-out", allow: 3,
		want: "streamed input buffer", call: updateWithOtherBytes},
	{name: "a reshape's buffers", mode: "buffers-run-out", allow: 3,
		want: "streamed output buffer", call: reshapeTaller},
	{name: "the first band", mode: "commands-run-out", allow: 0,
		want: "could not make a command buffer", call: drawWithAnInput},
	{name: "the band after the first", mode: "commands-run-out", allow: 1,
		want: "could not make a command buffer", call: drawWithAnInput},
	{name: "a band sent again after a stop", mode: "commands-run-out",
		allow: 1, want: "could not make a command buffer",
		call: drawStopped},
}

// drawWithAnInput draws the yield fixture with its one input.
func drawWithAnInput(t *testing.T) error {
	return yieldKernel(t).GridBands(yieldWidth, yieldHeight, aheadRows, 4,
		yieldGiven(), ignore)
}

// drawStopped draws the yield fixture met by one stop for the display.
func drawStopped(t *testing.T) error {
	kernel := yieldKernel(t)
	kernel.pretendStops = 1
	return kernel.GridBands(yieldWidth, yieldHeight, aheadRows, 4,
		yieldGiven(), ignore)
}

// updateWithOtherBytes opens a stream and gives its input other bytes, so
// a buffer of another size is made.
func updateWithOtherBytes(t *testing.T) error {
	stream := yieldStream(t, yieldKernel(t))
	return stream.Update(0, make([]byte, 8))
}

// reshapeTaller opens a stream and reshapes it to taller bands, so its two
// band buffers are made again.
func reshapeTaller(t *testing.T) error {
	stream := yieldStream(t, yieldKernel(t))
	return stream.Reshape(yieldWidth, yieldHeight, 2*aheadRows, 4)
}

// TestARunOutDeviceFailsTheCallThatMetItAndNamesIt
//
//	tests: Kernel.GridBands, GridStream.Update, GridStream.Reshape, bandDrawing.draw, bandDrawing.next, bandDrawing.await, Kernel.openBands
//	behaviour: a device refusing a buffer or command buffer at any step fails that call, in its own words, alone
//	added: 2026-12-10
//
// The steps are those of a stream and of a drawing. No other call fails.
func TestARunOutDeviceFailsTheCallThatMetItAndNamesIt(t *testing.T) {
	if name := os.Getenv(runOutCase); name != "" {
		for _, each := range runOutCases {
			if each.name == name {
				err := each.call(t)
				if err == nil || !strings.Contains(err.Error(), each.want) {
					t.Fatalf("%s: got %v, want %q", name, err, each.want)
				}
				return
			}
		}
		t.Fatalf("no run-out case called %q", name)
	}
	library := filepath.Join(t.TempDir(), "boundary.dylib")
	compile := exec.Command("cc", "-dynamiclib", "-fobjc-arc",
		"-framework", "Foundation", "-framework", "Metal",
		"testdata/boundary_faults.m", "-o", library)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile platform fault fixture: %v\n%s", err, out)
	}
	for _, each := range runOutCases {
		t.Run(each.name, func(t *testing.T) {
			args := []string{"-test.run=^TestARunOutDeviceFailsTheCallThatMetItAndNamesIt$"}
			if dir := flag.Lookup("test.gocoverdir"); testing.CoverMode() != "" &&
				dir != nil && dir.Value.String() != "" {
				args = append(args, "-test.gocoverdir="+dir.Value.String())
			}
			child := exec.Command(os.Args[0], args...)
			child.Env = append(os.Environ(),
				"DYLD_INSERT_LIBRARIES="+library,
				faultSwitch+"="+each.mode,
				runOutAllowed+"="+strconv.Itoa(each.allow),
				runOutCase+"="+each.name)
			if out, err := child.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", each.name, err, out)
			}
		})
	}
}

// TestTheSameCallsOfAHealthyDeviceSucceed
//
//	tests: Kernel.GridBands, GridStream.Update, GridStream.Reshape
//	behaviour: the calls the run-out device fails succeed, with no error, on a device that refuses nothing
//	anti-test of: TestARunOutDeviceFailsTheCallThatMetItAndNamesIt
//	added: 2026-12-10
func TestTheSameCallsOfAHealthyDeviceSucceed(t *testing.T) {
	for _, each := range runOutCases {
		if err := each.call(t); err != nil {
			t.Errorf("%s on a healthy device: %v", each.name, err)
		}
	}
}
