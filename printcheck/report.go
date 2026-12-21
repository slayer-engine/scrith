package printcheck

import (
	"slices"

	"github.com/slayer-engine/scrith/assess"
	"github.com/slayer-engine/scrith/maths"
)

// Severity classifies a manufacturing check finding.
type Severity uint8

const (
	// SeverityOK indicates a clean measurement with no issue.
	SeverityOK Severity = iota
	// SeverityWarning indicates an advisory finding that may require review or
	// supports, without blocking non-strict export.
	SeverityWarning
	// SeverityViolation indicates a blocking manufacturing or topology error.
	SeverityViolation
)

// String returns the human-readable severity name.
func (s Severity) String() string {
	switch s {
	case SeverityOK:
		return "ok"
	case SeverityWarning:
		return "warning"
	case SeverityViolation:
		return "violation"
	default:
		return "unknown"
	}
}

// Finding is one structured manufacturing or topology observation.
type Finding struct {
	Code       string
	Severity   Severity
	PartID     string
	Message    string
	MeasuredMM float64
	LimitMM    float64
	LocationMM maths.Vec
}

// WallSummary reports sampled inward ray wall-thickness statistics.
//
// This is a sampled thickness estimate from face centroids, not a certified
// global minimum across all surface points. CoverageFraction and
// UnmeasuredFaces expose how much of the surface produced an opposing hit.
type WallSummary struct {
	MinObservedMM    float64
	LocationMM       maths.Vec
	SampledFaces     int
	UnmeasuredFaces  int
	CoverageFraction float64
}

// ShellSummary describes one edge-connected triangle shell in printed mm.
type ShellSummary struct {
	Index               int
	Closed              bool
	Triangles           int
	SignedVolumeMM3     float64
	EulerCharacteristic int
	IsVoid              bool
	EnclosingShell      int
	BoundsMM            maths.Box
}

// Report is the immutable result of a read-only manufacturing check.
type Report struct {
	findings             []Finding
	shells               []ShellSummary
	boundsMM             maths.Box
	totalVolumeMM3       float64
	overhangFraction     float64
	bedContactAreaMM2    float64
	wall                 WallSummary
	evacuationThroatMM   float64
	hasEvacuationSample  bool
	openEdges            int
	nonManifoldEdges     int
	orientationConflicts int
	pinchVertices        int
	selfIntersections    int
	degenerateTriangles  int
}

// OK reports whether the report contains zero violations and zero warnings.
func (r Report) OK() bool { return !r.HasViolations() && !r.HasWarnings() }

// HasViolations reports whether any finding has SeverityViolation.
func (r Report) HasViolations() bool {
	for _, f := range r.findings {
		if f.Severity == SeverityViolation {
			return true
		}
	}
	return false
}

// HasWarnings reports whether any finding has SeverityWarning.
func (r Report) HasWarnings() bool {
	for _, f := range r.findings {
		if f.Severity == SeverityWarning {
			return true
		}
	}
	return false
}

// AssessSeverity converts a printcheck Severity to the shared assess.Severity.
func (s Severity) AssessSeverity() assess.Severity {
	switch s {
	case SeverityViolation:
		return assess.SeverityViolation
	case SeverityWarning:
		return assess.SeverityWarning
	default:
		return assess.SeverityOK
	}
}

// Findings returns a defensive copy of all findings in deterministic order.
func (r Report) Findings() []Finding { return slices.Clone(r.findings) }

// AssessFindings converts every manufacturing finding into the shared
// scrith/assess.Finding format so print verification participates in unified
// multi-family assessment reports.
func (r Report) AssessFindings() []assess.Finding {
	out := make([]assess.Finding, len(r.findings))
	for i, f := range r.findings {
		out[i] = assess.Finding{
			Code:     "printcheck." + f.Code,
			Severity: f.Severity.AssessSeverity(),
			PartPath: f.PartID,
			Region:   assess.PointRegion(f.LocationMM, 1),
			Measurement: assess.Measurement{
				Quantity: f.Code,
				Unit:     "mm",
				Measured: f.MeasuredMM,
				Limit:    f.LimitMM,
			},
			Message: f.Message,
		}
	}
	return out
}

// Shells returns a defensive copy of all shell summaries.
func (r Report) Shells() []ShellSummary { return slices.Clone(r.shells) }

// BoundsMM returns the bounding box of the checked geometry in printed mm.
func (r Report) BoundsMM() maths.Box { return r.boundsMM }

// TotalVolumeMM3 returns the net signed volume across all closed shells in mm^3.
func (r Report) TotalVolumeMM3() float64 { return r.totalVolumeMM3 }

// OverhangFraction returns the area fraction of faces steeper than MaxOverhangDeg
// above the print bed contact tolerance.
func (r Report) OverhangFraction() float64 { return r.overhangFraction }

// BedContactAreaMM2 returns the downward-facing surface area resting on the bed.
func (r Report) BedContactAreaMM2() float64 { return r.bedContactAreaMM2 }

// Wall returns the sampled wall-thickness summary.
func (r Report) Wall() WallSummary { return r.wall }

// EvacuationThroatMM returns the narrowest sampled interior passage throat in
// printed mm and whether any open passage was sampled.
func (r Report) EvacuationThroatMM() (float64, bool) {
	return r.evacuationThroatMM, r.hasEvacuationSample
}

// OpenEdges returns the count of undirected edges with incidence 1.
func (r Report) OpenEdges() int { return r.openEdges }

// NonManifoldEdges returns the count of undirected edges with incidence > 2.
func (r Report) NonManifoldEdges() int { return r.nonManifoldEdges }

// OrientationConflicts returns the count of manifold edges shared in the same direction.
func (r Report) OrientationConflicts() int { return r.orientationConflicts }

// PinchVertices returns the count of vertices whose incident triangles form
// more than one edge-connected fan or cycle.
func (r Report) PinchVertices() int { return r.pinchVertices }

// SelfIntersections returns the count of non-adjacent intersecting triangle pairs.
func (r Report) SelfIntersections() int { return r.selfIntersections }

// DegenerateTriangles returns the count of zero-area triangles.
func (r Report) DegenerateTriangles() int { return r.degenerateTriangles }
