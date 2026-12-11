package weather

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// TestWeatherMapsAreTheGridsSize
//
//	tests: Weather.Spun, Weather.Bands, Weather.Aged
//	behaviour: each weather map is as wide as the grid's rows and as high as its row count
//	anti-test of: TestWeatherMapsKeepSouthAtTheBottom
//	added: 2026-12-10
func TestWeatherMapsAreTheGridsSize(t *testing.T) {
	made := small(t, 7)
	grid := made.grid
	for name, size := range map[string]image.Rectangle{
		"spun": made.Spun().Bounds(), "bands": made.Bands(0.1).Bounds(),
		"aged": made.Aged(1).Bounds()} {
		if size.Dx() != grid.across || size.Dy() != grid.rows {
			t.Errorf("the %s map is %v, the grid %d by %d", name, size,
				grid.across, grid.rows)
		}
	}
}

// TestWeatherMapsKeepSouthAtTheBottom
//
//	tests: Weather.Spun, Weather.Bands, Weather.Aged, Weather.Fastest
//	behaviour: the vorticity, band and age maps keep south at the bottom, still air white; clock and wind read
//	added: 2026-11-09
func TestWeatherMapsKeepSouthAtTheBottom(t *testing.T) {
	made := small(t, 7)
	grid := made.grid
	for j := range grid.rows {
		for i := range grid.across {
			n := grid.at(i, j)
			made.origin[n] = 0
			made.age[n] = 0
			if j == 0 {
				made.vorticity[n] = made.spin
				made.age[n] = 1e9
			}
			if j == grid.rows-1 {
				made.vorticity[n] = -made.spin
			}
		}
	}
	spun, bands, aged := made.Spun(), made.Bands(0.1), made.Aged(1)
	if spun.RGBAAt(0, grid.rows-1) != (color.RGBA{255, 0, 0, 255}) || spun.RGBAAt(0, 0) != (color.RGBA{0, 0, 255, 255}) {
		t.Fatal("vorticity map reversed")
	}
	if spun.RGBAAt(0, 1) != (color.RGBA{255, 255, 255, 255}) {
		t.Fatal("still air is not white")
	}
	if bands.RGBAAt(0, 0) != (color.RGBA{128, 102, 70, 255}) {
		t.Fatal("equatorial bands changed")
	}
	if aged.RGBAAt(0, 0) != (color.RGBA{255, 255, 255, 255}) || aged.RGBAAt(0, grid.rows-1) != (color.RGBA{130, 75, 40, 255}) {
		t.Fatal("age map endpoint or latitude reversed")
	}
	if made.Clock() != 0 || made.Fastest() <= 0 {
		t.Fatal("clock or wind ignored")
	}
}

// ramped is a small weather whose bands and vorticity rise with the
// column and whose age falls with it, the same in every row.
func ramped(t *testing.T) *Weather {
	t.Helper()
	made := small(t, 5)
	g := made.grid
	for j := range g.rows {
		for i := range g.across {
			n := g.at(i, j)
			made.origin[n] = float64(i)
			made.vorticity[n] = made.spin * float64(i)
			made.age[n] = -float64(i)
		}
	}
	return made
}

// TestWeatherInterpolationAtACellsMiddleIsTheCell
//
//	tests: Weather.At
//	behaviour: read at a cell's own middle, the weather is that cell's bands and vorticity, with nothing mixed in
//	anti-test of: TestWeatherInterpolationWrapsAndPolesForgetLongitude
//	added: 2026-12-10
func TestWeatherInterpolationAtACellsMiddleIsTheCell(t *testing.T) {
	made := ramped(t)
	origin, spin, age := made.At(made.grid.latitude(5), 2*made.grid.run())
	if !(math.Abs(origin-2) <= 1e-12) || !(math.Abs(spin-1) <= 1e-12) ||
		age != 0 {
		t.Errorf("a cell's middle read %g %g %g", origin, spin, age)
	}
}

// TestWeatherInterpolationWrapsAndPolesForgetLongitude
//
//	tests: Weather.At
//	behaviour: reading between cells mixes them, the longitude seam wraps, and at the poles longitude is forgotten
//	added: 2026-11-09
func TestWeatherInterpolationWrapsAndPolesForgetLongitude(t *testing.T) {
	made := ramped(t)
	g := made.grid
	latitude := g.latitude(5)
	origin, spin, age := made.At(latitude, 1.5*g.run())
	if !(math.Abs(origin-1.5) <= 1e-12) || !(math.Abs(spin-.75) <= 1e-12) || age != 0 {
		t.Fatalf("midpoint %g %g %g", origin, spin, age)
	}
	a, b, c := made.At(latitude, -.5*g.run())
	d, e, f := made.At(latitude, (float64(g.across)-.5)*g.run())
	if !(math.Abs(a-d) <= 1e-12) || !(math.Abs(b-e) <= 1e-12) || c != f {
		t.Fatal("longitude seam")
	}
	for _, pole := range []float64{-math.Pi / 2, math.Pi / 2} {
		origin, spin, age := made.At(pole, 0)
		other, _, _ := made.At(pole, math.Pi)
		if !(math.Abs(origin-15.5) <= 1e-12) || origin != other || spin != 0 || age != 0 {
			t.Fatalf("pole %g %g %g %g", origin, other, spin, age)
		}
	}
}

// TestAWaveIsNotZonal
//
//	tests: Weather.Zonality
//	behaviour: vorticity that varies round the circles alone holds less than all its energy in the zonal flow
//	anti-test of: TestStillWeatherHasNoZonalEnergyAndJetsHoldTheirEnergy
//	added: 2026-12-10
func TestAWaveIsNotZonal(t *testing.T) {
	made := small(t, 4)
	for j := range made.grid.rows {
		for i := range made.grid.across {
			made.vorticity[made.grid.at(i, j)] = 1e-5 * math.Sin(
				float64(i)*made.grid.run()*3)
		}
	}
	if got := made.Zonality(); !(got < 0.5) {
		t.Errorf("a wave holds %g of its energy in the zonal flow", got)
	}
}

// TestStillWeatherHasNoZonalEnergyAndJetsHoldTheirEnergy
//
//	tests: Weather.Zonality, Weather.Zonal
//	behaviour: still air has no zonal wind or energy, and a pure zonal flow holds all its energy in the zonal flow
//	added: 2026-11-09
func TestStillWeatherHasNoZonalEnergyAndJetsHoldTheirEnergy(t *testing.T) {
	made := small(t, 4)
	if made.Zonality() != 0 {
		t.Fatal("energy in still air")
	}
	for _, v := range made.Zonal() {
		if v != 0 {
			t.Fatal("wind in still air")
		}
	}
	for j := range made.grid.rows {
		for i := range made.grid.across {
			made.vorticity[made.grid.at(i, j)] = 1e-5 * math.Sin(float64(j))
		}
	}
	if got := made.Zonality(); !(math.Abs(got-1) <= 1e-12) {
		t.Fatalf("pure zonal flow holds %g", got)
	}
}

// TestWeatherConstructorsAcceptTheDomainsJustInside
//
//	tests: NewGrid, NewStirring, New
//	behaviour: a grid of eight by four, a stirring and a weather of times of one are made
//	anti-test of: TestWeatherConstructorsRefuseInvalidDomains
//	added: 2026-12-10
func TestWeatherConstructorsAcceptTheDomainsJustInside(t *testing.T) {
	grid, err := NewGrid(8, 4, 1, 1)
	if err != nil {
		t.Fatalf("a grid of eight by four: %v", err)
	}
	stirring, err := NewStirring(1, 1, 1)
	if err != nil {
		t.Fatalf("a stirring of ones: %v", err)
	}
	if _, err := New(grid, 1, 1, 1, stirring, 1); err != nil {
		t.Fatalf("a weather of ones: %v", err)
	}
}

// TestWeatherConstructorsRefuseInvalidDomains
//
//	tests: NewGrid, NewStirring, New
//	behaviour: a grid not a power of two wide, too few rows, a bad limit, or a stirring or time of nought errs
//	added: 2026-11-09
//
// the bad limits are none at all and one past the pole.
func TestWeatherConstructorsRefuseInvalidDomains(t *testing.T) {
	for _, test := range [][4]float64{{7, 4, 1, 1}, {8, 3, 1, 1}, {8, 4, 0, 1}, {8, 4, math.Pi / 2, 1}, {8, 4, 1, 0}} {
		if _, err := NewGrid(int(test[0]), int(test[1]), test[2], test[3]); err == nil {
			t.Fatalf("grid %v", test)
		}
	}
	for _, test := range [][3]float64{{0, 1, 1}, {1, 0, 1}, {1, 1, 0}} {
		if _, err := NewStirring(test[0], test[1], test[2]); err == nil {
			t.Fatal("invalid stirring")
		}
		made := small(t, 1)
		if _, err := New(made.grid, test[0], test[1], test[2], made.stirring, 1); err == nil {
			t.Fatal("invalid weather time")
		}
	}
}
