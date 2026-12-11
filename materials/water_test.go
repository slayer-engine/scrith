package materials

import (
	"math"
	"testing"
)

// TestWaterCompositionCopiesIndependentObservations
//
//	tests: NewWaterComposition
//	behaviour: the composition keeps its own copy of the observations it was given
//	added: 2026-11-18
func TestWaterCompositionCopiesIndependentObservations(t *testing.T) {
	salt := WaterObservation{Value: 12, Source: "salinity sample"}
	silt := WaterObservation{Value: 30, Source: "sediment sample"}
	water, err := NewWaterComposition(&salt, &silt, nil)
	if err != nil {
		t.Fatal(err)
	}
	salt.Value = 2
	silt.Source = "changed"
	gotSalt, hasSalt := water.Salinity()
	gotSilt, hasSilt := water.SuspendedSediment()
	if !hasSalt || !hasSilt || gotSalt.Value != 12 || gotSalt.Source != "salinity sample" ||
		gotSilt.Value != 30 || gotSilt.Source != "sediment sample" {
		t.Fatalf("water observations changed: %+v %+v", gotSalt, gotSilt)
	}
	var missing *WaterComposition
	if _, has := missing.Salinity(); has {
		t.Fatal("nil composition reports salinity")
	}
	cloud := WaterObservation{Value: 4, Source: "turbidity sample",
		At: "2026-12-10T08:00:00Z", Qualifier: "after rain"}
	both, err := NewWaterComposition(nil, nil, &cloud)
	if err != nil {
		t.Fatal(err)
	}
	if got, has := both.Turbidity(); !has || got != cloud {
		t.Errorf("turbidity is %+v, %v, want %+v", got, has, cloud)
	}
}

// TestWaterCompositionReportsOnlyWhatWasSupplied
//
//	tests: WaterComposition.Turbidity, WaterComposition.SuspendedSediment
//	behaviour: an observation never supplied, or a nil composition, reports none
//	anti-test of: TestWaterCompositionCopiesIndependentObservations
//	added: 2026-12-10
func TestWaterCompositionReportsOnlyWhatWasSupplied(t *testing.T) {
	salt := WaterObservation{Value: 12, Source: "salinity sample"}
	water, err := NewWaterComposition(&salt, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, has := water.Turbidity(); has {
		t.Error("turbidity reported though none was supplied")
	}
	if _, has := water.SuspendedSediment(); has {
		t.Error("sediment reported though none was supplied")
	}
	var missing *WaterComposition
	if _, has := missing.SuspendedSediment(); has {
		t.Error("a nil composition reports sediment")
	}
	if _, has := missing.Turbidity(); has {
		t.Error("a nil composition reports turbidity")
	}
}

// TestWaterCompositionRejectsInvalidObservations
//
//	tests: NewWaterComposition
//	behaviour: an observation that cannot be, a negative value or no source, is refused
//	anti-test of: TestWaterCompositionCopiesIndependentObservations
//	added: 2026-11-18
func TestWaterCompositionRejectsInvalidObservations(t *testing.T) {
	for _, sample := range []WaterObservation{
		{Value: -1, Source: "sample"},
		{Value: math.NaN(), Source: "sample"},
		{Value: math.Inf(1), Source: "sample"},
		{Value: 1, Source: "  "},
		{Value: 1, Source: "sample", At: "yesterday"},
		{Value: 1, Source: "sample", Qualifier: "  "},
	} {
		if _, err := NewWaterComposition(&sample, nil, nil); err == nil {
			t.Errorf("accepted observation %+v", sample)
		}
		if _, err := NewWaterComposition(nil, &sample, nil); err == nil {
			t.Errorf("accepted sediment observation %+v", sample)
		}
		if _, err := NewWaterComposition(nil, nil, &sample); err == nil {
			t.Errorf("accepted turbidity observation %+v", sample)
		}
	}
	if _, err := NewWaterComposition(nil, nil, nil); err == nil {
		t.Error("accepted empty composition")
	}
}
