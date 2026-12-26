package arid

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/elements/water/foam"
	"github.com/slayer-engine/scrith/elements/water/wake"
	"github.com/slayer-engine/scrith/elements/water/whitecap"
	"github.com/slayer-engine/scrith/maths"
)

// foamingPassage is the plank going east twice as fast as planked has it,
// through water that takes eight times the foam the sea does.
func foamingPassage(t *testing.T) Passage {
	t.Helper()
	body, err := plankBody()
	if err != nil {
		t.Fatal(err)
	}
	raised, err := body.Raise(5, wake.Water{Foams: 8, Lasts: 1})
	if err != nil {
		t.Fatal(err)
	}
	return Passage{Raised: raised, East: 40, South: -25, Heading: math.Pi / 2}
}

// whitened is the share of a square metre about a place that shows as foam.
func whitened(sea *Sea, east, south float64) float64 {
	const looks = 20
	var all float64
	for index := range looks * looks {
		off, down := float64(index%looks), float64(index/looks)
		all += sea.White(maths.V(east+(off+0.5)/looks-0.5, 0,
			south+(down+0.5)/looks-0.5), 0.01).Share
	}
	return all / looks / looks
}

// TestASeaShowsTheFoamItsBodiesLeave
//
//	tests: Sea.White, Passage.In
//	behaviour: it lies behind a body and none before it, and two leave more
//	anti-test of: TestLaceGoesWithTheWaterUnderIt
//	added: 2026-12-23
func TestASeaShowsTheFoamItsBodiesLeave(t *testing.T) {
	going := foamingPassage(t)
	once := crossedBy(t, stillSea(t), going)
	astern, before := whitened(once, 37, -24.8), whitened(once, 43, -25)
	if !(astern > 0.1) || before != 0 {
		t.Errorf("%g of the water astern is white, and %g of it before", astern,
			before)
	}
	twice := crossedBy(t, once, going)
	if more := whitened(twice, 37, -24.8); !(more > 1.1*astern) {
		t.Errorf("one body whitens %g, and two there only %g", astern, more)
	}
}

// carriedSea is a level sea of bands that each carry all its water the same
// way, so far east and north.
func carriedSea(t *testing.T, pushes ...[2]float64) *Sea {
	t.Helper()
	var bands []oceantex.WaveCascade
	for index, push := range pushes {
		level := func() []float64 { return make([]float64, 4) }
		bands = append(bands, oceantex.WaveCascade{Reach: 1,
			Field: &oceantex.Field{N: 2, Extent: 8 / float64(index+1),
				Height: level(), SlopeX: level(), SlopeY: level(),
				PushX:     slices.Repeat([]float64{push[0]}, 4),
				PushY:     slices.Repeat([]float64{push[1]}, 4),
				StretchXX: level(), StretchXY: level(), StretchYY: level()}})
	}
	sea, err := seaOf(bands)
	if err != nil {
		t.Fatal(err)
	}
	return sea
}

// rested is where the water at a place lies when no band has moved it.
func rested(sea *Sea, east, south float64) (restEast, restSouth float64) {
	for band := range sea.bands {
		east, south = sea.under(band, east, south)
	}
	return east, south
}

// TestLaceGoesWithTheWaterUnderIt
//
//	tests: Sea.under
//	behaviour: it is looked up where the water came from, through every band
//	anti-test of: TestASeaShowsTheFoamItsBodiesLeave
//	added: 2026-12-23
func TestLaceGoesWithTheWaterUnderIt(t *testing.T) {
	if east, south := rested(stillSea(t), 3, 4); east != 3 || south != 4 {
		t.Errorf("still water at 3, 4 lies at %g, %g", east, south)
	}
	sea := carriedSea(t, [2]float64{0.5, -0.25}, [2]float64{0.125, 0.75})
	var carriedEast, carriedNorth float64
	for _, band := range sea.bands {
		carriedEast += band.PushX[0]
		carriedNorth += band.PushY[0]
	}
	east, south := rested(sea, 3, 4)
	if carriedEast == 0 || math.Abs(east-(3-carriedEast)) > 1e-12 ||
		math.Abs(south-(4+carriedNorth)) > 1e-12 {
		t.Errorf("water carried %g east and %g north lay at %g, %g",
			carriedEast, carriedNorth, east, south)
	}
}

// strewnCaps are whitecaps on the second band of carriedSea alone: a square of
// four metres with foam on one sample in three.
func strewnCaps() *whitecap.Caps {
	lies := make([]foam.Foam, 64)
	for at := range lies {
		if at%3 == 0 {
			lies[at] = foam.Foam{Brief: 1.5, Lasting: 0.3}
		}
	}
	return &whitecap.Caps{Wind: foam.Wind{Cos: 1},
		Sheets: []*foam.Sheet{nil, foam.NewSheet(4, lies)}}
}

// TestWhitecapsGoWithTheWaterTheyLieOn
//
//	tests: Sea.Capped, Sea.White
//	behaviour: a band's caps are looked up where that band and the longer took the water from
//	anti-test of: TestACappedSeaStandsAsItDid
//	added: 2026-12-24
func TestWhitecapsGoWithTheWaterTheyLieOn(t *testing.T) {
	caps := strewnCaps()
	sea := carriedSea(t, [2]float64{0.5, -0.25}, [2]float64{0.125, 0.75},
		[2]float64{0.3, 0.2}).Capped(caps)
	const width = 0.01
	white := 0
	for look := range 40 {
		east, south := 0.37*float64(look), -0.23*float64(look)
		overEast, overSouth := sea.under(0, east, south)
		overEast, overSouth = sea.under(1, overEast, overSouth)
		restEast, restSouth := rested(sea, east, south)
		want := caps.Lying(1, overEast, overSouth, width).
			Laced(restEast, restSouth, width)
		if got := sea.White(maths.V(east, 0, south), width); got != want {
			t.Fatalf("at %g, %g it shows %v, not %v", east, south, got, want)
		}
		if want.Share > 0 {
			white++
		}
	}
	if white < 5 {
		t.Errorf("only %d looks met any foam", white)
	}
	bodied := crossedBy(t, sea, foamingPassage(t))
	if alone, both := whitened(sea, 37, -24.8), whitened(bodied, 37,
		-24.8); !(both > alone) {
		t.Errorf("a body leaves %g of it white, and %g was", both, alone)
	}
}

// TestACappedSeaStandsAsItDid
//
//	tests: Sea.Capped, Sea.Pack, Sea.White
//	behaviour: caps preserve height through crossings and packing and show nothing without breaking
//	anti-test of: TestWhitecapsGoWithTheWaterTheyLieOn
//	added: 2026-12-24
func TestACappedSeaStandsAsItDid(t *testing.T) {
	open, caps := fixtureSea(t), strewnCaps()
	capped := open.Capped(caps)
	for look := range 50 {
		east, south := 1.7*float64(look), -0.9*float64(look)
		if got, want := capped.height(east, south),
			open.height(east, south); got != want {
			t.Fatalf("at %g, %g it stands %g high, and stood %g", east, south,
				got, want)
		}
	}
	if capped.reach != open.reach || capped.steepest != open.steepest ||
		capped.open != open.open {
		t.Error("it reaches or climbs another way than it did")
	}
	for name, sea := range map[string]*Sea{"it": capped,
		"it with a body": crossedBy(t, capped, Passage{Raised: plank(t)})} {
		if live := sea.Pack().Live; live == nil || live.Caps != caps ||
			len(live.Reaches) != len(sea.bands) {
			t.Errorf("%s is packed as %+v", name, live)
		}
	}
	if open.caps != nil || open.Pack().Live != nil {
		t.Error("the sea they were laid on has them too")
	}
	if shown := open.Capped(&whitecap.Caps{}).White(maths.V(3, 0, 4),
		0.01); shown != (foam.Shown{}) {
		t.Errorf("where nothing broke it shows %+v", shown)
	}
}
