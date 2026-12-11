package voxel

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/texture"
)

// Part is one thing cast into a voxset: its shape, where it stands, and
// its colour, a texture in the thing's own space when it has one.
type Part struct {
	Shape   shape.Shape
	At      maths.Subspace
	Colour  maths.Light
	Texture texture.Texture
}

// paintSteps is how finely a voxel's colour is told apart from another's
// when paints are made: each channel in 64 steps.
const paintSteps = 64

// facingAgree is how far the faces through a voxel must agree on a way
// out for the voxel to take the cut of their plane: the length of their
// summed normals, each as long as its face is large, over the sum of their
// sizes. Below it, as where a plate's two sides pass through one voxel,
// the voxel stays a cube.
const facingAgree = .5

// faced is a part's shape made of triangles, as a mesh is.
type faced interface {
	FaceCount() int
	Corners(i int) (maths.Vec, maths.Vec, maths.Vec)
}

// Casting is how parts are cast into a voxset.
type Casting struct {
	// Across is how many voxels lie along the largest side of the box
	// the parts fill together.
	Across int
	// Cut makes each voxel a surface passes through the cube or cut
	// nearest the surface there.
	Cut bool
	// Finest is the thinnest a part with no faces may be, in the parts'
	// lengths, and still fill the voxels it passes through: a voxel its
	// surface crosses is searched in eighths down to this size. Nought
	// fills only the voxels whose middles lie inside. A ronin's is a
	// millimetre. A part made of faces fills every voxel a face touches,
	// however thin it is.
	Finest float64
}

// Cast is the cast of parts with across voxels along their largest side,
// uncut: Casting{Across: across}.Cast(parts).
func Cast(parts []Part, across int) (*Grid, maths.Vec, error) {
	return Casting{Across: across}.Cast(parts)
}

// Cast casts parts into one grid. A part made of faces fills every voxel
// one of its faces touches; a part with no faces fills the voxels whose
// middles lie inside it, and with Finest, those it reaches. Every voxel
// walled in by filled voxels, which nothing beyond the grid can reach, is
// filled too.
//
// A filled voxel wears the colour of the first part that fills it, where
// its faces cross the voxel or at the voxel's middle; a walled-in voxel
// wears the paint of the nearest filled one. Colours alike to a step
// share a paint; once all 255 paints are made, a new colour takes the
// nearest. It gives the grid and the point in the parts' space its zero
// stands at.
//
// It refuses no parts, fewer than one voxel across, a Finest below nought
// or not a finite number, a part with no edge, a face or distance that is
// no number, and parts that fill no voxel.
func (how Casting) Cast(parts []Part) (*Grid, maths.Vec, error) {
	if len(parts) == 0 || how.Across < 1 {
		return nil, maths.Vec{}, errors.New("voxel: a cast needs parts and a voxel across")
	}
	if !(how.Finest >= 0) || math.IsInf(how.Finest, 1) {
		return nil, maths.Vec{}, errors.New("voxel: a cast's finest is not a length")
	}
	box := partsBox(parts)
	span := box.Max.Sub(box.Min)
	if !(span.X >= 0 && span.Y >= 0 && span.Z >= 0) || math.IsInf(span.X+span.Y+span.Z, 0) {
		return nil, maths.Vec{}, errors.New("voxel: a part has no edge")
	}
	size := max(span.X, span.Y, span.Z) / float64(how.Across)
	if !(size > 0) {
		return nil, maths.Vec{}, errors.New("voxel: the parts fill no space")
	}
	dims := maths.V(max(1, math.Ceil(span.X/size)), max(1, math.Ceil(span.Y/size)), max(1, math.Ceil(span.Z/size)))
	g, err := New(dims, size)
	if err != nil {
		return nil, maths.Vec{}, err
	}
	middle := box.Min.Add(span.Scale(.5))
	c := &caster{how: how, g: g, low: middle.Add(g.Bounds().Min), state: make([]cellState, g.nx*g.ny*g.nz),
		crossed: map[int]*surfaceNote{}, paints: map[[3]int]Voxel{}}
	for i, part := range parts {
		if f, ok := part.Shape.(faced); ok {
			err = c.faces(i, part, f)
		} else {
			err = c.measure(i, part)
		}
		if err != nil {
			return nil, maths.Vec{}, err
		}
	}
	if !c.finish(parts) {
		return nil, maths.Vec{}, errors.New("voxel: the parts fill no voxel")
	}
	return g, middle, nil
}

// partsBox is the box the parts fill together, in the parts' space: each
// part's box, its eight corners carried out of the part's own space.
func partsBox(parts []Part) maths.Box {
	box := maths.Box{Min: maths.V(math.Inf(1), math.Inf(1), math.Inf(1)), Max: maths.V(math.Inf(-1), math.Inf(-1), math.Inf(-1))}
	for _, part := range parts {
		b := part.Shape.Bounds()
		for corner := range 8 {
			pick := func(bit int, low, high float64) float64 {
				if corner&bit == 0 {
					return low
				}
				return high
			}
			out := part.At.Out(maths.V(pick(1, b.Min.X, b.Max.X), pick(2, b.Min.Y, b.Max.Y), pick(4, b.Min.Z, b.Max.Z)))
			box.Min = maths.V(min(box.Min.X, out.X), min(box.Min.Y, out.Y), min(box.Min.Z, out.Z))
			box.Max = maths.V(max(box.Max.X, out.X), max(box.Max.Y, out.Y), max(box.Max.Z, out.Z))
		}
	}
	return box
}

// cellState is what a cast knows of one voxel.
type cellState uint8

const (
	// open is a voxel nothing has filled yet.
	open cellState = iota
	// crossedCell is a voxel a part's surface passes through.
	crossedCell
	// held is a voxel wholly inside a part, or walled in and painted.
	held
	// outside is a voxel reached from beyond the grid through open ones.
	outside
)

// surfaceNote is what a part's surface says of a voxel it passes through:
// the part, the sum of its faces' normals there, each as long as its face
// is large, and their middles weighted by size, so a plane through the
// voxel; or, for a part with no faces, the kind already chosen.
type surfaceNote struct {
	part   int
	way    maths.Vec
	at     maths.Vec
	area   float64
	kind   Kind
	chosen bool
}

// caster is one cast under way: its grid, the grid's low corner in the
// parts' space, what it knows of each voxel, and the paints made so far.
type caster struct {
	how     Casting
	g       *Grid
	low     maths.Vec
	state   []cellState
	crossed map[int]*surfaceNote
	paints  map[[3]int]Voxel
}

// index is a voxel's place in the caster's own lists.
func (c *caster) index(x, y, z int) int { return x + c.g.nx*(y+c.g.ny*z) }

// cellOf is the voxel at an index in the caster's own lists.
func (c *caster) cellOf(k int) (int, int, int) {
	return k % c.g.nx, k / c.g.nx % c.g.ny, k / (c.g.nx * c.g.ny)
}

// faces marks every voxel a face of part i touches as crossed, adding the
// face to what is known of the voxel's surface. A voxel an earlier part
// holds whole stays its.
func (c *caster) faces(i int, part Part, f faced) error {
	size := c.g.size
	dims := maths.V(float64(c.g.nx), float64(c.g.ny), float64(c.g.nz))
	inCells := func(p maths.Vec) maths.Vec { return p.Sub(c.low).Scale(1 / size) }
	for n := range f.FaceCount() {
		a, b, d := f.Corners(n)
		a, b, d = part.At.Out(a), part.At.Out(b), part.At.Out(d)
		if !a.Finite() || !b.Finite() || !d.Finite() {
			return errors.New("voxel: a face of a cast part is not a finite triangle")
		}
		way := b.Sub(a).Cross(d.Sub(a))
		area := way.Len()
		middle := a.Add(b).Add(d).Scale(1. / 3)
		faceCells(inCells(a), inCells(b), inCells(d), dims, func(x, y, z int) {
			k := c.index(x, y, z)
			if c.state[k] == held {
				return
			}
			c.state[k] = crossedCell
			cr := c.crossed[k]
			if cr == nil {
				cr = &surfaceNote{part: i}
				c.crossed[k] = cr
			}
			cr.way, cr.at, cr.area = cr.way.Add(way), cr.at.Add(middle.Scale(area)), cr.area+area
		})
	}
	return nil
}

// measure marks the open voxels a part with no faces fills, by its
// distance: held when the voxel lies wholly inside, painted at its middle;
// crossed when its middle is inside and the surface is near, or, with
// Finest, when the part reaches into it at all.
func (c *caster) measure(i int, part Part) error {
	size := c.g.size
	half := size * math.Sqrt(3) / 2
	scale := part.At.In(c.low.Add(maths.V(size, 0, 0))).Sub(part.At.In(c.low)).Len() / size
	distance := func(p maths.Vec) float64 { return part.Shape.Distance(part.At.In(p)) / scale }
	for z := range c.g.nz {
		for y := range c.g.ny {
			for x := range c.g.nx {
				k := c.index(x, y, z)
				if c.state[k] != open {
					continue
				}
				corner := c.low.Add(maths.V(float64(x), float64(y), float64(z)).Scale(size))
				middle := corner.Add(maths.V(size/2, size/2, size/2))
				d := distance(middle)
				if math.IsNaN(d) {
					return errors.New("voxel: a cast part's distance is no number")
				}
				switch {
				case d <= -half:
					c.state[k] = held
					c.g.Set(x, y, z, c.paintOf(colourOf(part, middle)))
				case d <= 0 || d <= half && c.how.Finest > 0 && reaches(distance, corner, size, c.how.Finest):
					cr := &surfaceNote{part: i, at: middle, area: 1}
					if c.how.Cut {
						kind, _, err := ChooseKind(distance, corner, size)
						if err != nil {
							return err
						}
						cr.kind, cr.chosen = kind, true
					}
					c.state[k], c.crossed[k] = crossedCell, cr
				}
			}
		}
	}
	return nil
}

// reaches is whether a solid told by its distance holds any point of the
// cube at low with sides of side, looked for down to cubes of finest: a
// cube whose middle is inside does; one whose middle is further out than
// its half diagonal cannot, nor can one no larger than finest whose middle
// is outside; any other is asked in its eight halves.
func reaches(distance func(maths.Vec) float64, low maths.Vec, side, finest float64) bool {
	d := distance(low.Add(maths.V(side/2, side/2, side/2)))
	if d <= 0 {
		return true
	}
	if d > side*math.Sqrt(3)/2 || side <= finest {
		return false
	}
	half := side / 2
	for corner := range 8 {
		at := low.Add(maths.V(float64(corner&1), float64(corner>>1&1), float64(corner>>2&1)).Scale(half))
		if reaches(distance, at, half, finest) {
			return true
		}
	}
	return false
}

// finish paints the crossed voxels, in order, each its part's colour
// where the surface crosses it, and cut when asked; then fills the voxels
// walled in, each with the paint of the nearest filled voxel, outward-in.
// It reports whether any voxel is filled.
func (c *caster) finish(parts []Part) bool {
	var front []int
	for k, s := range c.state {
		switch s {
		case held:
			front = append(front, k)
		case crossedCell:
			x, y, z := c.cellOf(k)
			cr := c.crossed[k]
			at := cr.at.Scale(1 / cr.area)
			c.g.Set(x, y, z, c.paintOf(colourOf(parts[cr.part], at)))
			if c.how.Cut {
				c.g.SetKind(x, y, z, c.kindOf(cr, at, x, y, z))
			}
			front = append(front, k)
		}
	}
	if len(front) == 0 {
		return false
	}
	c.flood(c.borderOpen(), func(int, int) { /* reached from beyond: stays empty */ }, outside)
	c.flood(front, func(from, to int) {
		x, y, z := c.cellOf(from)
		tx, ty, tz := c.cellOf(to)
		c.g.Set(tx, ty, tz, c.g.At(x, y, z))
	}, held)
	return true
}

// kindOf is a crossed voxel's kind: the one chosen by distance for a part
// with no faces; else the cut of its faces' plane where they agree on a
// way out, and the cube where they do not.
func (c *caster) kindOf(cr *surfaceNote, at maths.Vec, x, y, z int) Kind {
	if cr.chosen {
		return cr.kind
	}
	if cr.way.Len() < facingAgree*cr.area {
		return Cube
	}
	corner := c.low.Add(maths.V(float64(x), float64(y), float64(z)).Scale(c.g.size))
	return kindOfPlane(at.Sub(corner).Scale(1/c.g.size), cr.way.Unit())
}

// borderOpen is every open voxel on the grid's sides, marked outside.
func (c *caster) borderOpen() []int {
	var seeds []int
	for k, s := range c.state {
		x, y, z := c.cellOf(k)
		side := x == 0 || y == 0 || z == 0 || x == c.g.nx-1 || y == c.g.ny-1 || z == c.g.nz-1
		if s == open && side {
			c.state[k] = outside
			seeds = append(seeds, k)
		}
	}
	return seeds
}

// flood spreads from the voxels in queue through open neighbours, face to
// face, marking each it reaches as mark and telling reach where from.
func (c *caster) flood(queue []int, reach func(from, to int), mark cellState) {
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		x, y, z := c.cellOf(k)
		for _, n := range [6][3]int{{-1, 0, 0}, {1, 0, 0}, {0, -1, 0}, {0, 1, 0}, {0, 0, -1}, {0, 0, 1}} {
			nx, ny, nz := x+n[0], y+n[1], z+n[2]
			if nx < 0 || ny < 0 || nz < 0 || nx >= c.g.nx || ny >= c.g.ny || nz >= c.g.nz {
				continue
			}
			to := c.index(nx, ny, nz)
			if c.state[to] != open {
				continue
			}
			c.state[to] = mark
			reach(k, to)
			queue = append(queue, to)
		}
	}
}

// restPointed is a part's shape that is a posed body: it names, for a
// point, the point of its rest shape nearest it, where paint that follows
// the body is read.
type restPointed interface {
	NearestRestPoint(maths.Vec) (maths.Vec, bool)
}

// colourOf is a part's colour at a point in the parts' space: its
// texture's there, in its own space, when it has one; and for a posed
// body, at the rest point nearest it, as the tracer paints a posed body.
func colourOf(part Part, p maths.Vec) maths.Light {
	if part.Texture == nil {
		return part.Colour
	}
	local := part.At.In(p)
	if posed, ok := part.Shape.(restPointed); ok {
		if rest, ok := posed.NearestRestPoint(local); ok {
			return part.Texture.At(rest)
		}
	}
	return part.Texture.At(local)
}

// paintOf is the paint for a colour: one made for a colour alike to a
// step, a new one while fewer than 255 are made, else the nearest made.
func (c *caster) paintOf(colour maths.Light) Voxel {
	key := [3]int{int(colour.R * paintSteps), int(colour.G * paintSteps), int(colour.B * paintSteps)}
	if v, ok := c.paints[key]; ok {
		return v
	}
	if len(c.paints) < 255 {
		v := Voxel(len(c.paints) + 1)
		c.paints[key], c.g.Palette[v] = v, colour
		return v
	}
	best, apart := Voxel(1), math.Inf(1)
	for _, v := range c.paints {
		p := c.g.Palette[v]
		dr, dg, db := p.R-colour.R, p.G-colour.G, p.B-colour.B
		if far := dr*dr + dg*dg + db*db; far < apart {
			best, apart = v, far
		}
	}
	return best
}

// faceCells calls visit for each voxel of a grid of dims whose cube the
// triangle a, b, c touches, its corners in voxels from the grid's low
// corner: the voxels of the triangle's box, each middle tested against the
// triangle's slab on ten separating axes, as Akenine-Möller's test.
func faceCells(a, b, c, dims maths.Vec, visit func(x, y, z int)) {
	span := func(u, v, w, n float64) (int, int) {
		return max(0, int(math.Ceil(min(u, v, w)))-1), min(int(n)-1, int(math.Floor(max(u, v, w))))
	}
	x0, x1 := span(a.X, b.X, c.X, dims.X)
	y0, y1 := span(a.Y, b.Y, c.Y, dims.Y)
	z0, z1 := span(a.Z, b.Z, c.Z, dims.Z)
	ab, bc, ca := b.Sub(a), c.Sub(b), a.Sub(c)
	axes := [10]maths.Vec{ab.Cross(bc), ab.Cross(maths.XAxis), ab.Cross(maths.YAxis), ab.Cross(maths.ZAxis),
		bc.Cross(maths.XAxis), bc.Cross(maths.YAxis), bc.Cross(maths.ZAxis),
		ca.Cross(maths.XAxis), ca.Cross(maths.YAxis), ca.Cross(maths.ZAxis)}
	var lo, hi [10]float64
	for j, v := range axes {
		r := (math.Abs(v.X) + math.Abs(v.Y) + math.Abs(v.Z)) * .5
		u1, u2, u3 := v.Dot(a), v.Dot(b), v.Dot(c)
		lo[j], hi[j] = min(u1, u2, u3)-r, max(u1, u2, u3)+r
	}
	for z := z0; z <= z1; z++ {
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				middle := maths.V(float64(x)+.5, float64(y)+.5, float64(z)+.5)
				touches := true
				for j, v := range axes {
					if d := middle.Dot(v); d < lo[j] || d > hi[j] {
						touches = false
						break
					}
				}
				if touches {
					visit(x, y, z)
				}
			}
		}
	}
}
