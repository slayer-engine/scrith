//go:build draw && darwin

package metal

import (
	"encoding/json"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/observability"
	"github.com/slayer-engine/scrith/slayerconfig/mocks"
)

// refusing is a mock reader that refuses the bands key.
func refusing(t *testing.T) *mocks.MockReader {
	t.Helper()
	reader := mocks.NewMockReader(gomock.NewController(t))
	reader.EXPECT().Lookup("SLAYER_BANDS").
		Return("", errors.New("config:2: bogus-bands"))
	return reader
}

// aheadRows is the height of the bands the checks below draw, so that
// the fixture picture is many bands and one is always ahead.
const aheadRows = 8

// grindKernel opens the fill_grid kernel, or skips with no gpu.
func grindKernel(t *testing.T) *Kernel {
	t.Helper()
	kernel, err := Open(fillGrid, "fill_grid")
	requireDevice(t, err)
	t.Cleanup(kernel.Close)
	return kernel
}

// ignore is a consumer that takes every band and does nothing.
func ignore(int, int, []float32) error { return nil }

// TestAClosedKernelRefusesWhatItIsAsked
//
//	tests: Kernel.GridBands, Kernel.OpenGrid, Kernel.accelerateOver, Kernel.SetLimit, Session.SetLimit
//	behaviour: a closed kernel or session refuses to draw, open a stream or build; a limit set on it is harmless
//	added: 2026-12-10
func TestAClosedKernelRefusesWhatItIsAsked(t *testing.T) {
	kernel, err := Open(fillGrid, "fill_grid")
	requireDevice(t, err)
	kernel.Close()
	if err := kernel.GridBands(2, 2, 1, 1, nil, ignore); err == nil ||
		!strings.Contains(err.Error(), "closed") {
		t.Errorf("a closed kernel drew: %v", err)
	}
	if _, err := kernel.OpenGrid(2, 2, 1, 1, nil); err == nil {
		t.Error("a closed kernel opened a stream")
	}
	if _, err := kernel.accelerateOver(nil, 0, keepFirst, nil, 0); err == nil ||
		!strings.Contains(err.Error(), "closed") {
		t.Errorf("a closed kernel built over a stream: %v", err)
	}
	kernel.SetLimit(5 * time.Second)
	if kernel.limit != 5*time.Second {
		t.Errorf("a closed kernel forgot its limit: %v", kernel.limit)
	}
	session, err := OpenSession(twoSteps, "twice")
	requireDevice(t, err)
	session.Close()
	session.SetLimit(time.Second)
}

// TestAnOpenKernelTakesTheSameCalls
//
//	tests: Kernel.GridBands, Kernel.OpenGrid, Kernel.SetLimit
//	behaviour: an open kernel draws, opens a stream and takes a limit
//	anti-test of: TestAClosedKernelRefusesWhatItIsAsked
//	added: 2026-12-10
func TestAnOpenKernelTakesTheSameCalls(t *testing.T) {
	kernel := grindKernel(t)
	if err := kernel.GridBands(2, 2, 1, 1, nil, ignore); err != nil {
		t.Errorf("an open kernel refused to draw: %v", err)
	}
	stream, err := kernel.OpenGrid(2, 2, 1, 1, nil)
	if err != nil {
		t.Fatalf("an open kernel refused a stream: %v", err)
	}
	stream.Close()
	kernel.SetLimit(7 * time.Second)
	if kernel.limit != 7*time.Second {
		t.Errorf("the limit is %v, want 7s", kernel.limit)
	}
}

// TestAGridCallRefusesWhatCannotBeDrawn
//
//	tests: Kernel.GridBands
//	behaviour: no numbers a pixel, rows or consumer, or an input or picture past its limit, is refused
//	added: 2026-12-10
//
// The input limit is the signed range, and the picture limit is the host's.
func TestAGridCallRefusesWhatCannotBeDrawn(t *testing.T) {
	kernel := grindKernel(t)
	huge := [][]byte{reservedBytes(t, math.MaxInt32+1)}
	// a header claiming more inputs than the signed range, over one
	// input: the count is refused before any is read
	one := make([][]byte, 1)
	many := unsafe.Slice(&one[0], math.MaxInt32+1)
	for _, each := range []struct {
		name                     string
		width, height, rows, per int
		inputs                   [][]byte
		consume                  func(int, int, []float32) error
		want                     string
	}{
		{"no numbers", 2, 2, 1, 0, nil, ignore, errNoNumbers.Error()},
		{"no rows", 2, 2, 0, 1, nil, ignore, "need rows and a consumer"},
		{"no consumer", 2, 2, 1, 1, nil, nil, "need rows and a consumer"},
		{"input past the range", 2, 2, 1, 1, huge, ignore,
			errTooBig.Error()},
		{"more inputs than the range", 2, 2, 1, 1, many, ignore,
			errTooBig.Error()},
		{"picture past the host", 1 << 30, 1 << 30, 1, 16, nil, ignore,
			errGridSize.Error()},
	} {
		err := kernel.GridBands(each.width, each.height, each.rows,
			each.per, each.inputs, each.consume)
		if err == nil || !strings.Contains(err.Error(), each.want) {
			t.Errorf("%s: got %v, want %q", each.name, err, each.want)
		}
	}
}

// TestAGridOfNoPixelsIsNotRefusedAndAGridOfSomeIsDrawn
//
//	tests: Kernel.GridBands
//	behaviour: a grid with no width or height draws nothing without error; one with pixels is drawn row by row
//	anti-test of: TestAGridCallRefusesWhatCannotBeDrawn
//	added: 2026-12-10
func TestAGridOfNoPixelsIsNotRefusedAndAGridOfSomeIsDrawn(t *testing.T) {
	kernel := grindKernel(t)
	bands, drawn := 0, 0
	count := func(_, down int, _ []float32) error {
		bands++
		drawn += down
		return nil
	}
	for _, size := range [][2]int{{0, 3}, {3, 0}} {
		if err := kernel.GridBands(size[0], size[1], 1, 1, nil, count); err != nil || bands != 0 {
			t.Errorf("%v: %d bands and %v, want none and no error", size, bands, err)
		}
	}
	if err := kernel.GridBands(2, 3, 1, 1, nil, count); err != nil || drawn != 3 {
		t.Errorf("a 2 by 3 grid drew %d rows, %v; want 3", drawn, err)
	}
}

// TestAStopWithABandAheadWaitsItOutAndDrawsTheSamePicture
//
//	tests: bandDrawing.await, bandDrawing.drop
//	behaviour: a stop met with a band in flight waits it out and forgets it; the picture is the unstopped one
//	added: 2026-12-10
func TestAStopWithABandAheadWaitsItOutAndDrawsTheSamePicture(t *testing.T) {
	kernel := yieldKernel(t)
	want := drawnWith(t, kernel, aheadRows)
	stream := yieldStream(t, kernel)
	for _, stops := range []int{1, 2} {
		got, err := drawArmed(stream, kernel, stops)
		if err != nil {
			t.Fatalf("%d stops: %v", stops, err)
		}
		if kernel.pretendStops != 0 {
			t.Errorf("%d stops left %d unmet", stops, kernel.pretendStops)
		}
		if !slices.Equal(got, want) {
			t.Errorf("%d stops with a band ahead drew another picture", stops)
		}
	}
}

// TestTooManyStopsWithABandAheadFailAndTheStreamDrawsAgain
//
//	tests: bandDrawing.await, bandDrawing.drop
//	behaviour: stops past the most, with bands ahead, fail naming the display; the stream then draws alike
//	anti-test of: TestAStopWithABandAheadWaitsItOutAndDrawsTheSamePicture
//	added: 2026-12-10
func TestTooManyStopsWithABandAheadFailAndTheStreamDrawsAgain(t *testing.T) {
	kernel := yieldKernel(t)
	want := drawnWith(t, kernel, aheadRows)
	stream := yieldStream(t, kernel)
	_, err := drawArmed(stream, kernel, 2*mostStops)
	if err == nil || !strings.Contains(err.Error(), "for the display") {
		t.Fatalf("too many stops gave %v", err)
	}
	kernel.pretendStops = 0
	got, err := drawArmed(stream, kernel, 0)
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("the stream after the stops drew %v, want the same picture", err)
	}
}

// yieldStream opens the yield fixture's stream, closed with the test.
func yieldStream(t *testing.T, kernel *Kernel) *GridStream {
	t.Helper()
	stream, err := kernel.OpenGrid(yieldWidth, yieldHeight, yieldMost, 4,
		yieldGiven())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Close)
	return stream
}

// drawArmed draws the stream's picture and, once its first band is
// read, has the next stops waits report that the system stopped them.
func drawArmed(stream *GridStream, kernel *Kernel, stops int) ([]float32, error) {
	got := make([]float32, yieldWidth*yieldHeight*4)
	armed := false
	err := stream.DrawBands(func(first, _ int, samples []float32) error {
		copy(got[first*yieldWidth*4:], samples)
		if !armed {
			armed = true
			kernel.pretendStops = stops
		}
		return nil
	})
	return got, err
}

// TestAKernelRefusesAReaderThatRefusesItsSettings
//
//	tests: OpenWith
//	behaviour: a settings reader that refuses a key stops the kernel opening and the error reaches the caller
//	added: 2026-12-10
func TestAKernelRefusesAReaderThatRefusesItsSettings(t *testing.T) {
	reader := refusing(t)
	if _, err := OpenWith(reader, fillGrid, "fill_grid"); errors.Is(err, ErrNoDevice) {
		t.Skip(err)
	} else if err == nil || !strings.Contains(err.Error(), "bogus-bands") {
		t.Errorf("a refusing reader opened a kernel: %v", err)
	}
}

// TestAKernelOpensWithTheSettingsItsReaderGives
//
//	tests: OpenWith
//	behaviour: a settings reader that answers gives the opened kernel its band height and aim
//	anti-test of: TestAKernelRefusesAReaderThatRefusesItsSettings
//	added: 2026-12-10
func TestAKernelOpensWithTheSettingsItsReaderGives(t *testing.T) {
	kernel, err := OpenWith(answering(t, "8", "3s"), fillGrid, "fill_grid")
	requireDevice(t, err)
	defer kernel.Close()
	if kernel.settingBands != 8 || kernel.settingAim != 3*time.Second {
		t.Errorf("settings are %d and %v, want 8 and 3s",
			kernel.settingBands, kernel.settingAim)
	}
}

// TestTheGeodesicLibraryCompilesBesideAKernel
//
//	tests: GeodesicLibrary
//	behaviour: the geodesic library is shader source that compiles beside a kernel of the caller's
//	added: 2026-12-10
func TestTheGeodesicLibraryCompilesBesideAKernel(t *testing.T) {
	kernel, err := Open(GeodesicLibrary()+doubler, "double_points")
	requireDevice(t, err)
	kernel.Close()
}

// TestTheGeodesicLibraryHasNoKernelOfItsOwn
//
//	tests: GeodesicLibrary
//	behaviour: the geodesic library alone has no entry point, so naming one is refused
//	anti-test of: TestTheGeodesicLibraryCompilesBesideAKernel
//	added: 2026-12-10
func TestTheGeodesicLibraryHasNoKernelOfItsOwn(t *testing.T) {
	kernel, err := Open(GeodesicLibrary(), "double_points")
	if errors.Is(err, ErrNoDevice) {
		t.Skip(err)
	}
	if err == nil {
		kernel.Close()
		t.Fatal("a library with no such kernel opened")
	}
}

// TestTheDeviceMemoryStageIsSaidWhenAskedFor
//
//	tests: MemorySnapshot, ReportDeviceMemoryStage
//	behaviour: with stages asked for, the default device's memory is read and said as one line of JSON
//	added: 2026-12-10
func TestTheDeviceMemoryStageIsSaidWhenAskedFor(t *testing.T) {
	kernel := grindKernel(t)
	if err := kernel.GridBands(2, 2, 1, 1, nil, ignore); err != nil {
		t.Fatal(err)
	}
	if _, recommended, available := MemorySnapshot(); !available || recommended == 0 {
		t.Fatalf("a device that drew reads %d recommended, available %t", recommended, available)
	}
	t.Setenv(observability.MemoryStagesVariable, "1")
	said := capturedStderr(t, func() { ReportDeviceMemoryStage("after-grid") })
	var line map[string]any
	if err := json.Unmarshal([]byte(said), &line); err != nil {
		t.Fatalf("the stage line %q is not JSON: %v", said, err)
	}
	if line["event"] != "device_memory_stage" || line["stage"] != "after-grid" ||
		line["available"] != true {
		t.Errorf("the stage line is %v", line)
	}
}

// TestTheDeviceMemoryStageIsSilentUnlessAskedFor
//
//	tests: ReportDeviceMemoryStage
//	behaviour: with stages not asked for, nothing is said
//	anti-test of: TestTheDeviceMemoryStageIsSaidWhenAskedFor
//	added: 2026-12-10
func TestTheDeviceMemoryStageIsSilentUnlessAskedFor(t *testing.T) {
	t.Setenv(observability.MemoryStagesVariable, "")
	if said := capturedStderr(t, func() { ReportDeviceMemoryStage("quiet") }); said != "" {
		t.Errorf("an unasked stage said %q", said)
	}
}

// TestABuildRefusesANodeBeyondTheNativeRange
//
//	tests: Kernel.accelerate
//	behaviour: a plan with a node word or node count past the signed 32-bit range is refused before staging
//	added: 2026-12-10
//
// The node word is the node's first or its count.
func TestABuildRefusesANodeBeyondTheNativeRange(t *testing.T) {
	kernel, err := Open(acceleratedProbe, "probe")
	requireDevice(t, err)
	defer kernel.Close()
	// a header claiming more nodes than the range, over one node
	root := []accelerationNode{{kind: 1}}
	for name, nodes := range map[string][]accelerationNode{
		"first": {{kind: 1, first: math.MaxInt32 + 1}},
		"count": {{kind: 1, count: math.MaxInt32 + 1}},
		"many":  unsafe.Slice(&root[0], math.MaxInt32+1),
	} {
		err := kernel.Rebuild(&Acceleration{nodes: nodes}, 0)
		if err == nil || !strings.Contains(err.Error(), "native range") {
			t.Errorf("%s: a node beyond the range gave %v", name, err)
		}
	}
}

// TestABuildOfAnEmptyInstanceRootIsNotRefusedForRange
//
//	tests: Kernel.accelerate
//	behaviour: an instance root with no placements is not refused for its range
//	anti-test of: TestABuildRefusesANodeBeyondTheNativeRange
//	added: 2026-12-10
func TestABuildOfAnEmptyInstanceRootIsNotRefusedForRange(t *testing.T) {
	kernel, err := Open(acceleratedProbe, "probe")
	requireDevice(t, err)
	defer kernel.Close()
	plan, err := NewAcceleration(nil, 16)
	if err != nil {
		t.Fatal(err)
	}
	root, err := plan.Instances()
	if err != nil {
		t.Fatal(err)
	}
	if err := kernel.Rebuild(plan, root); err != nil &&
		strings.Contains(err.Error(), "native range") {
		t.Errorf("an empty root was refused for range: %v", err)
	}
}
