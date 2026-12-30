package noise

import (
	"math"
	"testing"
)

// pointOf is the step from a place to the point of a lattice cell, by the hash
// alone.
func pointOf(seed uint64, cell [axes]int64, at step) step {
	var toward step
	for axis, stream := range [axes]uint64{0, pointStreamY, pointStreamZ} {
		toward[axis] = float64(cell[axis]) +
			Hash3(seed+stream, cell[0], cell[1], cell[2]) - at[axis]
	}
	return toward
}

// fieldAround is the steps from a place to every point of a seed's field
// in a block of lattice cells, six either way of the place's own, which is
// as far as any point near enough to matter is.
func fieldAround(seed uint64, at [3]float64) []step {
	var steps []step
	for ix := int64(-6); ix <= 6; ix++ {
		for iy := int64(-6); iy <= 6; iy++ {
			for iz := int64(-6); iz <= 6; iz++ {
				steps = append(steps, pointOf(seed, [3]int64{
					int64(math.Floor(at[0])) + ix,
					int64(math.Floor(at[1])) + iy,
					int64(math.Floor(at[2])) + iz}, at))
			}
		}
	}
	return steps
}

// TestCellularFindsTheNearestPointsAndTheBorderOfItsCell
//
//	tests: Cellular
//	behaviour: nearest, second and border agree with plain geometry over a block of cells round each point
//	added: 2026-11-26
//
// The agreement holds at all but a few points.
func TestCellularFindsTheNearestPointsAndTheBorderOfItsCell(t *testing.T) {
	const seed = 11
	wrong := 0
	for index := range int64(400) {
		at := [3]float64{7*Hash(1, index) - 3.5, 7*Hash(2, index) - 3.5,
			7*Hash(3, index) - 3.5}
		found := Cellular(seed, at[0], at[1], at[2])
		steps := fieldAround(seed, at)
		nearest, next := 0, math.Inf(1)
		for each := range steps {
			if steps[each].long() < steps[nearest].long() {
				nearest = each
			}
		}
		border := math.Inf(1)
		for each := range steps {
			if each != nearest {
				next = math.Min(next, steps[each].long())
				border = math.Min(border, steps[nearest].midway(steps[each]))
			}
		}
		if math.Abs(found.First-steps[nearest].long()) > 1e-9 {
			t.Fatalf("at %v: %v, want %v", at, found.First,
				steps[nearest].long())
		}
		if math.Abs(found.Second-next) > 1e-9 ||
			math.Abs(found.Border-border) > 1e-9 {
			wrong++
		}
		if found.Border < 0 {
			t.Fatalf("at %v the border is %v", at, found.Border)
		}
	}
	if wrong > 4 {
		t.Errorf("%d of 400 second and border were not found", wrong)
	}
}

// TestCellularBorderIsADistanceAndTheEdgeIsNot
//
//	tests: Cellular
//	behaviour: a step of a thousandth within a cell moves the border by no more than the step
//	added: 2026-11-26
func TestCellularBorderIsADistanceAndTheEdgeIsNot(t *testing.T) {
	const move = 1e-3
	for index := range int64(3000) {
		at := [3]float64{9 * Hash(7, index), 9 * Hash(8, index),
			9 * Hash(9, index)}
		found := Cellular(5, at[0], at[1], at[2])
		toward := Cellular(5, at[0], at[1], at[2]+move)
		if toward.Identity != found.Identity {
			continue
		}
		if math.Abs(toward.Border-found.Border) > move*(1+1e-6) {
			t.Fatalf("a step of %v moved the border by %v", move,
				toward.Border-found.Border)
		}
	}
}

// TestCellularEdgeMovesSlowlyWhereTheBorderDoesNot
//
//	tests: Nearest.Edge
//	behaviour: some thousandth step moves the edge by under a tenth of the step, as none does the border
//	anti-test of: TestCellularBorderIsADistanceAndTheEdgeIsNot
//	added: 2026-12-10
//
// The edge is the difference of the two distances.
func TestCellularEdgeMovesSlowlyWhereTheBorderDoesNot(t *testing.T) {
	const move = 1e-3
	slow := 0
	for index := range int64(3000) {
		at := [3]float64{9 * Hash(7, index), 9 * Hash(8, index),
			9 * Hash(9, index)}
		found := Cellular(5, at[0], at[1], at[2])
		toward := Cellular(5, at[0], at[1], at[2]+move)
		if toward.Identity != found.Identity {
			continue
		}
		if math.Abs(toward.Edge()-found.Edge()) < 0.1*move {
			slow++
		}
	}
	if slow == 0 {
		t.Errorf("the edge moved by a tenth of the step at no point tried")
	}
}

// TestCellularHasEdgesAndMiddles
//
//	tests: Cellular
//	behaviour: the border is under a twentieth of a cell at some points and over a quarter at others
//	added: 2026-11-26
//
// Identities are in the unit interval, so cells are not one size or a grid.
func TestCellularHasEdgesAndMiddles(t *testing.T) {
	var near, far int
	for index := range int64(5000) {
		found := Cellular(5, 9*Hash(4, index), 9*Hash(5, index),
			9*Hash(6, index))
		if found.Border < 0.05 {
			near++
		}
		if found.Border > 0.25 {
			far++
		}
		if found.Identity < 0 || found.Identity >= 1 {
			t.Fatalf("an identity of %v", found.Identity)
		}
	}
	if near < 500 || far < 100 {
		t.Errorf("%d points near an edge and %d far, of 5000", near, far)
	}
}

// TestCellularOfNoPlaceIsNoNumber
//
//	tests: Cellular
//	behaviour: a point with a NaN or infinite coordinate gives NaN in every field
//	anti-test of: TestCellularFindsTheNearestPointsAndTheBorderOfItsCell
//	added: 2026-11-26
//
// The answer is not a number that looks like a cell.
func TestCellularOfNoPlaceIsNoNumber(t *testing.T) {
	for _, nowhere := range []float64{math.NaN(), math.Inf(1)} {
		if found := Cellular(5, nowhere, 0, 0); !math.IsNaN(found.First) ||
			!math.IsNaN(found.Border) || !math.IsNaN(found.Identity) {
			t.Errorf("a point at %v is %+v", nowhere, found)
		}
	}
}

// TestCellularIdentityBelongsToTheCell
//
//	tests: Cellular
//	behaviour: a step of a billionth from a point stays in its cell and keeps its identity
//	added: 2026-11-26
func TestCellularIdentityBelongsToTheCell(t *testing.T) {
	first := Cellular(5, 0.3, 0.3, 0.3)
	near := Cellular(5, 0.3+1e-9, 0.3, 0.3)
	if first.Identity != near.Identity {
		t.Errorf("a step of a billionth changed the cell")
	}
}

// TestCellularTwoSeedsAreTwoFields
//
//	tests: Cellular
//	behaviour: the same point under two seeds has a different nearest distance
//	anti-test of: TestCellularIdentityBelongsToTheCell
//	added: 2026-12-10
//
// So a seed does not leave the field as it was.
func TestCellularTwoSeedsAreTwoFields(t *testing.T) {
	first := Cellular(5, 0.3, 0.3, 0.3)
	if other := Cellular(6, 0.3, 0.3, 0.3); other.First == first.First {
		t.Errorf("two seeds are one field")
	}
}

// TestCellularCellsAreNotALatticeGrid
//
//	tests: Cellular
//	behaviour: points within one lattice cell fall in more than one cell of the field
//	anti-test of: TestCellularHasEdgesAndMiddles
//	added: 2026-12-10
//
// So the cells are not the lattice's squares.
func TestCellularCellsAreNotALatticeGrid(t *testing.T) {
	first := Cellular(5, 0.05, 0.05, 0.05)
	for index := range int64(200) {
		found := Cellular(5, 0.95*Hash(1, index), 0.95*Hash(2, index),
			0.95*Hash(3, index))
		if found.Identity != first.Identity {
			return
		}
	}
	t.Error("every point of one lattice cell is in one cell of the field")
}
