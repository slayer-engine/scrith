package assess

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// AssemblyMetrics captures deterministic structural and termination counts for
// a manufactured assembly or procedural generator pass. Using explicit count
// and bounds invariants lets assess catch broken, runaway, or stalled recipes
// without relying on fragile wall-clock timeouts.
type AssemblyMetrics struct {
	Faces    int
	Members  int
	Steps    int
	MaxFaces int // optional upper bound; 0 means unchecked
	MaxSteps int // optional upper bound; 0 means unchecked
	Bounds   maths.Box
}

// EvalAssemblyHealth checks deterministic structural and termination invariants
// on a procedural assembly. All checks are independent of CPU speed and suite
// load, so large valid models are never falsely failed by a clock deadline.
func EvalAssemblyHealth(subject string, m AssemblyMetrics) Report {
	var findings []Finding
	add := func(code string, sev Severity, msg string, measured, limit float64, unit string) {
		findings = append(findings, Finding{
			Code:        code,
			Severity:    sev,
			Region:      PointRegion(maths.Vec{}, 1.0),
			Message:     msg,
			Measurement: Measurement{Quantity: code, Unit: unit, Measured: measured, Limit: limit},
		})
	}

	finiteVec := func(v maths.Vec) bool {
		return !math.IsNaN(v.X) && !math.IsInf(v.X, 0) &&
			!math.IsNaN(v.Y) && !math.IsInf(v.Y, 0) &&
			!math.IsNaN(v.Z) && !math.IsInf(v.Z, 0)
	}

	if !finiteVec(m.Bounds.Min) || !finiteVec(m.Bounds.Max) {
		add("assembly.non-finite-bounds", SeverityViolation,
			"assembly bounding box contains NaN or Inf coordinates",
			1, 0, "bool")
	} else if m.Bounds.Min.X > m.Bounds.Max.X || m.Bounds.Min.Y > m.Bounds.Max.Y || m.Bounds.Min.Z > m.Bounds.Max.Z {
		add("assembly.inverted-bounds", SeverityViolation,
			fmt.Sprintf("assembly bounding box is inverted: min=%v max=%v", m.Bounds.Min, m.Bounds.Max),
			1, 0, "bool")
	} else if m.Faces > 0 &&
		m.Bounds.Max.X-m.Bounds.Min.X <= 0 &&
		m.Bounds.Max.Y-m.Bounds.Min.Y <= 0 &&
		m.Bounds.Max.Z-m.Bounds.Min.Z <= 0 {
		add("assembly.degenerate-bounds", SeverityWarning,
			"assembly produced faces inside a zero-extent bounding box",
			0, 0, "m")
	}

	if m.Faces <= 0 && m.Members <= 0 {
		add("assembly.empty-output", SeverityWarning,
			"assembly produced neither faces nor members",
			0, 1, "items")
	}

	if m.MaxFaces > 0 && m.Faces > m.MaxFaces {
		add("assembly.unbounded-faces", SeverityViolation,
			fmt.Sprintf("assembly produced %d faces, exceeding budget %d (possible runaway subdivision)",
				m.Faces, m.MaxFaces),
			float64(m.Faces), float64(m.MaxFaces), "faces")
	}

	if m.MaxSteps > 0 && m.Steps > m.MaxSteps {
		add("assembly.unbounded-steps", SeverityViolation,
			fmt.Sprintf("assembly took %d steps, exceeding budget %d (possible non-terminating loop)",
				m.Steps, m.MaxSteps),
			float64(m.Steps), float64(m.MaxSteps), "steps")
	}

	if m.Steps > 0 && m.Faces == 0 && m.Members == 0 {
		add("assembly.no-progress", SeverityViolation,
			fmt.Sprintf("assembly ran %d steps with zero geometry output", m.Steps),
			float64(m.Steps), 0, "steps")
	}

	return NewReport("assembly-health", subject, 1, findings)
}
