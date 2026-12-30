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
	"runtime"
	"sync"
	"time"
	"unsafe"
)

// SubmissionTiming breaks down one submitted batch's lifecycle.
type SubmissionTiming struct {
	Encode     time.Duration
	Queue      time.Duration
	GPU        time.Duration
	Wait       time.Duration
	Dispatches int
}

// Flight is an asynchronous GPU submission returned by Session.Submit.
// Call Wait to collect completion status and timing; while a Flight is
// outstanding, CPU views of the session's shared buffers are blocked.
type Flight struct {
	mu      sync.Mutex
	session *Session
	handle  unsafe.Pointer
	timing  SubmissionTiming
	done    bool
	err     error
}

// Submit commits the session's encoded batch without waiting and returns
// a Flight to await completion. An empty batch returns a completed Flight.
func (s *Session) Submit() (*Flight, error) {
	if err := turn(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return nil, errors.New("metal: the session is closed")
	}
	if s.borrows > 0 {
		return nil, errors.New("metal: cannot submit while a buffer is borrowed")
	}
	var empty C.int
	var why [1024]C.char
	handle := C.slayer_session_submit(s.ctx, &empty, &why[0], C.int(len(why)))
	runtime.KeepAlive(s)
	if empty != 0 {
		return &Flight{session: s, done: true}, nil
	}
	if handle == nil {
		return nil, errors.New("metal: " + C.GoString(&why[0]))
	}
	s.inFlight++
	f := &Flight{session: s, handle: handle}
	runtime.SetFinalizer(f, (*Flight).finalize)
	return f, nil
}

// finalize releases the native flight handle if abandoned before Wait and
// drops the Go-side outstanding count. CPU access remains blocked until the
// GPU completion handler clears slayer_session_busy.
func (f *Flight) finalize() {
	f.mu.Lock()
	h := f.handle
	f.handle = nil
	f.done = true
	s := f.session
	f.mu.Unlock()
	if h != nil {
		C.slayer_flight_free(h)
		if s != nil {
			s.mu.Lock()
			s.inFlight--
			s.mu.Unlock()
		}
	}
}

// Wait blocks until the submitted batch finishes, times out, or ctx is
// cancelled. Cancelling ctx stops only this Wait, not other GPU waits.
func (f *Flight) Wait(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.done {
		return f.err
	}
	var tok unsafe.Pointer
	if ctx != nil && ctx.Done() != nil {
		sc := newScopedCancel(ctx)
		defer sc.release()
		tok = sc.token
	}
	var raw C.slayer_flight_timing
	var why [1024]C.char
	rc := C.slayer_flight_wait(f.handle, tok, &raw, &why[0], C.int(len(why)))
	C.slayer_flight_free(f.handle)
	f.handle = nil
	f.done = true
	f.session.mu.Lock()
	f.session.inFlight--
	if rc == waitStopped ||
		(rc != 0 && f.session.ctx != nil &&
			C.slayer_session_stuck(f.session.ctx) != 0) {
		f.session.poisoned = true
	}
	f.session.mu.Unlock()
	runtime.KeepAlive(f.session)
	f.err = flightWaitError(rc, ctx, C.GoString(&why[0]))
	if f.err == nil {
		f.timing = toTiming(raw)
	}
	return f.err
}

// flightWaitError translates the native wait status into a Go error.
func flightWaitError(rc C.int, ctx context.Context, why string) error {
	if rc == 0 {
		return nil
	}
	if rc == waitStopped {
		if ctx != nil && ctx.Err() != nil {
			return fmt.Errorf("metal: %s: %w", why, ctx.Err())
		}
		return stoppedError(why)
	}
	return errors.New("metal: " + why)
}

// toTiming converts native seconds into Go durations.
func toTiming(raw C.slayer_flight_timing) SubmissionTiming {
	sec := func(s C.double) time.Duration {
		return time.Duration(float64(s) * float64(time.Second))
	}
	return SubmissionTiming{
		Encode:     sec(raw.encode_sec),
		Queue:      sec(raw.queue_sec),
		GPU:        sec(raw.gpu_sec),
		Wait:       sec(raw.wait_sec),
		Dispatches: int(raw.dispatches),
	}
}

// Timing returns the structured timing breakdown collected by Wait.
func (f *Flight) Timing() SubmissionTiming {
	f.mu.Lock()
	t := f.timing
	f.mu.Unlock()
	return t
}

// GPUTime returns the GPU execution duration of this flight.
func (f *Flight) GPUTime() time.Duration {
	return f.Timing().GPU
}
