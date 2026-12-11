package voxel

import (
	"errors"
	"math"
	"math/bits"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// kindSamples is how many points along each axis of a cell a kind is
// chosen by: four, so sixty-four in all, one bit each.
const kindSamples = 4

// kindMasks is, for each kind, which of a cell's sample points it holds,
// a bit each, in the order samplePoint numbers them.
var kindMasks = sync.OnceValue(func() []uint64 {
	kinds := Kinds()
	masks := make([]uint64, len(kinds))
	for k, kind := range kinds {
		for i := range kindSamples * kindSamples * kindSamples {
			if kind.Keeps(samplePoint(i)) {
				masks[k] |= 1 << i
			}
		}
	}
	return masks
})

// samplePoint is the i-th sample point of a cell in its own units, the
// cell from nought to one on each axis.
func samplePoint(i int) maths.Vec {
	at := func(n int) float64 { return (float64(n) + .5) / kindSamples }
	return maths.V(at(i%kindSamples), at(i/kindSamples%kindSamples), at(i/(kindSamples*kindSamples)))
}

// nearestKind is the cube or cut whose held sample points differ least
// from inside, and by how many. Ties go to the cube, then to the kinds in
// order.
func nearestKind(inside uint64) (Kind, int) {
	masks := kindMasks()
	best, bestMiss := Cube, bits.OnesCount64(inside^masks[Cube])
	for k, mask := range masks[1:] {
		if miss := bits.OnesCount64(inside ^ mask); miss < bestMiss {
			best, bestMiss = Kind(k+1), miss
		}
	}
	return best, bestMiss
}

// ChooseKind is the kind of the cell whose low corner is at origin, of the
// given size, that best matches a solid told by its distance: the cube or
// cut whose held sample points differ least from those inside, and whether
// any is better than leaving the cell empty. An empty cell must be strictly
// better. Only the distance's sign is read.
func ChooseKind(distance func(maths.Vec) float64, origin maths.Vec, cell float64) (Kind, bool, error) {
	var inside uint64
	for i := range kindSamples * kindSamples * kindSamples {
		d := distance(origin.Add(samplePoint(i).Scale(cell)))
		if math.IsNaN(d) || math.IsInf(d, 0) {
			return Cube, false, errors.New("voxel: a kind met a distance that is no number")
		}
		if d <= 0 {
			inside |= 1 << i
		}
	}
	kind, miss := nearestKind(inside)
	return kind, bits.OnesCount64(inside) >= miss, nil
}

// kindOfPlane is the kind nearest the solid behind a plane through at that
// faces out along way, both in the cell's own units: the samples on the
// plane's inner side, matched to the kinds. It is never empty: a surface
// passes through the cell.
func kindOfPlane(at, way maths.Vec) Kind {
	var inside uint64
	for i := range kindSamples * kindSamples * kindSamples {
		if samplePoint(i).Sub(at).Dot(way) <= 0 {
			inside |= 1 << i
		}
	}
	kind, _ := nearestKind(inside)
	return kind
}
