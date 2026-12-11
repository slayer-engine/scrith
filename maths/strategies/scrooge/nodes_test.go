package scrooge_test

import (
	"iter"
	"math"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge"
	"github.com/slayer-engine/scrith/maths/strategies/scrooge/mocks"
)

// shape is the numbers behind a made-up node: a cube that gives fan
// smaller cubes along its x, each a fan-th of its side and of its light,
// for depth layers. Its flags make it break the contract one way each, for
// the checker's anti-tests.
type shape struct {
	node         *mocks.MockNode
	box          maths.Box
	light        maths.Light
	fan, depth   int
	worth, under float64
	stray        bool // its children stand outside it
	dim          bool // its children lose half its light
	eager        bool // it gives children finer than asked
	hollow       bool // it says it has detail and gives none
}

// world is the made-up nodes of one test, the mock controller that checks
// them and a count of the nodes made.
type world struct {
	ctrl   *gomock.Controller
	shapes map[scrooge.Node]*shape
	made   int
}

// newWorld is an empty world whose mocks are checked when the test ends.
func newWorld(t *testing.T) *world {
	t.Helper()
	return &world{ctrl: gomock.NewController(t),
		shapes: map[scrooge.Node]*shape{}}
}

// cube is the box of a cube so long a side from a corner.
func cube(low maths.Vec, side float64) maths.Box {
	return maths.Box{Min: low, Max: low.Add(maths.V(side, side, side))}
}

// add makes the mock node that answers from a shape's numbers.
func (w *world) add(one *shape) *shape {
	one.node = mocks.NewMockNode(w.ctrl)
	w.shapes[one.node] = one
	one.node.EXPECT().Aggregate().DoAndReturn(one.aggregate).AnyTimes()
	one.node.EXPECT().Coverage(gomock.Any()).Return(1.0).AnyTimes()
	one.node.EXPECT().Detail(gomock.Any()).DoAndReturn(
		func(at scrooge.Footprint) iter.Seq[scrooge.Node] {
			return w.detail(one, at)
		}).AnyTimes()
	return one
}

// aggregate is what the shape comes to: its box and light, and a grain
// that is its own size over its fan while it has layers under it.
func (one *shape) aggregate() scrooge.Aggregate {
	made := scrooge.Aggregate{Box: one.box, Emission: one.light}
	if one.depth > 0 {
		made.Grain = made.Size() / float64(one.fan)
	}
	return made
}

// side is how long a side of the shape's cube is.
func (one *shape) side() float64 { return one.box.Max.X - one.box.Min.X }

// top is a cube at the origin with four children to a layer, depth
// layers deep, worth so much itself and each layer under it worth under.
func (w *world) top(side float64, depth int, worth, under float64) *shape {
	return w.add(&shape{box: cube(maths.Vec{}, side), light: maths.Grey(64),
		fan: 4, depth: depth, worth: worth, under: under})
}

// chain is a node whose one child is the same cube a layer finer, depth
// layers down, standing at x metres along.
func (w *world) chain(x float64, depth int) *shape {
	return w.add(&shape{box: cube(maths.V(x, 0, 0), 8),
		light: maths.Grey(1), fan: 1, depth: depth})
}

// detail is the shape's children for a footprint, each made as it is
// taken and counted; none where the shape is hollow, has no layer left,
// or its children would be finer than asked and it is not eager.
func (w *world) detail(one *shape, at scrooge.Footprint) iter.Seq[scrooge.Node] {
	return func(yield func(scrooge.Node) bool) {
		if one.depth == 0 || one.hollow {
			return
		}
		side := one.side() / float64(one.fan)
		finer := side*math.Sqrt(3) < at.WidthAt(at.Nearest(one.box))
		if finer && !one.eager {
			return
		}
		share := 1 / float64(one.fan)
		if one.dim {
			share /= 2
		}
		for i := range one.fan {
			low := one.box.Min.Add(maths.V(float64(i)*side, 0, 0))
			if one.stray {
				low = low.Add(maths.V(0, 2*one.side(), 0))
			}
			child := w.add(&shape{box: cube(low, side),
				light: one.light.Scale(share), fan: one.fan,
				depth: one.depth - 1, worth: one.under, under: one.under,
				eager: one.eager})
			w.made++
			if !yield(child.node) {
				return
			}
		}
	}
}

// flat is an asker with a footprint of one width everywhere, which takes
// each shape's own worth.
func (w *world) flat(width float64) *mocks.MockAsker {
	asker := mocks.NewMockAsker(w.ctrl)
	asker.EXPECT().Footprint(gomock.Any()).Return(
		scrooge.Footprint{Width: width}).AnyTimes()
	asker.EXPECT().Worth(gomock.Any()).DoAndReturn(
		func(node scrooge.Node) float64 { return w.shapes[node].worth }).
		AnyTimes()
	return asker
}

// tabled is an asker of a width of 0.1 m, too fine to stop any chain,
// which says each shape's worth from a table of its depth and where it
// stands along x, and nought where the table is silent.
func (w *world) tabled(table map[[2]int]float64) *mocks.MockAsker {
	asker := mocks.NewMockAsker(w.ctrl)
	asker.EXPECT().Footprint(gomock.Any()).Return(
		scrooge.Footprint{Width: 0.1}).AnyTimes()
	asker.EXPECT().Worth(gomock.Any()).DoAndReturn(
		func(node scrooge.Node) float64 {
			one := w.shapes[node]
			return table[[2]int{one.depth, int(one.box.Min.X)}]
		}).AnyTimes()
	return asker
}

// depths counts the cut's leaves by how many layers each has under it.
func (w *world) depths(cut *scrooge.Cut) map[int]int {
	standing := map[int]int{}
	for _, leaf := range cut.Leaves() {
		standing[w.shapes[leaf].depth]++
	}
	return standing
}
