package gravitational

import "testing"

// TestMetalFieldWithNothingLiveRefusesWithoutADevice
//
//	tests: MetalField.At, MetalField.Close, Field.OpenMetal
//	behaviour: a nil, empty or planless Metal field refuses every query and closes quietly, and will not open
//	added: 2026-12-10
func TestMetalFieldWithNothingLiveRefusesWithoutADevice(t *testing.T) {
	conf := planeConfig()
	field := openPlane(t, conf, planeInitial(conf))
	for _, plan := range []*MetalField{nil, {}, {field: field}} {
		plan.Close()
		got, err := plan.At(1)
		if err == nil || got.Plus != nil || got.Cross != nil {
			t.Fatalf("a Metal field with nothing live answered %+v, %v",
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

// TestACPUFieldAnswersWithoutMetal
//
//	tests: Field.At
//	behaviour: the same field that Metal cannot open still answers on the CPU
//	anti-test of: TestMetalFieldWithNothingLiveRefusesWithoutADevice
//	added: 2026-12-10
func TestACPUFieldAnswersWithoutMetal(t *testing.T) {
	conf := planeConfig()
	field := openPlane(t, conf, planeInitial(conf))
	got, err := field.At(0.25)
	if err != nil {
		t.Fatal(err)
	}
	planeProfiles(t, got, conf.Samples)
}
