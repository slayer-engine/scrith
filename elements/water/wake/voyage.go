// This file is a body that goes its own way: faster and slower, turning, and
// leaning over and back. The theory is of a body that has always gone as it
// goes now. So its way is cut into stations near enough alike that what lies
// between two is a blend of both, and the pattern is worked out at each.

package wake

import (
	"errors"
	"math"
	"sort"
	"sync"

	"github.com/slayer-engine/scrith/maths"
)

// Stand is how a body is at one moment as it goes over level water.
type Stand struct {
	// East and South are where its frame's origin is, in metres, and Heading
	// the way it goes, in radians clockwise from north.
	East, South, Heading float64
	// Speed is how fast it goes, in metres a second.
	Speed float64
	// Pose is how it stands in its frame, off how its faces were given. An
	// empty one is as they were.
	Pose maths.Subspace
}

// Way is how a body stands at every time, in seconds. Before First and after
// Last it goes straight on, and nothing about it changes but its place.
type Way struct {
	At          func(seconds float64) Stand
	First, Last float64
}

// A body's pattern is worked out again where it goes so much otherwise than
// it did: quicker times as fast or as slow, or with a place on it moved in
// its own frame by shifted of its length. Speeds are told apart from slow
// up, in metres a second: under that a body raises next to nothing.
//
// Picked: a wave a seventh faster is a third longer, and two such patterns,
// each stretched to the speed between them, still agree crest for crest.
const quicker, shifted, slow = 1.15, 0.01, 0.5

// alike is how near two stations may be, of as far as neighbours may be
// apart, to share one pattern. A body that rolls comes back to the same few.
const alike = 0.25

// look is how often a way is looked at for a change, in seconds, and
// mostLooks how many times at the most, however long the way. Picked: a boat
// rolls and pitches in some seconds.
const look, mostLooks = 0.1, 50000

// marked is how many places on a body say how it stands: its fore end, its
// after end and its side.
const marked = 3

// mark is how a body goes at a moment, in numbers of which one is as far as
// two stations may be apart: its speed, and how far some places on it have
// moved.
type mark struct {
	speed float64
	moved [marked]maths.Vec
}

// less is a mark less another.
func (one mark) less(other mark) mark {
	one.speed -= other.speed
	for index, moved := range other.moved {
		one.moved[index] = one.moved[index].Sub(moved)
	}
	return one
}

// dot is the sum of what two marks' numbers make of each other.
func (one mark) dot(other mark) float64 {
	sum := one.speed * other.speed
	for index, moved := range other.moved {
		sum += one.moved[index].Dot(moved)
	}
	return sum
}

// station is a time on a way for which the pattern is worked out, and which
// of the voyage's states the body is in then.
type station struct {
	at    float64
	mark  mark
	state int
}

// state is one way of going, and the pattern of a body that has always gone
// so. It is worked out when it is first asked for.
type state struct {
	stand  Stand
	mark   mark
	once   sync.Once
	wet    maths.Box
	raised *Raised
	err    error
}

// Voyage is a body that goes its own way. What it raises at a moment comes of
// the way alone, whatever was asked before. It may be asked by many at once.
type Voyage struct {
	faces []Face
	way   Way
	water Water
	// churners are what on the body churns the water by itself.
	churners []Churner
	// corners are the places that say how it stands, and long its length.
	corners  [marked]maths.Vec
	long     float64
	stations []station
	states   []*state
}

// NewVoyage is a body of some faces going a way through some water, with what
// is on it that churns the water by itself, if anything is. It refuses faces
// that NewBody does, or none, and a way that ends before it begins.
func NewVoyage(faces []Face, way Way, water Water,
	churners ...Churner) (*Voyage, error) {
	if !(way.First <= way.Last) || way.At == nil {
		return nil, errors.New("wake: a way ends no sooner than it begins")
	}
	if _, err := NewBody(faces); err != nil {
		return nil, err
	}
	if len(faces) == 0 {
		return nil, errors.New("wake: a body that goes a way has faces")
	}
	all := &Body{wet: maths.EmptyBounds()}
	for _, face := range faces {
		for _, corner := range face {
			all.wetted(corner)
		}
	}
	low, high := all.wet.Min, all.wet.Max
	middle := low.Add(high).Scale(1.0 / 2)
	voyage := &Voyage{faces: faces, way: way, water: water,
		churners: churners, long: math.Max(high.X-low.X, high.Z-low.Z),
		corners: [marked]maths.Vec{{X: high.X, Z: middle.Z},
			{X: low.X, Z: middle.Z}, {X: middle.X, Z: high.Z}}}
	voyage.stationed()
	return voyage, nil
}

// mark is how the body goes as it stands.
func (voyage *Voyage) mark(stand Stand) mark {
	made := mark{speed: math.Log(1+stand.Speed/slow) / math.Log(quicker)}
	for index, place := range voyage.corners {
		made.moved[index] = stand.Pose.Out(place).Sub(place).
			Scale(1 / (shifted * voyage.long))
	}
	return made
}

// stationed sets the stations: at the way's beginning, wherever the body has
// come to go otherwise than at the last, and at the end if it does there.
func (voyage *Voyage) stationed() {
	way := voyage.way
	step := math.Max(look, (way.Last-way.First)/mostLooks)
	last := voyage.station(way.First)
	for at := way.First + step; at < way.Last; at += step {
		off := voyage.mark(way.At(at)).less(last)
		// asked so that a speed or a pose that is no number is a station of
		// its own, whose pattern says what is wrong with it
		if !(off.dot(off) < 1) {
			last = voyage.station(at)
		}
	}
	if off := voyage.mark(way.At(way.Last)).less(last); off.dot(off) != 0 {
		voyage.station(way.Last)
	}
}

// station sets a station at a time and gives its mark. It shares the pattern
// of a state that is near enough alike.
func (voyage *Voyage) station(at float64) mark {
	stand := voyage.way.At(at)
	made := station{at: at, mark: voyage.mark(stand),
		state: len(voyage.states)}
	for index, held := range voyage.states {
		if off := made.mark.less(held.mark); off.dot(off) < alike*alike {
			made.state = index
			break
		}
	}
	if made.state == len(voyage.states) {
		voyage.states = append(voyage.states,
			&state{stand: stand, mark: made.mark})
	}
	voyage.stations = append(voyage.stations, made)
	return made.mark
}

// solved is one of the voyage's states with its pattern worked out: that of
// the body's faces, posed as it stands then.
func (voyage *Voyage) solved(which int) *state {
	one := voyage.states[which]
	one.once.Do(func() {
		posed := make([]Face, len(voyage.faces))
		for index, face := range voyage.faces {
			for corner, place := range face {
				posed[index][corner] = one.stand.Pose.Out(place)
			}
		}
		body, err := NewBody(posed)
		if err == nil {
			one.wet = body.Wetted()
			one.raised, err = body.Churning(voyage.churned(one.stand)...).
				Raise(one.stand.Speed, voyage.water)
		}
		one.err = err
	})
	return one
}

// churned is the water that what is on the body churns as it stands, in its
// frame.
func (voyage *Voyage) churned(stand Stand) (churns []Churn) {
	for _, each := range voyage.churners {
		for _, one := range each.Churned(stand.Speed) {
			one.At = stand.Pose.Out(one.At)
			churns = append(churns, one)
		}
	}
	return churns
}

// blend is two of a voyage's states, and how far the body is on from the one
// to the other.
type blend struct {
	from, to int
	share    float64
}

// between is how the body goes at a time. Two stations may be a long while
// apart and the body change only near the end of it, so how far on it is goes
// by the body and not by the clock.
func (voyage *Voyage) between(seconds float64) blend {
	next := sort.Search(len(voyage.stations), func(index int) bool {
		return voyage.stations[index].at > seconds
	})
	one := voyage.stations[max(next-1, 0)]
	if next == 0 || next == len(voyage.stations) {
		return blend{from: one.state, to: one.state}
	}
	other := voyage.stations[next]
	along := other.mark.less(one.mark)
	gone := voyage.mark(voyage.way.At(seconds)).less(one.mark)
	made := blend{from: one.state, to: other.state, share: 1}
	if share := gone.dot(along) / along.dot(along); share < 1 {
		made.share = math.Max(0, share)
	} else if share != share && gone.dot(gone) < 1 {
		// the next station goes at no speed or stands nowhere, and the body
		// is not there yet
		made.share = 0
	}
	return made
}

// At is the pattern round the body at a time, in its frame as it stands then:
// what it raises as it goes now, and behind that what it raised as it came,
// along the way it came by. A body that has touched no water raises nothing.
//
// It refuses a body that goes, or went on the way it came by, at a speed
// under nought or not finite, or that stood at no finite place.
func (voyage *Voyage) At(seconds float64) (*Raised, error) {
	now, err := voyage.lastWet(seconds)
	if err != nil {
		return nil, err
	}
	if now == nil {
		return &Raised{}, nil
	}
	planned := windowsOver(now.wet)
	came := voyage.cameBy(seconds, now.wet.Min.X,
		further*(now.wet.Min.X-planned[0].Aft))
	laid := &trail{track: came, long: now.wet.Max.X - now.wet.Min.X}
	if err := laid.lanes(voyage); err != nil {
		return nil, err
	}
	if only := laid.steady(); only != nil {
		return only.raised, nil
	}
	return laid.pattern(planned, voyage.water), nil
}

// Near is the pattern close round the body at a time: what it raises as it
// goes then, as if it had never gone otherwise. It is At without what the
// body left on the way it came by, which is most of the work. It refuses a
// body that goes then as At does not let it.
func (voyage *Voyage) Near(seconds float64) (*Raised, error) {
	goes := voyage.between(seconds)
	nearer := goes.from
	if goes.share > 1.0/2 {
		nearer = goes.to
	}
	one := voyage.solved(nearer)
	return one.raised, one.err
}

// lastWet is the state the body is in at a time, or was in when it last
// touched the water, or none if it has not yet.
func (voyage *Voyage) lastWet(seconds float64) (*state, error) {
	next := sort.Search(len(voyage.stations), func(index int) bool {
		return voyage.stations[index].at > seconds
	})
	for index := max(next-1, 0); index >= 0; index-- {
		one := voyage.solved(voyage.stations[index].state)
		if one.err != nil {
			return nil, one.err
		}
		if one.wet.Min.Y < one.wet.Max.Y {
			return one, nil
		}
	}
	return nil, nil
}
