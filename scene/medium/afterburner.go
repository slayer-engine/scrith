package medium

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
)

// Afterburner is a one-sided display plume along local +Y. Its repeating
// bright cells and diffuse skirt are authored optics for the picture.
//
// The plume is gas leaving a nozzle, and in time it moves as that gas
// does. Speed is how fast the gas leaves, in local units a second.
// Nought is a plume that stands still but for the old gentle drift,
// as every plume was before Speed.
//
// With a Speed, the bright cells are standing shocks: they stay where
// they are along the plume, breathe in brightness, and slide back and
// forth by a small part of a cell length, each cell a little out of
// step with the last, faster and further the further from the nozzle.
//
// The gas moves through them. It is cut into knots of denser and
// thinner gas, streaks stretched along the axis three and a half to
// one, carried aft at about half of Speed through the core and through
// the sheath, the skirt close round the core.
//
// The core's knots are
// shallow at the nozzle, cutting a fifth of its brightness, and deepen
// to nearly all of it by the last cells, so the first cells stay crisp
// and the far ones break up and are swept away.
//
// The sheath carries knots one and a half times the core's size, so
// its outline ripples aft. Turbulence is how deep the knots cut: nought
// is none, one cuts the sheath to nought in a trough and the core to
// the depths above, and less cuts them by that share of those.
//
// The tail sheds. Past four fifths of its length the plume ends not in
// a smooth fade but in separate puffs that detach, are carried aft,
// grow, and fade, each about a radius or two long.
//
// And the far end wanders: past half its length the plume's centre
// line sways off its axis by up to a quarter of its radius at the
// end, slowly, as a flag does.
//
// The same plume at the same time is the same everywhere it is
// asked: the motion is a function of place, time, Phase and Seed
// alone, so two renderers and two frames of one film agree. Two
// plumes with different Seeds do not move in step.
type Afterburner struct {
	Length, RadiusX, RadiusZ float64
	Cells                    int
	Core                     bool
	Phase                    float64
	Speed                    float64
	Turbulence               float64
	Seed                     uint64
	seconds                  float64
}

// The numbers of the plume that stands still, which are the numbers it
// has always had: a Speed of nought is this plume, value for value. Each
// was picked by eye in the plume's first drawing, 2026-11-29, and is kept
// as it was.
const (
	// stillReach is how far out across the plume's box reaches, in
	// radii: the widest the skirt gets, 1.48 times its widest width of
	// 1.39 radii, is 2.06, and the box has a little over.
	stillReach = 2.08
	// stillDecay is the rate of the exponential in the plume's decay
	// along its length, which is also dimmed by the square of the
	// length that remains.
	stillDecay = 1.9
	// stillDrift is the depth of the old drift, a share of the
	// brightness, and stillWaves how many radians of it fit along the
	// length: fourteen, a little over two waves.
	stillDrift = .13
	stillWaves = 14
	// stillWidth is the plume's width at the nozzle, in radii, and
	// stillGrow how much wider it is at its end than at its nozzle.
	stillWidth = .83
	stillGrow  = .56
	// stillStrength is the skirt's brightness.
	stillStrength = .92
	// stillCut is how many widths from the axis the plume is cut to
	// nothing, and stillEdge the power its edge rises to the cut by,
	// so that it slopes to nought and does not step.
	stillCut  = 1.48
	stillEdge = 4
	// stillBell is the gaussian across the plume: it is exp(-bell d^2)
	// of the distance d from the axis in widths.
	stillBell = 3
	// coreWidth and coreDiamond make a cell's width from the diamond's
	// height: .12 of the width at a cell's ends and .87 of it in its
	// middle, where the diamond is one.
	coreWidth   = .12
	coreDiamond = .75
	// coreStrength is the core's brightness, and coreFloor the share
	// of a diamond's height it keeps between cells, where it is dim.
	coreStrength = 2.1
	coreFloor    = .10
	// stillHalf is the middle of a cell and the middle of the diamond
	// in it, as a share of the cell. Defined.
	stillHalf = .5
)

// The numbers of the plume that moves. Each is picked by the plume
// work, 2026-12-16, for how a plume of gas looks at film speed, the
// comment of Afterburner leaving it free. Rates are in cycles a second,
// and a film of twenty-four frames a second shows a cycle fully at six
// frames and over, so none is over four.
const (
	// slideShare is how far a cell slides at the far end, as a share
	// of a cell's length: a fifth. A cell nearer the nozzle slides by
	// its own place along the plume times it. It stays under a third,
	// past which a cell's slide would fold the cells over each other.
	slideShare = .2
	// slideRateNozzle and slideRateEnd are how fast a cell slides back
	// and forth, in cycles a second, for a cell at the nozzle and at
	// the end: one and three, the nearer cells slow and the far cells
	// quick, a cell between by its place.
	slideRateNozzle = 1.0
	slideRateEnd    = 3.0
	// breathDepth is how deep the cells breathe, as a share of the
	// diamond's brightness each way: .3, so the brightest cell is
	// near two and a half times the dimmest when they are out of step.
	breathDepth = .3
	// breathRateNozzle and breathRateEnd are the breathing's rate in
	// cycles a second at the nozzle and the end: one and a half, to
	// four, a cell's own by its place, so the far cells flicker.
	breathRateNozzle = 1.5
	breathRateEnd    = 4.0
	// cellStep is the phase in radians between a cell and the next:
	// .8, an eighth of a turn, a little out of step.
	cellStep = .8
	// knotAcross is the step of the lattice of the noise that makes
	// the core's knots, across the plume, as a share of its size, the
	// root of its radii's product: a half.
	knotAcross = .5
	// knotStretch is how many times longer a knot is along the axis
	// than across it: three and a half, so a streak is stretched along
	// the plume as flame is, between three and four to one.
	knotStretch = 3.5
	// sheathScale is how many times larger the sheath's knots are than
	// the core's, in every direction: one and a half, so a sheath knot
	// moves a smaller share of its length in a frame than a core knot.
	sheathScale = 1.5
	// knotDepthNozzle and knotDepthEnd are how deep the knots cut the
	// core at the nozzle and at its last cells, at a Turbulence of one,
	// as a share of its brightness: a fifth, and .95, so the first
	// cells stay crisp and the last are broken up and swept away.
	knotDepthNozzle = .2
	knotDepthEnd    = .95
	// knotGain is how much the noise is scaled by before it cuts: four.
	// Along the core's axis the noise seldom passes a quarter of its
	// limit, so this makes the knots bright and dark and not a haze, a
	// trough reaching nought at a Turbulence of one. It is held to one
	// either way after.
	knotGain = 4.0
	// knotOffset is how far the noise is read from its lattice across the
	// plume, in lattice steps: a half, so the axis runs through the middle
	// of a lattice cell, where the noise is strong, and not along a lattice
	// plane, where it is nought.
	knotOffset = .5
	// knotFinest is the share of the core's knot step across that is the
	// smallest thing the knots draw: half, the noise's trough.
	knotFinest = .5
	// tailStart is the share of the length the plume's tail begins at,
	// past which it sheds puffs: .8, just before the core's last cells
	// end, as manufactory's core ends at .83 of the plume.
	tailStart = .8
	// tailRamp is the share of the length over which the tail comes
	// in, from no gaps to whole ones: a twentieth.
	tailRamp = .05
	// tailNear and tailFar are a tail puff's step, in shares of the
	// plume's size, at the start of the tail and at its end: two and
	// four, a puff a radius or two long that grows as it goes aft.
	tailNear, tailFar = 2.0, 4.0
	// tailLow and tailHigh are the noise values, after its gain, below
	// which a tail puff is gap and above which it is whole: a little
	// under nought and a quarter, so about half the tail is gap.
	tailLow, tailHigh = -.15, .25
	// puffCarried is the share of Speed the knots and puffs are carried
	// at. It is half, defined by the comment of Afterburner.
	puffCarried = .5
	// swayStart is the share of the length the sway starts at: a half,
	// defined by the comment of Afterburner.
	swayStart = .5
	// swayShare is how far the end's centre line sways, as a share of
	// the radius: a quarter, defined by the comment of Afterburner.
	swayShare = .25
	// swayPeriod is the sway's period in seconds: 1.2, slow as a flag,
	// and short enough that a film of a second shows most of a swing.
	swayPeriod = 1.2
	// swayLag is how many turns of the sway the end is behind the
	// start of the sway: a half, so the sway runs down the plume as a
	// wave does and the plume does not tilt as a whole.
	swayLag = .5
)

// A seed gives each plume its own phase of cells and of sway, and its
// own way the sway goes. These are the places in the seed's stream they
// are drawn from, picked as nought, one and two.
const (
	seedCells = 0 // seedCells is where the cells' phase is drawn.
	seedWay   = 1 // seedWay is where the direction of the sway is drawn.
	seedSway  = 2 // seedSway is where the sway's own phase is drawn.
)

// turn is a full turn in radians. Defined.
const turn = 2 * math.Pi

// moves is whether the plume has a Speed: one above nought, and a
// number a plume can be carried by.
func (plume Afterburner) moves() bool {
	return plume.Speed > 0 && !math.IsInf(plume.Speed, 1)
}

// Bounds encloses the plume along local positive Y. A plume with a
// Speed is wider by the most its end sways, a quarter of a radius each
// way, so that it is never found outside the box.
func (plume Afterburner) Bounds() maths.Box {
	reachX, reachZ := stillReach*plume.RadiusX, stillReach*plume.RadiusZ
	if plume.moves() {
		reachX += swayShare * plume.RadiusX
		reachZ += swayShare * plume.RadiusZ
	}
	return maths.Box{
		Min: maths.V(-reachX, 0, -reachZ),
		Max: maths.V(reachX, plume.Length, reachZ),
	}
}

// Finest is the smallest thing the plume draws, in local units, for a
// renderer that samples it to a grid: half the core's knot step across,
// for a plume that has both a Speed and a Turbulence. Without either its
// cells are the finest, and they are as long as the plume over its
// count, which no grid asked for more than its usual need is short of.
func (plume Afterburner) Finest() float64 {
	if !plume.moves() || !(plume.Turbulence > 0) {
		return 0
	}
	return knotFinest * knotAcross * plume.size()
}

// Knot is how long a knot of the core is along the axis, in local units:
// its step across times knotStretch. It is the length a caller measures
// the speed of the gas by, as the knots are carried at half of Speed.
func (plume Afterburner) Knot() float64 {
	return knotStretch * knotAcross * plume.size()
}

// size is the plume's size: the root of the product of its radii.
func (plume Afterburner) size() float64 {
	return math.Sqrt(plume.RadiusX * plume.RadiusZ)
}

// Density evaluates the plume's radial falloff and time-varying core
// inside its axial span. With no Speed it is the old plume, whose
// bright cells stand and whose gentle drift runs once a second; with
// one it is the plume of the comment of Afterburner.
func (plume Afterburner) Density(point maths.Vec) float64 {
	if plume.Length <= 0 || plume.RadiusX <= 0 || plume.RadiusZ <= 0 ||
		point.Y < 0 || point.Y >= plume.Length {
		return 0
	}
	if plume.moves() {
		return plume.moving(point)
	}
	return plume.still(point)
}

// radial is the density at a place across the plume, in widths from its
// axis, with the width and the strength the caller has made of the place
// along the plume, its length share u, and the plume's size: the gaussian
// across, cut to nought continuously at its edge, and the decay along.
func radial(u, across, width, strength, size float64) float64 {
	decay := (1 - u) * (1 - u) * math.Exp(-stillDecay*u)
	if across >= stillCut*width {
		return 0
	}
	// The cutoff slopes continuously to zero.
	edge := 1 - math.Pow(across/(stillCut*width), stillEdge)
	bell := math.Exp(-stillBell * math.Pow(across/width, 2))
	return strength * decay * bell * edge / size
}

// still is the plume that has no Speed: broadening and decay soften the
// far end, the halo breaks up gently while the bright cells stay
// anchored to the nozzle, and a drift of brightness runs down the plume
// once a second.
func (plume Afterburner) still(point maths.Vec) float64 {
	u := point.Y / plume.Length
	across := math.Hypot(point.X/plume.RadiusX, point.Z/plume.RadiusZ)
	size := plume.size()
	drift := stillDrift * math.Sin(
		stillWaves*u-turn*plume.seconds+plume.Phase)
	width := stillWidth + stillGrow*u
	strength := stillStrength * (1 + u*drift)
	if plume.Core {
		cell := u * float64(max(1, plume.Cells))
		cycle := cell - math.Floor(cell)
		diamond := 1 - 2*math.Abs(cycle-stillHalf)
		width *= coreWidth + coreDiamond*diamond
		strength = coreStrength * (diamond + coreFloor) * (1 + drift)
	}
	return radial(u, across, width, strength, size)
}

// moving is the plume that has a Speed. Its cells breathe and slide in
// place, its gas is cut into knots that are carried aft through the core
// and the sheath, its tail sheds puffs, and its far end sways, each a
// function of the place, the time, the Phase and the Seed alone.
func (plume Afterburner) moving(point maths.Vec) float64 {
	u := point.Y / plume.Length
	swayX, swayZ := plume.sway(u)
	across := math.Hypot((point.X-swayX)/plume.RadiusX,
		(point.Z-swayZ)/plume.RadiusZ)
	width := stillWidth + stillGrow*u
	strength := stillStrength
	if plume.Core {
		strength, width = plume.cells(u, width)
	}
	base := radial(u, across, width, strength, plume.size())
	if base == 0 || !(plume.Turbulence > 0) {
		return base
	}
	if plume.Core {
		depth := lerp(knotDepthNozzle, knotDepthEnd, u)
		depth *= plume.Turbulence
		return base * plume.knots(point, depth, 1, 0)
	}
	return base * plume.knots(point, plume.Turbulence, sheathScale, 1) *
		plume.tail(point, u)
}

// cells is the brightness and the width of the core at the share u of
// the plume's length, for a width the plume would have there but for
// the cells. A cell's place is moved, in cell lengths, by the cell's
// own sine, fading to nought at its ends so the dark places between
// cells stand where they are and only the bright middles move; and
// the brightness of its diamond is breathed by a sine of its own.
func (plume Afterburner) cells(u, width float64) (strength, wide float64) {
	count := float64(max(1, plume.Cells))
	cell := u * count
	index := math.Floor(cell)
	cycle := cell - index
	// Each cell is in the middle of its place along the plume, and
	// its sine's rate and its reach are made from that share.
	place := (index + stillHalf) / count
	phase := plume.Phase + cellStep*index +
		turn*noise.Hash(plume.Seed, seedCells)
	slide := slideShare * place * math.Sin(turn*plume.seconds*
		lerp(slideRateNozzle, slideRateEnd, place)+phase) *
		math.Sin(math.Pi*cycle)
	breath := 1 + breathDepth*math.Sin(turn*plume.seconds*
		lerp(breathRateNozzle, breathRateEnd, place)+phase)
	diamond := math.Max(0, 1-2*math.Abs(cycle-slide-stillHalf))
	return coreStrength * (diamond*breath + coreFloor),
		width * (coreWidth + coreDiamond*diamond)
}

// lerp is the number the share of the way from first to last.
func lerp(first, last, share float64) float64 {
	return first + (last-first)*share
}

// sway is how far the plume's centre line is off its axis at the share
// u of its length, across X and across Z, in local units: nought up to
// half the length, then a swing of up to a quarter of the radius at the
// end, rising as the square of the way past the half. The swing is a
// wave that runs down the plume, in a direction the Seed draws.
func (plume Afterburner) sway(u float64) (x, z float64) {
	if u <= swayStart {
		return 0, 0
	}
	past := (u - swayStart) / (1 - swayStart)
	wave := math.Sin(turn*(plume.seconds/swayPeriod-swayLag*u) +
		plume.Phase + turn*noise.Hash(plume.Seed, seedSway))
	swing := swayShare * past * past * wave
	way := turn * noise.Hash(plume.Seed, seedWay)
	return swing * math.Cos(way) * plume.RadiusX,
		swing * math.Sin(way) * plume.RadiusZ
}

// knots is the share the knots leave of the density at a point when they
// cut as deep as depth: one, less depth times the noise there, never
// below nought. The noise is stretched along Y by knotStretch, its step
// across the core's times scale, and carried aft along Y at half of
// Speed, so a knot seen at one place is seen further along a moment
// later.
//
// Which picks the noise's own field, one for the core and another
// for the sheath.
func (plume Afterburner) knots(point maths.Vec, depth, scale float64,
	which uint64) float64 {
	across := scale * knotAcross * plume.size()
	carried := point.Y - puffCarried*plume.Speed*plume.seconds
	grain := noise.Gradient(plume.Seed+which*noise.Golden,
		point.X/across+knotOffset,
		carried/(knotStretch*across), point.Z/across+knotOffset)
	grain = math.Max(-1, math.Min(1, knotGain*grain))
	return math.Max(0, 1+depth*grain)
}

// tail is the share the plume's tail leaves of the sheath at a point at
// the share u of its length: one before the tail begins, and past it the
// plume ends not in a fade alone but in separate puffs, whole where the
// noise is high and gaps where it is low, carried aft at half of Speed.
// The puffs' step grows with the way aft, so each grows as it goes. A
// Turbulence of one makes the gaps whole; less leaves them part filled.
func (plume Afterburner) tail(point maths.Vec, u float64) float64 {
	if u <= tailStart {
		return 1
	}
	way := math.Min(1, (u-tailStart)/(1-tailStart))
	carried := point.Y - puffCarried*plume.Speed*plume.seconds
	grain := (1-way)*plume.puff(point, carried, tailNear, 2) +
		way*plume.puff(point, carried, tailFar, 3)
	whole := smooth((grain - tailLow) / (tailHigh - tailLow))
	comes := smooth((u - tailStart) / tailRamp)
	shed := math.Min(1, plume.Turbulence)
	return 1 + shed*comes*(whole-1)
}

// puff is the noise of one layer of the tail's puffs at a point, held to
// one either way: round, its step the plume's size times steps.
func (plume Afterburner) puff(point maths.Vec, carried, steps float64,
	which uint64) float64 {
	step := steps * plume.size()
	grain := noise.Gradient(plume.Seed+which*noise.Golden,
		point.X/step+knotOffset,
		carried/step, point.Z/step+knotOffset)
	return math.Max(-1, math.Min(1, knotGain*grain))
}

// smooth is the share from nought to one, held to them, rising smoothly
// with a flat start and end.
func smooth(share float64) float64 {
	share = math.Max(0, math.Min(1, share))
	return share * share * (3 - 2*share)
}

// Tick copies the plume with the requested scene time in seconds.
func (plume Afterburner) Tick(at time.Duration) Medium {
	plume.seconds = at.Seconds()
	return plume
}
