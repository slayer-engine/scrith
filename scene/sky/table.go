package sky

import (
	"iter"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// tableRows and tableColumns are the table's size, picked: a surface gathers the
// sky over half of it, so a table this coarse, read between its
// points, is close.
const tableRows, tableColumns = 33, 64

// looksPerSide is how many looks a side the mean of a cell is taken over.
const looksPerSide = 4

// Table is a sky's light, a cell's mean at each of its points.
type Table struct {
	cells [tableRows * tableColumns]maths.Light
}

// NewTable samples a sky for surface shading. A nil sky gives a dark table.
func NewTable(sky Sky) *Table {
	made := &Table{}
	if sky == nil {
		return made
	}
	high, round := math.Pi/(tableRows-1), 2*math.Pi/tableColumns
	for row := range tableRows {
		for column := range tableColumns {
			var sum maths.Light
			for i := range looksPerSide * looksPerSide {
				up := -math.Pi/2 + high*(float64(row)+
					(float64(i/looksPerSide)+0.5)/looksPerSide-0.5)
				about := round * (float64(column) +
					(float64(i%looksPerSide)+0.5)/looksPerSide - 0.5)
				sum = sum.Add(sky.Light(wayOf(up, about)))
			}
			mean := sum.Scale(1.0 / (looksPerSide * looksPerSide))
			made.cells[row*tableColumns+column] = mean
		}
	}
	return made
}

// wayOf is the way so high and so far round from minus z toward x.
func wayOf(up, about float64) maths.Vec {
	return maths.V(math.Sin(about)*math.Cos(up), math.Sin(up),
		-math.Cos(about)*math.Cos(up))
}

// CellCount is the number of samples in the table.
func (table *Table) CellCount() int { return len(table.cells) }

// Cells yields the samples from nadir to zenith, with each row in
// azimuth order from negative z toward x.
func (table *Table) Cells() iter.Seq[maths.Light] {
	return func(yield func(maths.Light) bool) {
		for _, light := range table.cells[:] {
			if !yield(light) {
				return
			}
		}
	}
}

// Light is the table's light along a way, read between its four
// nearest points, round the horizon wrapping. The kernel's sky_at reads
// it the same way.
func (table *Table) Light(way maths.Vec) maths.Light {
	way = way.Unit()
	up := math.Asin(math.Max(-1, math.Min(1, way.Y)))
	about := math.Atan2(way.X, -way.Z)
	if about < 0 {
		about += 2 * math.Pi
	}
	row := math.Max(0, math.Min((up+math.Pi/2)/math.Pi*(tableRows-1),
		tableRows-1))
	column := about / (2 * math.Pi) * tableColumns
	low := min(int(row), tableRows-2)
	left := int(column) % tableColumns
	right := (left + 1) % tableColumns
	down, across := row-float64(low), column-math.Floor(column)
	mix := func(a, b maths.Light, share float64) maths.Light {
		return a.Scale(1 - share).Add(b.Scale(share))
	}
	near := mix(table.cells[low*tableColumns+left],
		table.cells[low*tableColumns+right], across)
	far := mix(table.cells[(low+1)*tableColumns+left],
		table.cells[(low+1)*tableColumns+right], across)
	return mix(near, far, down)
}
