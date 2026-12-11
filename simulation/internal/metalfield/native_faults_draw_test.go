//go:build draw && darwin

package metalfield

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// the environment a faulted child is told its case by, and the fixture's
// own switches (metal/testdata/boundary_faults.m)
const (
	faultCase    = "SLAYER_METALFIELD_FAULT_CASE"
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

// faultedCases are the native failures a plan can meet: no device to open
// a session on, no buffer for the twiddles, none left after them for the
// plan's own, and a batch the device fails when it is committed.
var faultedCases = []faulted{
	{name: "no device", mode: "no-device", want: "open session",
		call: openThePlan},
	{name: "no buffer at all", mode: "no-buffers", want: "twiddles",
		call: openThePlan},
	{name: "none left after the twiddles", mode: "buffers-run-out",
		allow: 1, want: "allocate", call: openThePlan},
	{name: "a batch that fails", mode: "command-error",
		want: "injected command failure", call: evaluateThePlan},
}

// openThePlan opens a plan on the fixture, closing it with the test.
func openThePlan(t *testing.T) error {
	plan, err := Open(fixtureShape, impulse())
	if err == nil {
		t.Cleanup(plan.Close)
	}
	return err
}

// evaluateThePlan opens a plan, which must open, and evaluates a transfer.
func evaluateThePlan(t *testing.T) error {
	plan := openFixture(t)
	_, err := plan.Evaluate(uniform(1))
	return err
}

// TestADeviceThatFailsAFieldPlanFailsItWhereItFell
//
//	tests: Open, Plan.prepare, Plan.Evaluate
//	behaviour: an absent, refusing, exhausted or failing device fails the plan at that step, in its own words
//	added: 2026-12-10
//
// The device fails in four ways: it is absent, it refuses its buffers, it
// runs out of them, or it fails a committed batch.
func TestADeviceThatFailsAFieldPlanFailsItWhereItFell(t *testing.T) {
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
			args := []string{"-test.run=^TestADeviceThatFailsAFieldPlanFailsItWhereItFell$"}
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

// TestADeviceThatRefusesNothingOpensAndEvaluatesTheFieldPlan
//
//	tests: Open, Plan.prepare, Plan.Evaluate
//	behaviour: the calls the faulted device fails succeed, with no error, on a device that refuses nothing
//	anti-test of: TestADeviceThatFailsAFieldPlanFailsItWhereItFell
//	added: 2026-12-10
func TestADeviceThatRefusesNothingOpensAndEvaluatesTheFieldPlan(t *testing.T) {
	for _, each := range faultedCases {
		if err := each.call(t); err != nil {
			t.Errorf("%s on a healthy device: %v", each.name, err)
		}
	}
}
