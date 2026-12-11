package titan

import (
	"errors"
	"math"
	"testing"

	"github.com/janearc/celestial/grissom/mesh"
	"github.com/slayer-engine/scrith/elements/earth/titan/mocks"
	"go.uber.org/mock/gomock"
)

// TestKindsSayWhatTheyAre
//
//	tests: kind.String
//	behaviour: measured ground says measured and made ground says generated
//	added: 2026-11-18
func TestKindsSayWhatTheyAre(t *testing.T) {
	if measured.String() != "measured" || Generated.String() != "generated" {
		t.Errorf("kinds are %q and %q", measured.String(), Generated.String())
	}
}

// TestADirectionThatIsNotAPlaceStopsTheProgram
//
//	tests: vector.point
//	behaviour: a direction with no number in it is a fault, not a refusal
//	added: 2026-11-18
func TestADirectionThatIsNotAPlaceStopsTheProgram(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("a direction of NaN gave a place")
		}
	}()
	vector{x: math.NaN(), y: math.NaN(), z: math.NaN()}.point()
}

// provide is a mocked Provider that answers as the two functions say, for
// as many readings as it is asked. The mock is titan's generated one.
func provide(t *testing.T, source string, finest func(mesh.Point) float64,
	height func(mesh.Point) (float64, bool, error)) *mocks.MockProvider {
	t.Helper()
	made := mocks.NewMockProvider(gomock.NewController(t))
	made.EXPECT().Source().Return(source).AnyTimes()
	made.EXPECT().Finest(gomock.Any()).DoAndReturn(finest).AnyTimes()
	made.EXPECT().Height(gomock.Any()).DoAndReturn(height).AnyTimes()
	return made
}

// failing is a mocked map that gives the inner map's heights until its
// at-th reading, which it refuses with err; at of nought is never. The
// count it returns is how many readings were asked.
func failing(t *testing.T, inner *chart, at int,
	err error) (*mocks.MockProvider, *int) {
	t.Helper()
	calls := new(int)
	return provide(t, inner.Source(), inner.Finest,
		func(place mesh.Point) (float64, bool, error) {
			*calls++
			if *calls == at {
				return 0, false, err
			}
			return inner.Height(place)
		}), calls
}

// TestAMapThatFailsAtAnyReadingFailsTheGround
//
//	tests: Ground.At
//	behaviour: a map's error at any reading reaches the caller unchanged
//	added: 2026-11-18
func TestAMapThatFailsAtAnyReadingFailsTheGround(t *testing.T) {
	sentinel := errors.New("the map is gone")
	probe, calls := failing(t, &chart{finest: 100, relief: 300, share: 0.6},
		0, nil)
	world := ground(t, probe, 1)
	at := spot(t, 12.3, 4.5)
	if _, err := world.At(at, 20); err != nil {
		t.Fatal(err)
	}
	total := *calls
	if total < 3*(1+2*around) {
		t.Fatalf("a clean run read the map %d times", total)
	}
	for n := 1; n <= total; n++ {
		flaky, _ := failing(t, &chart{finest: 100, relief: 300, share: 0.6},
			n, sentinel)
		if _, err := ground(t, flaky, 1).At(at, 20); !errors.Is(err, sentinel) {
			t.Fatalf("a map failing at reading %d of %d gave %v", n, total, err)
		}
	}
}

// islet is a mocked flat map that is known only at a few places: every other
// place within a tenth of a degree of one of them is not. eastOnly makes
// only the places east of the known one unknown, so a ring round it is
// known on one side.
func islet(t *testing.T, places []mesh.Point, finest float64,
	eastOnly bool) *mocks.MockProvider {
	t.Helper()
	return provide(t, "an islet", func(mesh.Point) float64 { return finest },
		func(at mesh.Point) (float64, bool, error) {
			for _, place := range places {
				near := math.Hypot(at.Lon()-place.Lon(), at.Lat()-place.Lat())
				if near > 0 && near < 0.1 && (!eastOnly ||
					at.Lon() > place.Lon()) {
					return 0, false, nil
				}
			}
			return 0, true, nil
		})
}

// cellCorners is the places at the corners of the face a point falls in.
func cellCorners(t *testing.T, at *mesh.Point) []mesh.Point {
	t.Helper()
	cell, err := mesh.Locate(at, 0)
	if err != nil {
		t.Fatal(err)
	}
	a, b, c := cell.Corners()
	return []mesh.Point{a, b, c}
}

// TestRoughnessIsNoneWhereTheMapKnowsNothingRound
//
//	tests: Ground.differs
//	behaviour: a ring wholly or half unknown gives no roughness and no slope
//	added: 2026-11-18
func TestRoughnessIsNoneWhereTheMapKnowsNothingRound(t *testing.T) {
	at := spot(t, 12.3, 4.5)
	corners := cellCorners(t, at)
	for name, want := range map[string]struct {
		eastOnly bool
		unknown  bool
	}{"wholly unknown": {false, true}, "half unknown": {true, true}, "wholly known": {false, false}} {
		places := corners[1:2]
		if !want.unknown {
			places = nil
		}
		world := ground(t, islet(t, places, 100, want.eastOnly), 1)
		here := vectorOf(corners[1])
		differs, slope, err := world.differs(here, 0, 100)
		if err != nil || differs != 0 || slope != (vector{}) {
			t.Errorf("%s: roughness %v, slope %v, %v; want none of either on flat ground", name, differs, slope, err)
		}
	}
}

// slantHeight is 3 metres for each degree north of the equator.
func slantHeight(at mesh.Point) float64 { return 3 * at.Lat() }

// slanted is a mocked map whose height is slantHeight everywhere and whose
// samples are a hundred metres apart.
func slanted(t *testing.T) *mocks.MockProvider {
	t.Helper()
	return provide(t, "a slanted map",
		func(mesh.Point) float64 { return 100 },
		func(at mesh.Point) (float64, bool, error) {
			return slantHeight(at), true, nil
		})
}

// TestSlopeIsTrustedOnlyWhereTheWholeRingIsKnown
//
//	tests: Ground.differs
//	behaviour: a plane's slope is read with the whole ring, dropped without
//	added: 2026-11-18
func TestSlopeIsTrustedOnlyWhereTheWholeRingIsKnown(t *testing.T) {
	at := spot(t, 12.3, 4.5)
	corners := cellCorners(t, at)
	whole := ground(t, slanted(t), 1)
	here := vectorOf(corners[1])
	height := slantHeight(corners[1])
	_, slope, err := whole.differs(here, height, 100)
	if err != nil || math.Sqrt(slope.dot(slope)) == 0 {
		t.Fatalf("a plane has slope %v, %v", slope, err)
	}
	// 3 metres a degree is 3 / (earth * pi / 180) metres a metre.
	want := 3 / (earth * math.Pi / 180)
	if got := math.Sqrt(slope.dot(slope)); math.Abs(got-want) > want*1e-3 {
		t.Errorf("the slope is %v a metre, want about %v", got, want)
	}
	cut := ground(t, partial(t, corners[1]), 1)
	_, none, err := cut.differs(here, height, 100)
	if err != nil || none != (vector{}) {
		t.Errorf("a ring half known gave slope %v, %v", none, err)
	}
}

// partial is a mocked slanted map with no height east of one place, within
// a tenth of a degree of it.
func partial(t *testing.T, place mesh.Point) *mocks.MockProvider {
	t.Helper()
	return provide(t, "a partly slanted map",
		func(mesh.Point) float64 { return 100 },
		func(at mesh.Point) (float64, bool, error) {
			near := math.Hypot(at.Lon()-place.Lon(), at.Lat()-place.Lat())
			if near > 0 && near < 0.1 && at.Lon() > place.Lon() {
				return 0, false, nil
			}
			return slantHeight(at), true, nil
		})
}

// patchy is a mocked flat map whose samples are no distance apart at the
// corners of one face and a million kilometres apart anywhere else.
func patchy(t *testing.T, corners []mesh.Point) *mocks.MockProvider {
	t.Helper()
	return provide(t, "a patchy map", func(at mesh.Point) float64 {
		for _, corner := range corners {
			if math.Hypot(at.Lon()-corner.Lon(),
				at.Lat()-corner.Lat()) < 1e-6 {
				return 0
			}
		}
		return 1e9
	}, func(mesh.Point) (float64, bool, error) { return 0, true, nil })
}

// TestGroundMadeFromCornersWithNoSpacingAddsNothing
//
//	tests: Ground.At
//	behaviour: corners with no spacing give flat made ground with no noise
//	added: 2026-11-18
func TestGroundMadeFromCornersWithNoSpacingAddsNothing(t *testing.T) {
	at := spot(t, 12.3, 4.5)
	world := ground(t, patchy(t, cellCorners(t, at)), 1)
	got, err := world.At(at, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if got.Kind() != Generated || got.Height() != 0 || got.Made() != 0 {
		t.Errorf("ground made from no spacing: %v, %v m high, %v m made", got.Kind(), got.Height(), got.Made())
	}
}

// TestTheKeptCornersAreClearedWhenTheyReachTheirLimit
//
//	tests: Ground.read
//	behaviour: a full cache of corners is emptied and keeps the one just read
//	added: 2026-11-18
func TestTheKeptCornersAreClearedWhenTheyReachTheirLimit(t *testing.T) {
	world := ground(t, &chart{finest: 100, relief: 300, share: 0.6}, 1)
	for name := range uint64(most) {
		world.kept[name+1<<40] = read{}
	}
	if world.cornersHeld() != most {
		t.Fatalf("the cache holds %d corners", world.cornersHeld())
	}
	place := vectorOf(*spot(t, 12.3, 4.5))
	if _, err := world.read(place, 7); err != nil {
		t.Fatal(err)
	}
	if world.cornersHeld() != 1 {
		t.Errorf("the cache holds %d corners after a full cache was read", world.cornersHeld())
	}
}
