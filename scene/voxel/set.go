package voxel

import (
	"math"
	"sync"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
)

// Home is a filled voxel's place in its voxset: its cell, and its middle
// in the voxset's own space. A voxset is centred on its own zero, so the
// middle is also the way out from the whole.
type Home struct {
	X, Y, Z int
	Middle  maths.Vec
}

// Pose is where a voxel is at a moment, from its home: an offset in the
// voxset's own lengths, and a turn about its own middle, the zero turn
// none. A voxel keeps its size, kind and paint wherever it goes, and its
// cut turns with it.
type Pose struct {
	Offset maths.Vec
	Turn   maths.Orientation
}

// stillOffset is how far, as a part of a voxel's side, a pose may put a
// voxel off its home and still leave it at home. Chosen as a millionth: a
// skeleton's carrying divides a weighted sum, so a voxel on bones that do
// not move comes back off by rounding, some 1e-15, and no motion that is
// seen moves a voxel so little.
const stillOffset = 1e-6

// stillTurn is how far, in radians, a pose may turn a voxel and still
// leave it at home. Chosen as a millionth, as stillOffset, and measured
// as how far each turned axis lies from where it began, which for so
// small a turn is the angle.
const stillTurn = 1e-6

// still is whether a pose leaves its voxel at home, for a voxel of the
// given side: the offset within stillOffset of a side from nought, and
// the turn within stillTurn of no turn. The zero turn and the identity
// are both no turn.
func (p Pose) still(side float64) bool {
	if p.Offset.Len() > stillOffset*side {
		return false
	}
	turn := p.Turn
	if turn == (maths.Orientation{}) {
		turn = maths.Identity
	}
	return max(turn.X.Sub(maths.XAxis).Len(), turn.Y.Sub(maths.YAxis).Len(),
		turn.Z.Sub(maths.ZAxis).Len()) <= stillTurn
}

// Motion is where each voxel of a voxset is at a moment: a function of its
// home and the time, not a method to call. Exploding and coming back is a
// motion whose offset rises and falls; at a moment where it puts every
// voxel home, the voxset is its grid again.
type Motion func(home Home, at time.Duration) Pose

// Set is a voxset: a grid of homes and a motion, which may be nil. At rest
// it is its grid. It is a shape.Timed, so the tracer asks it once a
// picture for its shape at that moment.
//
// A Set made by NewSet remembers the last few moments it was ticked at, so
// the shape and the paint of one picture share one set of voxels apart. A
// Set written out as a literal remembers none, and is ticked afresh each
// time.
type Set struct {
	Grid   *Grid
	Motion Motion
	memo   *momentMemo
}

// NewSet is a voxset of a grid and a motion that remembers its moments.
func NewSet(grid *Grid, motion Motion) Set {
	return Set{Grid: grid, Motion: motion, memo: &momentMemo{}}
}

// rememberedMoments is how many moments a voxset keeps. Chosen as four:
// a picture asks for its own moment, and the portals and lenses that look
// at other moments ask for a few more, each moment twice, for the shape
// and the paint.
const rememberedMoments = 4

// momentMemo is the shapes a voxset made at its latest moments, oldest
// first, held for many workers at once.
type momentMemo struct {
	mu   sync.Mutex
	made []madeMoment
}

// madeMoment is the shape a voxset was at a moment.
type madeMoment struct {
	at    time.Duration
	shape shape.Shape
}

// at is the shape remembered for a moment, or the one build gives, which
// is then remembered. The lock is held while it builds, so one moment is
// built once however many ask at the same time.
func (m *momentMemo) at(moment time.Duration, build func() shape.Shape) shape.Shape {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, each := range m.made {
		if each.at == moment {
			return each.shape
		}
	}
	made := build()
	m.made = append(m.made, madeMoment{moment, made})
	if len(m.made) > rememberedMoments {
		m.made = m.made[1:]
	}
	return made
}

// Bounds is the grid's box, at home.
func (s Set) Bounds() maths.Box { return s.Grid.Bounds() }

// Distance is the grid's, at home.
func (s Set) Distance(p maths.Vec) float64 { return s.Grid.Distance(p) }

// Tick is the voxset at a moment: its grid when the motion is nil or puts
// every voxel home, and otherwise its voxels apart, each where the motion
// puts it.
func (s Set) Tick(at time.Duration) shape.Shape {
	if s.Motion == nil {
		return s.Grid
	}
	if s.memo == nil {
		return s.apartAt(at)
	}
	return s.memo.at(at, func() shape.Shape { return s.apartAt(at) })
}

// apartAt is the voxset at a moment, made from its motion each time.
func (s Set) apartAt(at time.Duration) shape.Shape {
	g := s.Grid
	var moved []apartVoxel
	home := true
	for z := range g.nz {
		for y := range g.ny {
			for x := range g.nx {
				if g.At(x, y, z) == Empty {
					continue
				}
				middle := g.centre(x, y, z)
				pose := s.Motion(Home{X: x, Y: y, Z: z, Middle: middle}, at)
				home = home && pose.still(g.size)
				moved = append(moved, apartVoxel{cell: [3]int{x, y, z}, middle: middle.Add(pose.Offset), turn: pose.Turn})
			}
		}
	}
	if home {
		return g
	}
	return newApart(g, moved)
}

// apartVoxel is one voxel of a voxset away from home: its cell, for its
// kind and paint, and the middle and turn of its cube where the motion
// put it.
type apartVoxel struct {
	cell   [3]int
	middle maths.Vec
	turn   maths.Orientation
}

// local is p in a voxel's own lengths: its cube from nought to one on
// each axis, turned with it.
func (v apartVoxel) local(p maths.Vec, size float64) maths.Vec {
	return v.turn.In(p.Sub(v.middle)).Scale(1 / size).Add(maths.V(.5, .5, .5))
}

// reach is how far a voxel's cube reaches from its middle along each
// axis, turned: half its side times the sum of its turned axes' parts.
func (v apartVoxel) reach(size float64) maths.Vec {
	x, y, z := v.turn.Out(maths.XAxis), v.turn.Out(maths.YAxis), v.turn.Out(maths.ZAxis)
	return maths.V(math.Abs(x.X)+math.Abs(y.X)+math.Abs(z.X), math.Abs(x.Y)+math.Abs(y.Y)+math.Abs(z.Y),
		math.Abs(x.Z)+math.Abs(y.Z)+math.Abs(z.Z)).Scale(size / 2)
}

// Apart is a voxset's voxels at a moment when not all are home, each a
// cube of the grid's size, or its cut, where the motion put it. An index
// of cells the grid's size says which voxels reach each cell.
type Apart struct {
	grid   *Grid
	voxels []apartVoxel
	box    maths.Box
	dims   [3]int
	index  map[[3]int][]int
}

// newApart indexes voxels moved from a grid.
func newApart(g *Grid, voxels []apartVoxel) *Apart {
	a := &Apart{grid: g, voxels: voxels, index: map[[3]int][]int{}}
	a.box = maths.Box{Min: voxels[0].middle, Max: voxels[0].middle}
	for _, v := range voxels {
		low, high := v.middle.Sub(v.reach(g.size)), v.middle.Add(v.reach(g.size))
		a.box.Min = maths.V(min(a.box.Min.X, low.X), min(a.box.Min.Y, low.Y), min(a.box.Min.Z, low.Z))
		a.box.Max = maths.V(max(a.box.Max.X, high.X), max(a.box.Max.Y, high.Y), max(a.box.Max.Z, high.Z))
	}
	span := a.box.Max.Sub(a.box.Min).Scale(1 / g.size)
	a.dims = [3]int{max(1, int(math.Ceil(span.X))), max(1, int(math.Ceil(span.Y))), max(1, int(math.Ceil(span.Z)))}
	for i, v := range voxels {
		from := a.cellOf(v.middle.Sub(v.reach(g.size)))
		to := a.cellOf(v.middle.Add(v.reach(g.size)))
		for z := from[2]; z <= to[2]; z++ {
			for y := from[1]; y <= to[1]; y++ {
				for x := from[0]; x <= to[0]; x++ {
					key := [3]int{x, y, z}
					a.index[key] = append(a.index[key], i)
				}
			}
		}
	}
	return a
}

// cellOf is the index cell a point is in, held to the index.
func (a *Apart) cellOf(p maths.Vec) [3]int {
	c := p.Sub(a.box.Min).Scale(1 / a.grid.size)
	return [3]int{clamp(int(math.Floor(c.X)), a.dims[0]), clamp(int(math.Floor(c.Y)), a.dims[1]),
		clamp(int(math.Floor(c.Z)), a.dims[2])}
}

// Bounds is the box the voxels reach at this moment.
func (a *Apart) Bounds() maths.Box { return a.box }

// Distance is how far p is from the nearest voxel, and negative inside one;
// it looks at every voxel, right and slow, as Grid.Distance does. Cut
// voxels are taken as their cubes.
func (a *Apart) Distance(p maths.Vec) float64 {
	best := math.Inf(1)
	half := a.grid.size / 2
	for _, v := range a.voxels {
		best = math.Min(best, cube(v.turn.In(p.Sub(v.middle)), half))
	}
	return best
}

// meets is where a ray first meets voxel i between near and far, in the
// ray's lengths, if it does: the ray taken into the voxel's own turned
// lengths, then its cube's slab, then its cut.
func (a *Apart) meets(i int, r maths.Ray, near, far float64) (float64, bool) {
	v := a.voxels[i]
	origin, way := v.local(r.At, a.grid.size), v.turn.In(r.Dir).Scale(1/a.grid.size)
	in, out := near, far
	for axis, at := range [3]float64{origin.X, origin.Y, origin.Z} {
		step := [3]float64{way.X, way.Y, way.Z}[axis]
		if step == 0 {
			if at < 0 || at > 1 {
				return 0, false
			}
			continue
		}
		t0, t1 := -at/step, (1-at)/step
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		in, out = max(in, t0), min(out, t1)
	}
	if in > out {
		return 0, false
	}
	return a.grid.KindAt(v.cell[0], v.cell[1], v.cell[2]).enter(origin, way, in, out)
}

// Hit is where a ray first meets any voxel between near and far: the
// index cells the ray crosses, in order, each asking the voxels that
// reach it, until a voxel is met no later than the cell's far side.
func (a *Apart) Hit(r maths.Ray, near, far float64) (float64, bool) {
	enter, leave, ok := slabOf(a.box, r, near, far)
	if !ok {
		return 0, false
	}
	size := a.grid.size
	p := r.At.Add(r.Dir.Scale(enter))
	cell := a.cellOf(p)
	pos := p.Sub(a.box.Min).Scale(1 / size)
	dir := [3]float64{r.Dir.X, r.Dir.Y, r.Dir.Z}
	at := [3]float64{pos.X, pos.Y, pos.Z}
	var step [3]int
	var tMax, tDelta [3]float64
	for i := range 3 {
		switch {
		case dir[i] > 0:
			step[i], tDelta[i] = 1, size/dir[i]
			tMax[i] = enter + (float64(cell[i]+1)-at[i])*size/dir[i]
		case dir[i] < 0:
			step[i], tDelta[i] = -1, -size/dir[i]
			tMax[i] = enter + (at[i]-float64(cell[i]))*size/-dir[i]
		default:
			tMax[i], tDelta[i] = math.Inf(1), math.Inf(1)
		}
	}
	best, found := math.Inf(1), false
	for {
		for _, i := range a.index[cell] {
			if t, ok := a.meets(i, r, near, far); ok && t < best {
				best, found = t, true
			}
		}
		axis := 0
		if tMax[1] < tMax[axis] {
			axis = 1
		}
		if tMax[2] < tMax[axis] {
			axis = 2
		}
		if found && best <= tMax[axis] || tMax[axis] > leave {
			return best, found
		}
		cell[axis] += step[axis]
		tMax[axis] += tDelta[axis]
		if cell[axis] < 0 || cell[axis] >= a.dims[axis] {
			return best, found
		}
	}
}

// Normal is the face of the voxel p lies on: the cut's when p is on a cut
// face, else the cube face it is furthest toward. A point on no voxel has
// the zero vector.
func (a *Apart) Normal(p maths.Vec) maths.Vec {
	size, half := a.grid.size, a.grid.size/2
	best, near := -1, math.Inf(1)
	for _, i := range a.index[a.cellOf(p)] {
		v := a.voxels[i]
		if d := cube(v.turn.In(p.Sub(v.middle)), half); math.Abs(d) < near {
			best, near = i, math.Abs(d)
		}
	}
	if best < 0 {
		return maths.Vec{}
	}
	v := a.voxels[best]
	local := v.local(p, size)
	cut := cuts[a.grid.KindAt(v.cell[0], v.cell[1], v.cell[2])]
	if !math.IsInf(cut.Offset, 1) && math.Abs(cut.Normal.Dot(local.Sub(maths.V(.5, .5, .5)))-cut.Offset) <= cutOn {
		return v.turn.Out(cut.Normal)
	}
	d := [3]float64{local.X - .5, local.Y - .5, local.Z - .5}
	axis := 0
	for i := range 3 {
		if math.Abs(d[i]) > math.Abs(d[axis]) {
			axis = i
		}
	}
	var n [3]float64
	n[axis] = math.Copysign(1, d[axis])
	return v.turn.Out(maths.V(n[0], n[1], n[2]))
}

// Paint is the voxset's paint as a texture for its material: the grid's
// paint at home, and, ticked at a moment the voxels are apart, each
// voxel's own paint where the motion put it, so a voxel's colour goes
// with it.
func (s Set) Paint() texture.Texture { return setPaint{s} }

// setPaint is a voxset's paint, timed by its motion.
type setPaint struct{ set Set }

// At is the grid's paint, at home.
func (sp setPaint) At(p maths.Vec) maths.Light { return sp.set.Grid.Paint().At(p) }

// Tick is the paint at a moment: the grid's when the voxset is its grid,
// else the paint of the voxels apart.
func (sp setPaint) Tick(at time.Duration) texture.Texture {
	if apart, ok := sp.set.Tick(at).(*Apart); ok {
		return apartPaint{apart}
	}
	return sp.set.Grid.Paint()
}

// apartPaint is the paint of a voxset's voxels apart.
type apartPaint struct{ a *Apart }

// At is the paint of the voxel nearest p among those that reach its index
// cell, or the zeroth paint where none does.
func (ap apartPaint) At(p maths.Vec) maths.Light {
	a, half := ap.a, ap.a.grid.size/2
	best, near := Empty, math.Inf(1)
	for _, i := range a.index[a.cellOf(p)] {
		v := a.voxels[i]
		if d := cube(v.turn.In(p.Sub(v.middle)), half); d < near {
			best, near = a.grid.At(v.cell[0], v.cell[1], v.cell[2]), d
		}
	}
	return a.grid.Palette[best]
}

// slabOf is where a ray enters and leaves a box between near and far.
func slabOf(b maths.Box, r maths.Ray, near, far float64) (float64, float64, bool) {
	lo, hi := near, far
	for axis := range 3 {
		at := [3]float64{r.At.X, r.At.Y, r.At.Z}[axis]
		way := [3]float64{r.Dir.X, r.Dir.Y, r.Dir.Z}[axis]
		low := [3]float64{b.Min.X, b.Min.Y, b.Min.Z}[axis]
		high := [3]float64{b.Max.X, b.Max.Y, b.Max.Z}[axis]
		if way == 0 {
			if at < low || at > high {
				return 0, 0, false
			}
			continue
		}
		t0, t1 := (low-at)/way, (high-at)/way
		if t0 > t1 {
			t0, t1 = t1, t0
		}
		lo, hi = max(lo, t0), min(hi, t1)
	}
	return lo, hi, lo <= hi
}
