package warp

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Built-in feature names assigned by PistonBlock.
const (
	FeatureCrankcase Feature = "crankcase"
	FeatureCylinder  Feature = "cylinder"
	FeatureDeck      Feature = "deck"
	FeatureBore      Feature = "bore"
)

// ErrInvalidPistonBlock is returned when a PistonBlockSpec has missing cranks,
// invalid references, degenerate bank geometry, or nonpositive dimensions.
var ErrInvalidPistonBlock = errors.New("warp: invalid piston block parameters")

// CrankSpec declares one crankshaft axis parallel to local +Z. Any number of
// cranks (>= 1) is supported — 1 for inline/V/W/X/boxer/radial, 2 for H,
// 3 for a Deltic triangle, or N for arbitrary polygonal opposed-piston layouts.
type CrankSpec struct {
	Name    string
	Origin  [2]float64 // (X, Y) axis center in metres
	Phase   float64    // gear phase offset relative to output shaft (rad)
	GearRat float64    // speed ratio to output shaft (0 defaults to 1)
}

// BankSpec declares one row of cylinders sharing a deck/orientation plane.
// When CrankB is empty, the bank extends along AngleRad from CrankA to a
// closed deck height (or MonoBlock head). When CrankB is set, every cylinder
// spans head-to-head between CrankA and CrankB (opposed-piston bore).
type BankSpec struct {
	Name         string
	CrankA       string
	CrankB       string  // optional: opposed-piston mate crank
	AngleRad     float64 // bank angle around CrankA (+Z) when CrankB == ""
	Cylinders    int     // per-bank count (e.g. V5 MotoGP = 3 and 2)
	AxialOffsetM float64 // stagger along Z relative to block center
	MonoBlock    bool    // true = integrated head/block casting (Offenhauser)
}

// PistonBlockSpec describes a general multi-crank, multi-bank piston engine
// block. Every layout (inline, V, V5, boxer, W, boxer-W24, X, H, radial,
// Deltic triangle, N-crank opposed-piston polygon) is pure data.
type PistonBlockSpec struct {
	BoreM          float64
	StrokeM        float64
	RodLengthM     float64
	DeckHeightM    float64 // crank center to deck face (single-ended banks)
	CylinderPitchM float64 // axial center-to-center spacing along Z
	WallThicknessM float64
	Cranks         []CrankSpec
	Banks          []BankSpec
}

// BlockCylinder is one resolved cylinder bore with its world-local frame.
type BlockCylinder struct {
	Bank    string
	Index   int // 0-based within bank
	Opposed bool
	Start   maths.Vec // CrankA end (centerline)
	End     maths.Vec // deck face (single-ended) or CrankB end (opposed)
	Axis    maths.Vec // unit direction from Start to End
	Length  float64
	Frame   maths.Subspace // origin at Start, +Z along Axis
}

// PistonBlock is a checked, multi-crank, multi-bank engine block solid with
// exported MateFrame attachment points for every crank and bank deck/bore.
type PistonBlock struct {
	spec      PistonBlockSpec
	cranks    map[string]CrankSpec
	cylinders []BlockCylinder
	frames    map[string]maths.Subspace
	bounds    maths.Box
}

var (
	_ Solid       = (*PistonBlock)(nil)
	_ shape.Shape = (*PistonBlock)(nil)
)

// NewPistonBlock validates spec, resolves every crank/bank/cylinder frame, and
// builds a conservative 1-Lipschitz signed distance solid with exported mates.
func NewPistonBlock(spec PistonBlockSpec) (*PistonBlock, error) {
	if !finiteNumber(spec.BoreM) || spec.BoreM <= 0 {
		return nil, fmt.Errorf("%w: BoreM must be positive", ErrInvalidPistonBlock)
	}
	if !finiteNumber(spec.StrokeM) || spec.StrokeM <= 0 {
		return nil, fmt.Errorf("%w: StrokeM must be positive", ErrInvalidPistonBlock)
	}
	if !finiteNumber(spec.RodLengthM) || spec.RodLengthM <= spec.StrokeM*0.5 {
		return nil, fmt.Errorf("%w: RodLengthM must exceed StrokeM/2", ErrInvalidPistonBlock)
	}
	if !finiteNumber(spec.DeckHeightM) || spec.DeckHeightM <= 0 {
		return nil, fmt.Errorf("%w: DeckHeightM must be positive", ErrInvalidPistonBlock)
	}
	if !finiteNumber(spec.CylinderPitchM) || spec.CylinderPitchM <= spec.BoreM {
		return nil, fmt.Errorf("%w: CylinderPitchM must exceed BoreM", ErrInvalidPistonBlock)
	}
	if !finiteNumber(spec.WallThicknessM) || spec.WallThicknessM <= 0 {
		return nil, fmt.Errorf("%w: WallThicknessM must be positive", ErrInvalidPistonBlock)
	}
	if len(spec.Cranks) == 0 {
		return nil, fmt.Errorf("%w: at least one crank is required", ErrInvalidPistonBlock)
	}
	if len(spec.Banks) == 0 {
		return nil, fmt.Errorf("%w: at least one bank is required", ErrInvalidPistonBlock)
	}

	cranks := make(map[string]CrankSpec, len(spec.Cranks))
	for i := range spec.Cranks {
		c := spec.Cranks[i]
		if c.Name == "" || strings.Contains(c.Name, "/") {
			return nil, fmt.Errorf("%w: invalid crank name %q", ErrInvalidPistonBlock, c.Name)
		}
		if _, dup := cranks[c.Name]; dup {
			return nil, fmt.Errorf("%w: duplicate crank %q", ErrInvalidPistonBlock, c.Name)
		}
		if !finiteNumber(c.Origin[0]) || !finiteNumber(c.Origin[1]) || !finiteNumber(c.Phase) || !finiteNumber(c.GearRat) {
			return nil, fmt.Errorf("%w: nonfinite crank %q parameters", ErrInvalidPistonBlock, c.Name)
		}
		if c.GearRat == 0 {
			c.GearRat = 1
		}
		cranks[c.Name] = c
	}

	bankNames := make(map[string]bool, len(spec.Banks))
	outerR := spec.BoreM*0.5 + spec.WallThicknessM
	var cyls []BlockCylinder
	frames := make(map[string]maths.Subspace)

	minX, minY, minZ := math.Inf(1), math.Inf(1), math.Inf(1)
	maxX, maxY, maxZ := math.Inf(-1), math.Inf(-1), math.Inf(-1)
	expand := func(p maths.Vec, pad float64) {
		minX = math.Min(minX, p.X-pad)
		minY = math.Min(minY, p.Y-pad)
		minZ = math.Min(minZ, p.Z-pad)
		maxX = math.Max(maxX, p.X+pad)
		maxY = math.Max(maxY, p.Y+pad)
		maxZ = math.Max(maxZ, p.Z+pad)
	}

	// Record crank front/rear span bounds based on max bank length.
	maxSpan := 0.0
	for _, b := range spec.Banks {
		span := float64(max(b.Cylinders, 1))*spec.CylinderPitchM + math.Abs(b.AxialOffsetM)*2
		if span > maxSpan {
			maxSpan = span
		}
	}
	crankCaseR := spec.StrokeM*0.5 + spec.BoreM*0.35 + spec.WallThicknessM
	for _, c := range cranks {
		p0 := maths.V(c.Origin[0], c.Origin[1], -maxSpan*0.5)
		p1 := maths.V(c.Origin[0], c.Origin[1], maxSpan*0.5)
		expand(p0, crankCaseR)
		expand(p1, crankCaseR)
	}

	for _, bank := range spec.Banks {
		if bank.Name == "" || strings.Contains(bank.Name, "/") {
			return nil, fmt.Errorf("%w: invalid bank name %q", ErrInvalidPistonBlock, bank.Name)
		}
		if bankNames[bank.Name] {
			return nil, fmt.Errorf("%w: duplicate bank %q", ErrInvalidPistonBlock, bank.Name)
		}
		bankNames[bank.Name] = true
		if bank.Cylinders < 1 {
			return nil, fmt.Errorf("%w: bank %q needs at least 1 cylinder", ErrInvalidPistonBlock, bank.Name)
		}
		if !finiteNumber(bank.AngleRad) || !finiteNumber(bank.AxialOffsetM) {
			return nil, fmt.Errorf("%w: bank %q has nonfinite angle or offset", ErrInvalidPistonBlock, bank.Name)
		}
		crankA, ok := cranks[bank.CrankA]
		if !ok {
			return nil, fmt.Errorf("%w: bank %q references unknown CrankA %q", ErrInvalidPistonBlock, bank.Name, bank.CrankA)
		}

		var dir maths.Vec
		var length float64
		opposed := false
		if bank.CrankB != "" {
			if bank.CrankB == bank.CrankA {
				return nil, fmt.Errorf("%w: bank %q CrankB must differ from CrankA", ErrInvalidPistonBlock, bank.Name)
			}
			crankB, ok := cranks[bank.CrankB]
			if !ok {
				return nil, fmt.Errorf("%w: bank %q references unknown CrankB %q", ErrInvalidPistonBlock, bank.Name, bank.CrankB)
			}
			delta := maths.V(crankB.Origin[0]-crankA.Origin[0], crankB.Origin[1]-crankA.Origin[1], 0)
			if delta.Len() <= spec.StrokeM {
				return nil, fmt.Errorf("%w: bank %q crank spacing %.4gm is too short for opposed stroke %.4gm",
					ErrInvalidPistonBlock, bank.Name, delta.Len(), spec.StrokeM)
			}
			dir = delta.Unit()
			length = delta.Len()
			opposed = true
		} else {
			sinA, cosA := math.Sincos(bank.AngleRad)
			dir = maths.V(sinA, cosA, 0)
			length = spec.DeckHeightM
		}

		// Right-handed frame: +Z along cylinder axis, +Y along block Z axis, +X = Y x Z.
		yAxis := maths.ZAxis
		xAxis := yAxis.Cross(dir).Unit()
		orient := maths.Orientation{X: xAxis, Y: yAxis, Z: dir}

		for j := range bank.Cylinders {
			z := (float64(j)-float64(bank.Cylinders-1)*0.5)*spec.CylinderPitchM + bank.AxialOffsetM
			start := maths.V(crankA.Origin[0], crankA.Origin[1], z)
			end := start.Add(dir.Scale(length))
			expand(start, outerR)
			expand(end, outerR)
			frame := maths.NewSubspace(start, orient, 1)
			cyls = append(cyls, BlockCylinder{
				Bank:    bank.Name,
				Index:   j,
				Opposed: opposed,
				Start:   start,
				End:     end,
				Axis:    dir,
				Length:  length,
				Frame:   frame,
			})
			frames[fmt.Sprintf("bank-%s-cyl-%d-bore", bank.Name, j+1)] = frame
		}
		if !opposed {
			deckOrigin := maths.V(crankA.Origin[0], crankA.Origin[1], bank.AxialOffsetM).Add(dir.Scale(length))
			frames["bank-"+bank.Name+"-deck"] = maths.NewSubspace(deckOrigin, orient, 1)
		}
	}

	// A crank's case runs the block's whole length, so its ends are the block's outside faces.
	square := maths.Orientation{X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}
	for _, c := range cranks {
		front := maths.V(c.Origin[0], c.Origin[1], minZ)
		rear := maths.V(c.Origin[0], c.Origin[1], maxZ)
		frames["crank-"+c.Name+"-front"] = maths.NewSubspace(front, square, 1)
		frames["crank-"+c.Name+"-rear"] = maths.NewSubspace(rear, square, 1)
	}

	return &PistonBlock{
		spec:      spec,
		cranks:    cranks,
		cylinders: cyls,
		frames:    frames,
		bounds:    maths.Box{Min: maths.V(minX, minY, minZ), Max: maths.V(maxX, maxY, maxZ)},
	}, nil
}

// NewPolygonOpposedBlock builds a symmetric N-crank polygonal opposed-piston
// block (N=3 is the Napier Deltic triangle; N=7 is a heptagonal 7-crank ring).
func NewPolygonOpposedBlock(crankCount, cylindersPerBank int, ringRadiusM, boreM, strokeM, rodLenM, pitchM, wallM float64) (*PistonBlock, error) {
	if crankCount < 3 {
		return nil, fmt.Errorf("%w: polygon opposed block needs >= 3 cranks", ErrInvalidPistonBlock)
	}
	cranks := make([]CrankSpec, crankCount)
	banks := make([]BankSpec, crankCount)
	for i := range crankCount {
		ang := 2 * math.Pi * float64(i) / float64(crankCount)
		name := fmt.Sprintf("c%d", i+1)
		nextName := fmt.Sprintf("c%d", (i+1)%crankCount+1)
		cranks[i] = CrankSpec{
			Name:   name,
			Origin: [2]float64{ringRadiusM * math.Cos(ang), ringRadiusM * math.Sin(ang)},
		}
		banks[i] = BankSpec{
			Name:      fmt.Sprintf("b%d", i+1),
			CrankA:    name,
			CrankB:    nextName,
			Cylinders: cylindersPerBank,
		}
	}
	return NewPistonBlock(PistonBlockSpec{
		BoreM:          boreM,
		StrokeM:        strokeM,
		RodLengthM:     rodLenM,
		DeckHeightM:    ringRadiusM,
		CylinderPitchM: pitchM,
		WallThicknessM: wallM,
		Cranks:         cranks,
		Banks:          banks,
	})
}

// NewBoxerWBlock builds a horizontally opposed boxer-W block (two opposed W
// clusters sharing one crank, e.g. cylindersPerBank=3 -> boxer-W12, 6 -> boxer-W24).
func NewBoxerWBlock(cylindersPerBank int, innerDeg, outerDeg, boreM, strokeM, rodLenM, deckM, pitchM, wallM float64) (*PistonBlock, error) {
	inner := innerDeg * math.Pi / 180
	outer := outerDeg * math.Pi / 180
	halfPi := math.Pi * 0.5
	return NewPistonBlock(PistonBlockSpec{
		BoreM:          boreM,
		StrokeM:        strokeM,
		RodLengthM:     rodLenM,
		DeckHeightM:    deckM,
		CylinderPitchM: pitchM,
		WallThicknessM: wallM,
		Cranks:         []CrankSpec{{Name: "main"}},
		Banks: []BankSpec{
			{Name: "left-upper", CrankA: "main", AngleRad: -halfPi + inner, Cylinders: cylindersPerBank},
			{Name: "left-lower", CrankA: "main", AngleRad: -halfPi - outer, Cylinders: cylindersPerBank},
			{Name: "right-upper", CrankA: "main", AngleRad: halfPi - inner, Cylinders: cylindersPerBank},
			{Name: "right-lower", CrankA: "main", AngleRad: halfPi + outer, Cylinders: cylindersPerBank},
		},
	})
}

// NewRadialBlock builds a single- or multi-row radial piston engine block
// (e.g. rows=1, cylindersPerRow=9 for a 9-cyl radial; rows=4, cylindersPerRow=7
// for a 28-cyl quad-row corncob radial). Odd/even row staggering offsets each
// row by half a sector angle so aft banks peek between forward cylinders.
func NewRadialBlock(rows, cylindersPerRow int, rowPitchM, boreM, strokeM, rodLenM, deckM, wallM float64) (*PistonBlock, error) {
	if rows < 1 {
		return nil, fmt.Errorf("%w: radial block needs >= 1 row", ErrInvalidPistonBlock)
	}
	if cylindersPerRow < 3 {
		return nil, fmt.Errorf("%w: radial block needs >= 3 cylinders per row", ErrInvalidPistonBlock)
	}
	if !finiteNumber(rowPitchM) || rowPitchM <= boreM {
		return nil, fmt.Errorf("%w: rowPitchM must exceed boreM", ErrInvalidPistonBlock)
	}
	sector := 2 * math.Pi / float64(cylindersPerRow)
	banks := make([]BankSpec, 0, rows*cylindersPerRow)
	for r := range rows {
		axial := (float64(r) - float64(rows-1)*0.5) * rowPitchM
		phase := 0.0
		if r%2 == 1 {
			phase = sector * 0.5
		}
		for c := range cylindersPerRow {
			banks = append(banks, BankSpec{
				Name:         fmt.Sprintf("r%d-c%d", r+1, c+1),
				CrankA:       "main",
				AngleRad:     float64(c)*sector + phase,
				Cylinders:    1,
				AxialOffsetM: axial,
			})
		}
	}
	return NewPistonBlock(PistonBlockSpec{
		BoreM:          boreM,
		StrokeM:        strokeM,
		RodLengthM:     rodLenM,
		DeckHeightM:    deckM,
		CylinderPitchM: rowPitchM,
		WallThicknessM: wallM,
		Cranks:         []CrankSpec{{Name: "main"}},
		Banks:          banks,
	})
}

// Bounds returns a conservative axis-aligned box enclosing the entire block.
func (pb *PistonBlock) Bounds() maths.Box { return pb.bounds }

// Cylinders returns a copy of all resolved cylinder bores and axes.
func (pb *PistonBlock) Cylinders() []BlockCylinder {
	out := make([]BlockCylinder, len(pb.cylinders))
	copy(out, pb.cylinders)
	return out
}

// Frames returns a copy of all exported attachment frames (cranks, decks, bores).
func (pb *PistonBlock) Frames() map[string]maths.Subspace {
	out := make(map[string]maths.Subspace, len(pb.frames))
	for k, v := range pb.frames {
		out[k] = v
	}
	return out
}

// Spec returns a copy of the validated spec.
func (pb *PistonBlock) Spec() PistonBlockSpec { return pb.spec }

// cylinderSleeveDist returns the 1-Lipschitz distance to one hollow cylinder
// sleeve (outer cylinder minus inner bore).
func (pb *PistonBlock) cylinderSleeveDist(p maths.Vec, c BlockCylinder) float64 {
	pa := p.Sub(c.Start)
	h := pa.Dot(c.Axis)
	radial := pa.Sub(c.Axis.Scale(h)).Len()
	outerR := pb.spec.BoreM*0.5 + pb.spec.WallThicknessM
	innerR := pb.spec.BoreM * 0.5
	// Axial span trimmed at Start and End.
	axial := math.Max(-h, h-c.Length)
	// Hollow wall shell: outside outerR or inside innerR.
	wall := math.Max(radial-outerR, innerR-radial)
	return math.Hypot(math.Max(wall, 0), math.Max(axial, 0)) + math.Min(math.Max(wall, axial), 0)
}

// crankCaseDist returns the signed distance from p to the nearest crank
// case. Each case is a solid cylinder about its crank's axis, running the
// block's whole length in Z, wide enough to clear the throw of the crank
// and the wall around it. The bool is always true.
func (pb *PistonBlock) crankCaseDist(p maths.Vec) (float64, bool) {
	best := math.Inf(1)
	crankR := pb.spec.StrokeM*0.5 + pb.spec.BoreM*0.35 + pb.spec.WallThicknessM
	halfSpan := (pb.bounds.Max.Z - pb.bounds.Min.Z) * 0.5
	midZ := (pb.bounds.Min.Z + pb.bounds.Max.Z) * 0.5
	for _, c := range pb.cranks {
		radial := math.Hypot(p.X-c.Origin[0], p.Y-c.Origin[1]) - crankR
		axial := math.Abs(p.Z-midZ) - halfSpan
		d := math.Hypot(math.Max(radial, 0), math.Max(axial, 0)) + math.Min(math.Max(radial, axial), 0)
		if d < best {
			best = d
		}
	}
	return best, true
}

// Distance returns the conservative 1-Lipschitz signed distance to the block.
func (pb *PistonBlock) Distance(point maths.Vec) float64 {
	best, _ := pb.crankCaseDist(point)
	for _, cyl := range pb.cylinders {
		if d := pb.cylinderSleeveDist(point, cyl); d < best {
			best = d
		}
	}
	return best
}

// Normal returns the outward unit geometric normal via central differences.
func (pb *PistonBlock) Normal(point maths.Vec) maths.Vec {
	eps := math.Max(1e-5, pb.spec.BoreM*1e-4)
	ex := maths.V(eps, 0, 0)
	ey := maths.V(0, eps, 0)
	ez := maths.V(0, 0, eps)
	grad := maths.V(
		pb.Distance(point.Add(ex))-pb.Distance(point.Sub(ex)),
		pb.Distance(point.Add(ey))-pb.Distance(point.Sub(ey)),
		pb.Distance(point.Add(ez))-pb.Distance(point.Sub(ez)),
	)
	if grad.Len() > 1e-12 {
		return grad.Unit()
	}
	return maths.YAxis
}

// GeometricNormal returns the unperturbed outward unit geometric normal.
func (pb *PistonBlock) GeometricNormal(point maths.Vec) maths.Vec { return pb.Normal(point) }

// Surface resolves outward normal and owning logical feature.
func (pb *PistonBlock) Surface(point maths.Vec) SurfaceSample {
	best, _ := pb.crankCaseDist(point)
	feat := FeatureCrankcase
	for _, cyl := range pb.cylinders {
		if d := pb.cylinderSleeveDist(point, cyl); d < best {
			best = d
			pa := point.Sub(cyl.Start)
			h := pa.Dot(cyl.Axis)
			radial := pa.Sub(cyl.Axis.Scale(h)).Len()
			if math.Abs(radial-pb.spec.BoreM*0.5) < pb.spec.WallThicknessM*0.5 {
				feat = FeatureBore
			} else if math.Abs(h-cyl.Length) < pb.spec.WallThicknessM*0.5 {
				feat = FeatureDeck
			} else {
				feat = FeatureCylinder
			}
		}
	}
	return SurfaceSample{
		Normal:  pb.Normal(point),
		Feature: feat,
	}
}
