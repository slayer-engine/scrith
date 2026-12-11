package weather

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestCheckpointRefusesTruncatedWrongAndMismatchedFiles
//
//	tests: Weather.load, Weather.resume, Weather.save
//	behaviour: a short head, wrong magic, another grid's cells, a short body or no file is refused
//	added: 2026-11-09
//
// each refusal changes nothing in the weather it was loaded into.
func TestCheckpointRefusesTruncatedWrongAndMismatchedFiles(t *testing.T) {
	made := small(t, 5)
	dir := t.TempDir()
	if err := made.save(dir); err != nil {
		t.Fatal(err)
	}
	originalPath := filepath.Join(dir, name(0))
	original, err := os.ReadFile(originalPath)
	if err != nil {
		t.Fatal(err)
	}
	wrong, padding := bytes.Clone(original), strings.Repeat("x", len(magic))
	copy(wrong, padding)
	count := bytes.Clone(original)
	count[len(magic)+16] ^= 1
	for _, test := range []struct {
		name string
		data []byte
	}{{"short-head", original[:2]}, {"wrong-magic", wrong}, {"wrong-grid", count}, {"short-body", original[:len(original)-1]}} {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "checkpoint")
			if err := os.WriteFile(path, test.data, 0600); err != nil {
				t.Fatal(err)
			}
			if err := made.load(path); err == nil {
				t.Fatal("invalid checkpoint accepted")
			}
			if made.Clock() != 0 {
				t.Fatal("failed load changed clock")
			}
		})
	}
	if err := made.load(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("missing checkpoint")
	}
	if err := made.resume(filepath.Join(dir, "absent"), 1); err == nil {
		t.Fatal("missing shelf")
	}
	if err := made.save(filepath.Join(dir, "absent")); err == nil {
		t.Fatal("save to missing shelf")
	}
}

// TestACheckpointThatCannotBeWrittenOrKeptIsAnError
//
//	tests: Weather.save
//	behaviour: a save errs where its partial file or its own name is a directory, leaving no partial
//	added: 2026-12-10
func TestACheckpointThatCannotBeWrittenOrKeptIsAnError(t *testing.T) {
	made := small(t, 5)
	made.Run(3600)
	blocked := t.TempDir()
	if err := os.Mkdir(filepath.Join(blocked, name(made.clock)+partialSuffix),
		0o700); err != nil {
		t.Fatal(err)
	}
	if err := made.save(blocked); err == nil {
		t.Error("a checkpoint was written over a directory")
	}
	if _, err := os.Stat(filepath.Join(blocked,
		name(made.clock)+partialSuffix)); !os.IsNotExist(err) {
		t.Errorf("a failed write left its partial behind: %v", err)
	}
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, name(made.clock)), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := made.save(folder); err == nil {
		t.Error("a checkpoint silently overwrote a directory")
	}
	if _, err := os.Stat(filepath.Join(folder,
		name(made.clock)+partialSuffix)); !os.IsNotExist(err) {
		t.Errorf("the partial file was left behind: %v", err)
	}
}

// TestASavedCheckpointLeavesNoPartialAndLoadsAsSaved
//
//	tests: Weather.save, Weather.load
//	behaviour: a save leaves only the checkpoint, and loading it into other weather gives the clock and fields
//	anti-test of: TestACheckpointThatCannotBeWrittenOrKeptIsAnError, TestCheckpointRefusesTruncatedWrongAndMismatchedFiles
//	added: 2026-12-10
func TestASavedCheckpointLeavesNoPartialAndLoadsAsSaved(t *testing.T) {
	made := small(t, 5)
	made.Run(3600)
	dir := t.TempDir()
	if err := made.save(dir); err != nil {
		t.Fatal(err)
	}
	found, err := os.ReadDir(dir)
	if err != nil || len(found) != 1 || found[0].Name() != name(made.clock) {
		t.Fatalf("a save left %v, %v", found, err)
	}
	other := small(t, 5)
	if err := other.load(filepath.Join(dir, name(made.clock))); err != nil {
		t.Fatal(err)
	}
	if other.clock != made.clock || !slices.Equal(other.vorticity,
		made.vorticity) || !slices.Equal(other.origin, made.origin) {
		t.Error("the loaded weather is not the weather saved")
	}
}

// TestReachReportsAReferencedBrokenCheckpointAndBlockedShelf
//
//	tests: Weather.Reach
//	behaviour: a note naming an absent checkpoint, a broken checkpoint or a blocked cache root is an error
//	added: 2026-11-09
func TestReachReportsAReferencedBrokenCheckpointAndBlockedShelf(t *testing.T) {
	made := small(t, 5)
	dir := t.TempDir()
	shelf := filepath.Join(dir, made.key(false))
	if err := os.MkdirAll(shelf, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(note(shelf, 10), []byte("absent.wx"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := made.Reach(dir, 10, 10, false); err == nil {
		t.Fatal("missing referenced checkpoint")
	}
	brokenPath := filepath.Join(shelf, name(20))
	if err := os.WriteFile(brokenPath, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := made.Reach(dir, 30, 10, false); err == nil {
		t.Fatal("broken resumed checkpoint")
	}
	file := filepath.Join(t.TempDir(), "held")
	if err := os.WriteFile(file, []byte("held"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := made.Reach(file, 10, 10, false); err == nil {
		t.Fatal("blocked cache root")
	}
}
