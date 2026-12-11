package weathering_test

import (
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/weathering"
	"github.com/slayer-engine/scrith/maths"
)

// the numbers the coverage tests lay their layers out by
const (
	// oldAge is the age, in years, by which each agent of the aging set
	// has covered some of the grid. Picked: the last of the aging test's.
	oldAge = 300
)

// agedGrid is every site the aging test walks: two materials, each facing
// three ways.
func agedGrid() []*weathering.Site {
	var grid []*weathering.Site
	for _, name := range []string{"wall", "steel rail"} {
		for _, normal := range []maths.Vec{faceSouth, faceNorth, faceUp} {
			grid = append(grid, sites(name, normal)...)
		}
	}
	return grid
}

// coveredBy is how much an agent covers over the aging grid, under the
// test ledge, at the old age, in a layer with a wind unless it is nought.
func coveredBy(agent weathering.Agent, wind maths.Vec) float64 {
	layer := layerOf(shelterWithLedge("steel beam"), agent)
	layer.Age = oldAge
	layer.Wind = wind
	return total(layer, agent, agedGrid())
}

// agentNamed is an agent of the aging set, or the test stops.
func agentNamed(t *testing.T, name string) weathering.Agent {
	t.Helper()
	for _, each := range agentsAging() {
		if each.Name == name {
			return each
		}
	}
	t.Fatalf("no aging agent is named %q", name)
	return weathering.Agent{}
}

// TestAnAgentThatSaysNothingToLayLaysNothing
//
//	tests: Layer.Amount
//	behaviour: no columns, no share, no reach and no crack each lay nothing
//	added: 2026-12-10
func TestAnAgentThatSaysNothingToLayLaysNothing(t *testing.T) {
	rows := map[string]struct {
		agent  string
		change func(*weathering.Agent)
	}{
		"rain with no columns": {"rain",
			func(agent *weathering.Agent) { agent.Spacing = 0 }},
		"soot with all its share kept": {"soot",
			func(agent *weathering.Agent) { agent.Share = 1 }},
		"mineral with no reach": {"mine",
			func(agent *weathering.Agent) { agent.Reach = 0 }},
		"spall with no crack and none flaked": {"spall",
			func(agent *weathering.Agent) {
				agent.Crack, agent.Spalled = 0, 0
			}},
		"vacancy, which lays no colour": {"rain",
			func(agent *weathering.Agent) { agent.Kind = weathering.Vacancy }},
	}
	for name, row := range rows {
		agent := agentNamed(t, row.agent)
		row.change(&agent)
		if got := coveredBy(agent, maths.V(1, 0, 0)); got != 0 {
			t.Errorf("%s laid %v", name, got)
		}
	}
}

// TestTheSameAgentsWholeLayWhereTheyAreAsked
//
//	tests: Layer.Amount
//	behaviour: the agents the refusals change each lay some when whole
//	anti-test of: TestAnAgentThatSaysNothingToLayLaysNothing
//	added: 2026-12-10
func TestTheSameAgentsWholeLayWhereTheyAreAsked(t *testing.T) {
	for _, name := range []string{"rain", "soot", "mine", "spall"} {
		agent := agentNamed(t, name)
		if got := coveredBy(agent, maths.V(1, 0, 0)); !(got > 0) {
			t.Errorf("%s laid nothing", name)
		}
	}
}

// TestSootWithNoReachAndMineralWithNoWindOrSpreadStillLay
//
//	tests: Layer.Amount
//	behaviour: soot of no reach, and a plume in no wind or of no spread, lay
//	added: 2026-12-10
func TestSootWithNoReachAndMineralWithNoWindOrSpreadStillLay(t *testing.T) {
	soot := agentNamed(t, "soot")
	soot.Reach = 0
	if got := coveredBy(soot, maths.V(1, 0, 0)); !(got > 0) {
		t.Errorf("soot with no reach laid %v", got)
	}
	mineral := agentNamed(t, "mine")
	if got := coveredBy(mineral, maths.Vec{}); !(got > 0) {
		t.Errorf("a plume in no wind laid %v", got)
	}
	mineral.Spread = 0
	if got := coveredBy(mineral, maths.V(1, 0, 0)); !(got > 0) {
		t.Errorf("a plume of no spread laid %v", got)
	}
}

// TestAPlumeInNoWindIsACircle
//
//	tests: Layer.Amount
//	behaviour: with no wind a plume lays as much downwind as upwind
//	anti-test of: TestSootWithNoReachAndMineralWithNoWindOrSpreadStillLay
//	added: 2026-12-10
func TestAPlumeInNoWindIsACircle(t *testing.T) {
	mineral := agentNamed(t, "mine")
	layer := layerOf(weathering.NewShelter(testBlock), mineral)
	layer.Age = oldAge
	layer.Wind = maths.Vec{}
	down := &weathering.Site{Point: maths.V(1, 0, 0), Normal: faceUp,
		Name: "wall"}
	up := &weathering.Site{Point: maths.V(-1, 0, 0), Normal: faceUp,
		Name: "wall"}
	if got, other := layer.Amount(mineral, down),
		layer.Amount(mineral, up); got != other {
		t.Errorf("a plume in no wind lays %v one way and %v the other",
			got, other)
	}
}

// TestANilShelterHasNothingOverOrUnder
//
//	tests: Shelter.Above, Shelter.Below
//	behaviour: a nil shelter finds nothing over a place or under it
//	added: 2026-12-10
func TestANilShelterHasNothingOverOrUnder(t *testing.T) {
	var none *weathering.Shelter
	if _, _, found := none.Above(maths.V(0, 0, 0), testBlock); found {
		t.Error("a nil shelter has something over a place")
	}
	if _, found := none.Below(maths.V(0, 1, 0), testBlock); found {
		t.Error("a nil shelter has something under a place")
	}
}

// TestAShelterWithALedgeFindsItOverAPlace
//
//	tests: Shelter.Above, Shelter.Below
//	behaviour: a shelter holding a ledge finds it over a place under it
//	anti-test of: TestANilShelterHasNothingOverOrUnder, TestAnUprightTriangleIsNotAShelter
//	added: 2026-12-10
func TestAShelterWithALedgeFindsItOverAPlace(t *testing.T) {
	shelter := shelterWithLedge("sill")
	under := maths.V(0, 0, ledgeDepth/2)
	if _, _, found := shelter.Above(under, ledgeHeight+1); !found {
		t.Error("the ledge was not found over a place under it")
	}
}

// TestAnUprightTriangleIsNotAShelter
//
//	tests: Shelter.Add
//	behaviour: a triangle standing up, as a wall, shelters nothing
//	added: 2026-12-10
func TestAnUprightTriangleIsNotAShelter(t *testing.T) {
	shelter := weathering.NewShelter(testBlock)
	shelter.Add(maths.V(0, 0, 0), maths.V(4, 0, 0), maths.V(0, ledgeHeight,
		0), "wall")
	if _, _, found := shelter.Above(maths.V(1, 0, 0), ledgeHeight+1); found {
		t.Error("an upright wall was found over a place")
	}
}

// TestAWeatheredSurfaceWithNoBaseIsItsColour
//
//	tests: Weathered.At
//	behaviour: a surface with no base texture is its flat colour
//	added: 2026-12-10
func TestAWeatheredSurfaceWithNoBaseIsItsColour(t *testing.T) {
	colour := maths.Grey(0.25)
	weathered := weathering.Weathered{Colour: colour}
	if got := weathered.At(maths.V(1, 2, 3)); got != colour {
		t.Errorf("a surface with no base is %v, want %v", got, colour)
	}
}

// TestAWeatheredSurfaceWithABaseIsTheBase
//
//	tests: Weathered.At
//	behaviour: a surface with a base texture is what the base says
//	anti-test of: TestAWeatheredSurfaceWithNoBaseIsItsColour
//	added: 2026-12-10
func TestAWeatheredSurfaceWithABaseIsTheBase(t *testing.T) {
	weathered := weathering.Weathered{Base: brickLike{},
		Colour: maths.Grey(0.25)}
	if got := weathered.At(maths.V(1, 2, 3)); got != maths.Grey(0.5) {
		t.Errorf("a surface with a base is %v", got)
	}
}

// TestGlitterOfNoStrengthLeavesTheBase
//
//	tests: Layer.Lay
//	behaviour: glitter of no strength leaves every site as its base
//	anti-test of: TestGlitterAddsLightWhereItLandsAndNowhereElse
//	added: 2026-12-10
func TestGlitterOfNoStrengthLeavesTheBase(t *testing.T) {
	glitter := agentNamed(t, "glitter")
	glitter.Strength = 0
	layer := layerOf(weathering.NewShelter(testBlock), glitter)
	layer.Age = oldAge
	base := maths.Grey(0.1)
	for _, site := range agedGrid() {
		if got := layer.Lay(base, site); got != base {
			t.Fatalf("glitter of no strength made %v of %v", got, base)
		}
	}
}

// TestGlitterAddsLightWhereItLandsAndNowhereElse
//
//	tests: Layer.Lay
//	behaviour: glitter adds its light to the base at a site it lands on
//	added: 2026-12-10
func TestGlitterAddsLightWhereItLandsAndNowhereElse(t *testing.T) {
	glitter := agentNamed(t, "glitter")
	glitter.Colour = maths.Grey(1)
	layer := layerOf(weathering.NewShelter(testBlock), glitter)
	layer.Age = oldAge
	base := maths.Grey(0.1)
	lit, dark := 0, 0
	for _, site := range agedGrid() {
		got := layer.Lay(base, site)
		switch {
		case layer.Amount(glitter, site) > 0:
			if got == base {
				t.Fatalf("glitter at %v left the base as it was", site.Point)
			}
			lit++
		case got != base:
			t.Fatalf("a site glitter does not land on is %v", got)
		default:
			dark++
		}
	}
	if lit == 0 || dark == 0 {
		t.Errorf("glitter lit %d sites and left %d", lit, dark)
	}
}
