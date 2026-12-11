package extant

import "testing"

// TestZeroKind
//
//	tests: Kind
//	behaviour: a Kind nobody set is Ray3D
//	added: 2026-12-06
func TestZeroKind(t *testing.T) {
	var kind Kind
	if kind != Ray3D {
		t.Fatalf("zero Kind = %d, want Ray3D (%d)", kind, Ray3D)
	}
}

// TestNoKindIsBothAWorldAndAView
//
//	tests: Kind.World, Kind.View
//	behaviour: across every kind there is, none is a world and a view both
//	anti-test of: TestClassification
//	added: 2026-12-10
func TestNoKindIsBothAWorldAndAView(t *testing.T) {
	for kind := Kind(0); ; kind++ {
		if kind.World() && kind.View() {
			t.Errorf("kind %d is a world and a view", kind)
		}
		if kind == 255 {
			return
		}
	}
}

// TestAnotherKindIsNotTheZeroKind
//
//	tests: Kind
//	behaviour: Voxel and Sextants are not the kind nobody set
//	anti-test of: TestZeroKind
//	added: 2026-12-10
func TestAnotherKindIsNotTheZeroKind(t *testing.T) {
	for _, kind := range []Kind{Voxel, Sextants} {
		if kind == Kind(0) {
			t.Errorf("kind %d is the zero kind", kind)
		}
	}
}

// TestClassification
//
//	tests: Kind.World, Kind.View
//	behaviour: Ray3D and Voxel are worlds, Sextants is a view, and a kind past them is neither
//	added: 2026-12-06
func TestClassification(t *testing.T) {
	for _, tc := range []struct {
		kind  Kind
		world bool
		view  bool
	}{
		{Ray3D, true, false},
		{Voxel, true, false},
		{Sextants, false, true},
		{3, false, false},
		{255, false, false},
	} {
		if world, view := tc.kind.World(), tc.kind.View(); world != tc.world || view != tc.view {
			t.Errorf("kind %d: (World, View) = (%t, %t), want (%t, %t)", tc.kind, world, view, tc.world, tc.view)
		}
	}
}
