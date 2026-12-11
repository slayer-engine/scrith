//go:build draw && darwin

package metalfft

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/metal"
)

// the environment a faulted child is told its case by, and the fixture's
// own switches (metal/testdata/boundary_faults.m)
const (
	faultCase    = "SLAYER_METALFFT_FAULT_CASE"
	faultSwitch  = "SLAYER_METAL_BOUNDARY_FAULT"
	faultAllowed = "SLAYER_METAL_BOUNDARY_ALLOW"
	faultFixture = "../../../metal/testdata/boundary_faults.m"
)

// faulted is one call met by a device the fixture has made fail: its
// mode, how many allocations it lets through first, what the call says
// when it fails, and the call.
type faulted struct {
	name  string
	mode  string
	allow int
	want  string
	call  func(t *testing.T) error
}

// faultedCases are the native failures an encoder can meet: the device
// refusing the buffer for its twiddles.
var faultedCases = []faulted{
	{name: "no buffer for the twiddles", mode: "no-buffers",
		want: "twiddles", call: newOnASession},
}

// newOnASession makes an encoder on a session of the transform's kernels.
func newOnASession(t *testing.T) error {
	session, err := metal.OpenSession(Source(), Kernels()...)
	requireDevice(t, err)
	t.Cleanup(session.Close)
	_, err = New(session, fixtureShape)
	return err
}

// TestADeviceThatRefusesTheTwiddlesFailsTheEncoder
//
//	tests: New, makeTwiddles
//	behaviour: a device that refuses the buffer for the twiddles fails the new encoder with the twiddles named
//	added: 2026-12-10
func TestADeviceThatRefusesTheTwiddlesFailsTheEncoder(t *testing.T) {
	if name := os.Getenv(faultCase); name != "" {
		for _, each := range faultedCases {
			if each.name == name {
				err := each.call(t)
				if err == nil || !strings.Contains(err.Error(), each.want) {
					t.Fatalf("%s: got %v, want %q", name, err, each.want)
				}
				return
			}
		}
		t.Fatalf("no faulted case called %q", name)
	}
	library := filepath.Join(t.TempDir(), "boundary.dylib")
	compile := exec.Command("cc", "-dynamiclib", "-fobjc-arc",
		"-framework", "Foundation", "-framework", "Metal",
		faultFixture, "-o", library)
	if out, err := compile.CombinedOutput(); err != nil {
		t.Fatalf("compile platform fault fixture: %v\n%s", err, out)
	}
	for _, each := range faultedCases {
		t.Run(each.name, func(t *testing.T) {
			args := []string{"-test.run=^TestADeviceThatRefusesTheTwiddlesFailsTheEncoder$"}
			if dir := flag.Lookup("test.gocoverdir"); testing.CoverMode() != "" &&
				dir != nil && dir.Value.String() != "" {
				args = append(args, "-test.gocoverdir="+dir.Value.String())
			}
			child := exec.Command(os.Args[0], args...)
			child.Env = append(os.Environ(),
				"DYLD_INSERT_LIBRARIES="+library,
				faultSwitch+"="+each.mode,
				faultAllowed+"="+strconv.Itoa(each.allow),
				faultCase+"="+each.name)
			if out, err := child.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", each.name, err, out)
			}
		})
	}
}

// TestADeviceThatRefusesNothingMakesTheEncoder
//
//	tests: New, makeTwiddles
//	behaviour: the encoder the faulted device fails to make is made on a device that refuses nothing
//	anti-test of: TestADeviceThatRefusesTheTwiddlesFailsTheEncoder
//	added: 2026-12-10
func TestADeviceThatRefusesNothingMakesTheEncoder(t *testing.T) {
	for _, each := range faultedCases {
		if err := each.call(t); err != nil {
			t.Errorf("%s on a healthy device: %v", each.name, err)
		}
	}
}

// TestAnEncoderOverASessionMissingAKernelFailsAtThatKernel
//
//	tests: Encoder.Append, Encoder.queue
//	behaviour: a session missing the stage or scale kernel fails the append there, naming it, and stays failed
//	added: 2026-12-10
//
// The append fails at the dispatch that needs the missing kernel, and the
// encoder remembers the failure.
func TestAnEncoderOverASessionMissingAKernelFailsAtThatKernel(t *testing.T) {
	for _, each := range []struct {
		missing string
		inverse bool
	}{
		{rowKernel, false}, {columnKernel, false}, {scaleKernel, true},
	} {
		session, buffers, encoder := sessionWithout(t, each.missing)
		_, err := encoder.Append(buffers[0], buffers[1], buffers[2],
			each.inverse)
		if err == nil || !strings.Contains(err.Error(), "dispatch "+each.missing) {
			t.Errorf("without %s the append gave %v", each.missing, err)
		}
		if _, err := encoder.Append(buffers[0], buffers[1], buffers[2],
			each.inverse); err == nil ||
			!strings.Contains(err.Error(), "failed earlier") {
			t.Errorf("without %s the next append gave %v", each.missing, err)
		}
		session.Close()
	}
}

// TestAnEncoderOverACompleteSessionAppendsBothWays
//
//	tests: Encoder.Append
//	behaviour: the same appends on a session with every kernel succeed, forward and inverse
//	anti-test of: TestAnEncoderOverASessionMissingAKernelFailsAtThatKernel
//	added: 2026-12-10
func TestAnEncoderOverACompleteSessionAppendsBothWays(t *testing.T) {
	session, buffers, encoder := sessionWithout(t, "")
	defer session.Close()
	for _, inverse := range []bool{false, true} {
		if _, err := encoder.Append(buffers[0], buffers[1], buffers[2],
			inverse); err != nil {
			t.Errorf("inverse %v on a complete session: %v", inverse, err)
		}
	}
}

// sessionWithout is a session of every transform kernel but the one named,
// an encoder on it and three buffers of the fixture grid.
func sessionWithout(t *testing.T, missing string) (*metal.Session,
	[3]metal.Buffer, *Encoder) {
	t.Helper()
	var names []string
	for _, name := range Kernels() {
		if name != missing {
			names = append(names, name)
		}
	}
	session, err := metal.OpenSession(Source(), names...)
	requireDevice(t, err)
	encoder, err := New(session, fixtureShape)
	if err != nil {
		t.Fatal(err)
	}
	var buffers [3]metal.Buffer
	for index := range buffers {
		if buffers[index], err = session.Buffer(2 * fixtureCells); err != nil {
			t.Fatal(err)
		}
	}
	return session, buffers, encoder
}
