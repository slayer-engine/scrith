package weather

import (
	"math"
	"testing"
)

// rough is a stream function zero on the walls and a field, both rough, for the
// jacobian's sums.
func rough(grid Grid) (psi, field []float64) {
	psi = make([]float64, grid.cells())
	field = make([]float64, grid.cells())
	for j := range grid.rows {
		for i := range grid.across {
			x, y := float64(i)*grid.run(), float64(j)
			psi[grid.at(i, j)] = math.Sin(3*x+y*0.4) * math.Sin(
				math.Pi*(y+0.5)/float64(grid.rows))
			field[grid.at(i, j)] = math.Cos(2*x-0.3*y) + 0.5*math.Sin(5*x+y)
		}
	}
	return psi, field
}

// TestTheJacobianMovesTheFieldAboutTheCells
//
//	tests: Grid.jacobian
//	behaviour: the jacobian of a rough stream function and field is not nought, so its kept sums hold something
//	anti-test of: TestTheJacobianKeepsTheFieldAndItsSquare
//	added: 2026-12-10
func TestTheJacobianMovesTheFieldAboutTheCells(t *testing.T) {
	grid := mustGrid(t, 32, 24)
	psi, field := rough(grid)
	stream, carried := grid.walled(psi), grid.mirrored(field)
	most := 0.0
	for j := range grid.rows {
		for i := range grid.across {
			most = math.Max(most, math.Abs(grid.jacobian(stream, carried, i, j)))
		}
	}
	if !(most > 0) {
		t.Error("the jacobian moves nothing")
	}
}

// TestTheJacobianKeepsTheFieldAndItsSquare
//
//	tests: Grid.jacobian
//	behaviour: summed over the sphere by area, the jacobian carries no field in or out, nor any of its square
//	added: 2026-11-01
func TestTheJacobianKeepsTheFieldAndItsSquare(t *testing.T) {
	grid := mustGrid(t, 32, 24)
	psi, field := rough(grid)
	stream, carried := grid.walled(psi), grid.mirrored(field)
	total, squared, scale := 0.0, 0.0, 0.0
	for j := range grid.rows {
		area := math.Cos(grid.latitude(j))
		for i := range grid.across {
			change := grid.jacobian(stream, carried, i, j)
			total += area * change
			squared += area * change * field[grid.at(i, j)]
			scale += area * math.Abs(change)
		}
	}
	if !(math.Abs(total) <= 1e-12*scale) || !(math.Abs(squared) <= 1e-12*scale) {
		t.Errorf("the field changes by %g, its square by %g, of %g",
			total, squared, scale)
	}
}

// TestAWaveFlowMovesAZonalField
//
//	tests: Grid.jacobian
//	behaviour: a stream function that varies round the circles carries a field of latitude alone somewhere
//	anti-test of: TestAZonalFlowLeavesAZonalField
//	added: 2026-12-10
func TestAWaveFlowMovesAZonalField(t *testing.T) {
	grid := mustGrid(t, 16, 12)
	psi := make([]float64, grid.cells())
	field := make([]float64, grid.cells())
	for j := range grid.rows {
		for i := range grid.across {
			psi[grid.at(i, j)] = math.Sin(float64(i)) * math.Sin(float64(j))
			field[grid.at(i, j)] = math.Cos(float64(j) * 0.7)
		}
	}
	moved, still := 0.0, 0.0
	for j := range grid.rows {
		got := grid.jacobian(grid.walled(psi), grid.mirrored(field), 5, j)
		moved = math.Max(moved, math.Abs(got))
	}
	for j := range grid.rows {
		for i := range grid.across {
			psi[grid.at(i, j)] = math.Sin(float64(j))
		}
	}
	for j := range grid.rows {
		got := grid.jacobian(grid.walled(psi), grid.mirrored(field), 5, j)
		still = math.Max(still, math.Abs(got))
	}
	if !(moved > zonalMargin*still) || !(moved > 0) {
		t.Errorf("a wave flow moves the field by %g, a zonal flow by %g",
			moved, still)
	}
}

// zonalMargin is how many times more a wave flow must move a zonal
// field than a zonal flow does, which is by roundoff alone. Picked.
const zonalMargin = 1e6

// TestAZonalFlowLeavesAZonalField
//
//	tests: Grid.jacobian
//	behaviour: a stream function and a field both of latitude alone leave the field as it is
//	added: 2026-11-01
func TestAZonalFlowLeavesAZonalField(t *testing.T) {
	grid := mustGrid(t, 16, 12)
	psi := make([]float64, grid.cells())
	field := make([]float64, grid.cells())
	for j := range grid.rows {
		for i := range grid.across {
			psi[grid.at(i, j)] = math.Sin(float64(j))
			field[grid.at(i, j)] = math.Cos(float64(j) * 0.7)
		}
	}
	for j := range grid.rows {
		got := grid.jacobian(grid.walled(psi), grid.mirrored(field), 5, j)
		if !(math.Abs(got) <= 1e-12) {
			t.Errorf("row %d: %g, want nought", j, got)
		}
	}
}
