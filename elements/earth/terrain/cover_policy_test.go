package terrain

import (
	"bytes"
	"errors"
	"os"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/terrain/mocks"
)

// TestOpenReaderAndBuildWindowRefuseABrokenPolicy
//
//	tests: OpenReader, BuildWindow
//	behaviour: a resource book that cannot be read refuses both, unchanged
//	added: 2026-12-10
func TestOpenReaderAndBuildWindowRefuseABrokenPolicy(t *testing.T) {
	gone := errors.New("book is gone")
	usePolicy(t, nil, gone)
	if _, err := OpenReader(bytes.NewReader(nil), 0); !errors.Is(err, gone) {
		t.Errorf("OpenReader with a broken book: %v", err)
	}
	height := func(int, int) (float64, error) { return 0, nil }
	if _, err := BuildWindow(0, 0, 2, 2, 1, height); !errors.Is(err, gone) {
		t.Errorf("BuildWindow with a broken book: %v", err)
	}
}

// TestBuildWindowTakesTheShippedPolicy
//
//	tests: BuildWindow
//	behaviour: with the shipped resource book a small window is built
//	anti-test of: TestOpenReaderAndBuildWindowRefuseABrokenPolicy
//	added: 2026-12-10
func TestBuildWindowTakesTheShippedPolicy(t *testing.T) {
	height := func(int, int) (float64, error) { return 1, nil }
	if _, err := BuildWindow(0, 0, 2, 2, 1, height); err != nil {
		t.Errorf("a small window with the shipped book: %v", err)
	}
}

// TestAFileThatCannotBeSizedIsRefusedAndClosed
//
//	tests: openFile
//	behaviour: a file whose size cannot be asked is closed, the error kept
//	added: 2026-12-10
func TestAFileThatCannotBeSizedIsRefusedAndClosed(t *testing.T) {
	unsized := errors.New("no size")
	file := mocks.NewSizedFile(gomock.NewController(t))
	file.EXPECT().Stat().Return(nil, unsized)
	file.EXPECT().Close().Return(nil)
	budget := RasterBudget{CacheBytes: 2000, CacheTiles: 5, TileBytes: 300,
		MetadataBytes: 400}
	if _, err := openFile(file, "x.tif", budget); !errors.Is(err, unsized) {
		t.Errorf("a file that cannot be sized: %v", err)
	}
}

// TestAFileThatCanBeSizedIsRead
//
//	tests: openFile
//	behaviour: an opened file of a raster is read, and the raster closes it
//	anti-test of: TestAFileThatCannotBeSizedIsRefusedAndClosed
//	added: 2026-12-10
func TestAFileThatCanBeSizedIsRead(t *testing.T) {
	path := newTiffSpec(tiffLittle, false, 5, 4, 4, 4, rampAt).
		place(100, 50, 1, 1).write(t)
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	budget := RasterBudget{CacheBytes: 2000, CacheTiles: 5, TileBytes: 300,
		MetadataBytes: 400}
	raster, err := openFile(file, path, budget)
	if err != nil {
		t.Fatal(err)
	}
	if err := raster.Close(); err != nil {
		t.Errorf("closing the raster: %v", err)
	}
}
