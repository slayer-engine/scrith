package texture

import "testing"

// TestAPickedFileThatDoesNotReadStopsTheProgram
//
//	tests: readPicked
//	behaviour: a picked numbers file that does not read panics, naming the fault
//	anti-test of: TestTheShippedPickedFileReadsWithoutStoppingTheProgram
//	added: 2026-12-10
func TestAPickedFileThatDoesNotReadStopsTheProgram(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a broken picked file was read")
		}
	}()
	readPicked([]byte("numbers: ["))
}

// TestTheShippedPickedFileReadsWithoutStoppingTheProgram
//
//	tests: readPicked
//	behaviour: the shipped picked numbers file reads and holds numbers
//	anti-test of: TestAPickedFileThatDoesNotReadStopsTheProgram
//	added: 2026-12-10
func TestTheShippedPickedFileReadsWithoutStoppingTheProgram(t *testing.T) {
	if len(readPicked(pickedRaw)) == 0 {
		t.Error("the shipped picked file holds no numbers")
	}
}
