// Package assess defines the shared spatial linting, reporting, and recursive
// refinement primitives used across Scrith, Manufactory, Rigs, and Slayer.
package assess

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// Refusal errors returned by assess constructors and runners.
var (
	ErrInvalidSuite     = errors.New("assess: invalid suite")
	ErrInvalidCriterion = errors.New("assess: invalid criterion")
	ErrNilSubject       = errors.New("assess: subject is nil")
)

// Severity classifies an assessment finding from clean to blocking.
type Severity uint8

const (
	// SeverityOK indicates a clean measurement with no issue.
	SeverityOK Severity = iota
	// SeverityAdvisory records a non-blocking craft or refinement suggestion.
	SeverityAdvisory
	// SeverityWarning records a likely geometric, visual, or fit defect that
	// should be inspected before acceptance.
	SeverityWarning
	// SeverityViolation records a blocking acceptance failure.
	SeverityViolation
)

// String returns the canonical lowercase name of s.
func (s Severity) String() string {
	switch s {
	case SeverityOK:
		return "ok"
	case SeverityAdvisory:
		return "advisory"
	case SeverityWarning:
		return "warning"
	case SeverityViolation:
		return "violation"
	default:
		return "unknown"
	}
}

// Region identifies the spatial extent and focal point of a finding in the
// subject's coordinate frame.
type Region struct {
	Area  maths.Box
	Focus maths.Vec
}

// PointRegion builds a cubic Region centred on point with half-size halfExtent.
// Negative or non-finite halfExtent is clamped to zero.
func PointRegion(point maths.Vec, halfExtent float64) Region {
	if math.IsNaN(halfExtent) || math.IsInf(halfExtent, 0) || halfExtent < 0 {
		halfExtent = 0
	}
	delta := maths.Vec{X: halfExtent, Y: halfExtent, Z: halfExtent}
	return Region{
		Area: maths.Box{
			Min: point.Sub(delta),
			Max: point.Add(delta),
		},
		Focus: point,
	}
}

// Overlaps reports whether the finding's spatial area intersects area.
func (r Region) Overlaps(area maths.Box) bool {
	return BoxOverlaps(r.Area, area)
}

// BoxOverlaps reports whether two axis-aligned bounding boxes intersect or touch.
func BoxOverlaps(a, b maths.Box) bool {
	return a.Min.X <= b.Max.X && a.Max.X >= b.Min.X &&
		a.Min.Y <= b.Max.Y && a.Max.Y >= b.Min.Y &&
		a.Min.Z <= b.Max.Z && a.Max.Z >= b.Min.Z
}

// Measurement records one quantitative comparison against a declared limit.
// When Minimum is true, Measured must be at least Limit; otherwise Measured
// must be at most Limit.
type Measurement struct {
	Quantity string
	Unit     string
	Measured float64
	Limit    float64
	Minimum  bool
}

// Violated reports whether the measurement falls outside its declared limit.
// A zero Measurement (empty Quantity) is never violated.
func (m Measurement) Violated() bool {
	if m.Quantity == "" {
		return false
	}
	if m.Minimum {
		return m.Measured < m.Limit
	}
	return m.Measured > m.Limit
}

// Amount is a number with a name and a unit, held against no limit.
type Amount struct {
	Quantity string
	Unit     string
	Value    float64
}

// Finding is one structured spatial, geometric, or fit observation returned by
// a Criterion.
type Finding struct {
	Code        string
	Severity    Severity
	PartPath    string
	Region      Region
	Measurement Measurement
	// Remedy is how much it would take to put this right, where that is a number: how far
	// a part has to move. The Hint says the rest.
	Remedy  Amount
	Message string
	Hint    string
}

// PartRef identifies one part returned by a Subject query. Value carries the
// underlying domain object (for example a warp.PlacedPart or rig joint) so
// callers can inspect or refine it without losing type identity.
type PartRef struct {
	Path   string
	Bounds maths.Box
	Value  any
}

// Subject is any authored solid, assembly, machine, bioform, or rig that can
// be assessed and queried spatially by problem region.
type Subject interface {
	Name() string
	Bounds() maths.Box
	Parts() []PartRef
	PartsIn(area maths.Box) []PartRef
	Part(path string) (PartRef, bool)
}

// Criterion evaluates one named acceptance rule against a Subject.
type Criterion interface {
	ID() string
	Assess(ctx context.Context, subject Subject) ([]Finding, error)
}

type funcCriterion struct {
	id string
	fn func(ctx context.Context, subject Subject) ([]Finding, error)
}

// ID returns the criterion's identifier.
func (c funcCriterion) ID() string { return c.id }

// Assess delegates evaluation to the wrapped callback function.
func (c funcCriterion) Assess(ctx context.Context, subject Subject) ([]Finding, error) {
	return c.fn(ctx, subject)
}

// NewCriterion wraps a function as a named Criterion.
func NewCriterion(id string,
	fn func(ctx context.Context, subject Subject) ([]Finding, error),
) (Criterion, error) {
	if id == "" {
		return nil, fmt.Errorf("%w: empty id", ErrInvalidCriterion)
	}
	if fn == nil {
		return nil, fmt.Errorf("%w %q: nil assess function", ErrInvalidCriterion, id)
	}
	return funcCriterion{id: id, fn: fn}, nil
}

// Report is the immutable, deterministically ordered outcome of one assessment
// pass over a Subject.
type Report struct {
	family   string
	subject  string
	pass     int
	findings []Finding
}

// NewReport constructs a sorted immutable Report from findings.
func NewReport(family, subject string, pass int, findings []Finding) Report {
	copied := slices.Clone(findings)
	slices.SortFunc(copied, compareFindings)
	return Report{
		family:   family,
		subject:  subject,
		pass:     pass,
		findings: copied,
	}
}

// compareFindings orders findings by severity descending, then path, code, and message.
func compareFindings(a, b Finding) int {
	if c := cmp.Compare(b.Severity, a.Severity); c != 0 {
		return c
	}
	if c := cmp.Compare(a.PartPath, b.PartPath); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Code, b.Code); c != 0 {
		return c
	}
	return cmp.Compare(a.Message, b.Message)
}

// Family returns the acceptance family name (for example "vehicle-coachwork").
func (r Report) Family() string { return r.family }

// Subject returns the assessed subject's name.
func (r Report) Subject() string { return r.subject }

// Pass returns the 1-based refinement pass number recorded for this report.
func (r Report) Pass() int { return r.pass }

// Findings returns a defensive copy of all findings in deterministic order.
func (r Report) Findings() []Finding { return slices.Clone(r.findings) }

// OK reports whether the report has zero violations and zero warnings.
// Advisory findings do not prevent OK from returning true.
func (r Report) OK() bool {
	return !r.HasViolations() && !r.HasWarnings()
}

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

// HasAdvisories reports whether any finding has SeverityAdvisory.
func (r Report) HasAdvisories() bool {
	for _, f := range r.findings {
		if f.Severity == SeverityAdvisory {
			return true
		}
	}
	return false
}

// Violations returns all SeverityViolation findings in deterministic order.
func (r Report) Violations() []Finding {
	var out []Finding
	for _, f := range r.findings {
		if f.Severity == SeverityViolation {
			out = append(out, f)
		}
	}
	return out
}

// FindingsIn returns all findings whose Region overlaps area.
func (r Report) FindingsIn(area maths.Box) []Finding {
	var out []Finding
	for _, f := range r.findings {
		if f.Region.Overlaps(area) {
			out = append(out, f)
		}
	}
	return out
}

// Progress summarises how non-OK findings changed between two consecutive
// refinement passes.
type Progress struct {
	Resolved  int
	Remaining int
	Regressed int
}

// Improved reports whether at least one finding was resolved with zero
// regressions introduced.
func (p Progress) Improved() bool {
	return p.Resolved > 0 && p.Regressed == 0
}

type findingKey struct {
	code     string
	partPath string
	severity Severity
}

// Delta compares r against an earlier report prev, counting resolved,
// remaining, and newly introduced non-OK findings.
func (r Report) Delta(prev Report) Progress {
	prevCounts := make(map[findingKey]int, len(prev.findings))
	for _, f := range prev.findings {
		if f.Severity == SeverityOK {
			continue
		}
		prevCounts[findingKey{f.Code, f.PartPath, f.Severity}]++
	}
	currCounts := make(map[findingKey]int, len(r.findings))
	for _, f := range r.findings {
		if f.Severity == SeverityOK {
			continue
		}
		currCounts[findingKey{f.Code, f.PartPath, f.Severity}]++
	}

	var p Progress
	for k, prevN := range prevCounts {
		currN := currCounts[k]
		if currN >= prevN {
			p.Remaining += prevN
			p.Regressed += currN - prevN
		} else {
			p.Remaining += currN
			p.Resolved += prevN - currN
		}
	}
	for k, currN := range currCounts {
		if _, existed := prevCounts[k]; !existed {
			p.Regressed += currN
		}
	}
	return p
}

// Suite groups an ordered slice of Criteria into a reusable family acceptance
// check.
type Suite struct {
	family   string
	criteria []Criterion
}

// NewSuite constructs a checked Suite for family.
func NewSuite(family string, criteria ...Criterion) (Suite, error) {
	if family == "" {
		return Suite{}, fmt.Errorf("%w: empty family name", ErrInvalidSuite)
	}
	for i, c := range criteria {
		if c == nil {
			return Suite{}, fmt.Errorf("%w %q: criterion %d is nil", ErrInvalidSuite, family, i)
		}
	}
	return Suite{
		family:   family,
		criteria: slices.Clone(criteria),
	}, nil
}

// Family returns the suite's family identifier.
func (s Suite) Family() string { return s.family }

// Criteria returns a defensive copy of the suite's criteria.
func (s Suite) Criteria() []Criterion { return slices.Clone(s.criteria) }

// With derives a new Suite by appending extra criteria without mutating s.
func (s Suite) With(extra ...Criterion) (Suite, error) {
	combined := make([]Criterion, 0, len(s.criteria)+len(extra))
	combined = append(combined, s.criteria...)
	combined = append(combined, extra...)
	return NewSuite(s.family, combined...)
}

// Assess runs pass 1 of the suite against subject.
func (s Suite) Assess(ctx context.Context, subject Subject) (Report, error) {
	return s.AssessPass(ctx, 1, subject)
}

// AssessPass runs every criterion in s against subject and returns an
// immutable sorted Report tagged with pass.
func (s Suite) AssessPass(ctx context.Context, pass int, subject Subject) (Report, error) {
	if subject == nil {
		return Report{}, ErrNilSubject
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	var all []Finding
	for _, c := range s.criteria {
		if err := ctx.Err(); err != nil {
			return Report{}, err
		}
		got, err := c.Assess(ctx, subject)
		if err != nil {
			return Report{}, fmt.Errorf("assess %s (%s): %w", s.family, c.ID(), err)
		}
		all = append(all, got...)
	}
	return NewReport(s.family, subject.Name(), pass, all), nil
}
