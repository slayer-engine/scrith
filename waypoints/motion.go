package waypoints

import (
	"sync"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Motion is the track as a thing's motion in a scene whose world is
// the frame given, most often a frame.Local: at each time the
// vehicle's place and facing there, at a scale of one. It is an
// ErrRoute when the track's first state cannot be carried to that
// frame. A state that cannot be carried later holds the last that
// could.
//
// The last that could is the pose the motion last gave, or the first
// until it has given one, so a motion asked out of order holds what it
// was last asked. It is safe to ask from several goroutines.
func (track *Track) Motion(world frame.Frame) (thing.Motion, error) {
	first, err := track.In(track.Start(), world)
	if err != nil {
		return nil, err
	}
	return &carried{track: track, world: world, last: posed(first)}, nil
}

// carried is a track as a thing's motion in a world frame: the track and
// the frame, and the last pose it could carry, kept for the times it
// cannot.
type carried struct {
	track *Track
	world frame.Frame
	mu    sync.Mutex
	last  maths.Subspace
}

// At is the vehicle's pose in the world at a time since the scene began:
// the track's state carried to the world frame, or the last pose carried
// when that is refused.
func (motion *carried) At(elapsed time.Duration) maths.Subspace {
	state, err := motion.track.In(elapsed, motion.world)
	motion.mu.Lock()
	defer motion.mu.Unlock()
	if err == nil {
		motion.last = posed(state)
	}
	return motion.last
}

// posed is a state as a subspace: its place for the origin, its facing for
// the orientation, at a scale of one.
func posed(state frame.State) maths.Subspace {
	return maths.NewSubspace(state.Place, state.Facing, unity)
}
