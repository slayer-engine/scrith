package film

import "github.com/slayer-engine/scrith/trace/extant"

type Reach uint8

const (
	ReachDirect Reach = iota
	ReachBounced
)

type Carries struct {
	Hand   *string
	Stack  extant.Stacking
	Extant *extant.Kind
	Reach  Reach
	// Accrue, when true, pushes the lamp's hand at every hit the lamp
	// lights, so paint builds up along the path. When false the hand
	// goes on a ray once: a ray that already carries it keeps its stack.
	Accrue bool
}

type carrying struct {
	Emitter
	state Carries
}

// Carry wraps a lamp so that it also reports the paint state it carries:
// the hand it pushes, how it stacks, the extant it names and its reach.
// The state is copied, so later changes to the caller's pointers do not
// reach the lamp. Carried reads the state back.
func Carry(lamp Emitter, state Carries) Emitter {
	return carrying{lamp, state.clone()}
}

// clone returns the state with its own copy of the hand name and the
// extant kind, so the copy and the original share no pointer.
func (state Carries) clone() Carries {
	if state.Hand != nil {
		name := *state.Hand
		state.Hand = &name
	}
	if state.Extant != nil {
		kind := *state.Extant
		state.Extant = &kind
	}
	return state
}

// Carried unwraps a lamp made by Carry. It returns the plain lamp, a copy
// of its paint state and true. A lamp that carries nothing comes back as
// it is, with the zero state and false.
func Carried(lamp Emitter) (Emitter, Carries, bool) {
	if carrying, ok := lamp.(carrying); ok {
		return carrying.Emitter, carrying.state.clone(), true
	}
	return lamp, Carries{}, false
}
