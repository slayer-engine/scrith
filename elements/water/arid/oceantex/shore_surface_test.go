package oceantex

import (
	"math"
	"testing"
)

// TestShoreSurfaceSamplesExistingShoreModel
//
//	tests: NewShoreSurface, ShoreSurface.Sample, ShoreSurface.Wet
//	behaviour: a surface samples the shore's own waves and foam, tells wet from dry, and leaves the shore alone
//	added: 2026-12-09
func TestShoreSurfaceSamplesExistingShoreModel(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -2, 2, -10, -2, 2, -10, -2, 2}}
	sea := Sea{Wind: 6, Fetch: 5000, Depth: 10, Toward: 0}
	snapshot, err := NewShoreSurface(shore, sea, 1, 42)
	if err != nil {
		t.Fatal(err)
	}
	for east := -45.0; east <= 45; east += 5 {
		height, foam, ok := snapshot.Sample(east, 0)
		if !ok {
			t.Fatalf("no shore sample at %g", east)
		}
		wave := snapshot.waves.arriving(east, 0, 0, 3)
		wantHeight := wave * snapshot.waves.shore.read(snapshot.waves.shore.gain, east, 0)
		wantFoam := snapshot.waves.shore.foam(east, 0, wave)
		if height != wantHeight || foam != wantFoam || foam < 0 || foam > 1 {
			t.Fatalf("sample %g: height=%g foam=%g, want %g and %g", east, height, foam, wantHeight, wantFoam)
		}
	}
	if _, _, ok := snapshot.Sample(51, 0); ok {
		t.Fatal("accepted point outside shore")
	}
	if _, _, ok := snapshot.Sample(math.NaN(), 0); ok {
		t.Fatal("accepted nonfinite point")
	}
	if !snapshot.Wet(-45, 0) || snapshot.Wet(45, 0) ||
		snapshot.Wet(51, 0) || snapshot.Wet(math.NaN(), 0) {
		t.Fatal("shore wet test did not distinguish water, land and invalid points")
	}
	if shore.gain != nil {
		t.Fatal("sampling changed the caller's shore")
	}
}

// TestShoreSurfaceRefusesWhatItCannotRead
//
//	tests: NewShoreSurface
//	behaviour: a calm or invalid sea, and a nil or unconstructed shore, are each refused
//	anti-test of: TestShoreSurfaceSamplesExistingShoreModel
//	added: 2026-12-10
func TestShoreSurfaceRefusesWhatItCannotRead(t *testing.T) {
	built := &Shore{extent: 1, step: 1, across: 2, height: []float64{-1, -1, -1, -1}}
	windy := Sea{Wind: 6, Fetch: 5000, Depth: 10}
	for name, row := range map[string]struct {
		shore *Shore
		sea   Sea
	}{
		"calm":              {built, Sea{}},
		"wind not a number": {built, Sea{Wind: math.NaN(), Fetch: 1}},
		"negative depth":    {built, Sea{Wind: 1, Fetch: 1, Depth: -1}},
		"no shore":          {nil, windy},
		"empty shore":       {&Shore{}, windy},
	} {
		if _, err := NewShoreSurface(row.shore, row.sea, 0, 1); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
