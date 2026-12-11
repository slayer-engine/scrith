package research_test

import (
	"strings"
	"testing"

	"github.com/janearc/puzzlemouth/numbers"
	"github.com/slayer-engine/scrith/research"
)

// TestANameTheDataDoesNotHoldStopsTheProgram
//
//	tests: Value
//	behaviour: asking for a name the data does not hold stops the program and says the name
//	anti-test of: TestValueReadsPublishedDataAndReportsBrokenEmbeddedData
//	added: 2026-11-01
func TestANameTheDataDoesNotHoldStopsTheProgram(t *testing.T) {
	defer stopped(t, "guessed-speed")
	research.Value("guessed-speed")
}

// stopped is a test held to a stop that says what it was asked.
func stopped(t *testing.T, saying string) {
	said := recover()
	err, ok := said.(error)
	if !ok || !strings.Contains(err.Error(), saying) {
		t.Errorf("stopped with %v, want %q", said, saying)
	}
}

// TestTwoReadsOfUntouchedDataAgree
//
//	tests: Read
//	behaviour: two reads that no caller has changed hold the same names and values
//	anti-test of: TestCallerChangesToReadCannotAlterTheRetainedValues
//	added: 2026-12-10
func TestTwoReadsOfUntouchedDataAgree(t *testing.T) {
	first, err := research.Read()
	if err != nil {
		t.Fatal(err)
	}
	second, err := research.Read()
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != len(second) || first[0].Name() != second[0].Name() ||
		first[0].Value() != second[0].Value() {
		t.Error("two reads of the same data differ")
	}
}

// TestCallerChangesToReadCannotAlterTheRetainedValues
//
//	tests: Read, Value
//	behaviour: a caller that changes what Read gave it alters neither the retained values nor a later read
//	added: 2026-11-09
func TestCallerChangesToReadCannotAlterTheRetainedValues(t *testing.T) {
	read, err := research.Read()
	if err != nil {
		t.Fatal(err)
	}
	name, value := read[0].Name(), read[0].Value()
	if got := research.Value(name); got != value {
		t.Fatal("wrong retained value")
	}
	originalText := read[0].From().Text()
	read[0] = numbers.Number{}
	later, err := research.Read()
	if err != nil {
		t.Fatal(err)
	}
	if research.Value(name) != value || later[0].Value() != value || later[0].From().Text() != originalText {
		t.Fatal("a caller changed the private catalogue or a later read")
	}
}
