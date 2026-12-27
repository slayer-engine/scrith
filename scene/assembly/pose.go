package assembly

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// PosedPart is a mesh, by its name, and where it is.
type PosedPart struct {
	MeshID string
	Pose   maths.Subspace
}

// SolvedPose is a mechanism at one time: its parts, and how they fit.
type SolvedPose struct {
	Time  time.Duration
	Parts []PosedPart
	Fit   FitReport
}

// MountAndBounds is where a mechanism's mounts are, and the room it takes up.
type MountAndBounds struct {
	Mounts     map[string]maths.Subspace
	Bounds     maths.Box
	BoundKnown bool
}

// Provider returns local mechanism geometry references and poses.
type Provider interface {
	MountsAndBounds(t0, t1 time.Duration) (MountAndBounds, error)
	PoseAt(t time.Duration) (SolvedPose, error)
}
