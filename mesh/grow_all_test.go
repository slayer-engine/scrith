package mesh

import (
	"errors"
	"strings"
	"testing"
)

// TestGrowAllOrdersMeshesByFaceCountAndGrowsEachTree
//
//	tests: GrowAll
//	behaviour: meshes come back with the most faces first and each has a tree grown
//	added: 2026-12-10
func TestGrowAllOrdersMeshesByFaceCountAndGrowsEachTree(t *testing.T) {
	small, large := tetrahedron(t), cube(t)
	meshes := []*Mesh{small, large}
	GrowAll(meshes, 2)
	if meshes[0] != large || meshes[1] != small {
		t.Fatal("the meshes were not put the larger first")
	}
	for _, each := range meshes {
		each.treeMu.RLock()
		grown := each.tree.nodes != nil
		each.treeMu.RUnlock()
		if !grown {
			t.Error("a mesh was left without a tree")
		}
	}
}

// TestGrowAllWithNoWorkersGrowsNothing
//
//	tests: GrowAll
//	behaviour: no workers grow no trees, and no meshes are no work
//	anti-test of: TestGrowAllOrdersMeshesByFaceCountAndGrowsEachTree
//	added: 2026-12-10
func TestGrowAllWithNoWorkersGrowsNothing(t *testing.T) {
	made := cube(t)
	GrowAll([]*Mesh{made}, 0)
	GrowAll(nil, 4)
	made.treeMu.RLock()
	grown := made.tree.nodes != nil
	made.treeMu.RUnlock()
	if grown {
		t.Error("a tree was grown by no worker")
	}
}

// TestAKeptTallySaysWhatTheShelfDid
//
//	tests: KeptTally.Used, KeptTally.String
//	behaviour: a tally is used once it counts anything, and says its first failure
//	added: 2026-12-10
func TestAKeptTallySaysWhatTheShelfDid(t *testing.T) {
	tally := KeptTally{Kept: 1, Grown: 2, Failed: 3, First: errors.New("no room")}
	if !tally.Used() {
		t.Error("a tally of work is not used")
	}
	said := tally.String()
	if !strings.Contains(said, "1 from the cache") || !strings.Contains(said, "the first because: no room") {
		t.Errorf("the tally says %q", said)
	}
}

// TestAnIdleKeptTallyIsNotUsedAndNothingIsKeptWithKeepingOff
//
//	tests: KeptTally.Used, KeptTally.String, TreesKept
//	behaviour: an empty tally is unused and names no failure, and with keeping off nothing is kept
//	anti-test of: TestAKeptTallySaysWhatTheShelfDid
//	added: 2026-12-10
func TestAnIdleKeptTallyIsNotUsedAndNothingIsKeptWithKeepingOff(t *testing.T) {
	if (KeptTally{}).Used() || strings.Contains((KeptTally{}).String(), "because") {
		t.Error("an empty tally says it did something")
	}
	KeepTreesOn(nil)
	if TreesKept() != (KeptTally{}) {
		t.Error("something was kept with keeping off")
	}
}
