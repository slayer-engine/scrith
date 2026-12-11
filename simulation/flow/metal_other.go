//go:build !darwin

package flow

import (
	"fmt"

	"github.com/slayer-engine/scrith/simulation/spectral"
)

// newMetalStepper reports that no native backend is available.
func newMetalStepper(plan *spectral.Plan, config Config, initial Velocity) (metalStepper, error) {
	return nil, fmt.Errorf("flow: Metal requires Darwin")
}
