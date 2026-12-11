//go:build draw

package cheeptune

import "testing"

// zappyLoud is, for each piece, a part its plan calls loud and the parts
// it must measure louder than, by breakOver.
var zappyLoud = map[string]struct {
	loud  string
	quiet []string
}{
	"zappy-ident":         {"behind", []string{"hello"}},
	"zappy-ident-falling": {"behind", []string{"hello"}},
	"zappy-bed-ominous":   {"the-fact", []string{"low", "held-breath"}},
	"zappy-bed-awe":       {"arrival", []string{"looking-up", "wider"}},
	"zappy-big-minor":     {"return", []string{"plain", "silence"}},
	"zappy-big-phrygian":  {"return", []string{"plain", "silence"}},
	"zappy-engine":        {"home", []string{"thin", "silence"}},
}

// TestEveryZappyPieceIsLoudWhereItsPlanSays
//
//	tests: OpenTune, CutSheet.Spans, Piece.At
//	behaviour: every zappy piece measures at least twice as loud in its loud part as in each quiet one
//	added: 2026-11-14
func TestEveryZappyPieceIsLoudWhereItsPlanSays(t *testing.T) {
	for name, want := range zappyLoud {
		levels := spanLevels(t, name)
		for _, quiet := range want.quiet {
			if levels[want.loud] < breakOver*levels[quiet] {
				t.Errorf("%s: %q measures %.3f and %q %.3f; the plan "+
					"says the first is the louder", name, want.loud,
					levels[want.loud], quiet, levels[quiet])
			}
		}
	}
}

// TestNoQuietPartOfAZappyPieceIsLoudAsItsLoudPart
//
//	tests: OpenTune, CutSheet.Spans, Piece.At
//	behaviour: no quiet part of a zappy piece measures as loud as the part its plan calls loud
//	anti-test of: TestEveryZappyPieceIsLoudWhereItsPlanSays
//	added: 2026-12-10
func TestNoQuietPartOfAZappyPieceIsLoudAsItsLoudPart(t *testing.T) {
	for name, want := range zappyLoud {
		levels := spanLevels(t, name)
		for _, quiet := range want.quiet {
			if levels[quiet] >= levels[want.loud] {
				t.Errorf("%s: the quiet part %q measures %.3f, as loud "+
					"as %q at %.3f", name, quiet, levels[quiet],
					want.loud, levels[want.loud])
			}
		}
	}
}

// TestTheBigPiecesBreakIsNearSilence
//
//	tests: OpenTune, CutSheet.Spans, Piece.At
//	behaviour: the big pieces' break measures under a tenth of the part before it
//	added: 2026-11-14
func TestTheBigPiecesBreakIsNearSilence(t *testing.T) {
	for _, name := range []string{"zappy-big-minor", "zappy-big-phrygian"} {
		levels := spanLevels(t, name)
		if levels["silence"]*silenceUnder > levels["destruction"] {
			t.Errorf("%s: the break measures %.3f against %.3f before "+
				"it; the plan says near silence", name, levels["silence"],
				levels["destruction"])
		}
	}
}

// TestThePartBeforeTheBigPiecesBreakIsNotSilent
//
//	tests: OpenTune, CutSheet.Spans, Piece.At
//	behaviour: the part before a big piece's break measures above nought and above the break itself
//	anti-test of: TestTheBigPiecesBreakIsNearSilence
//	added: 2026-12-10
//
// So a tenth is no empty claim.
func TestThePartBeforeTheBigPiecesBreakIsNotSilent(t *testing.T) {
	for _, name := range []string{"zappy-big-minor", "zappy-big-phrygian"} {
		levels := spanLevels(t, name)
		if levels["destruction"] <= 0 ||
			levels["destruction"] <= levels["silence"] {
			t.Errorf("%s: the part before the break measures %.3f and "+
				"the break %.3f", name, levels["destruction"],
				levels["silence"])
		}
	}
}

// silenceUnder is how many times quieter than the part before it the big
// piece's break must measure. Picked by the composer, 2026-11-12: a
// tenth is twenty decibels down.
const silenceUnder = 10.0
