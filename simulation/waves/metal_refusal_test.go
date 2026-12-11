package waves

import "testing"

// TestMetalFieldWithNothingLiveRefusesWithoutADevice
//
//	tests: MetalField.At, MetalField.Close, Field.OpenMetal
//	behaviour: a nil, empty or planless Metal field refuses every query and closes quietly, and will not open
//	added: 2026-12-10
func TestMetalFieldWithNothingLiveRefusesWithoutADevice(t *testing.T) {
	field := openWave(t, waveFrequencies(), waveState())
	for _, plan := range []*MetalField{nil, {}, {field: field}} {
		plan.Close()
		got, err := plan.At(1)
		if err == nil || got.Value != nil || got.Rate != nil {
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

// TestACPUFieldEvolvesWithoutMetal
//
//	tests: Field.At
//	behaviour: the same field that Metal cannot open evolves on the CPU
//	anti-test of: TestMetalFieldWithNothingLiveRefusesWithoutADevice
//	added: 2026-12-10
func TestACPUFieldEvolvesWithoutMetal(t *testing.T) {
	field := openWave(t, waveFrequencies(), waveState())
	got, err := field.At(0.1)
	if err != nil || len(got.Value) != 32 || len(got.Rate) != 32 {
		t.Fatalf("CPU evolution gave %v, %v", got, err)
	}
}
