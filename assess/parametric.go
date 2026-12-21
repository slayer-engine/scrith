package assess

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// ErrInvalidSpec reports a malformed parameter schema or invalid spec value.
var ErrInvalidSpec = errors.New("assess: invalid parametric spec")

// ParamKind identifies the type of a self-described constructor parameter.
type ParamKind uint8

const (
	// ParamFloat represents a bounded floating-point dimension or ratio.
	ParamFloat ParamKind = iota + 1
	// ParamInt represents a bounded integer count or index.
	ParamInt
	// ParamBool represents a boolean feature toggle.
	ParamBool
	// ParamEnum represents one choice from ParamSpec.Choices.
	ParamEnum
)

// String returns the canonical lowercase name of k.
func (k ParamKind) String() string {
	switch k {
	case ParamFloat:
		return "float"
	case ParamInt:
		return "int"
	case ParamBool:
		return "bool"
	case ParamEnum:
		return "enum"
	default:
		return "unknown"
	}
}

// ParamSpec describes one parameter of a parametric constructor for both
// interactive UIs (ferruccio) and agent discovery (assess guidance).
type ParamSpec struct {
	Name     string
	Label    string
	Group    string
	Kind     ParamKind
	Unit     string
	Default  any
	Min      float64
	Max      float64
	Step     float64
	Choices  []string
	Guidance string // concise agent-readable hint and typical real-world range
}

// SpecPreset provides a named starting configuration (for example,
// "ford-302-windsor" or "napier-deltic") so neither users nor agents have
// to invent every dimension from scratch.
type SpecPreset struct {
	Name    string
	Summary string
	Values  SpecValues
}

// SpecDescriptor is the single self-description shared by parametric
// constructors, interactive UIs, and agent assessment guidance.
type SpecDescriptor struct {
	Family  string
	Summary string
	Params  []ParamSpec
	Presets []SpecPreset
}

// TelemetryItem reports one computed engineering or layout metric alongside
// an assess Report (for example, displacement in L, CFM, FAR, or mass in kg).
type TelemetryItem struct {
	Label string
	Value float64
	Unit  string
}

// SpecValues holds a parameter assignment for a SpecDescriptor.
type SpecValues map[string]any

// ParametricSubject is the shared domain adapter interface consumed by both
// agents (self-describing guidance + assess feedback) and interactive front-ends
// like ferruccio (schema-driven controls + live telemetry).
type ParametricSubject interface {
	Describe() SpecDescriptor
	Evaluate(ctx context.Context, values SpecValues) (Report, []TelemetryItem, error)
}

// Validate checks that d has a family name, unique valid parameters, valid
// ranges/choices, and presets whose names are unique.
func (d SpecDescriptor) Validate() error {
	if strings.TrimSpace(d.Family) == "" {
		return fmt.Errorf("%w: family is required", ErrInvalidSpec)
	}
	seen := make(map[string]bool, len(d.Params))
	for _, p := range d.Params {
		if strings.TrimSpace(p.Name) == "" {
			return fmt.Errorf("%w: parameter name is required", ErrInvalidSpec)
		}
		if seen[p.Name] {
			return fmt.Errorf("%w: duplicate parameter %q", ErrInvalidSpec, p.Name)
		}
		seen[p.Name] = true
		switch p.Kind {
		case ParamFloat, ParamInt:
			if math.IsNaN(p.Min) || math.IsNaN(p.Max) || math.IsInf(p.Min, 0) || math.IsInf(p.Max, 0) || p.Max < p.Min {
				return fmt.Errorf("%w: parameter %q has invalid range [%v, %v]", ErrInvalidSpec, p.Name, p.Min, p.Max)
			}
			if p.Step < 0 || math.IsNaN(p.Step) || math.IsInf(p.Step, 0) {
				return fmt.Errorf("%w: parameter %q has invalid step %v", ErrInvalidSpec, p.Name, p.Step)
			}
		case ParamBool:
		case ParamEnum:
			if len(p.Choices) == 0 {
				return fmt.Errorf("%w: enum parameter %q has no choices", ErrInvalidSpec, p.Name)
			}
		default:
			return fmt.Errorf("%w: parameter %q has unknown kind %d", ErrInvalidSpec, p.Name, p.Kind)
		}
	}
	presetSeen := make(map[string]bool, len(d.Presets))
	for _, pr := range d.Presets {
		if strings.TrimSpace(pr.Name) == "" {
			return fmt.Errorf("%w: preset name is required", ErrInvalidSpec)
		}
		if presetSeen[pr.Name] {
			return fmt.Errorf("%w: duplicate preset %q", ErrInvalidSpec, pr.Name)
		}
		presetSeen[pr.Name] = true
	}
	return nil
}

// Resolve merges supplied values on top of parameter defaults, rejects unknown
// keys, and enforces type/range/enum constraints.
func (d SpecDescriptor) Resolve(in SpecValues) (SpecValues, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	byName := make(map[string]ParamSpec, len(d.Params))
	out := make(SpecValues, len(d.Params))
	for _, p := range d.Params {
		byName[p.Name] = p
		if p.Default != nil {
			out[p.Name] = p.Default
		}
	}
	for k, v := range in {
		if _, ok := byName[k]; !ok {
			return nil, fmt.Errorf("%w: unknown parameter %q for family %q", ErrInvalidSpec, k, d.Family)
		}
		out[k] = v
	}
	for _, p := range d.Params {
		v, ok := out[p.Name]
		if !ok {
			return nil, fmt.Errorf("%w: missing value for parameter %q", ErrInvalidSpec, p.Name)
		}
		switch p.Kind {
		case ParamFloat:
			f, ok := asFloat(v)
			if !ok || math.IsNaN(f) || math.IsInf(f, 0) {
				return nil, fmt.Errorf("%w: parameter %q must be a finite number", ErrInvalidSpec, p.Name)
			}
			if f < p.Min || f > p.Max {
				return nil, fmt.Errorf("%w: parameter %q value %v outside [%v, %v]", ErrInvalidSpec, p.Name, f, p.Min, p.Max)
			}
			out[p.Name] = f
		case ParamInt:
			n, ok := asInt(v)
			if !ok {
				return nil, fmt.Errorf("%w: parameter %q must be an integer", ErrInvalidSpec, p.Name)
			}
			if float64(n) < p.Min || float64(n) > p.Max {
				return nil, fmt.Errorf("%w: parameter %q value %d outside [%v, %v]", ErrInvalidSpec, p.Name, n, p.Min, p.Max)
			}
			out[p.Name] = n
		case ParamBool:
			b, ok := v.(bool)
			if !ok {
				return nil, fmt.Errorf("%w: parameter %q must be a bool", ErrInvalidSpec, p.Name)
			}
			out[p.Name] = b
		case ParamEnum:
			s, ok := v.(string)
			if !ok || !slices.Contains(p.Choices, s) {
				return nil, fmt.Errorf("%w: parameter %q value %v not in %v", ErrInvalidSpec, p.Name, v, p.Choices)
			}
			out[p.Name] = s
		}
	}
	return out, nil
}

// FormatGuidance renders a compact, deterministic plain-text summary of the
// constructor's parameters, ranges, defaults, presets, and guidance hints for
// consumption by agents working inside assess() refinement loops.
func (d SpecDescriptor) FormatGuidance() string {
	var b strings.Builder
	fmt.Fprintf(&b, "Family: %s\n", d.Family)
	if d.Summary != "" {
		fmt.Fprintf(&b, "Summary: %s\n", d.Summary)
	}
	if len(d.Params) > 0 {
		b.WriteString("Parameters:\n")
		for _, p := range d.Params {
			unit := ""
			if p.Unit != "" {
				unit = " " + p.Unit
			}
			switch p.Kind {
			case ParamFloat, ParamInt:
				fmt.Fprintf(&b, "  - %s (%s): [%g, %g]%s, default=%v", p.Name, p.Kind, p.Min, p.Max, unit, p.Default)
			case ParamEnum:
				fmt.Fprintf(&b, "  - %s (enum): {%s}, default=%v", p.Name, strings.Join(p.Choices, "|"), p.Default)
			default:
				fmt.Fprintf(&b, "  - %s (%s): default=%v", p.Name, p.Kind, p.Default)
			}
			if p.Guidance != "" {
				fmt.Fprintf(&b, " — %s", p.Guidance)
			}
			b.WriteByte('\n')
		}
	}
	if len(d.Presets) > 0 {
		b.WriteString("Presets:\n")
		for _, pr := range d.Presets {
			fmt.Fprintf(&b, "  - %s", pr.Name)
			if pr.Summary != "" {
				fmt.Fprintf(&b, ": %s", pr.Summary)
			}
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// Float returns a float64 value from v, or fallback if absent/wrong type.
func (v SpecValues) Float(name string, fallback float64) float64 {
	if f, ok := asFloat(v[name]); ok {
		return f
	}
	return fallback
}

// Int returns an int value from v, or fallback if absent/wrong type.
func (v SpecValues) Int(name string, fallback int) int {
	if n, ok := asInt(v[name]); ok {
		return n
	}
	return fallback
}

// Bool returns a bool value from v, or fallback if absent/wrong type.
func (v SpecValues) Bool(name string, fallback bool) bool {
	if b, ok := v[name].(bool); ok {
		return b
	}
	return fallback
}

// Enum returns a string value from v, or fallback if absent/wrong type.
func (v SpecValues) Enum(name, fallback string) string {
	if s, ok := v[name].(string); ok {
		return s
	}
	return fallback
}

// asFloat reads an untyped spec value as a float64. It takes the number
// kinds a decoder hands over: float64, float32, int and int64. Anything
// else is not a number, and ok is false. NaN and infinities pass through;
// the caller checks for finiteness.
func asFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case int64:
		return float64(n), true
	default:
		return 0, false
	}
}

// asInt reads an untyped spec value as an int. It takes int and int64, and
// a float64 only when it is a whole, finite number, since YAML and JSON
// decoders hand integers back as floats. Anything else, a fraction
// included, is not an integer, and ok is false.
func asInt(v any) (int, bool) {
	switch n := v.(type) {
	case int:
		return n, true
	case int64:
		return int(n), true
	case float64:
		if math.Trunc(n) == n && !math.IsNaN(n) && !math.IsInf(n, 0) {
			return int(n), true
		}
		return 0, false
	default:
		return 0, false
	}
}
