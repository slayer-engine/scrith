// This file is how foam lies where a wind's own waves left it: torn into
// streaks down the wind, and more of it on one patch of sea than on another.
// It is worked out where the foam is looked at. A sheet of foam repeats, and
// its samples are some metres apart, and neither may be seen.

package foam

import "math"

// Wind is the way a wind blows over the water: the sine and the cosine of its
// angle from east, counted toward north.
type Wind struct{ Sin, Cos float64 }

// Streaks are the numbers blown foam is torn by, for a renderer that works it
// out on a device as Sheet.Seen does here.
type Streaks struct {
	// Wide and Long are how wide a streak is and how long, in metres, and
	// Finer how many times finer the ones within it are.
	Wide, Long, Finer float64
	// Torn is how uneven they leave foam that has all but gone. Foam as thick
	// as it gets is not torn at all.
	Torn float64
	// Patch is how wide a patch of sea is where the wind is up, or down, in
	// metres, and Patched how much more or less foam there is on it, as a
	// share.
	Patch, Patched float64
	// Aside is how far aside of a place a sheet is read for it, or its
	// samples would show as corners, and Bend how far on that changes, both
	// in the sheet's own samples.
	Aside, Bend float64
	// First is the number of the first noise these are drawn from: the first
	// of five the lace has no use for.
	First int
}

// streaks is this package's own. All of it is picked by eye.
var streaks = Streaks{Wide: 1.5, Long: 6, Finer: 2.6, Torn: 0.8, Patch: 170,
	Patched: 0.9, Aside: 0.6, Bend: 1.3, First: pair + holes*(pair+1)}

// Blown is the numbers blown foam is torn by.
func Blown() Streaks { return streaks }

// Seen is the foam on a sheet as a wind has it lie, at a place in metres east
// and south of the middle of its square, and as a pixel width metres wide sees
// it. The place is one that goes with the water.
func (sheet *Sheet) Seen(east, south float64, wind Wind, width float64) Foam {
	overEast, overSouth := sheet.aside(east, south, width)
	lies := sheet.At(sheet.Extent/2+east+overEast,
		sheet.Extent/2-south-overSouth, width)
	layers := lies.Layers()
	if layers < least {
		return Foam{}
	}
	much, _ := sway(east/streaks.Patch, south/streaks.Patch, streaks.First+2)
	times := (1 + streaks.Patched*much) * torn(east, south, wind, width,
		layers)
	return Foam{lies.Brief * times, lies.Lasting * times}
}

// aside is how far aside of a place a sheet is read for it, in metres east and
// south: nowhere for a pixel that is wider than its samples.
func (sheet *Sheet) aside(east, south, width float64) (overEast,
	overSouth float64) {
	each := sheet.Extent / float64(sheet.samples)
	far := streaks.Aside * each * shownOf(each, width)
	if far == 0 {
		return 0, 0
	}
	fine := 1 / (streaks.Bend * each)
	one, two := sway(east*fine, south*fine, streaks.First+3)
	fine *= streaks.Finer
	three, four := sway(east*fine, south*fine, streaks.First+4)
	return far * (one + three/2), far * (two + four/2)
}

// torn is how many times what lies there on the mean the foam in the streaks
// at a place is, given how many layers that is.
func torn(east, south float64, wind Wind, width, layers float64) float64 {
	much := streaks.Torn * (1 - math.Min(1, layers/Fullest)) *
		shownOf(streaks.Wide, width)
	if much == 0 {
		return 1
	}
	along := (east*wind.Cos - south*wind.Sin) / streaks.Long
	across := (east*wind.Sin + south*wind.Cos) / streaks.Wide
	one, _ := sway(along, across, streaks.First)
	two, _ := sway(along*streaks.Finer, across*streaks.Finer, streaks.First+1)
	return unevenly(much, one+two)
}
