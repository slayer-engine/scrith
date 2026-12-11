package optics

import "testing"

// TestMetalFieldWithNothingLiveRefusesWithoutADevice
//
//	tests: MetalField.At, MetalField.Close, Field.OpenMetal
//	behaviour: a nil, empty or planless Metal field refuses every distance and closes quietly, and will not open
//	added: 2026-12-10
func TestMetalFieldWithNothingLiveRefusesWithoutADevice(t *testing.T) {
	cfg := config(2, 2, 1, 1, 0.5)
	field, err := New(cfg, mode(cfg.Shape, 0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	for _, plan := range []*MetalField{nil, {}, {field: field}} {
		plan.Close()
		got, err := plan.At(1)
		if err == nil || got != nil {
			t.Fatalf("a Metal field with nothing live answered %v, %v",
				got, err)
		}
	}
	for _, empty := range []*Field{nil, {}} {
		plan, err := empty.OpenMetal()
		if err == nil || plan != nil {
			t.Fatalf("an uninitialized field opened Metal: %v, %v", plan, err)
		}
	}
}

// TestACPUFieldPropagatesWithoutMetal
//
//	tests: Field.At
//	behaviour: the same field that Metal cannot open propagates on the CPU
//	anti-test of: TestMetalFieldWithNothingLiveRefusesWithoutADevice
//	added: 2026-12-10
func TestACPUFieldPropagatesWithoutMetal(t *testing.T) {
	cfg := config(2, 2, 1, 1, 0.5)
	field, err := New(cfg, mode(cfg.Shape, 0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	got, err := field.At(1)
	if err != nil || len(got) != 4 {
		t.Fatalf("CPU propagation gave %v, %v", got, err)
	}
}
