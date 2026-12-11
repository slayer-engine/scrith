//go:build darwin && cgo

package metal

import (
	"bytes"
	"reflect"
	"testing"
)

// TestFirstBandMemoryMarksOnlyOnce
//
//	tests: firstBandMemory.mark
//	behaviour: each of the four stages of the first band is marked once, in its name, however many bands follow
//	added: 2026-11-18
func TestFirstBandMemoryMarksOnlyOnce(t *testing.T) {
	var got []string
	marks := firstBandMemory{emit: func(stage string) { got = append(got, stage) }}
	for range 3 {
		marks.mark(bandMemoryCommit)
		marks.mark(bandMemoryWait)
		marks.mark(bandMemoryCopy)
		marks.mark(bandMemoryConsume)
	}
	want := []string{"first-band-committed", "first-band-waited", "first-band-copied", "first-band-consumed"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("first band marks = %v, want %v", got, want)
	}
}

// TestFirstBandMemoryEnabledEmitsOncePerStage
//
//	tests: newFirstBandMemoryWith
//	behaviour: an enabled reporter writes a process record and a device record for each stage, once, over two bands
//	added: 2026-11-18
func TestFirstBandMemoryEnabledEmitsOncePerStage(t *testing.T) {
	var output bytes.Buffer
	marks := newFirstBandMemoryWith(&output, true, func() (uint64, uint64, bool) { return 123, 456, true })
	for range 2 {
		marks.mark(bandMemoryCommit)
		marks.mark(bandMemoryWait)
		marks.mark(bandMemoryCopy)
		marks.mark(bandMemoryConsume)
	}
	for _, name := range firstBandMemoryNames {
		if got := bytes.Count(output.Bytes(), []byte(name)); got != 2 {
			t.Errorf("stage %s count = %d, want process and device records: %s", name, got, output.String())
		}
	}
}

// TestADisabledFirstBandMemoryWritesAndSamplesNothing
//
//	tests: newFirstBandMemoryWith
//	behaviour: a disabled reporter writes nothing and never calls its sampler, over bands an enabled one records
//	anti-test of: TestFirstBandMemoryEnabledEmitsOncePerStage
//	added: 2026-12-10
func TestADisabledFirstBandMemoryWritesAndSamplesNothing(t *testing.T) {
	var output bytes.Buffer
	sampled := false
	marks := newFirstBandMemoryWith(&output, false, func() (uint64, uint64, bool) {
		sampled = true
		return 123, 456, true
	})
	for range 2 {
		marks.mark(bandMemoryCommit)
		marks.mark(bandMemoryWait)
		marks.mark(bandMemoryCopy)
		marks.mark(bandMemoryConsume)
	}
	if sampled || output.Len() != 0 {
		t.Fatalf("a disabled reporter sampled=%v output=%q", sampled, output.String())
	}
}

// TestFirstBandMemoryIsOffByDefault
//
//	tests: newFirstBandMemory
//	behaviour: with the memory stages setting empty the reporter installs no emitter and keeps no state
//	anti-test of: TestFirstBandMemoryMarksOnlyOnce
//	added: 2026-11-18
func TestFirstBandMemoryIsOffByDefault(t *testing.T) {
	t.Setenv("SLAYER_MEMORY_STAGES", "")
	marks := newFirstBandMemory()
	if marks.emit != nil {
		t.Fatal("disabled diagnostic installed a reporter")
	}
	marks.mark(bandMemoryCommit)
	if marks.seen != 0 {
		t.Fatal("disabled diagnostic retained state")
	}
}
