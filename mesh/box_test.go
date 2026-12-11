package mesh

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// The csv files of this file's fixtures, each row named in its first
// column.
const (
	boxSpansFile    = "testdata/box-spans.csv"
	boxPointsFile   = "testdata/box-points.csv"
	boxFlatFile     = "testdata/box-flat-areas.csv"
	boxBinsFile     = "testdata/box-bins.csv"
	boxNearerFile   = "testdata/box-nearer.csv"
	boxRaysFile     = "testdata/box-rays.csv"
	boxDescentsFile = "testdata/box-descents.csv"
	boxEntersFile   = "testdata/box-enters.csv"
	boxSightsFile   = "testdata/box-sights.csv"
)

// boxSlackName is the box whose low end on x is the slack past a far side.
const boxSlackName = "slack-edge"

// boxSlackRowName is the row of the enters file whose way in is at the
// slack.
const boxSlackRowName = "at the slack"

// boxLoosenedWord is what the enter column of a row says when the way in
// is as far as the slack allows.
const boxLoosenedWord = "loosened"

// The places of a stack, from its bottom.
const (
	boxStackBottom = nought // defined: the first place of a stack
	boxStackSecond = unity  // defined: the place above the bottom
	boxStackThird  = pair   // defined: the place above the second
)

const (
	// boxHalf is half of one.
	boxHalf = 0.5 // defined: half is one over two
	// boxLastPlace is the step from one to the next float64 above it.
	boxLastPlace = 0x1p-52 // defined by float64: its fraction is 52 bits
)

// boxRowNamed is the row of a csv file with the given name. A name that
// no row has stops the test.
func boxRowNamed(test testing.TB, file, name string) map[string]string {
	test.Helper()
	for _, row := range read(test, file) {
		if row["name"] == name {
			return row
		}
	}
	test.Fatalf("%s: no row named %q", file, name)
	return nil
}

// boxPartsIn is the three parts of a point, read from the columns of a
// row that are named for the prefix and then x, y and z.
func boxPartsIn(test testing.TB, row map[string]string,
	prefix string) [axes]float64 {
	test.Helper()
	along := float(test, row, prefix+"x")
	up := float(test, row, prefix+"y")
	deep := float(test, row, prefix+"z")
	return partsOf(along, up, deep)
}

// boxVectorOf is a point's three parts as a vector.
func boxVectorOf(point [axes]float64) maths.Vec {
	return maths.V(point[alongX], point[alongY], point[alongZ])
}

// boxPointNamed is a point of the points file, by name.
func boxPointNamed(test testing.TB, name string) [axes]float64 {
	test.Helper()
	return boxPartsIn(test, boxRowNamed(test, boxPointsFile, name), "")
}

// boxSpanNamed is a box of the spans file, by name.
func boxSpanNamed(test testing.TB, name string) span {
	test.Helper()
	row := boxRowNamed(test, boxSpansFile, name)
	return span{
		low:  boxPartsIn(test, row, "low"),
		high: boxPartsIn(test, row, "high"),
	}
}

// boxNodeNamed is a node whose bounds are those of a box of the spans
// file, by name.
func boxNodeNamed(test testing.TB, name string) node {
	test.Helper()
	box := boxSpanNamed(test, name)
	return node{bounds: [boundEnds][axes]float64{low: box.low, high: box.high}}
}

// boxNodeAt is the node of a box of the spans file, by name, to be
// entered. The box named for the slack has the slack for its low end
// on x.
func boxNodeAt(test testing.TB, name string) *node {
	test.Helper()
	at := boxNodeNamed(test, name)
	if name == boxSlackName {
		at.bounds[low][alongX] = loosened
	}
	return &at
}

// boxRayIn is the ray of a row, from its at and dir columns.
func boxRayIn(test testing.TB, row map[string]string) maths.Ray {
	test.Helper()
	at := boxPartsIn(test, row, "at")
	dir := boxPartsIn(test, row, "dir")
	return maths.NewRay(boxVectorOf(at), boxVectorOf(dir))
}

// boxSightIn is the sight a row says a ray is made ready as.
func boxSightIn(test testing.TB, row map[string]string) sight {
	test.Helper()
	return sight{
		from:    boxPartsIn(test, row, "at"),
		inverse: boxPartsIn(test, row, "inverse"),
		entry: [axes]int{whole(test, row, "entryx"),
			whole(test, row, "entryy"), whole(test, row, "entryz")},
		kx:     whole(test, row, "kx"),
		ky:     whole(test, row, "ky"),
		kz:     whole(test, row, "kz"),
		shearX: float(test, row, "shearx"),
		shearY: float(test, row, "sheary"),
		shearZ: float(test, row, "shearz"),
	}
}

// boxEnterIn is the distance a row says a sight enters a box at.
func boxEnterIn(test testing.TB, row map[string]string) float64 {
	test.Helper()
	if row["enter"] == boxLoosenedWord {
		return loosened
	}
	return float(test, row, "enter")
}

// boxTopNodes is the nodes a row says are on top of a stack, from the
// top down, as whole numbers with spaces between.
func boxTopNodes(test testing.TB, text string) []int {
	test.Helper()
	var nodes []int
	for _, word := range strings.Fields(text) {
		number, err := strconv.Atoi(word)
		if err != nil {
			test.Fatal(err)
		}
		nodes = append(nodes, number)
	}
	return nodes
}

// this file's name sorts before any that builds a mesh. game mutants
// runs the suite failfast, in file order, so a change that makes a
// cut, a root or a walk never end is killed here, by name, before a
// mesh's build hangs. renamed to sort later, those changes time out.

// TestAnEmptySpanTakesWhatIsJoinedToIt
//
//	tests: emptySpan, span.with, span.joined
//	behaviour: an empty box joined to a point is the box of that point alone, and to a box is that box
//	added: 2026-11-01
func TestAnEmptySpanTakesWhatIsJoinedToIt(t *testing.T) {
	empty := emptySpan()
	for axis := range axes {
		if !math.IsInf(empty.low[axis], plusInfinity) ||
			!math.IsInf(empty.high[axis], -plusInfinity) {
			t.Errorf("axis %d runs %v to %v", axis, empty.low[axis],
				empty.high[axis])
		}
	}
	point := boxPointNamed(t, "join-point")
	if got := empty.with(point); got.low != point || got.high != point {
		t.Errorf("a point alone is %v", got)
	}
	box := boxSpanNamed(t, "join-box")
	if got := empty.joined(box); got != box {
		t.Errorf("joined to nothing it is %v", got)
	}
	if got := box.joined(empty); got != box {
		t.Errorf("nothing joined to it makes %v", got)
	}
}

// TestJoinedSpansTakeTheirExtremesByAxis
//
//	tests: span.joined, span.with
//	behaviour: two boxes joined are the box round both: the lows' least and the highs' greatest per axis
//	anti-test of: TestAnEmptySpanTakesWhatIsJoinedToIt
//	added: 2026-11-01
func TestJoinedSpansTakeTheirExtremesByAxis(t *testing.T) {
	one := boxSpanNamed(t, "join-one")
	other := boxSpanNamed(t, "join-other")
	want := boxSpanNamed(t, "join-want")
	if got := one.joined(other); got != want {
		t.Errorf("joined they are %v, not %v", got, want)
	}
	grown := boxSpanNamed(t, "join-grown-want")
	if got := one.with(boxPointNamed(t, "grown-point")); got != grown {
		t.Errorf("grown to a point it is %v", got)
	}
}

// TestASpansMiddleIsHalfwayOnEachAxis
//
//	tests: span.middle
//	behaviour: the middle is halfway between low and high on each axis
//	added: 2026-11-01
func TestASpansMiddleIsHalfwayOnEachAxis(t *testing.T) {
	box := boxSpanNamed(t, "middle-box")
	if got := box.middle(); got != boxPointNamed(t, "middle-want") {
		t.Errorf("the middle is %v", got)
	}
}

// TestASpansAreaIsHalfItsSurface
//
//	tests: span.area
//	behaviour: the area is half the surface: wide by tall, tall by deep and deep by wide, added
//	added: 2026-11-01
func TestASpansAreaIsHalfItsSurface(t *testing.T) {
	box := boxSpanNamed(t, "area-box")
	wide := picked(t, "box-area-wide")
	tall := picked(t, "box-area-tall")
	deep := picked(t, "box-area-deep")
	want := wide*tall + tall*deep + deep*wide
	if got := box.area(); got != want {
		t.Errorf("the area is %v, not %v", got, want)
	}
	for axis := range axes {
		boxCheckFlatArea(t, axis)
		boxCheckThinArea(t, axis)
	}
}

// boxCheckFlatArea checks that a box flat on one axis has the area of
// its face.
func boxCheckFlatArea(test testing.TB, axis int) {
	test.Helper()
	flat := boxSpanNamed(test, "flat-base")
	flat.high[axis] = unity
	want := float(test, read(test, boxFlatFile)[axis], "area")
	if got := flat.area(); got != want {
		test.Errorf("flat on %d: %v, not %v", axis, got, want)
	}
}

// boxCheckThinArea checks that a box half a unit thin on one axis has
// an area.
func boxCheckThinArea(test testing.TB, axis int) {
	test.Helper()
	thin := boxSpanNamed(test, "origin-base")
	thin.high[axis] = boxHalf
	if got := thin.area(); got == nought {
		test.Errorf("half a unit thin on %d has no area", axis)
	}
}

// boxCheckInsideOutArea checks that a box with its high below its low on
// one axis has no area.
func boxCheckInsideOutArea(test testing.TB, axis int) {
	test.Helper()
	inside := boxSpanNamed(test, "origin-base")
	inside.high[axis] = -unity
	if got := inside.area(); got != nought {
		test.Errorf("inside out on %d: %v", axis, got)
	}
}

// TestAnInsideOutSpanHasNoArea
//
//	tests: span.area
//	behaviour: a box with a high below its low on any axis, or none at all, has no area
//	anti-test of: TestASpansAreaIsHalfItsSurface
//	added: 2026-11-01
func TestAnInsideOutSpanHasNoArea(t *testing.T) {
	for axis := range axes {
		boxCheckInsideOutArea(t, axis)
	}
	if got := emptySpan().area(); got != nought {
		t.Errorf("an empty box has area %v", got)
	}
}

// TestPartsAndVectorsKeepEachPartInItsPlace
//
//	tests: parts, vectorOf, node.box
//	behaviour: parts and vectors go to and from three parts, each part in its place, and a node's box is its bounds
//	added: 2026-11-01
func TestPartsAndVectorsKeepEachPartInItsPlace(t *testing.T) {
	ascending := boxSpanNamed(t, "ascending")
	if got := vectorOf(ascending.low); got != boxVectorOf(ascending.low) {
		t.Errorf("vectorOf gave %v", got)
	}
	if got := parts(boxVectorOf(ascending.high)); got != ascending.high {
		t.Errorf("parts gave %v", got)
	}
	at := boxNodeNamed(t, "ascending")
	if got := at.box(); got.Min != boxVectorOf(ascending.low) ||
		got.Max != boxVectorOf(ascending.high) {
		t.Errorf("the node's box is %v", got)
	}
}

// boxNoWidthPrefix begins the name of each row of the bins file whose box
// has no width on its axis.
const boxNoWidthPrefix = "no width"

// boxCheckBins holds each row of the bins file whose box has no width, or
// each that has some, to the bin the row gives.
func boxCheckBins(t *testing.T, noWidth bool) {
	t.Helper()
	for _, row := range read(t, boxBinsFile) {
		if strings.HasPrefix(row["name"], boxNoWidthPrefix) != noWidth {
			continue
		}
		box := boxSpanNamed(t, row["span"])
		axis := whole(t, row, "axis")
		middle := float(t, row, "middle")
		want := whole(t, row, "bin")
		if got := binOf(middle, box, axis); got != want {
			t.Errorf("%s: %v falls in bin %d, not %d", row["name"],
				middle, got, want)
		}
	}
}

// TestAMiddleFallsInABinAlongTheBox
//
//	tests: binOf
//	behaviour: a middle falls in one of sixteen bins along a box's width, the last at its far side
//	added: 2026-11-01
func TestAMiddleFallsInABinAlongTheBox(t *testing.T) {
	boxCheckBins(t, false)
}

// TestAMiddleAlongABoxWithNoWidthFallsInTheFirstBin
//
//	tests: binOf
//	behaviour: where the box has no width on the axis a middle, below, at or above it, falls in the first bin
//	anti-test of: TestAMiddleFallsInABinAlongTheBox
//	added: 2026-12-10
func TestAMiddleAlongABoxWithNoWidthFallsInTheFirstBin(t *testing.T) {
	boxCheckBins(t, true)
}

// boxCheckNearerOnTop checks that closer puts the child a point is nearer
// to on top of the stack, and the other below it.
func boxCheckNearerOnTop(test testing.TB, nodes []node,
	row map[string]string) {
	test.Helper()
	point := boxPartsIn(test, row, "")
	top := whole(test, row, "top")
	other := unity - top
	under := pickedCount(test, "box-stack-bottom")
	var stack [deepest + pushed]waiting
	stack[boxStackBottom] = waiting{node: under}
	height := closer(nodes, nought, point, &stack, unity)
	if height != unity+pushed {
		test.Fatalf("the stack is %d high", height)
	}
	shown := stack[:boxStackThird+unity]
	if stack[boxStackBottom].node != under ||
		stack[boxStackThird].node != top ||
		stack[boxStackSecond].node != other {
		test.Errorf("from %v the stack is %v", point, shown)
	}
	if stack[boxStackThird].enter != awayFrom(&nodes[top], point) ||
		stack[boxStackSecond].enter != awayFrom(&nodes[other], point) {
		test.Errorf("from %v the stack's distances are %v", point, shown)
	}
}

// boxTiedName begins the name of the row of the nearer file whose point
// is as near both children.
const boxTiedName = "as near"

// boxCheckNearer holds the rows of the nearer file whose point is as near
// both children, or is nearer one, to the child put on top.
func boxCheckNearer(t *testing.T, tied bool) {
	t.Helper()
	nodes := []node{boxNodeNamed(t, "unit"), boxNodeNamed(t, "far")}
	for _, row := range read(t, boxNearerFile) {
		if strings.HasPrefix(row["name"], boxTiedName) == tied {
			boxCheckNearerOnTop(t, nodes, row)
		}
	}
}

// TestTheNearerChildIsOnTopOfTheStack
//
//	tests: closer
//	behaviour: both children go on the stack, the nearer on top with its distance, whichever side
//	added: 2026-11-01
func TestTheNearerChildIsOnTopOfTheStack(t *testing.T) {
	boxCheckNearer(t, false)
}

// TestTheLeftChildIsOnTopWhenBothAreAsNear
//
//	tests: closer
//	behaviour: a point the same distance from both children puts the left on top
//	anti-test of: TestTheNearerChildIsOnTopOfTheStack
//	added: 2026-12-10
func TestTheLeftChildIsOnTopWhenBothAreAsNear(t *testing.T) {
	boxCheckNearer(t, true)
}

// TestTheSlackIsThreeUnitsInTheLastPlace
//
//	tests: package
//	behaviour: the slack let to a box's far side is three units in the last place above one
//	added: 2026-11-01
//
// One and two gammas of three, a little over 6.66e-16, rounded to three
// steps of 2^-52 above one.
func TestTheSlackIsThreeUnitsInTheLastPlace(t *testing.T) {
	steps := picked(t, "box-slack-steps")
	if want := unity + steps*boxLastPlace; loosened != want {
		t.Errorf("the slack is %v, not %v", loosened, want)
	}
}

// TestAWayInOneStepPastTheSlackIsMissed
//
//	tests: sight.enters
//	behaviour: a box whose near side is a step past the slack beyond the way out is missed; at the slack, entered
//	anti-test of: TestTheSlackIsThreeUnitsInTheLastPlace
//	added: 2026-12-10
func TestAWayInOneStepPastTheSlackIsMissed(t *testing.T) {
	row := boxRowNamed(t, boxEntersFile, boxSlackRowName)
	look := aimed(boxRayIn(t, row))
	far := math.Inf(plusInfinity)
	if _, ok := look.enters(boxNodeAt(t, row["node"]), nought, far); !ok {
		t.Fatal("a way in at the slack is missed")
	}
	past := boxNodeAt(t, row["node"])
	past.bounds[low][alongX] = math.Nextafter(loosened, pair)
	if _, ok := look.enters(past, nought, far); ok {
		t.Error("a way in one step past the slack is entered")
	}
}

// TestARayIsMadeReadyAxisByAxis
//
//	tests: aimed
//	behaviour: aimed gives a ray's start, inverse parts, first bounds, longest axis and shear
//	added: 2026-11-01
func TestARayIsMadeReadyAxisByAxis(t *testing.T) {
	for _, row := range read(t, boxSightsFile) {
		ray := boxRayIn(t, row)
		want := boxSightIn(t, row)
		if got := aimed(ray); got != want {
			t.Errorf("%s: %+v, not %+v", row["name"], got, want)
		}
	}
}

// boxCheckEnters holds each row of the enters file whose sight enters its
// box, or each whose sight does not, to where it enters, if it does.
func boxCheckEnters(t *testing.T, entered bool) {
	t.Helper()
	for _, row := range read(t, boxEntersFile) {
		if (whole(t, row, "ok") == unity) != entered {
			continue
		}
		look := aimed(boxRayIn(t, row))
		at := boxNodeAt(t, row["node"])
		near, far := float(t, row, "near"), float(t, row, "far")
		enter, ok := look.enters(at, near, far)
		wantEnter := boxEnterIn(t, row)
		wantOk := whole(t, row, "ok") == unity
		if ok != wantOk || enter != wantEnter {
			t.Errorf("%s: %v %v, not %v %v", row["name"], enter, ok,
				wantEnter, wantOk)
		}
	}
}

// TestASightEntersABoxWhereItsSlabsSay
//
//	tests: sight.enters
//	behaviour: the sight enters a box at the last of its slabs' ways in, clipped by near and far
//	added: 2026-11-01
func TestASightEntersABoxWhereItsSlabsSay(t *testing.T) {
	boxCheckEnters(t, true)
}

// TestASightMissesABoxWhereItsSlabsSayItIsPast
//
//	tests: sight.enters
//	behaviour: the sight misses a box when the way in is after the way out or past far, or parallel outside
//	anti-test of: TestASightEntersABoxWhereItsSlabsSay
//	added: 2026-12-10
func TestASightMissesABoxWhereItsSlabsSayItIsPast(t *testing.T) {
	boxCheckEnters(t, false)
}

// boxCheckDescent checks one row of the descents: the stack's height
// after descend, the places under it left alone, and the nodes on top.
func boxCheckDescent(test testing.TB, row map[string]string) {
	test.Helper()
	nodes := []node{boxNodeNamed(test, row["left"])}
	nodes = append(nodes, boxNodeNamed(test, row["right"]))
	ray := boxRayIn(test, boxRowNamed(test, boxRaysFile, row["ray"]))
	under := pickedCount(test, "box-stack-bottom")
	above := pickedCount(test, "box-stack-second")
	var stack [deepest + pushed]waiting
	stack[boxStackBottom] = waiting{node: under}
	stack[boxStackSecond] = waiting{node: above}
	look := aimed(ray)
	near, far := float(test, row, "near"), float(test, row, "far")
	top := look.descend(nodes, nought, near, far, &stack, pair)
	want := boxTopNodes(test, row["top"])
	if top != pair+len(want) || stack[boxStackBottom].node != under ||
		stack[boxStackSecond].node != above {
		test.Errorf("%s: the stack is %d high: %v", row["name"], top,
			stack[:top])
		return
	}
	for place, wanted := range want {
		if got := stack[top-unity-place].node; got != wanted {
			test.Errorf("%s: %d from the top is node %d, not %d",
				row["name"], place, got, wanted)
		}
	}
}

// boxCheckDescents holds each row of the descents file that puts both
// children on the stack, or each that puts fewer, to its stack.
func boxCheckDescents(t *testing.T, both bool) {
	t.Helper()
	for _, row := range read(t, boxDescentsFile) {
		if (len(boxTopNodes(t, row["top"])) == pair) == both {
			boxCheckDescent(t, row)
		}
	}
}

// TestTheNearerChildTheSightEntersIsOnTop
//
//	tests: sight.descend
//	behaviour: descend stacks both children a sight enters, the nearer on top, the left first on a tie
//	added: 2026-11-01
func TestTheNearerChildTheSightEntersIsOnTop(t *testing.T) {
	boxCheckDescents(t, true)
}

// TestAChildTheSightDoesNotEnterIsNotOnTheStack
//
//	tests: sight.descend
//	behaviour: a child a sight does not enter is not stacked, and with neither entered the stack is as it was
//	anti-test of: TestTheNearerChildTheSightEntersIsOnTop
//	added: 2026-12-10
func TestAChildTheSightDoesNotEnterIsNotOnTheStack(t *testing.T) {
	boxCheckDescents(t, false)
}
