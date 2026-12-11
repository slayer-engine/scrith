//go:build darwin

package metalwave

import "github.com/slayer-engine/scrith/metal"

//go:generate go tool mockgen -source dispatcher.go -destination mocks/dispatcher.go -package mocks

// Dispatcher is what a plan needs of a Metal session to run its batch: to
// queue a kernel and to commit what is queued. A *metal.Session is one,
// and a generated mock in mocks stands in for it, so a test can make a
// dispatch fail after the batch's earlier dispatches have gone through.
type Dispatcher interface {
	// Dispatch queues a kernel, as metal.Session.Dispatch does.
	Dispatch(kernel string, width, height int, params []byte, buffers ...metal.Buffer) error
	// Commit runs what is queued, as metal.Session.Commit does.
	Commit() error
}
