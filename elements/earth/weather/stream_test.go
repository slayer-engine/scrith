package weather

import (
	"math"
	"testing"
)

// mustGrid is a grid, or the test stops.
func mustGrid(t *testing.T, across, rows int) Grid {
	t.Helper()
	grid, err := NewGrid(across, rows, 70*math.Pi/180, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	return grid
}

// TestNoVorticityHasNoStreamFunction
//
//	tests: Grid.streamOf
//	behaviour: a field of no vorticity has a stream function of nought in every cell
//	anti-test of: TestTheStreamFunctionUndoesTheLaplacian
//	added: 2026-12-10
func TestNoVorticityHasNoStreamFunction(t *testing.T) {
	grid := mustGrid(t, 32, 24)
	for k, got := range grid.streamOf(make([]float64, grid.cells())) {
		if math.Abs(got) > 1e-30 {
			t.Fatalf("cell %d: %g, want nought", k, got)
		}
	}
}

// TestTheStreamFunctionUndoesTheLaplacian
//
//	tests: Grid.streamOf, Grid.laplacian
//	behaviour: the stream function streamOf finds has the vorticity it was given for its laplacian, cell by cell
//	added: 2026-11-01
func TestTheStreamFunctionUndoesTheLaplacian(t *testing.T) {
	grid := mustGrid(t, 32, 24)
	psi := make([]float64, grid.cells())
	for j := range grid.rows {
		for i := range grid.across {
			psi[grid.at(i, j)] = 1e12 * (math.Sin(float64(3*i)*grid.run()+
				0.4)*math.Sin(float64(j+1)*0.3) + math.Cos(float64(j)*0.7))
		}
	}
	vorticity := make([]float64, grid.cells())
	for j := range grid.rows {
		for i := range grid.across {
			vorticity[grid.at(i, j)] = grid.laplacian(grid.walled(psi), i, j)
		}
	}
	back := grid.streamOf(vorticity)
	for k := range psi {
		if !(math.Abs(back[k]-psi[k]) <= 1e-6*1e12) {
			t.Fatalf("cell %d: %g, want %g", k, back[k], psi[k])
		}
	}
}

// TestTheStreamFunctionIsNotNoughtInsideTheWalls
//
//	tests: Grid.walled
//	behaviour: between two rows inside the walls the field and its neighbour do not sum to nought
//	anti-test of: TestTheStreamFunctionIsNoughtOnTheWalls
//	added: 2026-12-10
func TestTheStreamFunctionIsNotNoughtInsideTheWalls(t *testing.T) {
	grid := mustGrid(t, 8, 6)
	field := make([]float64, grid.cells())
	for k := range field {
		field[k] = float64(k + 1)
	}
	walled := grid.walled(field)
	if sum := walled(3, 2) + walled(3, 3); sum == 0 {
		t.Errorf("two rows inside the walls sum to %g", sum)
	}
}

// TestTheStreamFunctionIsNoughtOnTheWalls
//
//	tests: Grid.walled
//	behaviour: a wall lies half a row past the last, the field's mirror there its negative, so zero on the wall
//	added: 2026-11-01
func TestTheStreamFunctionIsNoughtOnTheWalls(t *testing.T) {
	grid := mustGrid(t, 8, 6)
	field := make([]float64, grid.cells())
	for k := range field {
		field[k] = float64(k + 1)
	}
	walled := grid.walled(field)
	for _, j := range []int{0, grid.rows - 1} {
		past := j - 1
		if j > 0 {
			past = j + 1
		}
		if sum := walled(3, j) + walled(3, past); sum != 0 {
			t.Errorf("row %d and its mirror sum to %g", j, sum)
		}
	}
}
