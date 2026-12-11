//go:build draw

package cheeptune

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// dusk is one rendered piece the tests below share, so that a render is
// paid for once.
var dusk = sync.OnceValues(func() (*Piece, error) {
	return Open("@dusk", "@dmg-pad")
})

// TestACookedPieceThatWasRenderedNotOpenedIsNamedForItsSamples
//
//	tests: Piece.Cook, keyOf
//	behaviour: a piece rendered and not opened is cooked under a name from its samples, to the same file again
//	added: 2026-11-14
func TestACookedPieceThatWasRenderedNotOpenedIsNamedForItsSamples(t *testing.T) {
	s, err := ReadScore("@dusk")
	if err != nil {
		t.Fatal(err)
	}
	v, err := ReadVoicing("@dmg-pad")
	if err != nil {
		t.Fatal(err)
	}
	p, err := Render(s, v)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	first, err := p.Cook(dir)
	if err != nil {
		t.Fatal(err)
	}
	again, err := p.Cook(dir)
	if err != nil || again != first {
		t.Errorf("a second cook moved the file: %v %s %s", err, first, again)
	}
	if !strings.Contains(filepath.Base(first), "dusk-dmg-pad-") {
		t.Errorf("the name %s does not hold the score and voicing", first)
	}
}

// TestACookIntoAFileIsRefused
//
//	tests: Piece.Cook
//	behaviour: a cook into a path under a file, where no folder can be made, is an error
//	anti-test of: TestACookedPieceThatWasRenderedNotOpenedIsNamedForItsSamples
//	added: 2026-12-10
func TestACookIntoAFileIsRefused(t *testing.T) {
	p, err := dusk()
	if err != nil {
		t.Fatal(err)
	}
	first, err := p.Cook(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.Cook(filepath.Join(first, "inside")); err == nil {
		t.Error("a cook into a file was accepted")
	}
}

// TestAPieceIsWrittenAsAWavWhereItCanBeCreated
//
//	tests: Piece.SaveWAV, Piece.WriteWAV
//	behaviour: a piece saved into a folder that exists is a file that starts as a RIFF wave
//	added: 2026-12-10
func TestAPieceIsWrittenAsAWavWhereItCanBeCreated(t *testing.T) {
	p, err := dusk()
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "x.wav")
	if err := p.SaveWAV(path); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 12 || string(b[0:4]) != "RIFF" || string(b[8:12]) != "WAVE" {
		t.Errorf("the saved file does not start as a wave: %q", b[:12])
	}
}

// TestAPieceCannotBeWrittenWhereNothingCanBeCreated
//
//	tests: Piece.SaveWAV, saveTo
//	behaviour: a piece is not written into a directory that is not there
//	anti-test of: TestAPieceIsWrittenAsAWavWhereItCanBeCreated
//	added: 2026-11-14
func TestAPieceCannotBeWrittenWhereNothingCanBeCreated(t *testing.T) {
	p, err := dusk()
	if err != nil {
		t.Fatal(err)
	}
	nowhere := filepath.Join(t.TempDir(), "no", "such", "dir", "x")
	if err := p.SaveWAV(nowhere + ".wav"); err == nil {
		t.Error("a wav was written into a directory that is not there")
	}
}

// TestARollIsWrittenAsAPNG
//
//	tests: Piece.WriteRoll
//	behaviour: a roll is written to a writer as a PNG
//	added: 2026-11-14
func TestARollIsWrittenAsAPNG(t *testing.T) {
	p, err := dusk()
	if err != nil {
		t.Fatal(err)
	}
	var written bytes.Buffer
	if err := p.WriteRoll(&written); err != nil {
		t.Fatal(err)
	}
	b := written.Bytes()
	if !bytes.HasPrefix(b, []byte("\x89PNG")) {
		t.Errorf("the file starts %q", b[:4])
	}
}

// TestARollIsNotWrittenToAFileThatIsClosed
//
//	tests: Piece.WriteRoll
//	behaviour: a roll written to a closed file is an error and not a silent loss
//	anti-test of: TestARollIsWrittenAsAPNG
//	added: 2026-12-10
func TestARollIsNotWrittenToAFileThatIsClosed(t *testing.T) {
	p, err := dusk()
	if err != nil {
		t.Fatal(err)
	}
	closed, err := os.Create(filepath.Join(t.TempDir(), "roll.png"))
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	if err := p.WriteRoll(closed); err == nil {
		t.Error("a roll was written to a file that is closed")
	}
}
