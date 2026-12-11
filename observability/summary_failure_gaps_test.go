package observability

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// failureLimit is the most bytes of a failure's text that is kept.
const failureLimit = 2048

// loggedBytes is the bytes in the file at path so far.
func loggedBytes(path string) int {
	raw, _ := os.ReadFile(path)
	return len(raw)
}

// TestAFailureTextPastTheLimitIsCut
//
//	tests: NoteSummaryFailure
//	behaviour: the text of a failure past 2048 bytes reaches the log as its first 2048
//	added: 2026-12-10
func TestAFailureTextPastTheLimitIsCut(t *testing.T) {
	path := filepath.Join(t.TempDir(), "long.log")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	NoteSummaryFailure(file, strings.Repeat("y", 3*failureLimit/2))
	if !waitUntil(func() bool { return loggedBytes(path) >= failureLimit }) {
		t.Fatalf("the log holds %d bytes", loggedBytes(path))
	}
	if got := loggedBytes(path); got != failureLimit {
		t.Errorf("the log holds %d bytes; want %d", got, failureLimit)
	}
}

// TestAFailureTextAtTheLimitIsKeptWhole
//
//	tests: NoteSummaryFailure
//	behaviour: the text of a failure of exactly 2048 bytes reaches the log whole
//	anti-test of: TestAFailureTextPastTheLimitIsCut
//	added: 2026-12-10
func TestAFailureTextAtTheLimitIsKeptWhole(t *testing.T) {
	path := filepath.Join(t.TempDir(), "exact.log")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	NoteSummaryFailure(file, strings.Repeat("y", failureLimit))
	if !waitUntil(func() bool { return loggedBytes(path) >= failureLimit }) {
		t.Fatalf("the log holds %d bytes", loggedBytes(path))
	}
	if got := loggedBytes(path); got != failureLimit {
		t.Errorf("the log holds %d bytes; want %d", got, failureLimit)
	}
}

// TestALogThatDoesNotDrainDropsAndCountsTheWarnings
//
//	tests: NoteSummaryFailure
//	behaviour: warnings noted faster than a log takes them are dropped and counted, and the noter never waits
//	added: 2026-12-10
func TestALogThatDoesNotDrainDropsAndCountsTheWarnings(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { writer.Close(); reader.Close() })
	const notes = 400
	before := SummaryLogDrops()
	for range notes {
		NoteSummaryFailure(writer, strings.Repeat("z", failureLimit))
	}
	drops := SummaryLogDrops() - before
	go func() { _, _ = io.Copy(io.Discard, reader) }()
	if drops == 0 {
		t.Error("no warning was dropped though the log took none")
	}
}

// TestALogThatKeepsUpDropsNothing
//
//	tests: NoteSummaryFailure
//	behaviour: a few warnings noted to a file that takes them are all written and none dropped
//	anti-test of: TestALogThatDoesNotDrainDropsAndCountsTheWarnings
//	added: 2026-12-10
func TestALogThatKeepsUpDropsNothing(t *testing.T) {
	waitUntil(func() bool { return len(summaryLog) == 0 })
	path := filepath.Join(t.TempDir(), "kept.log")
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	before := SummaryLogDrops()
	for range 3 {
		NoteSummaryFailure(file, "kept\n")
	}
	if !waitUntil(func() bool { return loggedBytes(path) == 3*len("kept\n") }) {
		t.Errorf("the log holds %d bytes; want all three warnings",
			loggedBytes(path))
	}
	if SummaryLogDrops() != before {
		t.Errorf("%d warnings dropped; want none", SummaryLogDrops()-before)
	}
}
