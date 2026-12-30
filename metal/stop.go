//go:build darwin

package metal

/*
#include "bridge.h"
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"unsafe"
)

// A drawing waits for the device in the bridge, and Metal cannot take a
// running command back. StopOn ends waits when ctx is done, with ctx's
// error, leaving the device to finish or drop the command. Overlapping
// registrations are tracked independently so releasing one does not
// clear another.

type stopEntry struct {
	id  uint64
	ctx context.Context
}

// stopping tracks active StopOn registrations so overlapping calls do
// not overwrite or prematurely clear one another.
var stopping struct {
	sync.Mutex
	next    uint64
	entries []stopEntry
}

// syncStopLocked updates the native global stop flag from active entries.
func syncStopLocked() {
	for _, e := range stopping.entries {
		if e.ctx.Err() != nil {
			C.slayer_stop_waits(1)
			return
		}
	}
	C.slayer_stop_waits(0)
}

// StopOn stops waits for the device when ctx is done: the wait returns
// an error wrapping ctx's error. Calling the returned release function
// unregisters ctx; calling it again does nothing. A nil context stops
// nothing.
func StopOn(ctx context.Context) (release func()) {
	if ctx == nil {
		return func() {}
	}
	stopping.Lock()
	stopping.next++
	id := stopping.next
	stopping.entries = append(stopping.entries, stopEntry{id: id, ctx: ctx})
	stopping.Unlock()
	ended := make(chan struct{})
	cancel := context.AfterFunc(ctx, func() {
		defer close(ended)
		C.slayer_stop_waits(1)
	})
	var once sync.Once
	return func() {
		once.Do(func() {
			if !cancel() {
				<-ended
			}
			removeStop(id)
		})
	}
}

// removeStop drops one registration and refreshes the native stop flag.
func removeStop(id uint64) {
	stopping.Lock()
	for i, e := range stopping.entries {
		if e.id == id {
			stopping.entries = append(
				stopping.entries[:i], stopping.entries[i+1:]...)
			break
		}
	}
	syncStopLocked()
	stopping.Unlock()
}

// errStoppedWait is why a wait ended when no context says; it is a
// cancellation.
var errStoppedWait = fmt.Errorf("metal: a wait was stopped: %w",
	context.Canceled)

// stoppedError is the error of a wait that was stopped, wrapping the
// error of the active done context it stopped on.
func stoppedError(why string) error {
	err := stopCause()
	if err == nil {
		return errors.Join(errStoppedWait, errors.New("metal: "+why))
	}
	return fmt.Errorf("metal: %s: %w", why, err)
}

// stopCause is the error of a done context that StopOn holds, or nil.
func stopCause() error {
	stopping.Lock()
	defer stopping.Unlock()
	for _, e := range stopping.entries {
		if e.ctx != nil && e.ctx.Err() != nil {
			return e.ctx.Err()
		}
	}
	return nil
}

// scopedCancel binds a native per-wait cancellation token to ctx.
type scopedCancel struct {
	token  unsafe.Pointer
	cancel func() bool
	ended  chan struct{}
}

// newScopedCancel allocates a native token triggered when ctx ends.
func newScopedCancel(ctx context.Context) *scopedCancel {
	tok := C.slayer_cancel_new()
	ended := make(chan struct{})
	stop := context.AfterFunc(ctx, func() {
		defer close(ended)
		C.slayer_cancel_trigger(tok)
	})
	return &scopedCancel{token: tok, cancel: stop, ended: ended}
}

// release detaches ctx and frees the native cancellation token.
func (c *scopedCancel) release() {
	if !c.cancel() {
		<-c.ended
	}
	C.slayer_cancel_free(c.token)
}
