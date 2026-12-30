// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package cue_test

import (
	"errors"
	"io"
	"math"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/slayer-engine/scrith/scene/cue"
)

// full is a sheet with something of everything in it.
func full() cue.Sheet {
	torn := .5
	return cue.Sheet{Version: cue.Version, Seconds: 9,
		Listener: []cue.Spot{{Place: [3]float64{0, 2, 0}}},
		Makers: []cue.Maker{{
			Who: "wyvern", Kind: "wyvern", Long: 24, Span: 36, Tall: 6, Tonnes: 14, Torn: &torn,
			Many: 2, Wide: 8, Loud: -3,
			Path:    []cue.Spot{{At: 0, Place: [3]float64{1, 2, 3}}},
			Beats:   []cue.Moment{{At: 1, For: 2, Force: .5}},
			Calls:   []cue.Call{{Moment: cue.Moment{At: 2}, Say: "roar", Words: "Go.", Seed: 4}},
			Breaths: []cue.Breath{{Moment: cue.Moment{At: 3, For: 1}, Of: "fire"}},
			Touches: []cue.Touch{{Moment: cue.Moment{At: 4}, On: "ash"}},
			Sheds:   []cue.Shed{{At: 5, Size: 1}},
			Sounds:  []cue.Extra{{Moment: cue.Moment{At: 6}, What: "gate", Size: 2, Count: 3}},
			Gape:    []cue.Open{{At: 7, Open: .2}},
		}, {Who: "nobody"}},
	}
}

// TestASheetIsReadAsItWasWritten
//
//	tests: Write, Read
//	behaviour: every field of a sheet comes back as it was written
//	ft:id=scene.cue.a_sheet_is_read_as_it_was_written
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestASheetIsReadAsItWasWritten(t *testing.T) {
	t.Parallel()
	var written strings.Builder
	if err := cue.Write(&written, full()); err != nil {
		t.Fatal(err)
	}
	read, err := cue.Read(strings.NewReader(written.String()))
	if err != nil || !reflect.DeepEqual(read, full()) {
		t.Errorf("%v: %+v, from %s", err, read, written.String())
	}
}

// TestWhatIsNotKnownIsRefusedByName
//
//	tests: Read
//	behaviour: a version that isn't 1, or none, and a field there isn't, anywhere in the
//	sheet, are refused by name
//	ft:id=scene.cue.what_is_not_known_is_refused_by_name
//	ft:role=robustness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestWhatIsNotKnownIsRefusedByName(t *testing.T) {
	t.Parallel()
	for text, named := range map[string]string{
		`{"version": 2, "seconds": 3, "scent": 1}`: "version 2",
		`{"seconds": 3}`: "version 0",
		`{"version": 1, "seconds": 3, "scent": 1}`:                                      "scent",
		`{"version": 1, "seconds": 3, "makers": [{"who":"a","hue":1}]}`:                 "hue",
		`{"version": 1, "seconds": 3, "makers": [{"who":"a", "beats": [{"loud": 1}]}]}`: "loud",
		`{"version": 1, "Seconds": 3}`:                                                  "Seconds",
		`{"version": 1`:                                                                 "EOF",
		``:                                                                              "EOF",
		`{"version": "one"}`:                                                            "version",
		`{"version": 1, "seconds": 3} {}`:                                               "after",
	} {
		_, err := cue.Read(strings.NewReader(text))
		if !errors.Is(err, cue.ErrSheet) || !strings.Contains(err.Error(), named) {
			t.Errorf("%s: wanted %q, and it says %v", text, named, err)
		}
	}
}

// TestWhatCannotBeIsRefused
//
//	tests: Sheet.Check, Write
//	behaviour: a number out of reach, or a name that can't be a file's, is refused with
//	the maker's name, and such a sheet is not written
//	ft:id=scene.cue.what_cannot_be_is_refused
//	ft:role=robustness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestWhatCannotBeIsRefused(t *testing.T) {
	t.Parallel()
	bad := -1.
	for named, change := range map[string]func(*cue.Sheet, *cue.Maker){
		"version 3":             func(s *cue.Sheet, _ *cue.Maker) { s.Version = 3 },
		"a shot of 0.1":         func(s *cue.Sheet, _ *cue.Maker) { s.Seconds = .1 },
		"a shot of 601":         func(s *cue.Sheet, _ *cue.Maker) { s.Seconds = 601 },
		"a shot of NaN":         func(s *cue.Sheet, _ *cue.Maker) { s.Seconds = math.NaN() },
		`maker 1 is called ""`:  func(_ *cue.Sheet, m *cue.Maker) { m.Who = "" },
		`"../a"`:                func(_ *cue.Sheet, m *cue.Maker) { m.Who = "../a" },
		`".a"`:                  func(_ *cue.Sheet, m *cue.Maker) { m.Who = ".a" },
		"two makers":            func(_ *cue.Sheet, m *cue.Maker) { m.Who = "nobody" },
		`"NoBody" and "nobody"`: func(_ *cue.Sheet, m *cue.Maker) { m.Who = "NoBody" },
		"wyvern: a size":        func(_ *cue.Sheet, m *cue.Maker) { m.Long = -1 },
		"wyvern: a size, many":  func(_ *cue.Sheet, m *cue.Maker) { m.Tonnes = math.Inf(1) },
		"many or loud":          func(_ *cue.Sheet, m *cue.Maker) { m.Many = 2e6 },
		"size, many or loud":    func(_ *cue.Sheet, m *cue.Maker) { m.Loud = 41 },
		"torn -1":               func(_ *cue.Sheet, m *cue.Maker) { m.Torn = &bad },
		"a beat at 10 s":        func(_ *cue.Sheet, m *cue.Maker) { m.Beats[0].At = 10 },
		"beat at 1 s lasts":     func(_ *cue.Sheet, m *cue.Maker) { m.Beats[0].For = .01 },
		"the call at 2 s":       func(_ *cue.Sheet, m *cue.Maker) { m.Calls[0].Force = 2 },
		"a breath at -1":        func(_ *cue.Sheet, m *cue.Maker) { m.Breaths[0].At = -1 },
		"the touch at 4 s":      func(_ *cue.Sheet, m *cue.Maker) { m.Touches[0].For = 601 },
		"a shed at 11":          func(_ *cue.Sheet, m *cue.Maker) { m.Sheds[0].At = 11 },
		"feather at 5 s is 0":   func(_ *cue.Sheet, m *cue.Maker) { m.Sheds[0].Size = 0 },
		"the sound at 6 s":      func(_ *cue.Sheet, m *cue.Maker) { m.Sounds[0].Force = -1 },
	} {
		sheet := full()
		change(&sheet, &sheet.Makers[0])
		var written strings.Builder
		err := cue.Write(&written, sheet)
		if !errors.Is(err, cue.ErrSheet) || !strings.Contains(err.Error(), named) {
			t.Errorf("wanted %q, and it says %v", named, err)
		}
		if written.Len() > 0 {
			t.Errorf("%s: it was written", named)
		}
	}
	sheet := full()
	sheet.Makers[0].Path[0].Place[1] = math.NaN()
	if err := cue.Write(&strings.Builder{}, sheet); !errors.Is(err, cue.ErrSheet) {
		t.Errorf("a place that is no number: %v", err)
	}
}

// TestWhatCannotBeReadOrWritten
//
//	tests: Read, Write
//	behaviour: a reader or a writer that fails is said to have failed
//	ft:id=scene.cue.what_cannot_be_read_or_written
//	ft:role=robustness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-27
func TestWhatCannotBeReadOrWritten(t *testing.T) {
	t.Parallel()
	broken := errors.New("broken")
	if _, err := cue.Read(iotest.ErrReader(broken)); !errors.Is(err, broken) {
		t.Errorf("reading: %v", err)
	}
	read, write := io.Pipe()
	if err := read.CloseWithError(broken); err != nil {
		t.Fatal(err)
	}
	if err := cue.Write(write, full()); !errors.Is(err, broken) {
		t.Errorf("writing: %v", err)
	}
}
