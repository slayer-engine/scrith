//go:build darwin

package metal

/*
#include "bridge.h"
*/
import "C"

import (
	"errors"
	"runtime"
	"unsafe"
)

// PlanStep describes one compute dispatch inside a reusable Plan.
type PlanStep struct {
	Pipeline    Pipeline
	Width       int
	Height      int
	Threadgroup ThreadgroupSize
	Grouped     bool
	Params      []byte
	Buffers     []Buffer
}

// Plan is a prevalidated sequence of session dispatches that encodes
// into Metal through a single cgo transition.
type Plan struct {
	owner     *Session
	steps     []C.slayer_plan_step
	paramBlob []byte
	buffers   []Buffer
}

// Steps is the number of dispatches in the plan.
func (p *Plan) Steps() int { return len(p.steps) }

// CompilePlan validates every step once and builds a reusable Plan.
func (s *Session) CompilePlan(steps ...PlanStep) (*Plan, error) {
	if s.isClosed() {
		return nil, errors.New("metal: the session is closed")
	}
	if len(steps) == 0 {
		return nil, errors.New("metal: a plan needs at least one step")
	}
	csteps := make([]C.slayer_plan_step, len(steps))
	var blob []byte
	var keptBufs []Buffer
	for i, st := range steps {
		if err := s.validateDispatch(st.Pipeline, st.Width, st.Height,
			st.Threadgroup, st.Grouped, st.Params, st.Buffers); err != nil {
			return nil, err
		}
		off := len(blob)
		if len(st.Params) > 0 {
			blob = append(blob, st.Params...)
		}
		keptBufs = append(keptBufs, st.Buffers...)
		csteps[i] = buildCStep(st, off)
	}
	return &Plan{
		owner:     s,
		steps:     csteps,
		paramBlob: blob,
		buffers:   keptBufs,
	}, nil
}

// buildCStep packs a validated PlanStep into its native C layout.
func buildCStep(st PlanStep, paramOff int) C.slayer_plan_step {
	var cs C.slayer_plan_step
	cs.kernel = C.int(st.Pipeline.index)
	cs.width = C.int(st.Width)
	cs.height = C.int(st.Height)
	cs.tg_width = C.int(st.Threadgroup.Width)
	cs.tg_height = C.int(st.Threadgroup.Height)
	if st.Grouped {
		cs.grouped = 1
	}
	cs.buffer_count = C.int(len(st.Buffers))
	for b, buf := range st.Buffers {
		cs.buffers[b] = C.int(buf.index)
		cs.offsets[b] = C.long(buf.offset)
	}
	cs.param_offset = C.int(paramOff)
	cs.param_len = C.int(len(st.Params))
	return cs
}

// EncodePlan encodes every step of plan onto s in a single cgo call.
func (s *Session) EncodePlan(plan *Plan) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return errors.New("metal: the session is closed")
	}
	if plan == nil || plan.owner != s {
		return errors.New("metal: plan belongs to another session")
	}
	var why [1024]C.char
	var blobPtr unsafe.Pointer
	if len(plan.paramBlob) > 0 {
		blobPtr = unsafe.Pointer(unsafe.SliceData(plan.paramBlob))
	}
	failed := C.slayer_session_encode_plan(s.ctx, &plan.steps[0],
		C.int(len(plan.steps)), blobPtr, C.long(len(plan.paramBlob)),
		&why[0], C.int(len(why)))
	runtime.KeepAlive(plan)
	runtime.KeepAlive(s)
	if failed != 0 {
		return errors.New("metal: " + C.GoString(&why[0]))
	}
	return nil
}

// SubmitPlan encodes plan in one cgo call and submits it asynchronously.
func (s *Session) SubmitPlan(plan *Plan) (*Flight, error) {
	if err := s.EncodePlan(plan); err != nil {
		return nil, err
	}
	return s.Submit()
}

// RunPlan encodes plan in one cgo call, submits it, and waits for it.
func (s *Session) RunPlan(plan *Plan) error {
	if err := s.EncodePlan(plan); err != nil {
		return err
	}
	return s.Commit()
}
