//go:build draw && darwin

package metal

import (
	"slices"
	"testing"
)

// TestFixedBandsKeepTheirRowsWhateverTheyCost
//
//	tests: Kernel.GridBands, Kernel.FixBands
//	behaviour: bands fixed at three rows are each three rows, the last perhaps fewer, and draw the same picture
//	anti-test of: TestQuickBandsGrowFromOneRow
//	added: 2026-12-10
//
// This holds from the first band to the foot of the picture.
func TestFixedBandsKeepTheirRowsWhateverTheyCost(t *testing.T) {
	const fixedRows = 3
	kernel := yieldKernel(t)
	want := drawnWith(t, kernel, yieldMost)
	kernel.FixBands(fixedRows)
	var heights []int
	got := make([]float32, 0, len(want))
	consume := func(_, down int, samples []float32) error {
		heights = append(heights, down)
		got = append(got, samples...)
		return nil
	}
	if err := kernel.GridBands(yieldWidth, yieldHeight, yieldMost, 4,
		yieldGiven(), consume); err != nil {
		t.Fatal(err)
	}
	for index, height := range heights[:len(heights)-1] {
		if height != fixedRows {
			t.Errorf("band %d is %d rows; want %d", index, height, fixedRows)
		}
	}
	if last := heights[len(heights)-1]; last > fixedRows {
		t.Errorf("the last band is %d rows; want at most %d", last, fixedRows)
	}
	if !slices.Equal(got, want) {
		t.Error("fixed bands drew another picture")
	}
}

// TestQuickBandsGrowFromOneRow
//
//	tests: Kernel.GridBands
//	behaviour: a cheap kernel's bands begin at one row, at most double, reach the buffers' most, draw alike
//	added: 2026-11-14
//
// Bands of a cheap kernel under the default limit begin at one row, never
// hold more than twice the tallest before them, and grow to the most the
// buffers hold; the picture is the one fixed bands draw.
func TestQuickBandsGrowFromOneRow(t *testing.T) {
	kernel := yieldKernel(t)
	want := drawnWith(t, kernel, yieldMost)
	kernel.FixBands(0)
	var heights []int
	got := make([]float32, 0, len(want))
	consume := func(_, down int, samples []float32) error {
		heights = append(heights, down)
		got = append(got, samples...)
		return nil
	}
	if err := kernel.GridBands(yieldWidth, yieldHeight, yieldMost, 4,
		yieldGiven(), consume); err != nil {
		t.Fatal(err)
	}
	if heights[0] != 1 {
		t.Errorf("the first band is %d rows; want one", heights[0])
	}
	for index := 1; index < len(heights); index++ {
		if tallest := slices.Max(heights[:index]); heights[index] > 2*tallest {
			t.Errorf("band %d is %d rows, after none over %d", index,
				heights[index], tallest)
		}
	}
	if tallest := slices.Max(heights); tallest != yieldMost {
		t.Errorf("the tallest band is %d rows; want %d", tallest, yieldMost)
	}
	if !slices.Equal(got, want) {
		t.Error("bands sized by their time drew another picture")
	}
}
