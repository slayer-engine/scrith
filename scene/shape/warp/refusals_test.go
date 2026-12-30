package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/materials/fibre"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/drawable"
	"github.com/slayer-engine/scrith/scene/shape/warp"
	"github.com/slayer-engine/scrith/scene/texture"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// saysNo is the head of the tables in the guides of what you're told when the answer is no.
const saysNo = "| It says |"

// quotesOf is the first cell of each row of a page's table of refusals, without its backticks.
func quotesOf(page string) []string {
	var quotes []string
	within := false
	for _, line := range linesOf(page) {
		switch {
		case strings.HasPrefix(line, saysNo):
			within = true
		case !strings.HasPrefix(line, "|"):
			within = false
		case within && !strings.HasPrefix(line, "|---"):
			quotes = append(quotes, strings.Trim(strings.Split(line, "|")[1], " `"))
		}
	}
	return quotes
}

// misquoted is each quote that isn't in what was said when that was brought about, and each thing
// that was said and has no quote.
func misquoted(quotes []string, said map[string]error) []string {
	var wrong []string
	for _, quote := range quotes {
		if err := said[quote]; err == nil || !strings.Contains(err.Error(), quote) {
			wrong = append(wrong, quote)
		}
	}
	for quote := range said {
		if !slices.Contains(quotes, quote) {
			wrong = append(wrong, quote)
		}
	}
	return wrong
}

// curveRefusals is what NewCurve says no to, by the words the guides quote.
func curveRefusals() map[string]error {
	from := warp.Knot{Tangent: maths.YAxis}
	line := func(up, tangent, to maths.Vec) error {
		_, err := warp.NewCurve([]warp.Knot{from, {Point: to, Tangent: tangent}}, up)
		return err
	}
	_, alone := warp.NewCurve([]warp.Knot{from}, maths.ZAxis)
	return map[string]error{
		"curve needs at least two knots":            alone,
		"knot has nonfinite vector":                 line(maths.ZAxis, maths.YAxis, maths.V(math.NaN(), 1, 0)),
		"curve has degenerate tangent":              line(maths.ZAxis, maths.V(0, 6, 0), maths.YAxis),
		"up is nearly collinear with start tangent": line(maths.YAxis, maths.YAxis, maths.YAxis),
	}
}

// sweepRefusals is what NewSweep says no to: a hoop that comes back near its own mouth, a hairpin,
// and pipes with the wrong ends.
func sweepRefusals(t *testing.T) map[string]error {
	t.Helper()
	pipe := func(outer, inner float64, ends warp.EndStyle, knots ...warp.Knot) error {
		line, err := warp.NewCurve(knots, maths.ZAxis)
		if err != nil {
			t.Fatal(err)
		}
		_, err = warp.NewSweep(warp.SweepSpec{Curve: line, OuterRadius: outer, InnerRadius: inner, Ends: ends})
		return err
	}
	from, along := warp.Knot{Tangent: maths.YAxis}, warp.Knot{Point: maths.YAxis, Tangent: maths.YAxis}
	round := warp.Knot{Point: maths.V(0.3, 0.3, 0), Tangent: maths.V(0.3, 0, 0)}
	hoop := []warp.Knot{
		{Tangent: maths.V(0, 1.2, 0)}, {Point: maths.V(0.6, 0.6, 0), Tangent: maths.V(1.2, 0, 0)},
		{Point: maths.V(1.2, 0, 0), Tangent: maths.V(0, -1.2, 0)}, {Point: maths.V(0.6, -0.6, 0), Tangent: maths.V(-1.2, 0, 0)},
		{Point: maths.V(0.22, -0.05, 0), Tangent: maths.V(0, 0.5, 0)},
	}
	loop := []warp.Knot{{Tangent: maths.V(0, 1.02, 0)}, {Point: maths.V(0.12, 0.12, 0), Tangent: maths.V(1.02, 0, 0)}}
	return map[string]error{
		"bend radius pinches sweep wall":          pipe(0.5, 0.4, warp.OpenEnds, from, round),
		"sweep overlaps itself":                   pipe(0.006, 0.0045, warp.OpenEnds, loop...),
		"curve re-enters end trim zone":           pipe(0.1, 0.08, warp.OpenEnds, hoop...),
		"open ends require positive inner radius": pipe(0.1, 0, warp.OpenEnds, from, along),
		"too short for closed wall":               pipe(2, 1, warp.ClosedEnds, from, along),
	}
}

// skinRefusals is what NewCoonsShell and SlotArray say no to.
func skinRefusals(t *testing.T) map[string]error {
	t.Helper()
	skin := func(left, thick float64) error {
		south, southErr := arch(0.12)
		north, northErr := arch(-0.12)
		west, westErr := side(left, -0.04)
		east, eastErr := side(0.065, 0.04)
		for _, err := range []error{southErr, northErr, westErr, eastErr} {
			if err != nil {
				t.Fatal(err)
			}
		}
		_, err := warp.NewCoonsShell(warp.CoonsShellSpec{South: south, North: north, West: west, East: east,
			Thickness: thick, Direction: warp.ShellInward})
		return err
	}
	_, slots := warp.SlotArray(warp.SlotArraySpec{StartU0: 0.8, StartU1: 0.8, StartV1: 1, StepU: 0.5, Count: 2,
		Width: 0.01, Depth: 0.01})
	return map[string]error{
		"Coons boundary curves do not meet at corners": skin(-0.060, 0.003),
		"reduce thickness to":                          skin(-0.065, 0.060),
		"endpoints must lie in [0, 1]":                 slots,
	}
}

// cardRefusals is what the graphics card won't draw of the lamp's shade, by the words that the guide
// quotes.
func cardRefusals(t *testing.T) map[string]error {
	t.Helper()
	shade, err := shadeSkin()
	if err != nil {
		t.Fatal(err)
	}
	cubes, err := voxel.New(maths.V(2, 2, 2), 0.01)
	if err != nil {
		t.Fatal(err)
	}
	of := func(look thing.Material) error {
		return drawable.Check(&thing.Thing{Shape: shade, Material: &look})
	}
	return map[string]error{
		"CPU-only rough mirror":              of(thing.Material{Bumps: 0.1}),
		"CPU-only fibre scattering":          of(thing.Material{Fibre: &fibre.Model{}}),
		"CPU-only procedural surface finish": of(thing.Material{Finish: texture.NewCover(maths.Grey(0.5), 0)}),
		"not a mesh, which is CPU-only":      of(thing.Material{Pane: true, Through: 0.9}),
		"a voxel grid":                       drawable.Check(&thing.Thing{Shape: cubes}),
	}
}

// quoting holds the table of refusals on a page to what was really said.
func quoting(t *testing.T, page string, said map[string]error) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "doc", page))
	if err != nil {
		t.Fatal(err)
	}
	quotes := quotesOf(string(raw))
	if len(quotes) == 0 {
		t.Fatalf("%s: there's no table of refusals on it", page)
	}
	for _, quote := range misquoted(quotes, said) {
		t.Errorf("%s: %q, but what was said is %v", page, quote, said[quote])
	}
}

// TestTheGuidesQuoteWhatIsSaid
//
//	tests: NewCurve, NewSweep, NewCoonsShell, SlotArray
//	behaviour: each row of the guides' tables of refusals quotes a refusal brought about here
//	added: 2026-12-28
//
//	ft:id=warp.guides.quote_what_is_said
//	ft:role=correctness
//	ft:inputs=fixture:doc
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGuidesQuoteWhatIsSaid(t *testing.T) {
	t.Parallel()
	said := curveRefusals()
	maps.Copy(said, sweepRefusals(t))
	maps.Copy(said, skinRefusals(t))
	quoting(t, "warp-refining-assets.md", said)
	quoting(t, "warp-on-gpu.md", cardRefusals(t))
}

// TestAWrongQuoteIsCaught
//
//	tests: NewCurve
//	behaviour: a row that nobody says is found, and so is a refusal with no row
//	anti-test of: TestTheGuidesQuoteWhatIsSaid
//	added: 2026-12-28
//
//	ft:id=warp.guides.a_wrong_quote_is_caught
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAWrongQuoteIsCaught(t *testing.T) {
	t.Parallel()
	said := curveRefusals()
	delete(said, "knot has nonfinite vector")
	delete(said, "up is nearly collinear with start tangent")
	page := saysNo + " What's wrong |\n|---|---|\n| `curve needs at least two knots` | one |\n| `the curve is sad` | two |\n\nwords\n"
	wrong := misquoted(quotesOf(page), said)
	slices.Sort(wrong)
	if want := []string{"curve has degenerate tangent", "the curve is sad"}; !slices.Equal(wrong, want) {
		t.Errorf("found %q, wanted %q", wrong, want)
	}
}
