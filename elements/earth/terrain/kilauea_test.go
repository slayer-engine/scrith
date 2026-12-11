package terrain

import (
	"math"
	"os"
	"path/filepath"
	"testing"
)

// kilauea is the usgs's 2019 model of kilauea on this machine's shelf,
// unpacked, or the test is skipped: it is 1.9 gb and never in the
// repository.
func kilauea(t *testing.T) *Raster {
	t.Helper()
	shelf := os.Getenv("SLAYER_SHELF")
	path := filepath.Join(shelf, "unpacked", "kil_2019dem", "kil_2019dem.tif")
	if shelf == "" {
		t.Skip("no SLAYER_SHELF")
	}
	if _, err := os.Stat(path); err != nil {
		t.Skipf("the kīlauea model is not unpacked on the shelf: %v", err)
	}
	raster, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { raster.Close() })
	return raster
}

// TestKilaueaIsWhereItsFilesSay
//
//	tests: Open
//	behaviour: the model is 59,405 by 25,350 samples a metre apart, its first corner where its tags say
//	added: 2026-11-01
//
// the world file says the same corner.
func TestKilaueaIsWhereItsFilesSay(t *testing.T) {
	raster := kilauea(t)
	across, down := raster.Size()
	west, north, spacing := raster.Corner()
	near := func(got, want float64) bool { return math.Abs(got-want) < 1e-6 }
	if across != 59405 || down != 25350 || spacing != 1 ||
		!near(west, 251015.7644) || !near(north, 2160186.5221) {
		t.Errorf("%d by %d, %g apart, corner %f e %f n", across, down,
			spacing, west, north)
	}
}

// TestKilaueaIkiIsACrater
//
//	tests: Raster.Window
//	behaviour: a 600 m window at Kilauea Iki has every height in the model's range, the crater 100 m down
//	added: 2026-11-01
//
// the crater is a hundred metres or more below its rim.
func TestKilaueaIkiIsACrater(t *testing.T) {
	raster := kilauea(t)
	window, err := raster.Window(264500, 2148100, 61, 61, 10)
	if err != nil {
		t.Fatal(err)
	}
	lowest, highest := 1e9, -1e9
	for down := range 61 {
		for across := range 61 {
			height := window.At(across, down)
			lowest, highest = min(lowest, height), max(highest, height)
		}
	}
	t.Logf("kīlauea iki window: %.1f m to %.1f m", lowest, highest)
	if lowest < -1.03 || highest > 1305.67 || highest-lowest < 100 {
		t.Errorf("heights %.1f to %.1f m", lowest, highest)
	}
}

// TestKilaueaIsAMapInMetresAndNotADegreeGridOrASphere
//
//	tests: Raster.Earth, Raster.EquirectangularSphere
//	behaviour: the model is a projected map in metres, so it is neither a degree grid nor a sphere map
//	anti-test of: TestKilaueaIsWhereItsFilesSay
//	added: 2026-12-10
func TestKilaueaIsAMapInMetresAndNotADegreeGridOrASphere(t *testing.T) {
	raster := kilauea(t)
	if _, ok := raster.Earth(); ok {
		t.Error("the model was taken for a degree grid of the earth")
	}
	if _, ok := raster.EquirectangularSphere(); ok {
		t.Error("the model was taken for a sphere map")
	}
}

// TestAWindowOffTheKilaueaModelIsRefused
//
//	tests: Raster.Window
//	behaviour: a window placed far west of the model's corner leaves the raster and is refused
//	anti-test of: TestKilaueaIkiIsACrater
//	added: 2026-12-10
func TestAWindowOffTheKilaueaModelIsRefused(t *testing.T) {
	const west, north = 0.0, 2148100.0 // picked: a place the model does not reach
	raster := kilauea(t)
	if _, err := raster.Window(west, north, 61, 61, 10); err == nil {
		t.Error("a window off the model was made")
	}
}
