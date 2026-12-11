package maths_test

import (
	_ "embed"
	"testing"

	"github.com/janearc/puzzlemouth/yamlfile"
	"github.com/slayer-engine/scrith/maths"
)

//go:embed testdata/segment-box.yaml
var segmentBoxRaw []byte

// TestSegmentBoxRetainsBothEndpointsAndMargin
//
//	tests: SegmentBox
//	behaviour: the box of a segment is the fixture's expected box with its margin, whichever endpoint comes first
//	added: 2026-11-09
func TestSegmentBoxRetainsBothEndpointsAndMargin(test *testing.T) {
	var fixture struct {
		From     maths.Vec `json:"from"`
		To       maths.Vec `json:"to"`
		Margin   float64   `json:"margin"`
		Expected maths.Box `json:"expected"`
	}
	if err := yamlfile.Read("testdata/segment-box.yaml", segmentBoxRaw, &fixture); err != nil {
		test.Fatal(err)
	}
	forward := maths.SegmentBox(fixture.From, fixture.To, fixture.Margin)
	reverse := maths.SegmentBox(fixture.To, fixture.From, fixture.Margin)
	if forward != fixture.Expected || reverse != fixture.Expected {
		test.Fatal("segment bound changed with endpoint order", forward, reverse)
	}
}
