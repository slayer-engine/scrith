// Package cue is a film's cue sheet, cues.json: everything in a shot that can be heard,
// written by what draws the picture and read by what makes the sound. It has the sheet's
// types, reads and writes it, and checks whatever can be checked without knowing which
// creatures and sounds there are. Seconds and metres, y up, in the set's own frame.
//
// A sheet says its version. A version or a field this package doesn't know is refused.
package cue

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strings"
)

// Version is the version of a sheet, and the only one there is.
const Version = 1

// ErrSheet is what every refusal of a sheet wraps.
var ErrSheet = errors.New("cue")

// Sheet is one shot.
type Sheet struct {
	Version  int     `json:"version"`
	Seconds  float64 `json:"seconds"`
	Listener []Spot  `json:"listener,omitempty"`
	Makers   []Maker `json:"makers"`
}

// Spot is where something is at a time.
type Spot struct {
	At    float64    `json:"at"`
	Place [3]float64 `json:"place"`
}

// Moment is anything that begins, lasts and has a force, from 0 to 1.
type Moment struct {
	At    float64 `json:"at"`
	For   float64 `json:"for,omitzero"`
	Force float64 `json:"force,omitzero"`
}

// Call is one thing said: one of a creature's calls, or Words. Seed is another take.
type Call struct {
	Moment
	Say   string `json:"say,omitempty"`
	Words string `json:"words,omitempty"`
	Seed  uint64 `json:"seed,omitzero"`
}

// Breath is one breath of fire, ice or light.
type Breath struct {
	Moment
	Of string `json:"of,omitempty"`
}

// Touch is something coming down on the ground.
type Touch struct {
	Moment
	On string `json:"on,omitempty"`
}

// Shed is a feather let go. Size is its length.
type Shed struct {
	At   float64 `json:"at"`
	Size float64 `json:"size"`
}

// Extra is any sound that has a name, at a time: a gate, a portcullis, a stoop.
type Extra struct {
	Moment
	What  string  `json:"what"`
	Size  float64 `json:"size,omitzero"`
	Count int     `json:"count,omitzero"`
}

// Open is how far a mouth is open at a second.
type Open struct {
	At   float64 `json:"at"`
	Open float64 `json:"open"`
}

// Maker is one thing that can be heard. Its Kind is a creature, or a sound that goes on
// from end to end of the shot, or nothing for a place where Sounds happen. Many is how
// many of it there are, within Wide metres. Loud is decibels over, or under, what the
// mix would make it.
type Maker struct {
	Who     string   `json:"who"`
	Kind    string   `json:"kind,omitempty"`
	Long    float64  `json:"long,omitzero"`
	Span    float64  `json:"span,omitzero"`
	Tall    float64  `json:"tall,omitzero"`
	Tonnes  float64  `json:"tonnes,omitzero"`
	Torn    *float64 `json:"torn,omitzero"`
	Many    int      `json:"many,omitzero"`
	Wide    float64  `json:"wide,omitzero"`
	Loud    float64  `json:"loud,omitzero"`
	Path    []Spot   `json:"path,omitempty"`
	Beats   []Moment `json:"beats,omitempty"`
	Calls   []Call   `json:"calls,omitempty"`
	Breaths []Breath `json:"breaths,omitempty"`
	Touches []Touch  `json:"touches,omitempty"`
	Sheds   []Shed   `json:"sheds,omitempty"`
	Sounds  []Extra  `json:"sounds,omitempty"`
	Gape    []Open   `json:"gape,omitempty"`
}

// The reach of a sheet and what is in it. Each is chosen.
const (
	leastSeconds = .2
	mostSeconds  = 600.0
	leastBeat    = .05 // seconds a beat lasts
	mostMany     = 1e6 // of one maker
	leastLoud    = -90 // decibels
	mostLoud     = 40
	mostFeather  = 20 // metres long
)

// refuse is a refusal of a sheet.
func refuse(format string, values ...any) error {
	return fmt.Errorf("%w: %w", ErrSheet, fmt.Errorf(format, values...))
}

// Read reads a sheet and checks it.
func Read(from io.Reader) (Sheet, error) {
	text, err := io.ReadAll(from)
	if err != nil {
		return Sheet{}, refuse("%w", err)
	}
	// the version first, so that a later sheet is refused as that, and not for a field
	var said struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(text, &said); err != nil {
		return Sheet{}, refuse("%w", err)
	}
	if err := known(said.Version); err != nil {
		return Sheet{}, err
	}
	var sheet Sheet
	if err := json.Unmarshal(text, &sheet, json.RejectUnknownMembers(true)); err != nil {
		return Sheet{}, refuse("%w", err)
	}
	return sheet, sheet.Check()
}

// Write checks a sheet and writes it. One that would not be read back is not written.
func Write(to io.Writer, sheet Sheet) error {
	if err := sheet.Check(); err != nil {
		return err
	}
	text, err := json.Marshal(sheet)
	if err != nil {
		return refuse("%w", err)
	}
	if _, err := to.Write(append(text, '\n')); err != nil {
		return refuse("%w", err)
	}
	return nil
}

// known refuses a version that isn't the one there is.
func known(version int) error {
	if version != Version {
		return refuse("a sheet of version %d; the only one is %d", version, Version)
	}
	return nil
}

// Check says what is wrong with a sheet, as far as can be said without knowing which
// creatures and sounds there are.
func (sheet Sheet) Check() error {
	if err := known(sheet.Version); err != nil {
		return err
	}
	if !(sheet.Seconds >= leastSeconds && sheet.Seconds <= mostSeconds) {
		return refuse("a shot of %g seconds", sheet.Seconds)
	}
	// by name without its capitals: a disk may hold "Wyrm" and "wyrm" as one file
	seen := map[string]string{}
	for i, maker := range sheet.Makers {
		if maker.Who == "" || maker.Who != filepath.Base(maker.Who) ||
			strings.HasPrefix(maker.Who, ".") {
			return refuse("maker %d is called %q, which cannot be the name of a file", i+1,
				maker.Who)
		}
		plain := strings.ToLower(maker.Who)
		switch was, taken := seen[plain]; {
		case taken && was == maker.Who:
			return refuse("two makers are both %q", maker.Who)
		case taken:
			return refuse("two makers, %q and %q, would be one file", was, maker.Who)
		}
		seen[plain] = maker.Who
		if err := maker.check(sheet.Seconds); err != nil {
			return refuse("%s: %w", maker.Who, err)
		}
	}
	return nil
}

// check says what is wrong with a maker in a shot so long.
func (maker Maker) check(seconds float64) error {
	for _, size := range []float64{maker.Long, maker.Span, maker.Tall, maker.Tonnes,
		maker.Wide} {
		if !(size >= 0 && size <= math.MaxFloat64) {
			return fmt.Errorf("a size, many or loud is out of reach")
		}
	}
	if !(maker.Many >= 0 && maker.Many <= mostMany && maker.Loud >= leastLoud &&
		maker.Loud <= mostLoud) {
		return fmt.Errorf("a size, many or loud is out of reach")
	}
	if maker.Torn != nil && !(*maker.Torn >= 0 && *maker.Torn <= 1) {
		return fmt.Errorf("torn %g, which runs from 0 to 1", *maker.Torn)
	}
	for _, beat := range maker.Beats {
		if err := beat.check("beat", seconds); err != nil {
			return err
		}
		if !(beat.For >= leastBeat) {
			return fmt.Errorf("the beat at %g s lasts %g s", beat.At, beat.For)
		}
	}
	return maker.checkMoments(seconds)
}

// checkMoments says what is wrong with anything a maker does but beat.
func (maker Maker) checkMoments(seconds float64) error {
	for _, call := range maker.Calls {
		if err := call.check("call", seconds); err != nil {
			return err
		}
	}
	for _, breath := range maker.Breaths {
		if err := breath.check("breath", seconds); err != nil {
			return err
		}
	}
	for _, touch := range maker.Touches {
		if err := touch.check("touch", seconds); err != nil {
			return err
		}
	}
	for _, shed := range maker.Sheds {
		if err := (Moment{At: shed.At}).check("shed", seconds); err != nil {
			return err
		}
		if !(shed.Size > 0 && shed.Size <= mostFeather) {
			return fmt.Errorf("the feather at %g s is %g m long", shed.At, shed.Size)
		}
	}
	for _, sound := range maker.Sounds {
		if err := sound.check("sound", seconds); err != nil {
			return err
		}
	}
	return nil
}

// check says what is wrong with a moment of a kind in a shot so long.
func (moment Moment) check(what string, seconds float64) error {
	if !(moment.At >= 0 && moment.At <= seconds) {
		return fmt.Errorf("a %s at %g s of %g", what, moment.At, seconds)
	}
	if !(moment.For >= 0 && moment.For <= mostSeconds && moment.Force >= 0 &&
		moment.Force <= 1) {
		return fmt.Errorf("the %s at %g s goes on for %g s with a force of %g", what,
			moment.At, moment.For, moment.Force)
	}
	return nil
}
