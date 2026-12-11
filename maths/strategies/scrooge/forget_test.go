package scrooge_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
)

// forgettingTable is the worths of two chains, one at x of 0 and one at
// 100, so that the second chain's child is worth more than the first
// chain's second node, and the cut, held to five nodes, must forget.
var forgettingTable = map[[2]int]float64{
	{3, 0}: 6, {2, 0}: 5, {1, 0}: 1.5,
	{2, 100}: 2, {1, 100}: 9,
}

// TestACutForgetsTheLesserOpenedNodeAndSettlesItsParent
//
//	tests: Cut.Refine
//	behaviour: a worthier node opened over budget makes the cut forget a lesser one, which stands as a leaf
//	added: 2026-12-10
//
// The lesser node lets go the child it had queued.
func TestACutForgetsTheLesserOpenedNodeAndSettlesItsParent(t *testing.T) {
	world := newWorld(t)
	tops := []scrooge.Node{world.chain(0, 3).node, world.chain(100, 2).node}
	cut, err := scrooge.NewCut(tops, world.tabled(forgettingTable),
		scrooge.Budget{Nodes: 5})
	if err != nil {
		t.Fatal(err)
	}
	spent := cut.Refine()
	if spent.Forgotten != 1 || spent.Opened != 4 || spent.Held != 5 {
		t.Errorf("opened %d, forgot %d, held %d; want 4, 1 and 5",
			spent.Opened, spent.Forgotten, spent.Held)
	}
	standing := world.depths(cut)
	if standing[2] != 1 || standing[0] != 1 || len(standing) != 2 {
		t.Errorf("leaves by depth %v; want the forgotten node, depth 2, and "+
			"the finest of the second chain, depth 0", standing)
	}
}

// TestACutWithRoomForgetsNothing
//
//	tests: Cut.Refine
//	behaviour: the same two chains with no budget are opened to their finest and nothing is forgotten
//	anti-test of: TestACutForgetsTheLesserOpenedNodeAndSettlesItsParent
//	added: 2026-12-10
func TestACutWithRoomForgetsNothing(t *testing.T) {
	world := newWorld(t)
	tops := []scrooge.Node{world.chain(0, 3).node, world.chain(100, 2).node}
	cut, err := scrooge.NewCut(tops, world.tabled(forgettingTable),
		scrooge.Budget{})
	if err != nil {
		t.Fatal(err)
	}
	spent := cut.Refine()
	standing := world.depths(cut)
	if spent.Forgotten != 0 || spent.Opened != 5 || standing[0] != 2 ||
		len(standing) != 1 {
		t.Errorf("opened %d, forgot %d, leaves by depth %v; want 5, 0 and two "+
			"finest leaves", spent.Opened, spent.Forgotten, standing)
	}
}

// TestANodeThatGivesNoDetailStandsAsItself
//
//	tests: Cut.Refine
//	behaviour: a node the resolver opens but whose detail is empty stays a leaf, not opened
//	added: 2026-12-10
func TestANodeThatGivesNoDetailStandsAsItself(t *testing.T) {
	world := newWorld(t)
	empty := world.chain(0, 2)
	empty.hollow = true
	cut, err := scrooge.NewCut([]scrooge.Node{empty.node},
		world.tabled(map[[2]int]float64{{2, 0}: 1}), scrooge.Budget{})
	if err != nil {
		t.Fatal(err)
	}
	spent := cut.Refine()
	leaves := cut.Leaves()
	if spent.Opened != 1 || len(leaves) != 1 ||
		leaves[0] != scrooge.Node(empty.node) || spent.Held != 1 {
		t.Errorf("opened %d, held %d, %d leaves; want the one node as it was",
			spent.Opened, spent.Held, len(leaves))
	}
}

// TestANodeThatGivesDetailIsReplacedByIt
//
//	tests: Cut.Refine
//	behaviour: the same node with detail to give is opened and its child stands in its place
//	anti-test of: TestANodeThatGivesNoDetailStandsAsItself
//	added: 2026-12-10
func TestANodeThatGivesDetailIsReplacedByIt(t *testing.T) {
	world := newWorld(t)
	whole := world.chain(0, 1)
	cut, err := scrooge.NewCut([]scrooge.Node{whole.node},
		world.tabled(map[[2]int]float64{{1, 0}: 1}), scrooge.Budget{})
	if err != nil {
		t.Fatal(err)
	}
	cut.Refine()
	leaves := cut.Leaves()
	if len(leaves) != 1 || leaves[0] == scrooge.Node(whole.node) ||
		world.made != 1 {
		t.Errorf("%d leaves, %d made; want the node's one child",
			len(leaves), world.made)
	}
}
