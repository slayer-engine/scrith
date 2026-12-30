// Package printcheck says whether a mesh will print, and what's in the way if it
// won't: a hole in it, faces that run through one another, a hollow with no way
// out, a wall that's too thin, an overhang, or something bigger than the
// printer. It changes nothing.
//
// Up is z here, as it is on a printer, and not y as in the rest of scrith. So
// turn a thing before you ask, or it's checked lying down.
package printcheck

import (
	"fmt"
	"math"
)

// PrinterEnvelope describes the printable build volume of a machine or bureau
// process in millimetres along the print-bed X, Y, and Z axes.
type PrinterEnvelope struct {
	Name  string
	BedMM [3]float64
}

// MaterialSpec describes provisional material printability limits in printed
// millimetres. Values in starter bundles are provisional assumptions pending
// service-specific validation and physical coupon measurement.
type MaterialSpec struct {
	Name             string
	MinWallMM        float64
	MinFeatureDiamMM float64
	MinEvacuationMM  float64
	AllowsSealedVoid bool
}

// ProcessSpec describes provisional process clearances, overhang threshold,
// and expected dimensional uncertainty in printed millimetres.
type ProcessSpec struct {
	Name                   string
	SlipRadialClearanceMM  float64
	TightRadialClearanceMM float64
	AxialClearanceMM       float64
	MaxOverhangDeg         float64
	ExpectedToleranceMM    float64
}

// Profile bundles an envelope, material specification, and process
// specification for one manufacturing check.
type Profile struct {
	Name     string
	Envelope PrinterEnvelope
	Material MaterialSpec
	Process  ProcessSpec
}

// Validate checks that every numeric threshold in the profile is finite and
// within physically valid bounds.
func (p Profile) Validate() error {
	for axis, dim := range p.Envelope.BedMM {
		if !(dim > 0) || math.IsInf(dim, 0) {
			return fmt.Errorf("printcheck: envelope axis %d must be positive and finite", axis)
		}
	}
	if !nonNegFinite(p.Material.MinWallMM) || !nonNegFinite(p.Material.MinFeatureDiamMM) ||
		!nonNegFinite(p.Material.MinEvacuationMM) {
		return fmt.Errorf("printcheck: material limits must be finite and non-negative")
	}
	if !nonNegFinite(p.Process.SlipRadialClearanceMM) || !nonNegFinite(p.Process.TightRadialClearanceMM) ||
		!nonNegFinite(p.Process.AxialClearanceMM) || !nonNegFinite(p.Process.ExpectedToleranceMM) ||
		!(p.Process.MaxOverhangDeg >= 0 && p.Process.MaxOverhangDeg <= 90) {
		return fmt.Errorf("printcheck: process parameters are out of valid bounds")
	}
	return nil
}

// nonNegFinite reports whether v is finite and >= 0.
func nonNegFinite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0
}

// SLSPA12Std returns a picked provisional starter bundle for standard 300 mm
// SLS/MJF PA12 nylon production, pending bureau and coupon verification.
func SLSPA12Std() Profile {
	return Profile{
		Name:     "sls-pa12-std",
		Envelope: PrinterEnvelope{Name: "300mm-cube", BedMM: [3]float64{300, 300, 300}},
		Material: MaterialSpec{
			Name:             "pa12-nylon",
			MinWallMM:        1.0,
			MinFeatureDiamMM: 1.2,
			MinEvacuationMM:  3.0,
			AllowsSealedVoid: false,
		},
		Process: ProcessSpec{
			Name:                   "sls-mjf-pa12",
			SlipRadialClearanceMM:  0.25,
			TightRadialClearanceMM: 0.10,
			AxialClearanceMM:       0.25,
			MaxOverhangDeg:         90,
			ExpectedToleranceMM:    0.15,
		},
	}
}

// SLSPA12Large returns a provisional starter bundle for large-bed 450 mm
// SLS/MJF PA12 nylon production.
func SLSPA12Large() Profile {
	p := SLSPA12Std()
	p.Name = "sls-pa12-large"
	p.Envelope = PrinterEnvelope{Name: "450mm-cube", BedMM: [3]float64{450, 450, 450}}
	return p
}

// SLAResinStd returns a provisional starter bundle for desktop/bureau SLA
// photopolymer resin printing.
func SLAResinStd() Profile {
	return Profile{
		Name:     "sla-resin-std",
		Envelope: PrinterEnvelope{Name: "sla-200x125x200", BedMM: [3]float64{200, 125, 200}},
		Material: MaterialSpec{
			Name:             "standard-resin",
			MinWallMM:        0.8,
			MinFeatureDiamMM: 0.8,
			MinEvacuationMM:  3.0,
			AllowsSealedVoid: false,
		},
		Process: ProcessSpec{
			Name:                   "sla-resin",
			SlipRadialClearanceMM:  0.20,
			TightRadialClearanceMM: 0.08,
			AxialClearanceMM:       0.20,
			MaxOverhangDeg:         45,
			ExpectedToleranceMM:    0.10,
		},
	}
}

// FDM04PLA returns a provisional starter bundle for 0.4 mm nozzle FDM PLA/PETG.
func FDM04PLA() Profile {
	return Profile{
		Name:     "fdm-04-pla",
		Envelope: PrinterEnvelope{Name: "fdm-250mm-cube", BedMM: [3]float64{250, 250, 250}},
		Material: MaterialSpec{
			Name:             "pla",
			MinWallMM:        1.2,
			MinFeatureDiamMM: 1.6,
			MinEvacuationMM:  0,
			AllowsSealedVoid: true,
		},
		Process: ProcessSpec{
			Name:                   "fdm-04",
			SlipRadialClearanceMM:  0.30,
			TightRadialClearanceMM: 0.15,
			AxialClearanceMM:       0.30,
			MaxOverhangDeg:         45,
			ExpectedToleranceMM:    0.20,
		},
	}
}

// DMLSTiStd returns a provisional starter bundle for DMLS metal printing.
func DMLSTiStd() Profile {
	return Profile{
		Name:     "dmls-ti-std",
		Envelope: PrinterEnvelope{Name: "dmls-250mm-cube", BedMM: [3]float64{250, 250, 250}},
		Material: MaterialSpec{
			Name:             "ti6al4v",
			MinWallMM:        1.0,
			MinFeatureDiamMM: 1.5,
			MinEvacuationMM:  4.0,
			AllowsSealedVoid: false,
		},
		Process: ProcessSpec{
			Name:                   "dmls-metal",
			SlipRadialClearanceMM:  0.25,
			TightRadialClearanceMM: 0.10,
			AxialClearanceMM:       0.25,
			MaxOverhangDeg:         45,
			ExpectedToleranceMM:    0.15,
		},
	}
}

// Options configures a read-only manufacturing check. The zero value uses
// ScaleToMM = 1 (input already in printed mm) and requires an explicit valid
// Profile.
type Options struct {
	PartID              string
	ScaleToMM           float64
	Profile             Profile
	StrictDfAM          bool
	SinglePiece         bool
	AllowCaptiveIslands bool
}
