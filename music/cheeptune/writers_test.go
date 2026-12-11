package cheeptune

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image/png"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/music/cheeptune/mocks"
)

// This file holds the tests of the writers, which take an io.Writer and are
// tried with a generated mock of one, and of what is compiled in or built
// by the package and so cannot be refused. Each has its anti-test.

// errDisk is what the mock writer answers when it is told the disk is full.
var errDisk = errors.New("the disk is full")

// TestAWavThatCannotBeWrittenIsRefusedWithTheWritersError
//
//	tests: Piece.WriteWAV
//	behaviour: a writer that fails makes WriteWAV return that error, after one write
//	added: 2026-12-10
func TestAWavThatCannotBeWrittenIsRefusedWithTheWritersError(t *testing.T) {
	writer := mocks.NewMockWriter(gomock.NewController(t))
	writer.EXPECT().Write(gomock.Any()).Return(0, errDisk)
	err := pieceOf(t, 4, stillLead).WriteWAV(writer)
	if !errors.Is(err, errDisk) {
		t.Errorf("a full disk gave %v", err)
	}
}

// TestAWavIsWrittenWholeInOneWrite
//
//	tests: Piece.WriteWAV
//	behaviour: a writer that takes it gets a header, then every sample as 16 bits left and right
//	anti-test of: TestAWavThatCannotBeWrittenIsRefusedWithTheWritersError
//	added: 2026-12-10
func TestAWavIsWrittenWholeInOneWrite(t *testing.T) {
	p := pieceOf(t, 4, stillLead)
	var got []byte
	writer := mocks.NewMockWriter(gomock.NewController(t))
	writer.EXPECT().Write(gomock.Any()).DoAndReturn(
		func(b []byte) (int, error) {
			got = append(got, b...)
			return len(b), nil
		})
	if err := p.WriteWAV(writer); err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	if want := wavHeader + wavFrame*len(p.Left); len(got) != want {
		t.Fatalf("%d bytes written, want %d", len(got), want)
	}
	if string(got[:4]) != "RIFF" || string(got[8:16]) != "WAVEfmt " {
		t.Errorf("the file starts %q", got[:16])
	}
	if le.Uint32(got[24:]) != uint32(p.Rate) {
		t.Errorf("the rate is %d, want %d", le.Uint32(got[24:]), p.Rate)
	}
	if le.Uint32(got[40:]) != uint32(wavFrame*len(p.Left)) {
		t.Errorf("the data is %d bytes", le.Uint32(got[40:]))
	}
	at := len(p.Left) / 2
	left := le.Uint16(got[wavHeader+wavFrame*at:])
	right := le.Uint16(got[wavHeader+wavFrame*at+2:])
	if left != uint16(pcm16(p.Left[at])) || right != uint16(pcm16(p.Right[at])) {
		t.Errorf("sample %d is %d and %d, want %d and %d", at, left, right,
			pcm16(p.Left[at]), pcm16(p.Right[at]))
	}
}

// TestARollThatCannotBeWrittenIsRefusedWithTheWritersError
//
//	tests: Piece.WriteRoll
//	behaviour: a writer that fails makes WriteRoll return that error
//	added: 2026-12-10
func TestARollThatCannotBeWrittenIsRefusedWithTheWritersError(t *testing.T) {
	writer := mocks.NewMockWriter(gomock.NewController(t))
	writer.EXPECT().Write(gomock.Any()).Return(0, errDisk)
	err := pieceOf(t, 4, stillLead).WriteRoll(writer)
	if !errors.Is(err, errDisk) {
		t.Errorf("a full disk gave %v", err)
	}
}

// TestARollIsWrittenAsAPictureTheSizeOfTheRoll
//
//	tests: Piece.WriteRoll
//	behaviour: a writer that takes it gets a PNG that decodes to the picture roll draws
//	anti-test of: TestARollThatCannotBeWrittenIsRefusedWithTheWritersError
//	added: 2026-12-10
func TestARollIsWrittenAsAPictureTheSizeOfTheRoll(t *testing.T) {
	p := pieceOf(t, 4, stillLead)
	var got bytes.Buffer
	writer := mocks.NewMockWriter(gomock.NewController(t))
	writer.EXPECT().Write(gomock.Any()).DoAndReturn(got.Write).AnyTimes()
	if err := p.WriteRoll(writer); err != nil {
		t.Fatal(err)
	}
	img, err := png.Decode(&got)
	if err != nil {
		t.Fatal(err)
	}
	if want := p.roll().Bounds(); img.Bounds() != want {
		t.Errorf("the picture is %v, want %v", img.Bounds(), want)
	}
}

// TestEnsurePanicsWithTheErrorItIsGiven
//
//	tests: ensure, must
//	behaviour: an error given to ensure or must is the panic, so a failure of the compiled-in is loud
//	added: 2026-12-10
func TestEnsurePanicsWithTheErrorItIsGiven(t *testing.T) {
	for name, call := range map[string]func(){
		"ensure": func() { ensure(errDisk) },
		"must":   func() { must(1, errDisk) },
	} {
		func() {
			defer func() {
				if got := recover(); got != errDisk {
					t.Errorf("%s panicked with %v", name, got)
				}
			}()
			call()
		}()
	}
}

// TestMustGivesBackWhatIsGoodAndEnsureLetsItBe
//
//	tests: ensure, must
//	behaviour: with no error, must returns its value and neither panics
//	anti-test of: TestEnsurePanicsWithTheErrorItIsGiven
//	added: 2026-12-10
func TestMustGivesBackWhatIsGoodAndEnsureLetsItBe(t *testing.T) {
	ensure(nil)
	if got := must(7, nil); got != 7 {
		t.Errorf("must gave %d, want 7", got)
	}
}

// TestTheCompiledInDocumentsAndFontAreAllThere
//
//	tests: documents, newFace
//	behaviour: the built-in and library documents are read and the font makes a face, none panicking
//	added: 2026-12-10
func TestTheCompiledInDocumentsAndFontAreAllThere(t *testing.T) {
	if len(builtinDocs) == 0 || len(libraryDocs) == 0 {
		t.Errorf("%d built-in and %d library documents",
			len(builtinDocs), len(libraryDocs))
	}
	if len(documents(builtin, "builtin")) != len(builtinDocs) {
		t.Error("reading the built-ins again found other documents")
	}
	newFace().Close()
}

// TestADirectoryThatIsNotCompiledInPanicsWhenItIsRead
//
//	tests: documents
//	behaviour: documents on a directory the embed does not have panics, so a bad embed is loud
//	anti-test of: TestTheCompiledInDocumentsAndFontAreAllThere
//	added: 2026-12-10
func TestADirectoryThatIsNotCompiledInPanicsWhenItIsRead(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a directory that is not there was read without a panic")
		}
	}()
	documents(builtin, "nowhere")
}
