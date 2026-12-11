package medium

import (
	"maps"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// What the anti-tests of the propeller, shell and transport groups choose,
// each by its reason.
const (
	// antiFieldsBeside is how far, on x, a ray is moved to run beside a
	// shaft or a shell.
	antiFieldsBeside = 1000
	// antiFieldsOut is how many times the outer radius of a shape a point
	// is taken from its middle, to lie clear of it.
	antiFieldsOut = 2
	// antiFieldsNarrowFeather is a feather narrower than the shoulder of
	// the cloud it is laid on is far from its face.
	antiFieldsNarrowFeather = 0.25
	// antiFieldsLateral is how far a point is taken off a plume's
	// centreline, in the plume's units.
	antiFieldsLateral = 300
	// antiFieldsDistance is how far along its stretch the bent plume is
	// asked, in metres.
	antiFieldsDistance = 1500
	// antiFieldsAbove is how high above a column a ray runs.
	antiFieldsAbove = 3
	// antiFieldsSteps is how many places a pattern is looked at.
	antiFieldsSteps = 12
	// antiFieldsGap is how far past the end of a span a ray is asked from.
	antiFieldsGap = 1
	// antiFieldsAlong is how far along its length a ray meets a jet or a
	// tail.
	antiFieldsAlong = 1
	// antiFieldsFar is a distance far past anything the shapes here reach.
	antiFieldsFar = 100
	// antiFieldsRadius is the radius of the puffs of the recording test.
	antiFieldsRadius = 2
)

// TestAHalfOfAFifthOfAPassageDoesNotRepeatTheField
//
//	tests: PropellerCavitation.Density
//	behaviour: half of a fifth of a blade-passage period later the field downstream is not as it was
//	anti-test of: TestPropellerCavitationHasFivePhaseLockedFilaments
//	added: 2026-12-10
func TestAHalfOfAFifthOfAPassageDoesNotRepeatTheField(t *testing.T) {
	field := testPropellerCavitation(t)
	shaftRate := picked(t, "propeller-cavitation-shaft-rate")
	passageBlades := picked(t, "propeller-cavitation-passage-blades")
	fifth := time.Duration(float64(time.Second) / (shaftRate * passageBlades))
	tip := field.origin.Add(field.radial.Scale(field.radius))
	point := tip.Add(field.axis.Scale(picked(t, "propeller-cavitation-two-turns")))
	if field.Tick(nought).Density(point) == field.Tick(fifth/2).Density(point) {
		t.Errorf("half a fifth of a passage left the field at %v as it was",
			point)
	}
}

// TestAFieldWhoseDeficitOutlastsItsLengthIsNotShortened
//
//	tests: PropellerCavitation.Density
//	behaviour: a field whose deficit outlasts its length is not shortened, and keeps its full length
//	anti-test of: TestPropellerCavitationPressureRecoveryShortensTheField
//	added: 2026-12-10
//
// The deficit over the recovery is 100 m for this field, past its authored
// 40 m, so the length wins and the recovery shortens nothing.
func TestAFieldWhoseDeficitOutlastsItsLengthIsNotShortened(t *testing.T) {
	config := propellerCavitationConfigNamed(t, "unrecovered")
	field, err := NewPropellerCavitation(config)
	if err != nil {
		t.Fatal(err)
	}
	if field.activeLength != config.LengthM {
		t.Errorf("a field authored %g m long is active for %g m",
			config.LengthM, field.activeLength)
	}
}

// TestAFilamentDoesNotTravelInNoTime
//
//	tests: PropellerCavitation.Density
//	behaviour: a field ticked to nought has each filament centre where it was
//	anti-test of: TestPropellerCavitationFilamentPhaseTravelsWithSlipstream
//	added: 2026-12-10
func TestAFilamentDoesNotTravelInNoTime(t *testing.T) {
	field := testPropellerCavitation(t)
	blade := pickedCount(t, "propeller-cavitation-filament-blade")
	from := picked(t, "propeller-cavitation-filament-from")
	later := field.Tick(nought).(PropellerCavitation)
	if before, after := field.filamentCentre(from, blade),
		later.filamentCentre(from, blade); before != after {
		t.Errorf("a filament moved from %v to %v in no time", before, after)
	}
}

// TestAFieldWithItsVisualOnsetAskedForHasDensityOnItsFilament
//
//	tests: PropellerCavitation.Density
//	behaviour: the silent configuration with its visual onset asked for has density on a filament centre
//	anti-test of: TestPropellerCavitationIsOffWithoutExplicitVisualOnset
//	added: 2026-12-10
func TestAFieldWithItsVisualOnsetAskedForHasDensityOnItsFilament(
	t *testing.T) {
	config := propellerCavitationConfigNamed(t, "silent")
	config.VisualOnset = true
	field, err := NewPropellerCavitation(config)
	if err != nil {
		t.Fatal(err)
	}
	centre := field.filamentCentre(picked(t, "propeller-cavitation-two-turns"),
		nought)
	if got := field.Density(centre); !(got > nought) {
		t.Errorf("an asked-for onset has density %g on a filament", got)
	}
}

// TestDensityIsNotNoughtOnAFilamentInsideItsRadialSupport
//
//	tests: PropellerCavitation.Density
//	behaviour: on a filament's centre, inside the radial support, the density is above nought
//	anti-test of: TestPropellerCavitationDensityEndsAtItsDeclaredRadialSupport
//	added: 2026-12-10
func TestDensityIsNotNoughtOnAFilamentInsideItsRadialSupport(t *testing.T) {
	field := testPropellerCavitation(t)
	centre := field.filamentCentre(picked(t, "propeller-cavitation-two-turns"),
		nought)
	if got := field.Density(centre); !(got > nought) {
		t.Errorf("density %g on a filament's centre", got)
	}
}

// TestAContinuousFieldHasNoGapsAlongItsFilament
//
//	tests: PropellerCavitation.Density
//	behaviour: with no fragment contrast the filament has no gaps along its length
//	anti-test of: TestPropellerCavitationBreaksIntoAdvectedFragments
//	added: 2026-12-10
func TestAContinuousFieldHasNoGapsAlongItsFilament(t *testing.T) {
	config := propellerCavitationConfigNamed(t, "fragments")
	config.FragmentContrast = nought
	continuous, err := NewPropellerCavitation(config)
	if err != nil {
		t.Fatal(err)
	}
	gaps, kept := propellerCavitationFragmentCounts(t, continuous, continuous)
	if gaps != nought || kept == nought {
		t.Errorf("a continuous filament has %d gaps and %d kept", gaps, kept)
	}
}

// TestSpreadingChangesNothingBeforeItBegins
//
//	tests: PropellerCavitation.Density
//	behaviour: before the station where spreading starts the widened field has the narrow one's density
//	anti-test of: TestPropellerDispersalDilutesWithoutCreatingCrossSectionDensity
//	added: 2026-12-10
func TestSpreadingChangesNothingBeforeItBegins(t *testing.T) {
	config := testPropellerCavitation(t).Parameters()
	config.Blades = pickedCount(t, "propeller-dispersal-single-blade")
	narrow, _ := NewPropellerCavitation(config)
	propellerDispersalSpread(t, &config)
	widened, _ := NewPropellerCavitation(config)
	station := halfway * picked(t, "propeller-dispersal-spread-start")
	centre := narrow.filamentCentre(station, nought)
	if narrow.Density(centre) != widened.Density(centre) {
		t.Errorf("spreading changed the density before its start: %g to %g",
			narrow.Density(centre), widened.Density(centre))
	}
}

// TestAWanderingFieldIsNotTheFieldThatDoesNotWander
//
//	tests: PropellerCavitation.Density
//	behaviour: where a wandering field has a filament, the field that does not wander differs
//	anti-test of: TestPropellerDispersalOmittedControlsRemainExact
//	added: 2026-12-10
func TestAWanderingFieldIsNotTheFieldThatDoesNotWander(t *testing.T) {
	wandered, err := NewPropellerCavitation(propellerDispersalWandered(t))
	if err != nil {
		t.Fatal(err)
	}
	plain := testPropellerCavitation(t)
	centre := wandered.filamentCentre(picked(t, "propeller-dispersal-station"),
		nought)
	if plain.Density(centre) == wandered.Density(centre) {
		t.Errorf("a wandering field and a plain one agree at %v", centre)
	}
}

// TestWeathersOfTwoSeedsKeepTheirSeedsApart
//
//	tests: NewWeather
//	behaviour: two weathers described alike but for the seed keep each its seed and all else alike
//	anti-test of: TestNewWeatherKeepsWhatItIsGiven
//	added: 2026-12-10
func TestWeathersOfTwoSeedsKeepTheirSeedsApart(t *testing.T) {
	row := readSheet(t, shellWeatherDescribedFile).row(t,
		shellWeatherDescribedFile, "shell-weather-described")
	seed := uint64(cellCount(t, row, "seed"))
	wind := shellWeatherWind(t, row)
	one := NewWeather(cell(t, row, "extinction"), cell(t, row, "depth"),
		cell(t, row, "coverage"), seed, wind)
	other := NewWeather(cell(t, row, "extinction"), cell(t, row, "depth"),
		cell(t, row, "coverage"), seed+1, wind)
	if one.Seed != seed || other.Seed != seed+1 {
		t.Errorf("seeds %d and %d were kept as %d and %d", seed, seed+1,
			one.Seed, other.Seed)
	}
	other.Seed = one.Seed
	if one != other {
		t.Errorf("weathers %+v and %+v differ in more than their seed", one,
			other)
	}
}

// TestNothingOfAShellLiesPastItsOuterSphere
//
//	tests: ShellWeather.Density
//	behaviour: a point at twice the outer radius has no density in the shell whose box is the outer sphere
//	anti-test of: TestShellBoundsEncloseTheOuterSphere
//	added: 2026-12-10
func TestNothingOfAShellLiesPastItsOuterSphere(t *testing.T) {
	shape := shellWeatherShape(t, "clear")
	past := maths.V(antiFieldsOut*(shape.radius+shape.high), nought, nought)
	if got := shellOf(t).Density(past); got != nought {
		t.Errorf("density %v past the outer sphere", got)
	}
}

// TestTickingAShellToNoTimeSetsItsClockToNought
//
//	tests: ShellWeather.Tick
//	behaviour: a shell ticked after a tick has the clock of the last tick, not the sum
//	anti-test of: TestShellTickSetsTheClockOnACopy
//	added: 2026-12-10
//
// A tick of nought sets the clock to nought, as it is not the sum.
func TestTickingAShellToNoTimeSetsItsClockToNought(t *testing.T) {
	wait := time.Duration(pickedCount(t, "shell-weather-tick-milliseconds")) *
		time.Millisecond
	later := shellOf(t).Tick(wait).(*ShellWeather)
	again := later.Tick(nought).(*ShellWeather)
	if got := again.Parameters().Seconds; got != nought {
		t.Errorf("seconds = %v after a tick to nought", got)
	}
}

// TestAPatchyShellIsNothingInItsHollowOrPastItsTop
//
//	tests: ShellWeather.Density
//	behaviour: a patchy shell has no density in its hollow interior or past its outer sphere
//	anti-test of: TestShellDensityWithPatchesStaysUnderTheClearShell
//	added: 2026-12-10
func TestAPatchyShellIsNothingInItsHollowOrPastItsTop(t *testing.T) {
	shape := shellWeatherShape(t, "patchy")
	shell := shellWeatherBuild(t, shape)
	for _, at := range []maths.Vec{maths.V(halfway*shape.radius, nought, nought),
		maths.V(antiFieldsOut*(shape.radius+shape.high), nought, nought)} {
		if got := shell.Density(at); got != nought {
			t.Errorf("density %v at %v", got, at)
		}
	}
}

// TestARayBesideTheShellHasNoSpans
//
//	tests: ShellWeather.Spans
//	behaviour: a ray that runs beside the shell has no interval on either leg
//	anti-test of: TestShellSpansLeaveOutTheInteriorBall
//	added: 2026-12-10
func TestARayBesideTheShellHasNoSpans(t *testing.T) {
	ray := maths.Ray{At: maths.V(nought, antiFieldsBeside, nought),
		Dir: maths.ZAxis}
	if got := shellOf(t).Spans(ray, nought, picked(t,
		"shell-weather-spans-far")); got != ([shellLegs]Interval{}) {
		t.Errorf("a ray beside the shell has spans %v", got)
	}
}

// TestNothingOfAFizzLiesBesideItsWidestReach
//
//	tests: Fizz.Density
//	behaviour: a point at twice the reach of the fizz's box, at its middle height, has no density
//	anti-test of: TestFizzBoundsAreTheColumnAtItsWidest
//	added: 2026-12-10
func TestNothingOfAFizzLiesBesideItsWidestReach(t *testing.T) {
	fizz := shellWeatherFizz(t)
	reach := picked(t, "shell-weather-fizz-reach")
	beside := maths.V(antiFieldsOut*reach, halfway*fizz.Height, nought)
	if got := fizz.Density(beside); got != nought {
		t.Errorf("density %v beside the fizz", got)
	}
}

// TestANarrowFeatherLeavesTheShoulderAlone
//
//	tests: Cloud.Feather
//	behaviour: a feather narrower than a shoulder's distance from the face leaves its density as it was
//	anti-test of: TestCloudFeatherAndWindPreserveTheUnfeatheredInterior
//	added: 2026-12-10
//
// The shoulder's density is the one it had with no feather.
func TestANarrowFeatherLeavesTheShoulderAlone(t *testing.T) {
	box := maths.NewBox(maths.V(0, 0, 0), maths.V(8, 8, 8))
	weather := NewWeather(2, 0, 1, 7, maths.XAxis)
	cloud, err := NewCloud(weather, box, 0, 8)
	if err != nil {
		t.Fatal(err)
	}
	shoulder := maths.V(0.5, 2, 2)
	before := cloud.Density(shoulder)
	if err := cloud.Feather(antiFieldsNarrowFeather); err != nil {
		t.Fatal(err)
	}
	if got := cloud.Density(shoulder); got != before {
		t.Errorf("a narrow feather changed the shoulder: %g to %g", before,
			got)
	}
}

// TestAnUnlockedSkyKeepsItsStormsOffTheTerminator
//
//	tests: CloudWeather.Locking
//	behaviour: a sky that is not locked, turned as the polar one is, has storms off the terminator ring
//	anti-test of: TestPolarCloudWeatherKeepsStormsOnTheTerminator
//	added: 2026-12-10
//
// Storms that are not all on the terminator's ring are the contrast to the
// polar locked sky, which keeps them all there.
func TestAnUnlockedSkyKeepsItsStormsOffTheTerminator(t *testing.T) {
	clouds := Clouds{Toward: maths.YAxis, HasTurn: true, Turn: 0.75}
	weather := clouds.Weather()
	off := false
	for _, storm := range weather.Storms {
		away := math.Acos(storm.Centre.Dot(weather.Toward))
		off = off || math.Abs(away-weather.LockedStorm) > lockedStormSpread
	}
	if !off {
		t.Error("every storm of a sky that turns is on the terminator")
	}
}

// TestABentPlumeIsThinnerOffItsCentreline
//
//	tests: Bent.Density
//	behaviour: a point far off the centreline of the bent plume has less density than a point on it
//	anti-test of: TestBentPlumeUsesTheFarVerticalSpreadAndAuthoredScattering
//	added: 2026-12-10
func TestABentPlumeIsThinnerOffItsCentreline(t *testing.T) {
	stack, err := NewStack(1, 0, 2, 3, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	plume, err := NewBent(stack, 1200, 1800)
	if err != nil {
		t.Fatal(err)
	}
	on := plume.Density(maths.V(antiFieldsDistance, 0, 0))
	off := plume.Density(maths.V(antiFieldsDistance, antiFieldsLateral, 0))
	if !(off < on) {
		t.Errorf("off the centreline %g, on it %g", off, on)
	}
}

// TestAVerticalPropellerHasNoSpanForARayBesideItsShaft
//
//	tests: PropellerCavitation.Span
//	behaviour: a ray parallel to the vertical shaft but far beside it has no clip
//	anti-test of: TestVerticalPropellerKeepsAClipAndAnAdvectedFilament
//	added: 2026-12-10
func TestAVerticalPropellerHasNoSpanForARayBesideItsShaft(t *testing.T) {
	config := propellerCavitationConfigNamed(t, "standard")
	config.Axis = maths.YAxis
	field, err := NewPropellerCavitation(config)
	if err != nil {
		t.Fatal(err)
	}
	beside := config.Origin.Add(maths.V(antiFieldsBeside, nought, nought))
	ray := maths.NewRay(beside, maths.YAxis)
	if _, _, ok := field.Span(ray, 0, 2*config.LengthM); ok {
		t.Error("a ray far beside the shaft has a span")
	}
}

// TestARayAboveAColumnHasNoSpanInTheClearCloudAroundIt
//
//	tests: ClearCloud.Span
//	behaviour: a ray above the column a clear cloud wraps has no span
//	anti-test of: TestClearCloudKeepsAnalyticSpanOrUsesTheFieldBox
//	added: 2026-12-10
func TestARayAboveAColumnHasNoSpanInTheClearCloudAroundIt(t *testing.T) {
	column := Fizz{Radius: 0.5, Height: 2, Thick: 1, Rise: 2}
	cloud, err := NewClearCloud(column)
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.NewRay(maths.V(-3, antiFieldsAbove, 0), maths.XAxis)
	if _, _, ok := cloud.Span(ray, 0, 6); ok {
		t.Error("a ray above the column has a span in the clear cloud")
	}
}

// TestAnEnvelopeThatIsNeitherOverflowedNorCollapsedIsAccepted
//
//	tests: NewSedimentPlume
//	behaviour: the plume whose configuration the refusals alter is accepted as it stands
//	anti-test of: TestSedimentRejectsOverflowedAndCollapsedEnvelopes
//	added: 2026-12-10
func TestAnEnvelopeThatIsNeitherOverflowedNorCollapsedIsAccepted(
	t *testing.T) {
	plume, err := NewSedimentPlume(sedimentConfig(t, "fade"))
	if err != nil || plume == nil {
		t.Fatalf("plume %v, error %v", plume, err)
	}
}

// TestAnAerosolInStillAirIsNotCarried
//
//	tests: Aerosol.Tick
//	behaviour: an aerosol over a layer with no wind has the same density at each place after a tick
//	anti-test of: TestAerosolAdvectsWhileRetainingItsGasAndExponent
//	added: 2026-12-10
func TestAnAerosolInStillAirIsNotCarried(t *testing.T) {
	weather := NewWeather(2, 4, 0.5, 7, maths.V(0, 0, 0))
	box := maths.NewBox(maths.V(0, 0, 0), maths.V(16, 4, 16))
	layer, err := NewLayer(weather, box, func(float64, float64) float64 {
		return 0
	})
	if err != nil {
		t.Fatal(err)
	}
	aerosol, err := NewAbsorbingAerosol(layer, 1, maths.RGB(0.1, 0.2, 0.3))
	if err != nil {
		t.Fatal(err)
	}
	later := aerosol.Tick(time.Second).(*Aerosol)
	for step := range antiFieldsSteps {
		point := maths.V(1+float64(step), 1, 2)
		if later.Density(point) != aerosol.Density(point) {
			t.Fatalf("aerosol in still air moved at %v", point)
		}
	}
}

// TestAChoiceThatIsInTheFileIsReadWithoutAFault
//
//	tests: choice
//	behaviour: a named choice the file holds is read at startup with no panic
//	anti-test of: TestMediumChoicesReportInvalidData
//	added: 2026-12-10
func TestAChoiceThatIsInTheFileIsReadWithoutAFault(t *testing.T) {
	defer func() {
		if got := recover(); got != nil {
			t.Errorf("a named choice panicked with %v", got)
		}
	}()
	choice("cloud-frequency")
}

// TestShellsLeaveNoSpanForARayThatMissesThem
//
//	tests: Aurora.Span
//	behaviour: a ray that runs wide of the shell has no span, in an aurora or in clouds
//	anti-test of: TestShellsClipToTheRequestedRayInterval
//	added: 2026-12-10
func TestShellsLeaveNoSpanForARayThatMissesThem(t *testing.T) {
	ray := maths.NewRay(maths.V(-10, antiFieldsFar, 0), maths.XAxis)
	for name, shell := range map[string]Spanner{
		"aurora": Aurora{Radius: 4, High: 2},
		"clouds": Clouds{Radius: 4, High: 2}} {
		if _, _, ok := shell.Span(ray, 5, 15); ok {
			t.Errorf("%s: a ray wide of the shell has a span", name)
		}
	}
}

// TestRoundVolumesAcceptRaysThroughTheirMiddle
//
//	tests: Disc.Span, Jet.Span, Tail.Span
//	behaviour: a ray through the middle of a disc, a jet or a tail has a span; one at a corner has none
//	anti-test of: TestRoundVolumesRejectBoxCornerRays
//	added: 2026-12-10
//
// The ray through the box corner has none.
func TestRoundVolumesAcceptRaysThroughTheirMiddle(t *testing.T) {
	for name, test := range map[string]struct {
		field Medium
		y     float64
	}{
		"disc": {Disc{Outer: 4, Thick: 2}, 0},
		"jet":  {Jet{Length: 4, Base: 1, Thick: 1}, 1},
		"tail": {Tail{Length: 4, Base: 1, Thick: 1}, 1}} {
		radius := test.field.Bounds().Max.X
		ray := maths.NewRay(maths.V(-antiFieldsOut*radius, test.y, 0),
			maths.XAxis)
		if _, _, ok := test.field.(Spanner).Span(ray, 0, antiFieldsFar); !ok {
			t.Errorf("%s: a ray through the middle has no span", name)
		}
	}
}

// TestSpansAcceptTheJetPastItsBaseAndTheTailAlongIt
//
//	tests: Jet.Span, Tail.Span
//	behaviour: a jet that starts at its origin and a tail, each met by a ray along its length, have a span
//	anti-test of: TestSpansRefuseTheEmptyJetBaseAndTheSpaceBelowATail
//	added: 2026-12-10
func TestSpansAcceptTheJetPastItsBaseAndTheTailAlongIt(t *testing.T) {
	jet := Jet{Length: 5, Base: 2, Thick: 1}
	ray := maths.NewRay(maths.V(-5, antiFieldsAlong, 0), maths.XAxis)
	if _, _, ok := jet.Span(ray, 0, 10); !ok {
		t.Error("a ray through a jet that starts at its origin missed it")
	}
	tail := Tail{Length: 5, Base: 2, Thick: 1}
	if _, _, ok := tail.Span(ray, 0, 10); !ok {
		t.Error("a ray along the tail missed it")
	}
}

// TestASpanBeyondTheEndOfAClippedRayIsNotFound
//
//	tests: Puff.Span
//	behaviour: a ray asked only from past the far end of the span a sphere has is not found in it
//	anti-test of: TestSphericalMediumSpansContainPositiveDistanceOnly
//	added: 2026-12-10
func TestASpanBeyondTheEndOfAClippedRayIsNotFound(t *testing.T) {
	row := readSheet(t, aSphereIntervalContractsFile).row(t,
		aSphereIntervalContractsFile, "a-sphere-interval-contracts-clipped")
	puff := Puff{Radius: picked(t, "a-sphere-interval-contracts-radius"),
		Thick: picked(t, "a-sphere-interval-contracts-thick")}
	ray := aSphereIntervalContractsRay(t, row)
	near := cell(t, row, "leave") + antiFieldsGap
	if _, _, ok := puff.Span(ray, near, near+antiFieldsGap); ok {
		t.Error("a span past the sphere's far end was found")
	}
}

// TestTheRecordingTellsOnePuffFromAnother
//
//	tests: package
//	behaviour: the digest the recording keeps of a puff differs from that of a puff of another radius
//	anti-test of: TestEveryMediumIsRecorded
//	added: 2026-12-10
func TestTheRecordingTellsOnePuffFromAnother(t *testing.T) {
	thick := picked(t, "mutants-puff-thick")
	small := digest(Puff{Radius: unity, Thick: thick})
	large := digest(Puff{Radius: antiFieldsRadius, Thick: thick})
	if maps.Equal(small, large) {
		t.Error("the digest does not tell a puff from a larger one")
	}
}
