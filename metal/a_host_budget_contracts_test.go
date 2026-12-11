//go:build draw && darwin

package metal

import (
	"encoding/binary"
	"math"
	"strings"
	"testing"
)

// nativeLimit is the largest signed 32-bit number, the most any one
// native count may be.
const nativeLimit = 2_147_483_647

// TestNativeHostGridBudgetAcceptsTheLargestGrids
//
//	tests: gridFits
//	behaviour: the largest grids the signed native limit and the host's byte budget allow are accepted
//	added: 2026-11-09
//
// The limit is met in each of width, height and numbers a pixel, and the
// largest grid is one whose four-byte output fits the budget. None is
// allocated.
func TestNativeHostGridBudgetAcceptsTheLargestGrids(t *testing.T) {
	for _, test := range [][3]int{
		{nativeLimit, 1, 1}, {1, nativeLimit, 1}, {1, 1, nativeLimit},
		{1 << 30, 1, nativeLimit},
		// Four-byte outputs may occupy at most MaxInt bytes. These
		// adjacent grids lie on either side of that byte budget.
		{1 << 30, (1 << 30) - 1, 2}, {(1 << 30) - 1, 1 << 30, 2},
	} {
		if !gridFits(test[0], test[1], test[2]) {
			t.Errorf("%dx%dx%d was refused", test[0], test[1], test[2])
		}
	}
}

// TestNativeHostGridBudgetRefusesOneBeyond
//
//	tests: gridFits
//	behaviour: a grid one past the signed native limit, or past the host's byte budget, is refused
//	anti-test of: TestNativeHostGridBudgetAcceptsTheLargestGrids
//	added: 2026-11-09
//
// One past the limit is in any of width, height and numbers a pixel. Past
// the budget is a four-byte output that passes it.
func TestNativeHostGridBudgetRefusesOneBeyond(t *testing.T) {
	for _, test := range [][3]int{
		{nativeLimit + 1, 1, 1}, {1, nativeLimit + 1, 1},
		{1, 1, nativeLimit + 1},
		{1 << 30, 1 << 30, 2}, {1 << 30, 1 << 30, 4},
	} {
		if gridFits(test[0], test[1], test[2]) {
			t.Errorf("%dx%dx%d was accepted", test[0], test[1], test[2])
		}
	}
}

// TestNativeHostPlacementBudgetAcceptsTheSignedLimit
//
//	tests: instancePlacementCount
//	behaviour: placements held and added that total exactly the signed native limit are accepted
//	added: 2026-11-09
//
// None of the placements is allocated.
func TestNativeHostPlacementBudgetAcceptsTheSignedLimit(t *testing.T) {
	for _, test := range [][2]int{
		{0, nativeLimit}, {1, nativeLimit - 1}, {nativeLimit, 0},
	} {
		if !instancePlacementCount(test[0], test[1]) {
			t.Errorf("%d held + %d added was refused", test[0], test[1])
		}
	}
}

// TestNativeHostPlacementBudgetRefusesOneBeyond
//
//	tests: instancePlacementCount
//	behaviour: placements held and added that total one past the signed native limit are refused
//	anti-test of: TestNativeHostPlacementBudgetAcceptsTheSignedLimit
//	added: 2026-11-09
func TestNativeHostPlacementBudgetRefusesOneBeyond(t *testing.T) {
	for _, test := range [][2]int{
		{1, nativeLimit}, {nativeLimit, 1}, {nativeLimit - 1, 2},
	} {
		if instancePlacementCount(test[0], test[1]) {
			t.Errorf("%d held + %d added was accepted", test[0], test[1])
		}
	}
}

// TestNativeInputLimitIncludesItsLastByte
//
//	tests: Kernel.Grid
//	behaviour: an input of exactly the signed native limit in bytes is not refused for its size
//	added: 2026-11-09
func TestNativeInputLimitIncludesItsLastByte(t *testing.T) {
	kernel, err := Open(fillGrid, "fill_grid")
	requireDevice(t, err)
	defer kernel.Close()
	// Zero output dimensions return before any C copy. This holds the
	// exact input endpoint with a virtual reservation and no GPU upload.
	input := reservedBytes(t, 2_147_483_647)
	got, err := kernel.Grid(0, 1, 1, 1, [][]byte{input})
	if err != nil || len(got) != 0 {
		t.Fatalf("last allowed input byte: %v, %v", got, err)
	}
}

// TestNativeSingleRowBandsRetainEveryBandOrigin
//
//	tests: Kernel.Grid
//	behaviour: a grid drawn a row to a band gives every pixel its column, row and band origin
//	added: 2026-11-09
//
// This holds from the first band to the last.
func TestNativeSingleRowBandsRetainEveryBandOrigin(t *testing.T) {
	kernel, err := Open(where, "where")
	requireDevice(t, err)
	defer kernel.Close()
	given := binary.LittleEndian.AppendUint32(nil, math.Float32bits(7))
	out, err := kernel.Grid(3, 4, 1, 4, [][]byte{given})
	if err != nil {
		t.Fatal(err)
	}
	for row := range 4 {
		for column := range 3 {
			got := [4]float32(out[(row*3+column)*4:][:4])
			want := [4]float32{float32(column), float32(row), float32(row), 7}
			if got != want {
				t.Fatalf("pixel %d,%d: %v, want %v", column, row, got, want)
			}
		}
	}
}

// TestNativeOneBandHoldsOriginNoughtForEveryRow
//
//	tests: Kernel.Grid
//	behaviour: a grid drawn in one band gives every pixel a band origin of nought, whatever its row
//	anti-test of: TestNativeSingleRowBandsRetainEveryBandOrigin
//	added: 2026-12-10
//
// Single-row bands give each pixel its own row, as the test it contrasts
// shows.
func TestNativeOneBandHoldsOriginNoughtForEveryRow(t *testing.T) {
	kernel, err := Open(where, "where")
	requireDevice(t, err)
	defer kernel.Close()
	given := binary.LittleEndian.AppendUint32(nil, math.Float32bits(7))
	kernel.FixBands(4)
	out, err := kernel.Grid(3, 4, 4, 4, [][]byte{given})
	if err != nil {
		t.Fatal(err)
	}
	for row := range 4 {
		for column := range 3 {
			got := [4]float32(out[(row*3+column)*4:][:4])
			want := [4]float32{float32(column), float32(row), 0, 7}
			if got != want {
				t.Fatalf("pixel %d,%d: %v, want %v", column, row, got, want)
			}
		}
	}
}

// TestNativeMissingFunctionPreservesItsFullCause
//
//	tests: Kernel.Function
//	behaviour: a function the source does not hold is refused with the whole cause, naming the function
//	anti-test of: TestKernelSelectsFunctionsAndKeepsItsContext
//	added: 2026-11-09
func TestNativeMissingFunctionPreservesItsFullCause(t *testing.T) {
	kernel, err := Open(functions, "first_value")
	requireDevice(t, err)
	defer kernel.Close()
	if err := kernel.Function("absent_entry"); err == nil || err.Error() != "metal: no kernel named absent_entry" {
		t.Fatalf("missing function diagnostic: %v", err)
	}
}

// TestNativeSessionMaximumHostCountReachesTheDeviceLimit
//
//	tests: Session.Buffer
//	behaviour: the largest countable buffer is refused by the device's limit in its own words
//	anti-test of: TestASessionKeepsItsBuffersAcrossBatches
//	added: 2026-11-09
//
// The refusal is the device's message and not an integer overflow.
func TestNativeSessionMaximumHostCountReachesTheDeviceLimit(t *testing.T) {
	session, err := OpenSession(twoSteps, "twice")
	requireDevice(t, err)
	defer session.Close()
	// The bridge rejects this size before calling newBufferWithLength.
	// Its device refusal must remain distinct from Go integer overflow.
	if _, err := session.Buffer(math.MaxInt / 4); err == nil ||
		!strings.Contains(err.Error(), "buffer exceeds device limit") {
		t.Fatalf("last representable host buffer count: %v", err)
	}
}
