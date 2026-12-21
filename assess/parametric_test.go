package assess

import (
	"errors"
	"strings"
	"testing"
)

// TestSpecDescriptorValidatesResolvesAndFormatsGuidance
//
//	tests: SpecDescriptor.Validate, SpecDescriptor.Resolve, SpecDescriptor.FormatGuidance, SpecValues.Float, SpecValues.Int, SpecValues.Enum
//	behaviour: valid schema resolves defaults and overrides and renders concise agent guidance
//	added: 2026-12-19
func TestSpecDescriptorValidatesResolvesAndFormatsGuidance(t *testing.T) {
	desc := SpecDescriptor{
		Family:  "piston-engine",
		Summary: "Multi-crank, multi-bank piston engine block",
		Params: []ParamSpec{
			{Name: "bore_mm", Label: "Bore", Kind: ParamFloat, Unit: "mm", Default: 101.6, Min: 20, Max: 300, Step: 0.5, Guidance: "Ford 302 uses 101.6 mm"},
			{Name: "cylinders", Label: "Cylinders", Kind: ParamInt, Default: 8, Min: 1, Max: 32, Step: 1},
			{Name: "topology", Label: "Headers", Kind: ParamEnum, Default: "8-4-2", Choices: []string{"8-4-2", "8-2-1", "8-1"}},
		},
		Presets: []SpecPreset{
			{Name: "ford-302-windsor", Summary: "4.94 L 90-deg V8, 101.6 x 76.2 mm"},
		},
	}
	if err := desc.Validate(); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	got, err := desc.Resolve(SpecValues{"bore_mm": 102.0})
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if got.Float("bore_mm", 0) != 102.0 {
		t.Fatalf("bore_mm = %v, want 102.0", got.Float("bore_mm", 0))
	}
	if got.Int("cylinders", 0) != 8 {
		t.Fatalf("cylinders = %v, want 8", got.Int("cylinders", 0))
	}
	if got.Enum("topology", "") != "8-4-2" {
		t.Fatalf("topology = %q, want 8-4-2", got.Enum("topology", ""))
	}
	guidance := desc.FormatGuidance()
	if !strings.Contains(guidance, "ford-302-windsor") || !strings.Contains(guidance, "bore_mm") {
		t.Fatalf("guidance missing expected entries:\n%s", guidance)
	}
}

// TestSpecDescriptorRefusesInvalidSchemaAndValues
//
//	tests: SpecDescriptor.Validate, SpecDescriptor.Resolve
//	behaviour: duplicate params, bad ranges, unknown keys, and out-of-range values are refused
//	anti-test of: TestSpecDescriptorValidatesResolvesAndFormatsGuidance
//	added: 2026-12-19
func TestSpecDescriptorRefusesInvalidSchemaAndValues(t *testing.T) {
	if err := (SpecDescriptor{}).Validate(); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for empty family, got %v", err)
	}
	bad := SpecDescriptor{
		Family: "bad",
		Params: []ParamSpec{
			{Name: "bore_mm", Kind: ParamFloat, Default: 100.0, Min: 20, Max: 200},
			{Name: "bore_mm", Kind: ParamFloat, Default: 100.0, Min: 20, Max: 200},
		},
	}
	if err := bad.Validate(); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for duplicate param, got %v", err)
	}
	desc := SpecDescriptor{
		Family: "engine",
		Params: []ParamSpec{
			{Name: "bore_mm", Kind: ParamFloat, Default: 100.0, Min: 20, Max: 200},
			{Name: "layout", Kind: ParamEnum, Default: "v", Choices: []string{"inline", "v", "boxer"}},
		},
	}
	if _, err := desc.Resolve(SpecValues{"unknown": 1}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for unknown param, got %v", err)
	}
	if _, err := desc.Resolve(SpecValues{"bore_mm": 999}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for out-of-range value, got %v", err)
	}
	if _, err := desc.Resolve(SpecValues{"layout": "warp"}); !errors.Is(err, ErrInvalidSpec) {
		t.Fatalf("expected ErrInvalidSpec for invalid enum, got %v", err)
	}
}
