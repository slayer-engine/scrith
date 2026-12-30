package noise

import (
	"cmp"
	"math"
	"slices"
)

// Nearest is what Cellular finds at a point: the distance to the nearest
// of the field's points, the distance to the next nearest, how far the
// point is from the edge of the nearest point's cell, and a number from
// zero up to one that belongs to the nearest point and to nothing else.
type Nearest struct {
	First, Second, Border, Identity float64
}

// Edge is the second distance less the first, nought where two cells meet
// and growing into either. It does not grow evenly: where the two points
// are near each other it grows slowly, and the cells' edge looks wide.
// Border is the distance from the edge itself, and does.
func (found Nearest) Edge() float64 { return found.Second - found.First }

// step is a vector in space, from a point to another.
type step [axes]float64

// long is how long a step is.
func (by step) long() float64 {
	return math.Sqrt(by[0]*by[0] + by[1]*by[1] + by[2]*by[2])
}

// midway is how far along the way to a point, from the origin, the plane
// midway between the origin and the point is crossed, as the distance of
// the origin from that plane, when the origin is at the step from the
// nearest point: the half of the two steps' sum, taken along the line
// between them.
func (by step) midway(other step) float64 {
	var along, apart float64
	for axis := range by {
		difference := other[axis] - by[axis]
		along += 0.5 * (by[axis] + other[axis]) * difference
		apart += difference * difference
	}
	return along / math.Sqrt(apart)
}

// The lattice cells that are looked at about a point: three to a side, its own
// and the twenty six round it.
const (
	side          = 3
	neighbourhood = side * side * side
)

// Which of the three cells along an axis: the point's own, the neighbour it is
// nearer to, and the one across from that.
const (
	own = iota
	nearer
	farther
)

// visits is the neighbourhood in the order it is looked at, each cell by which
// one it is along x, y and z: those that begin nearest to most points first, so
// that the rest can soon be left out.
var visits = nearestFirst()

// nearestFirst is every cell of a neighbourhood, those a point in the middle of
// its nearer half is nearest to first.
func nearestFirst() (order [neighbourhood][axes]uint8) {
	away := [side]int{own: 0, nearer: 1, farther: 9} // a quarter of a cell and three, squared, in sixteenths
	for index := range order {
		order[index] = [axes]uint8{uint8(index % side),
			uint8(index / side % side), uint8(index / (side * side))}
	}
	slices.SortStableFunc(order[:], func(one, other [axes]uint8) int {
		return cmp.Compare(away[one[0]]+away[one[1]]+away[one[2]],
			away[other[0]]+away[other[1]]+away[other[2]])
	})
	return order
}

// about is a place and the lattice cells about it: along each axis which cell
// is its own, its nearer and its farther, how far off each begins, squared, and
// the part of each cell's hash that comes before its x and the seed.
type about struct {
	at       step
	cells    [axes][side]int64
	begins   [axes][side]float64
	columned [side][side]uint64 // by y, then z
}

// aboutPlace is the cells about a place.
func aboutPlace(at step) about {
	here := about{at: at}
	for axis, along := range at {
		floor := math.Floor(along)
		home, into := int64(floor), along-floor
		near, far := home-1, home+1
		toNear, toFar := into, 1-into
		if toFar < toNear {
			near, far, toNear, toFar = far, near, toFar, toNear
		}
		here.cells[axis] = [side]int64{home, near, far}
		here.begins[axis] = [side]float64{0, toNear * toNear, toFar * toFar}
	}
	for deep, third := range here.cells[2] {
		under := Mix(uint64(third) + Golden)
		for up, second := range here.cells[1] {
			here.columned[up][deep] = Mix(uint64(second) + under)
		}
	}
	return here
}

// begin is how far off a cell begins, squared: no point in it is nearer.
func (here *about) begin(which [axes]uint8) float64 {
	return here.begins[0][which[0]] + here.begins[1][which[1]] + here.begins[2][which[2]]
}

// placed is a cell's hash before the seed is mixed in, as Bits3 has it.
func (here *about) placed(which [axes]uint8) uint64 {
	return Mix(uint64(here.cells[0][which[0]]) + here.columned[which[1]][which[2]])
}

// toward is the step from the place to the point the seed puts in a cell.
func (here *about) toward(seed uint64, which [axes]uint8) step {
	placed := here.placed(which)
	return step{
		float64(here.cells[0][which[0]]) + Stirred(seed^placed) - here.at[0],
		float64(here.cells[1][which[1]]) + Stirred((seed+pointStreamY)^placed) - here.at[1],
		float64(here.cells[2][which[2]]) + Stirred((seed+pointStreamZ)^placed) - here.at[2],
	}
}

// comesBefore is whether one cell is before another when they are counted along
// x, then y, then z. Two points as near as each other to the last bit are as
// good as never met; the one whose cell is first is then the nearest.
func (here *about) comesBefore(one, other [axes]uint8) bool {
	for axis := axes - 1; axis >= 0; axis-- {
		if first, second := here.cells[axis][one[axis]], here.cells[axis][other[axis]]; first != second {
			return first < second
		}
	}
	return false
}

// loose is how much farther than it need be a cell is still looked at, for each
// unit the place is from the origin: a coordinate's last bit is worth more the
// larger the coordinate is. It is far more than rounding can come to, and far
// less than a cell.
const loose = 1e-9

// Cellular is cellular noise (Worley 1996, "A cellular texture basis
// function", SIGGRAPH; from memory, to shelve) in three dimensions: each
// cell of the integer lattice holds one point, put in it by the seed's
// hash, and a point of space is asked how far the nearest two of them are.
//
// Space falls into irregular polyhedral cells, one to each point, which
// meet along the planes midway between points. Border is the distance of
// the point from the nearest of those planes of its own cell, worked as
// Quilez does (iquilezles.org, "Voronoi edges", from memory, to shelve):
// the distance to the plane midway between the nearest point and each
// other, the least of them.
//
// Only the point's own lattice cell and the twenty six round it are
// looked at: the nearest point is always among them. The rest is right
// at all but a few in a thousand places, where the Second is a little too
// far and the Border a little too wide.
//
// Most of those cells begin too far off to matter, and no point is worked out
// for them. What comes back is what looking at every one gives, to the bit.
//
// A coordinate that is NaN or infinite is no place, and every number is
// NaN there, as Fractal's is.
func Cellular(seed uint64, x, y, z float64) Nearest {
	if !finite(x) || !finite(y) || !finite(z) {
		return Nearest{First: math.NaN(), Second: math.NaN(),
			Border: math.NaN(), Identity: math.NaN()}
	}
	here := aboutPlace(step{x, y, z})
	slack := loose * (1 + math.Abs(x) + math.Abs(y) + math.Abs(z))
	var steps [neighbourhood]step
	var longs [neighbourhood]float64 // nought for a cell not looked at
	first, second := math.Inf(1), math.Inf(1)
	nearest, next := 0, 0
	reach := math.Inf(1)
	for visit, which := range visits {
		if here.begin(which) > reach {
			continue
		}
		steps[visit] = here.toward(seed, which)
		long := steps[visit].long()
		longs[visit] = long
		switch {
		case long < first || long == first && here.comesBefore(which, visits[nearest]):
			second, next = first, nearest
			first, nearest = long, visit
		case long < second:
			second, next = long, visit
		default:
			continue
		}
		reach = (second + slack) * (second + slack)
	}

	// The plane midway to a point is at least half as far off as the point is
	// farther than the nearest, so what is past the nearest by twice the border
	// can't make the border less.
	border := steps[nearest].midway(steps[next])
	limit := first + 2*border + slack
	for visit, which := range visits {
		if visit == nearest || visit == next || here.begin(which) > limit*limit {
			continue
		}
		if longs[visit] == 0 {
			steps[visit] = here.toward(seed, which)
			longs[visit] = steps[visit].long()
		}
		if longs[visit] > limit {
			continue
		}
		if plane := steps[nearest].midway(steps[visit]); plane < border {
			border = plane
			limit = first + 2*border + slack
		}
	}
	return Nearest{First: first, Second: second, Border: border,
		Identity: Stirred((seed + pointStreamIdentity) ^ here.placed(visits[nearest]))}
}

// The streams a cell's point takes its three coordinates and its identity
// from, offsets of the seed, so that each is its own field. Picked: any
// four different numbers do.
const (
	pointStreamY        = 101
	pointStreamZ        = 202
	pointStreamIdentity = 303
)
