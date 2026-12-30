// Package repair mends a mesh that somebody else made. It welds corners that are
// in the same place, throws away loose crumbs, turns shells the right way out,
// puts a bottom on a scan that has none, and, when there's no saving what's
// there, builds the surface again from its winding numbers or from points.
//
// Each of these changes the shape, so nothing here runs unless you call it, and
// each gives you a report of what it did. CapPlanar and AddPlinth take z as up,
// as a printer does, and not y as in the rest of scrith.
//
// To find out what's wrong and change nothing, use scrith/printcheck.
package repair

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// rawSurfaceFn is the constructor seam used internally to build output
// RawSurface values cleanly while keeping refusal propagation testable.
type rawSurfaceFn func([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error)

// Budget caps memory, sampling density, output size, and iteration counts
// before any repair or reconstruction allocates working grids.
type Budget struct {
	MaxFieldSamples    int64
	MaxWorkingBytes    int64
	MaxOutputTriangles int
	MaxRepairIters     int
	MaxTileCount       int
}

// DefaultBudget returns picked conservative working budgets suitable for
// tabletop and cropped miniature print reconstruction without OOM risk.
func DefaultBudget() Budget {
	return Budget{
		MaxFieldSamples:    64_000_000,
		MaxWorkingBytes:    1 << 30, // 1 GiB
		MaxOutputTriangles: 4_000_000,
		MaxRepairIters:     4,
		MaxTileCount:       4096,
	}
}

// resolved fills zero fields from DefaultBudget and refuses negative values.
func (b Budget) resolved() (Budget, error) {
	def := DefaultBudget()
	if b.MaxFieldSamples < 0 || b.MaxWorkingBytes < 0 ||
		b.MaxOutputTriangles < 0 || b.MaxRepairIters < 0 || b.MaxTileCount < 0 {
		return Budget{}, fmt.Errorf("repair: budget limits must be non-negative")
	}
	if b.MaxFieldSamples == 0 {
		b.MaxFieldSamples = def.MaxFieldSamples
	}
	if b.MaxWorkingBytes == 0 {
		b.MaxWorkingBytes = def.MaxWorkingBytes
	}
	if b.MaxOutputTriangles == 0 {
		b.MaxOutputTriangles = def.MaxOutputTriangles
	}
	if b.MaxRepairIters == 0 {
		b.MaxRepairIters = def.MaxRepairIters
	}
	if b.MaxTileCount == 0 {
		b.MaxTileCount = def.MaxTileCount
	}
	return b, nil
}

// checkGridBudget verifies grid dimensions against Budget before allocation,
// using overflow-safe arithmetic.
func checkGridBudget(dims [3]int, bytesPerSample int64, b Budget) (samples, workingBytes int64, err error) {
	for axis, n := range dims {
		if n < 1 {
			return 0, 0, fmt.Errorf("repair: grid axis %d dimension %d must be positive", axis, n)
		}
	}
	if bytesPerSample < 1 {
		return 0, 0, fmt.Errorf("repair: bytesPerSample must be positive")
	}
	n0, n1, n2 := int64(dims[0]), int64(dims[1]), int64(dims[2])
	if n0 > math.MaxInt64/n1 || n0*n1 > math.MaxInt64/n2 {
		return 0, 0, fmt.Errorf("repair: grid dimensions %v overflow sample count", dims)
	}
	samples = n0 * n1 * n2
	if samples > b.MaxFieldSamples {
		return samples, 0, fmt.Errorf("repair: grid requires %d samples, exceeding MaxFieldSamples %d",
			samples, b.MaxFieldSamples)
	}
	if samples > math.MaxInt64/bytesPerSample {
		return samples, 0, fmt.Errorf("repair: projected working memory overflows int64")
	}
	workingBytes = samples * bytesPerSample
	if workingBytes > b.MaxWorkingBytes {
		return samples, workingBytes, fmt.Errorf("repair: grid requires %d working bytes, exceeding MaxWorkingBytes %d",
			workingBytes, b.MaxWorkingBytes)
	}
	return samples, workingBytes, nil
}
