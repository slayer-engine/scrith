package strew

import (
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/strew/mocks"
	"github.com/slayer-engine/scrith/maths"
)

// aStone is a stone placed at the origin, of a colour, unrotated.
func aStone(colour int) placed {
	return placed{space: maths.Subspace{Scale: 1,
		Orientation: maths.Identity}, colour: colour}
}

// TestGroupedLeavesAColourWithNoStoneWithoutAGroup
//
//	tests: Laid.grouped
//	behaviour: a colour no stone wears has no group; a worn one has
//	added: 2026-12-10
func TestGroupedLeavesAColourWithNoStoneWithoutAGroup(t *testing.T) {
	laid := Laid{placed: []placed{aStone(0)}}
	groups, err := laid.grouped(stoneShapes(t), 2)
	if err != nil {
		t.Fatal(err)
	}
	if groups[0] == nil || groups[1] != nil {
		t.Errorf("groups are %v, want one for colour 0 and none for 1",
			groups)
	}
}

// TestGroupedRefusesAStoneThatCannotBePlaced
//
//	tests: Laid.grouped
//	behaviour: a stone with no scale is refused, not grouped
//	anti-test of: TestGroupedLeavesAColourWithNoStoneWithoutAGroup
//	added: 2026-12-10
func TestGroupedRefusesAStoneThatCannotBePlaced(t *testing.T) {
	spoiled := aStone(0)
	spoiled.space.Scale = math.NaN()
	laid := Laid{placed: []placed{spoiled}}
	if _, err := laid.grouped(stoneShapes(t), 1); err == nil {
		t.Error("a stone with no scale was grouped")
	}
}

// TestAWallOverNoGroundLaysNothing
//
//	tests: Lay
//	behaviour: a wall over ground that is nowhere under it lays no stone
//	added: 2026-12-10
func TestAWallOverNoGroundLaysNothing(t *testing.T) {
	made := testStrew()
	made.Density = 1
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {4, 0}}, Height: 0.6,
		Stone: 0.4}}
	empty := mocks.NewMockGround(gomock.NewController(t))
	empty.EXPECT().Seen(gomock.Any(), gomock.Any()).Return(true).AnyTimes()
	empty.EXPECT().Under(gomock.Any(), gomock.Any()).Return(maths.Vec{},
		maths.Vec{}, false).AnyTimes()
	laid, err := Lay(made, stoneShapes(t), empty, maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatal(err)
	}
	if laid.Walled() != 0 {
		t.Errorf("a wall over no ground laid %d stones", laid.Walled())
	}
}

// TestAWallOverAPlaneLaysItsStones
//
//	tests: Lay
//	behaviour: the same wall over a plane lays stones
//	anti-test of: TestAWallOverNoGroundLaysNothing
//	added: 2026-12-10
func TestAWallOverAPlaneLaysItsStones(t *testing.T) {
	made := testStrew()
	made.Density = 1
	made.Walls = []Wall{{Line: [][2]float64{{0, 0}, {4, 0}}, Height: 0.6,
		Stone: 0.4}}
	laid, err := Lay(made, stoneShapes(t), plane(t, 0),
		maths.V(0, eyeHeight, 0))
	if err != nil {
		t.Fatal(err)
	}
	if laid.Walled() == 0 {
		t.Error("a wall over a plane laid no stone")
	}
}
