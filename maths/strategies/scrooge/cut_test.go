package scrooge_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

// TestACutOpensNothingFinerThanItsFootprint
//
//	tests: Cut.Refine
//	behaviour: a cube 64 m a side asked at 5 m is opened twice, to sixteen cubes 4 m a side, and no finer
//	added: 2026-11-21
//
// Their own layer, 1 m a side, is never made.
func TestACutOpensNothingFinerThanItsFootprint(t *testing.T) {
	world := newWorld(t)
	cut, err := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{})
	if err != nil {
		t.Fatal(err)
	}
	spent := cut.Refine()
	if got := len(cut.Leaves()); got != 16 {
		t.Errorf("%d leaves, want 16", got)
	}
	if world.made != 20 || spent.Opened != 5 || spent.Short {
		t.Errorf("made %d nodes in %d opens (short %v), want 20 in 5",
			world.made, spent.Opened, spent.Short)
	}
}

// TestACutAskedCoarselyOpensNothing
//
//	tests: Cut.Refine
//	behaviour: at a footprint wider than the cube it stays one node and makes nothing
//	anti-test of: TestACutOpensNothingFinerThanItsFootprint
//	added: 2026-11-21
func TestACutAskedCoarselyOpensNothing(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(200), scrooge.Budget{})
	cut.Refine()
	if len(cut.Leaves()) != 1 || world.made != 0 {
		t.Errorf("%d leaves and %d made, want 1 and none",
			len(cut.Leaves()), world.made)
	}
}

// TestANodeWorthNothingIsNeverOpened
//
//	tests: Cut.Refine
//	behaviour: a node the picture cannot show, as one behind closed pixels, is never asked for detail
//	added: 2026-11-21
func TestANodeWorthNothingIsNeverOpened(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 0, 1).node},
		world.flat(5), scrooge.Budget{})
	if spent := cut.Refine(); spent.Opened != 0 || world.made != 0 {
		t.Errorf("opened %d and made %d, want none", spent.Opened, world.made)
	}
}

// TestANodeWorthSomethingIsOpened
//
//	tests: Cut.Refine
//	behaviour: the same cube worth something to the picture is opened and its children made
//	anti-test of: TestANodeWorthNothingIsNeverOpened
//	added: 2026-12-10
func TestANodeWorthSomethingIsOpened(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{})
	if spent := cut.Refine(); spent.Opened == 0 || world.made == 0 {
		t.Errorf("opened %d and made %d, want some", spent.Opened, world.made)
	}
}

// TestACutStaysInsideItsBudget
//
//	tests: Cut.Refine
//	behaviour: where every node matters the same, a cut of at most ten nodes stops short with seven leaves
//	added: 2026-11-21
//
// Of the seven leaves, three are unopened and one is opened to four.
func TestACutStaysInsideItsBudget(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{Nodes: 10})
	spent := cut.Refine()
	if !spent.Short || spent.Held > 10 {
		t.Errorf("held %d (short %v), want at most 10 and short",
			spent.Held, spent.Short)
	}
	if got := len(cut.Leaves()); got != 7 {
		t.Errorf("%d leaves, want 7: three cubes unopened and one "+
			"opened to four", got)
	}
}

// TestACutWithNoBudgetHoldsTheWholeTree
//
//	tests: Cut.Refine
//	behaviour: the same cube with no node limit is held whole, twenty-one nodes, and does not stop short
//	anti-test of: TestACutStaysInsideItsBudget
//	added: 2026-12-10
func TestACutWithNoBudgetHoldsTheWholeTree(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{})
	if spent := cut.Refine(); spent.Short || spent.Held != 21 {
		t.Errorf("held %d (short %v), want 21 and not short",
			spent.Held, spent.Short)
	}
}

// worthierAndLesser is two cubes, the lesser opened first and the greater
// worth more under it, for a cut held to so many nodes.
func worthierAndLesser(world *world, limit int) (*scrooge.Cut, *shape) {
	lesser := world.top(64, 1, 8.5, 1)
	greater := world.top(64, 2, 8, 9)
	greater.box = cube(maths.V(100, 0, 0), 64)
	cut, _ := scrooge.NewCut([]scrooge.Node{lesser.node, greater.node},
		world.flat(5), scrooge.Budget{Nodes: limit})
	return cut, lesser
}

// TestAWorthierNodeDisplacesALesser
//
//	tests: Cut.Refine
//	behaviour: under a budget a lesser opened cube is closed when a worthier one's children are opened
//	added: 2026-11-21
//
// The lesser cube stands as a leaf again.
func TestAWorthierNodeDisplacesALesser(t *testing.T) {
	world := newWorld(t)
	cut, lesser := worthierAndLesser(world, 16)
	spent := cut.Refine()
	if spent.Held > 16 || spent.Forgotten == 0 {
		t.Errorf("held %d, forgot %d", spent.Held, spent.Forgotten)
	}
	found := false
	for _, leaf := range cut.Leaves() {
		found = found || leaf == scrooge.Node(lesser.node)
	}
	if !found {
		t.Error("the lesser cube is not a leaf again")
	}
}

// TestAWorthierNodeWithRoomDisplacesNothing
//
//	tests: Cut.Refine
//	behaviour: the same two cubes held to a hundred nodes forget nothing, and the lesser stays opened
//	anti-test of: TestAWorthierNodeDisplacesALesser
//	added: 2026-12-10
func TestAWorthierNodeWithRoomDisplacesNothing(t *testing.T) {
	world := newWorld(t)
	cut, lesser := worthierAndLesser(world, 100)
	spent := cut.Refine()
	if spent.Forgotten != 0 {
		t.Errorf("forgot %d, want none", spent.Forgotten)
	}
	for _, leaf := range cut.Leaves() {
		if leaf == scrooge.Node(lesser.node) {
			t.Error("the lesser cube was forgotten with room to spare")
		}
	}
}

// TestAnOpenLimitStopsARefining
//
//	tests: Cut.Refine
//	behaviour: a refining opens no more nodes than its budget allows, and says it stopped short
//	added: 2026-11-21
func TestAnOpenLimitStopsARefining(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{Opens: 2})
	if spent := cut.Refine(); spent.Opened != 2 || !spent.Short {
		t.Errorf("opened %d (short %v), want 2 and short", spent.Opened,
			spent.Short)
	}
}

// TestAnOpenLimitOfWhatIsNeededStopsNothing
//
//	tests: Cut.Refine
//	behaviour: a limit of exactly the five opens the cube needs opens all five and does not say it stopped short
//	anti-test of: TestAnOpenLimitStopsARefining
//	added: 2026-12-10
func TestAnOpenLimitOfWhatIsNeededStopsNothing(t *testing.T) {
	world := newWorld(t)
	cut, _ := scrooge.NewCut([]scrooge.Node{world.top(64, 3, 1, 1).node},
		world.flat(5), scrooge.Budget{Opens: 5})
	if spent := cut.Refine(); spent.Opened != 5 || spent.Short {
		t.Errorf("opened %d (short %v), want 5 and not short", spent.Opened,
			spent.Short)
	}
}

// TestACutIsRefinedForSomebody
//
//	tests: NewCut
//	behaviour: a cut made for no asker is refused with ErrNoAsker
//	added: 2026-11-21
func TestACutIsRefinedForSomebody(t *testing.T) {
	if _, err := scrooge.NewCut(nil, nil, scrooge.Budget{}); err !=
		scrooge.ErrNoAsker {
		t.Errorf("got %v, want ErrNoAsker", err)
	}
}

// TestACutForAnAskerIsMade
//
//	tests: NewCut
//	behaviour: a cut made for an asker is made, and of no nodes it has no leaves
//	anti-test of: TestACutIsRefinedForSomebody
//	added: 2026-12-10
func TestACutForAnAskerIsMade(t *testing.T) {
	cut, err := scrooge.NewCut(nil, newWorld(t).flat(5), scrooge.Budget{})
	if err != nil || len(cut.Leaves()) != 0 {
		t.Errorf("got %v with %d leaves, want a cut with none", err,
			len(cut.Leaves()))
	}
}

// TestFrugalPassesAnHonestNode
//
//	tests: Frugal
//	behaviour: the checker finds nothing wrong with a node that keeps the contract, fine or coarse
//	added: 2026-11-21
//
// It is run at a fine footprint and a coarse one.
func TestFrugalPassesAnHonestNode(t *testing.T) {
	world := newWorld(t)
	for _, width := range []float64{5, 200} {
		if err := scrooge.Frugal(world.top(64, 3, 1, 1).node,
			scrooge.Footprint{Width: width}, 1e-9); err != nil {
			t.Errorf("at %g m: %v", width, err)
		}
	}
}

// TestFrugalCatchesEachBreach
//
//	tests: Frugal
//	behaviour: a node whose children stand outside it, lose its light, or give layers finer than asked is caught
//	anti-test of: TestFrugalPassesAnHonestNode
//	added: 2026-11-21
//
// Each of the three breaches is caught on its own.
func TestFrugalCatchesEachBreach(t *testing.T) {
	world := newWorld(t)
	stray, dim, eager := world.top(64, 3, 1, 1), world.top(64, 3, 1, 1),
		world.top(64, 3, 1, 1)
	stray.stray, dim.dim, eager.eager = true, true, true
	for name, one := range map[string]struct {
		node  *shape
		width float64
	}{"stray": {stray, 5}, "dim": {dim, 5}, "eager": {eager, 200}} {
		if scrooge.Frugal(one.node.node,
			scrooge.Footprint{Width: one.width}, 1e-9) == nil {
			t.Errorf("a %s node passed", name)
		}
	}
}

// TestAFootprintWidensWithDistance
//
//	tests: Footprint.WidthAt, Footprint.Nearest
//	behaviour: a cone's width is its start's plus its spread a metre, and a box it starts inside is nought away
//	added: 2026-11-21
//
// The nearest distance to a box the cone starts inside is nought.
func TestAFootprintWidensWithDistance(t *testing.T) {
	cone := scrooge.Footprint{From: maths.V(-10, 5, 5), Width: 1, Spread: 0.5}
	if got := cone.WidthAt(10); got != 6 {
		t.Errorf("width %g at 10 m, want 6", got)
	}
	box := cube(maths.Vec{}, 10)
	if got := cone.Nearest(box); got != 10 {
		t.Errorf("nearest %g, want 10", got)
	}
	cone.From = maths.V(5, 5, 5)
	if got := cone.Nearest(box); got != 0 {
		t.Errorf("nearest %g from inside, want 0", got)
	}
}

// TestAFootprintDoesNotNarrowBehindItsStart
//
//	tests: Footprint.WidthAt
//	behaviour: a distance behind where the cone starts gives its starting width, never a narrower one
//	anti-test of: TestAFootprintWidensWithDistance
//	added: 2026-12-10
func TestAFootprintDoesNotNarrowBehindItsStart(t *testing.T) {
	cone := scrooge.Footprint{Width: 1, Spread: 0.5}
	if got := cone.WidthAt(-10); got != 1 {
		t.Errorf("width %g behind the start, want 1", got)
	}
}
