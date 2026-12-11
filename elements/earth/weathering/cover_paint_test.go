package weathering_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/earth/weathering"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
	"github.com/slayer-engine/scrith/scene/thing"
)

// the numbers the paint and world tests lay out by
const (
	// paintSlack is how far a paint, found by dividing a laid colour by
	// the amount laid, may be from the paint it was, for float rounding.
	paintSlack = 1e-9
	// lampHeight is how high, in metres, the test lamp's thing stands.
	lampHeight = 2.0
	// columnStoreys is how many storeys a column of the vacancy tests holds.
	columnStoreys = 8
	// storeyHeight is how tall a storey is, in metres.
	storeyHeight = 3.0
)

// plazaFestival is a festival of splatter in two colours round a plaza.
func plazaFestival() weathering.Agent {
	return weathering.Agent{Kind: weathering.Festival, Name: "plaza",
		Strength: 1, Settle: 8, Reach: 12, Grain: 0.4, Share: 0.9, Tilt: 0.5,
		Level: 0.2, High: 1.5, At: maths.V(0, 0, 3),
		Colour: maths.RGB(1, 0, 0), Other: maths.RGB(0, 0, 1)}
}

// paintsLaid is the paint, of every site an agent lays any on, found by
// laying it on nothing and dividing by what was laid.
func paintsLaid(layer weathering.Layer, agent weathering.Agent,
	grid []*weathering.Site) []maths.Light {
	var found []maths.Light
	for _, site := range grid {
		amount := layer.Amount(agent, site)
		if !(amount > 0) {
			continue
		}
		found = append(found, layer.Lay(maths.Light{}, site).Scale(1/amount))
	}
	return found
}

// reds is the lowest and the highest red of some paints.
func reds(paints []maths.Light) (lowest, highest float64) {
	lowest, highest = math.Inf(1), math.Inf(-1)
	for _, paint := range paints {
		lowest, highest = min(lowest, paint.R), max(highest, paint.R)
	}
	return lowest, highest
}

// TestAFestivalSplattersInBothOfItsColours
//
//	tests: Layer.Lay
//	behaviour: a festival's marks are each a mix of its two colours, and between them reach both ends
//	added: 2026-12-10
func TestAFestivalSplattersInBothOfItsColours(t *testing.T) {
	festival := plazaFestival()
	layer := layerOf(weathering.NewShelter(testBlock), festival)
	paints := paintsLaid(layer, festival, sites("ground", faceUp))
	if len(paints) == 0 {
		t.Fatal("the festival laid nothing")
	}
	for _, paint := range paints {
		if math.Abs(paint.R+paint.B-1) > paintSlack || paint.G != 0 {
			t.Fatalf("a mark of %v is no mix of red and blue", paint)
		}
	}
	lowest, highest := reds(paints)
	if !(lowest < 0.2 && highest > 0.8) {
		t.Errorf("marks only from %v to %v of red", lowest, highest)
	}
}

// TestAFestivalOfOneColourSplattersInThatColour
//
//	tests: Layer.Lay
//	behaviour: a festival whose two colours are the same lays only that colour
//	anti-test of: TestAFestivalSplattersInBothOfItsColours
//	added: 2026-12-10
func TestAFestivalOfOneColourSplattersInThatColour(t *testing.T) {
	festival := plazaFestival()
	festival.Other = festival.Colour
	layer := layerOf(weathering.NewShelter(testBlock), festival)
	paints := paintsLaid(layer, festival, sites("ground", faceUp))
	if len(paints) == 0 {
		t.Fatal("the festival laid nothing")
	}
	if lowest, highest := reds(paints); math.Abs(lowest-1) > paintSlack ||
		math.Abs(highest-1) > paintSlack {
		t.Errorf("marks from %v to %v of red, all of it wanted", lowest,
			highest)
	}
}

// TestSpallPaintsFlakedBrickBareAndTheRestInCrack
//
//	tests: Layer.Lay
//	behaviour: spall lays its bare face where brick has flaked and its crack's colour elsewhere
//	added: 2026-12-10
func TestSpallPaintsFlakedBrickBareAndTheRestInCrack(t *testing.T) {
	spall := agentNamed(t, "spall")
	spall.Colour, spall.Other = maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	layer := layerOf(shelterWithLedge("steel beam"), spall)
	layer.Age = oldAge
	lowest, highest := reds(paintsLaid(layer, spall, agedGrid()))
	if !(lowest < paintSlack && highest > 1-paintSlack) {
		t.Errorf("spall in reds from %v to %v: want its crack and its bare "+
			"face both", lowest, highest)
	}
}

// TestSpallWithNothingFlakedIsAllCrack
//
//	tests: Layer.Lay
//	behaviour: spall with no brick flaked lays only the crack's colour
//	anti-test of: TestSpallPaintsFlakedBrickBareAndTheRestInCrack
//	added: 2026-12-10
func TestSpallWithNothingFlakedIsAllCrack(t *testing.T) {
	spall := agentNamed(t, "spall")
	spall.Spalled = 0
	spall.Colour, spall.Other = maths.RGB(1, 0, 0), maths.RGB(0, 0, 1)
	layer := layerOf(shelterWithLedge("steel beam"), spall)
	layer.Age = oldAge
	paints := paintsLaid(layer, spall, agedGrid())
	if len(paints) == 0 {
		t.Fatal("cracks laid nothing")
	}
	if lowest, _ := reds(paints); lowest < 1-paintSlack {
		t.Errorf("a flake of red %v where none had flaked", lowest)
	}
}

// TestAFestivalLaysNothingPastItsReachOrWithoutOne
//
//	tests: Layer.Amount
//	behaviour: a festival of no reach, of no grain, or a site past its reach, lays nothing
//	anti-test of: TestAFestivalOnlyFades
//	added: 2026-12-10
func TestAFestivalLaysNothingPastItsReachOrWithoutOne(t *testing.T) {
	near := &weathering.Site{Point: maths.V(0, 0.05, 3), Normal: faceUp,
		Name: "ground"}
	far := &weathering.Site{Point: maths.V(0, 0.05, 3+100), Normal: faceUp,
		Name: "ground"}
	whole := plazaFestival()
	noReach, noGrain := whole, whole
	noReach.Reach, noGrain.Grain = 0, 0
	for name, row := range map[string]struct {
		agent weathering.Agent
		site  *weathering.Site
	}{"no reach": {noReach, near}, "no grain": {noGrain, near},
		"past its reach": {whole, far}} {
		layer := layerOf(weathering.NewShelter(testBlock), row.agent)
		if got := layer.Amount(row.agent, row.site); got != 0 {
			t.Errorf("%s laid %v", name, got)
		}
	}
}

// TestIvyOfNoHeightCoversOnlyTheGroundsEdge
//
//	tests: Layer.Amount
//	behaviour: ivy that climbs no height covers the foot of a wall and no site above it
//	added: 2026-12-10
func TestIvyOfNoHeightCoversOnlyTheGroundsEdge(t *testing.T) {
	ivy := weathering.Agent{Kind: weathering.Ivy, Name: "ivy", Strength: 1,
		Settle: 10, Level: 0.2, Spacing: 0.5, Share: 1, Climb: 0}
	layer := layerOf(weathering.NewShelter(testBlock), ivy)
	layer.Age = oldAge
	foot := &weathering.Site{Point: maths.V(0, 0, 0), Normal: faceSouth,
		Name: "wall"}
	if got := layer.Amount(ivy, foot); !(got > 0) {
		t.Errorf("ivy of no growth covers %v at the foot", got)
	}
	for _, height := range []float64{0.5, 1, 2} {
		site := &weathering.Site{Point: maths.V(0, height, 0),
			Normal: faceSouth, Name: "wall"}
		if got := layer.Amount(ivy, site); got != 0 {
			t.Errorf("ivy of no growth covers %v at %v m", got, height)
		}
	}
}

// TestIvyThatHasGrownCoversWhatIsAboveTheFoot
//
//	tests: Layer.Amount
//	behaviour: ivy given years covers some of a wall above the ground
//	anti-test of: TestIvyOfNoHeightCoversOnlyTheGroundsEdge
//	added: 2026-12-10
func TestIvyThatHasGrownCoversWhatIsAboveTheFoot(t *testing.T) {
	ivy := weathering.Agent{Kind: weathering.Ivy, Name: "ivy", Strength: 1,
		Settle: 10, Level: 0.2, Spacing: 0.5, Share: 1, Climb: 3}
	layer := layerOf(weathering.NewShelter(testBlock), ivy)
	layer.Age = oldAge
	site := &weathering.Site{Point: maths.V(0, 0.5, 0), Normal: faceSouth,
		Name: "wall"}
	if got := layer.Amount(ivy, site); !(got > 0) {
		t.Errorf("grown ivy covers %v at half a metre", got)
	}
}

// panedWorld is a world of one pane a thing, each a thing of its own in
// a material, forty dwellings along a street.
func panedWorld(t *testing.T, name string, along maths.Vec) *thing.World {
	t.Helper()
	pane, err := mesh.New([]maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0),
		maths.V(1, 1, 0), maths.V(0, 1, 0)},
		[][3]int{{0, 1, 2}, {0, 2, 3}}, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	world := thing.NewWorld()
	for index := range paneCount {
		origin := maths.V(0, 1, 0).Add(along.Scale(float64(index) *
			paneSpacing))
		world.Add(thing.Thing{Shape: pane, Material: &thing.Material{
			Name: name, Through: 1},
			Motion: thing.Still(maths.Subspace{Origin: origin})})
	}
	return world
}

// TestVacancyBoardsPanesThatAreThingsOfTheirOwn
//
//	tests: Apply
//	behaviour: panes that are things, not members of a group, are boarded or broken in the same dwellings
//	added: 2026-12-10
func TestVacancyBoardsPanesThatAreThingsOfTheirOwn(t *testing.T) {
	alone := panedWorld(t, "cities clear glazing", maths.V(1, 0, 0))
	layer := emptyStreet(testAge)
	if err := weathering.Apply(alone, &layer); err != nil {
		t.Fatal(err)
	}
	grouped := street(t)
	again := emptyStreet(testAge)
	if err := weathering.Apply(grouped, &again); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{boardsName, brokenName} {
		got, _ := added(alone, name)
		want, _ := added(grouped, name)
		if got == 0 || got != want {
			t.Errorf("%d triangles of %s on lone panes, %d in a group", got,
				name, want)
		}
	}
}

// TestVacancyLeavesThingsItDoesNotNameAndWallsThatDoNotFaceIt
//
//	tests: Apply
//	behaviour: a pane of a material the agent does not name, or in a wall turned from its fronts, is left as it is
//	anti-test of: TestVacancyBoardsPanesThatAreThingsOfTheirOwn
//	added: 2026-12-10
func TestVacancyLeavesThingsItDoesNotNameAndWallsThatDoNotFaceIt(t *testing.T) {
	for name, world := range map[string]*thing.World{
		"another material": panedWorld(t, "cities brick",
			maths.V(1, 0, 0)),
		"a wall turned from the fronts": panedWorld(t,
			"cities clear glazing", maths.V(0, 0, 1)),
	} {
		layer := emptyStreet(testAge)
		if name == "a wall turned from the fronts" {
			layer.Agents[0].Facing = maths.V(1, 0, 0)
		}
		if err := weathering.Apply(world, &layer); err != nil {
			t.Fatal(err)
		}
		boards, _ := added(world, boardsName)
		shards, _ := added(world, brokenName)
		if boards != 0 || shards != 0 {
			t.Errorf("%s: %d boards and %d shards", name, boards, shards)
		}
	}
}

// emptiedColumns is how many of forty columns of storeys hold some
// storeys empty and some lived in, with the storeys' height as given.
func emptiedColumns(storey float64) int {
	empty := emptyStreet(testAge)
	empty.Agents[0].Storey = storey
	dimmed := weathering.Dimmed{Light: maths.Grey(1), Layer: &empty}
	mixed := 0
	for index := range paneCount {
		dark, lit := 0, 0
		for floor := range columnStoreys {
			at := maths.V(float64(index)*paneSpacing+0.5,
				float64(floor)*storeyHeight+0.5, 0)
			if dimmed.At(at) == (maths.Light{}) {
				dark++
			} else {
				lit++
			}
		}
		if dark > 0 && lit > 0 {
			mixed++
		}
	}
	return mixed
}

// TestVacancyEmptiesStoreysSeparatelyWhereItIsToldTheirHeight
//
//	tests: Layer.Lay, Dimmed.At
//	behaviour: with a storey height some storeys of a column stand empty and others do not
//	added: 2026-12-10
func TestVacancyEmptiesStoreysSeparatelyWhereItIsToldTheirHeight(t *testing.T) {
	if got := emptiedColumns(storeyHeight); got == 0 {
		t.Error("no column had some storeys empty and some lived in")
	}
}

// TestVacancyWithNoStoreyHeightEmptiesWholeColumns
//
//	tests: Layer.Lay, Dimmed.At
//	behaviour: with no storey height a column is empty at every height or at none
//	anti-test of: TestVacancyEmptiesStoreysSeparatelyWhereItIsToldTheirHeight
//	added: 2026-12-10
func TestVacancyWithNoStoreyHeightEmptiesWholeColumns(t *testing.T) {
	if got := emptiedColumns(0); got != 0 {
		t.Errorf("%d columns were empty at some heights and not others", got)
	}
}

// TestApplyKeepsSpoutsAndDimsLampsWhereDwellingsStandEmpty
//
//	tests: Apply
//	behaviour: a spout's place is kept, a lamp dims where there is vacancy, a thing with no material is passed over
//	added: 2026-12-10
func TestApplyKeepsSpoutsAndDimsLampsWhereDwellingsStandEmpty(t *testing.T) {
	spoutAt := maths.V(4, 9, 2)
	world := thing.NewWorld()
	pane := panedWorld(t, "x", maths.V(1, 0, 0)).Things[0].Shape
	world.Add(thing.Thing{Shape: pane, Material: &thing.Material{
		Name: weathering.SpoutMaterial}, Motion: thing.Still(
		maths.Subspace{Origin: spoutAt})})
	world.Add(thing.Thing{Shape: pane, Material: &thing.Material{
		Name: "cities lamp", Glow: maths.Grey(1)}, Motion: thing.Still(
		maths.Subspace{Origin: maths.V(0, lampHeight, 0)})})
	world.Add(thing.Thing{Shape: pane})
	layer := emptyStreet(testAge)
	if err := weathering.Apply(world, &layer); err != nil {
		t.Fatal(err)
	}
	if len(layer.Spouts) != 1 || layer.Spouts[0] != spoutAt {
		t.Errorf("spouts %v, wanted one at %v", layer.Spouts, spoutAt)
	}
	if _, dims := world.Things[1].Material.Shine.(weathering.Dimmed); !dims {
		t.Error("a lamp in a layer with vacancy was not dimmed")
	}
}

// TestApplyDimsNoLampWhereNoDwellingIsEmptied
//
//	tests: Apply
//	behaviour: without a vacancy agent a lamp keeps its glow, and a thing that is no spout is no spout
//	anti-test of: TestApplyKeepsSpoutsAndDimsLampsWhereDwellingsStandEmpty
//	added: 2026-12-10
func TestApplyDimsNoLampWhereNoDwellingIsEmptied(t *testing.T) {
	world := thing.NewWorld()
	pane := panedWorld(t, "x", maths.V(1, 0, 0)).Things[0].Shape
	world.Add(thing.Thing{Shape: pane, Material: &thing.Material{
		Name: "cities lamp", Glow: maths.Grey(1)}})
	layer := layerOf(nil, agentNamed(t, "rain"))
	if err := weathering.Apply(world, &layer); err != nil {
		t.Fatal(err)
	}
	if world.Things[0].Material.Shine != nil {
		t.Error("a lamp was dimmed where no dwelling is emptied")
	}
	if len(layer.Spouts) != 0 {
		t.Errorf("spouts %v where nothing is one", layer.Spouts)
	}
}

// TestWritersCatchMoreOfAnEmptyDwelling
//
//	tests: Layer.Amount
//	behaviour: a writer with a catch marks more of the fronts of empty dwellings than the same writer with none
//	added: 2026-12-10
func TestWritersCatchMoreOfAnEmptyDwelling(t *testing.T) {
	empty := emptyStreet(testAge).Agents[0]
	catches, shrugs := writer(0.2), writer(0.2)
	catches.Catch = 1
	catching := layerOf(nil, empty, catches)
	plain := layerOf(nil, empty, shrugs)
	grid := wallSites("wall", catches.Low, catches.High)
	more, less := total(catching, catches, grid), total(plain, shrugs, grid)
	if !(more > less) {
		t.Errorf("a catch of one laid %v, none laid %v", more, less)
	}
}

// TestWritersCatchNothingMoreWhereNoDwellingIsEmpty
//
//	tests: Layer.Amount
//	behaviour: with no vacancy agent a catch changes nothing
//	anti-test of: TestWritersCatchMoreOfAnEmptyDwelling
//	added: 2026-12-10
func TestWritersCatchNothingMoreWhereNoDwellingIsEmpty(t *testing.T) {
	agent := writer(0.2)
	grid := wallSites("wall", agent.Low, agent.High)
	plain := total(layerOf(nil, agent), agent, grid)
	agent.Catch = 1
	if got := total(layerOf(nil, agent), agent, grid); got != plain {
		t.Errorf("a catch laid %v where none laid %v with no empty "+
			"dwelling", got, plain)
	}
}

// catwalkBeforeTheWall is a shelter holding a catwalk in front of the wall
// at z of nought, a long way over the street.
func catwalkBeforeTheWall(height float64) *weathering.Shelter {
	shelter := weathering.NewShelter(testBlock)
	plate(shelter, maths.V(-ledgeSpan, height, 0),
		maths.V(ledgeSpan, height, roofDepth), "catwalk")
	return shelter
}

// TestAWriterReachesWhatAHighCatwalkInFrontOfAWallLeadsTo
//
//	tests: Layer.Amount
//	behaviour: a writer who climbs marks a wall above a catwalk in front of it
//	added: 2026-12-10
func TestAWriterReachesWhatAHighCatwalkInFrontOfAWallLeadsTo(t *testing.T) {
	agent := writer(1)
	agent.Heaven = 1
	layer := layerOf(catwalkBeforeTheWall(roofHeight/2), agent)
	grid := wallSites("wall", roofHeight/2+agent.Low+0.3,
		roofHeight/2+agent.High-0.3)
	if got := total(layer, agent, grid); !(got > 0) {
		t.Error("a wall over a catwalk held no marks")
	}
}

// TestNoWriterClimbsWithoutACatwalkOrToAFloorAtStreetReach
//
//	tests: Layer.Amount
//	behaviour: no catwalk, or a floor low enough to be reached from the street, leaves a high wall bare
//	anti-test of: TestAWriterReachesWhatAHighCatwalkInFrontOfAWallLeadsTo
//	added: 2026-12-10
func TestNoWriterClimbsWithoutACatwalkOrToAFloorAtStreetReach(t *testing.T) {
	agent := writer(1)
	agent.Heaven = 1
	high := wallSites("wall", agent.High+0.6, agent.High+1.4)
	for name, shelter := range map[string]*weathering.Shelter{
		"no catwalk":      weathering.NewShelter(testBlock),
		"a low catwalk":   catwalkBeforeTheWall(agent.Low + 0.5),
		"a catwalk, over": catwalkBeforeTheWall(roofHeight),
	} {
		if got := total(layerOf(shelter, agent), agent, high); got != 0 {
			t.Errorf("%s: %v of marks on a wall past the street's reach",
				name, got)
		}
	}
}
