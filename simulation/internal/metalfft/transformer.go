//go:build darwin

package metalfft

import "github.com/slayer-engine/scrith/metal"

// Transformer is what a plan needs of an encoder: to queue a transform and
// say where its result is. An Encoder is one, and a generated mock in
// mocks stands in for it, so a test can make an append fail after the
// plan's own earlier dispatches in the same batch have gone through.
type Transformer interface {
	// Append queues the transform of input, as Encoder.Append does.
	Append(input, output, scratch metal.Buffer, inverse bool) (metal.Buffer, error)
}
