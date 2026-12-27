//go:build darwin

package metal

/*
#include <stdlib.h>
#include "bridge.h"
*/
import "C"

import (
	"context"
	"errors"
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"
)

const (
	// maxBufferBindings is Metal's compute buffer argument table capacity.
	maxBufferBindings = 31
	// maxParamBytes is Metal's inline setBytes limit.
	maxParamBytes = 4096
)

// A Session is many kernels compiled once from one source, buffers that
// live on the GPU as long as it does, and dispatches gathered into a
// batch and run as one command: for work that steps many times without
// coming back, as a fluid does.
//
// Its shared buffers are memory the CPU and the GPU share; private
// buffers reside exclusively on the GPU.
type Session struct {
	mu           sync.Mutex
	ctx          unsafe.Pointer
	pendingClose unsafe.Pointer
	source       string
	limit        time.Duration
	kernels      map[string]int
	pipelines    []Pipeline
	bufCount     int
	inFlight     int
	borrows      int
	poisoned     bool
}

// Pipeline is an immutable handle to a compiled compute kernel in a
// Session, carrying its hardware threadgroup limits.
type Pipeline struct {
	owner      *Session
	index      int
	name       string
	maxThreads int
	execWidth  int
}

// Name is the kernel's Metal function name.
func (p Pipeline) Name() string { return p.name }

// MaxThreadsPerThreadgroup is the pipeline's hardware threadgroup cap.
func (p Pipeline) MaxThreadsPerThreadgroup() int { return p.maxThreads }

// ThreadExecutionWidth is the pipeline's SIMD execution width.
func (p Pipeline) ThreadExecutionWidth() int { return p.execWidth }

// ThreadgroupSize configures a 2D compute threadgroup shape.
type ThreadgroupSize struct {
	Width  int
	Height int
}

// A Buffer is an owned GPU allocation or sub-range belonging to a
// Session. Holding a Buffer keeps its owning Session alive against GC.
type Buffer struct {
	owner   *Session
	index   int
	offset  int
	length  int
	private bool
	numbers []float32
	raw     []byte
}

// Numbers returns an untracked float32 convenience view of the buffer, or
// nil if the buffer is unowned, private, or a flight is in progress. Do not
// retain the returned slice across Submit or Close; prefer WithNumbers for
// scoped CPU access. After its session closes, Numbers returns a detached
// zeroed slice rather than exposing freed device memory.
func (b Buffer) Numbers() []float32 {
	if b.private || b.owner == nil || b.owner.inFlightNow() {
		return nil
	}
	if b.owner.isClosed() {
		return make([]float32, len(b.numbers))
	}
	return b.numbers
}

// Bytes returns an untracked byte convenience view of the buffer, or nil
// if the buffer is unowned, private, its session is closed, or a flight is
// in progress. Do not retain the returned slice across Submit or Close;
// prefer WithBytes for scoped CPU access.
func (b Buffer) Bytes() []byte {
	if b.private || b.owner == nil || b.owner.cpuBlocked() {
		return nil
	}
	return b.raw
}

// WithNumbers borrows the buffer's float32 view for the duration of fn.
// While borrowed, Submit is refused and Close is deferred until fn returns.
func (b Buffer) WithNumbers(fn func([]float32) error) error {
	if fn == nil {
		return errors.New("metal: nil borrow callback")
	}
	if b.owner == nil || b.private {
		return errors.New("metal: buffer has no CPU view")
	}
	if err := b.owner.beginBorrow(); err != nil {
		return err
	}
	defer b.owner.endBorrow()
	return fn(b.numbers)
}

// WithBytes borrows the buffer's byte view for the duration of fn.
// While borrowed, Submit is refused and Close is deferred until fn returns.
func (b Buffer) WithBytes(fn func([]byte) error) error {
	if fn == nil {
		return errors.New("metal: nil borrow callback")
	}
	if b.owner == nil || b.private {
		return errors.New("metal: buffer has no CPU view")
	}
	if err := b.owner.beginBorrow(); err != nil {
		return err
	}
	defer b.owner.endBorrow()
	return fn(b.raw)
}

// Len is the buffer's byte length.
func (b Buffer) Len() int { return b.length }

// IsPrivate reports whether the buffer uses GPU-private storage.
func (b Buffer) IsPrivate() bool { return b.private }

// Slice returns a sub-range view sharing the same underlying buffer.
func (b Buffer) Slice(offset, length int) (Buffer, error) {
	if b.owner == nil || b.owner.isClosed() {
		return Buffer{}, errors.New("metal: buffer has no open session")
	}
	if offset < 0 || length < 0 || offset > b.length-length {
		return Buffer{}, errors.New("metal: buffer slice out of range")
	}
	sub := Buffer{
		owner:   b.owner,
		index:   b.index,
		offset:  b.offset + offset,
		length:  length,
		private: b.private,
	}
	if !b.private && len(b.raw) >= offset+length {
		sub.raw = b.raw[offset : offset+length : offset+length]
		if sub.offset%4 == 0 && length%4 == 0 && length > 0 {
			sub.numbers = unsafe.Slice(
				(*float32)(unsafe.Pointer(unsafe.SliceData(sub.raw))),
				length/4)
		}
	}
	return sub, nil
}

// OpenSession compiles a source and each named kernel in it.
func OpenSession(source string, kernels ...string) (*Session, error) {
	src := C.CString(source)
	defer C.free(unsafe.Pointer(src))
	names := make([]*C.char, len(kernels))
	for k, name := range kernels {
		names[k] = C.CString(name)
		defer C.free(unsafe.Pointer(names[k]))
	}
	listed := (**C.char)(C.malloc(C.size_t(len(names)) *
		C.size_t(unsafe.Sizeof(uintptr(0)))))
	defer C.free(unsafe.Pointer(listed))
	copy(unsafe.Slice(listed, len(names)), names)
	var why [1024]C.char
	var noDevice C.int
	ctx := C.slayer_session_open(src, listed, C.int(len(names)), &noDevice,
		&why[0], C.int(len(why)))
	if noDevice != 0 {
		return nil, ErrNoDevice
	}
	if ctx == nil {
		return nil, errors.New("metal: " + C.GoString(&why[0]))
	}
	made := newSession(ctx, kernels)
	made.source = source
	return made, nil
}

// newSession initializes a Session and caches immutable pipeline info.
func newSession(ctx unsafe.Pointer, kernels []string) *Session {
	made := &Session{
		ctx:       ctx,
		kernels:   make(map[string]int, len(kernels)),
		pipelines: make([]Pipeline, len(kernels)),
	}
	made.SetLimit(defaultLimit)
	for k, name := range kernels {
		var maxT, execW C.int
		C.slayer_session_pipeline_info(ctx, C.int(k), &maxT, &execW)
		made.kernels[name] = k
		made.pipelines[k] = Pipeline{
			owner:      made,
			index:      k,
			name:       name,
			maxThreads: int(maxT),
			execWidth:  int(execW),
		}
	}
	runtime.SetFinalizer(made, (*Session).Close)
	return made
}

// isClosed reports whether the session has been closed.
func (s *Session) isClosed() bool {
	s.mu.Lock()
	closed := s.ctx == nil
	s.mu.Unlock()
	return closed
}

// inFlightNow reports whether the session has an active GPU flight.
func (s *Session) inFlightNow() bool {
	s.mu.Lock()
	busy := s.ctx != nil && (s.inFlight > 0 || C.slayer_session_busy(s.ctx) != 0)
	s.mu.Unlock()
	return busy
}

// cpuBlocked reports whether CPU buffer access is disallowed.
func (s *Session) cpuBlocked() bool {
	s.mu.Lock()
	blocked := s.ctx == nil || s.inFlight > 0 || C.slayer_session_busy(s.ctx) != 0
	s.mu.Unlock()
	return blocked
}

// beginBorrow marks a scoped CPU buffer borrow active on s.
func (s *Session) beginBorrow() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return errors.New("metal: the session is closed")
	}
	if s.inFlight > 0 || C.slayer_session_busy(s.ctx) != 0 {
		return errors.New("metal: buffer is in use by a flight")
	}
	s.borrows++
	return nil
}

// endBorrow finishes a scoped CPU buffer borrow and runs any deferred Close.
func (s *Session) endBorrow() {
	s.mu.Lock()
	s.borrows--
	var pending unsafe.Pointer
	if s.borrows == 0 && s.pendingClose != nil {
		pending = s.pendingClose
		s.pendingClose = nil
	}
	s.mu.Unlock()
	if pending != nil {
		C.slayer_session_close(pending)
	}
}

// Pipeline returns the immutable Pipeline handle for a named kernel.
func (s *Session) Pipeline(name string) (Pipeline, error) {
	if s.isClosed() {
		return Pipeline{}, errors.New("metal: the session is closed")
	}
	which, ok := s.kernels[name]
	if !ok {
		return Pipeline{}, errors.New("metal: no kernel " + name + " in the session")
	}
	if which < 0 || which >= len(s.pipelines) {
		return Pipeline{owner: s, index: which, name: name}, nil
	}
	return s.pipelines[which], nil
}

// Buffer is a new shared buffer of count float32 numbers, all zero.
func (s *Session) Buffer(count int) (Buffer, error) {
	if count < 0 || count > math.MaxInt/4 {
		return Buffer{}, errors.New("metal: invalid session buffer size")
	}
	return s.allocBuffer(count*4, false)
}

// BytesBuffer allocates a zeroed shared buffer of size bytes.
func (s *Session) BytesBuffer(size int) (Buffer, error) {
	if size < 0 {
		return Buffer{}, errors.New("metal: invalid session buffer size")
	}
	return s.allocBuffer(size, false)
}

// PrivateBuffer allocates a GPU-private buffer of size bytes.
func (s *Session) PrivateBuffer(size int) (Buffer, error) {
	if size < 0 {
		return Buffer{}, errors.New("metal: invalid session buffer size")
	}
	return s.allocBuffer(size, true)
}

// allocBuffer creates a shared or private Metal buffer owned by s.
func (s *Session) allocBuffer(bytes int, private bool) (Buffer, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return Buffer{}, errors.New("metal: the session is closed")
	}
	mode := C.int(0)
	if private {
		mode = 1
	}
	var why [1024]C.char
	index := C.slayer_session_buffer_with_mode(s.ctx, C.long(bytes), mode,
		&why[0], C.int(len(why)))
	if index < 0 {
		return Buffer{}, errors.New("metal: " + C.GoString(&why[0]))
	}
	s.bufCount++
	b := Buffer{
		owner:   s,
		index:   int(index),
		length:  bytes,
		private: private,
	}
	if !private {
		at := C.slayer_session_contents(s.ctx, index)
		b.raw = unsafe.Slice((*byte)(at), bytes)
		b.numbers = unsafe.Slice((*float32)(at), bytes/4)
	}
	return b, nil
}

// Copy encodes a GPU-to-GPU blit copy from src into dst in the batch.
func (s *Session) Copy(dst, src Buffer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return errors.New("metal: the session is closed")
	}
	if dst.owner != s || src.owner != s {
		return errors.New("metal: copy buffer belongs to another session")
	}
	if dst.length != src.length {
		return errors.New("metal: copy buffer lengths differ")
	}
	var why [1024]C.char
	failed := C.slayer_session_copy(s.ctx, C.int(dst.index),
		C.long(dst.offset), C.int(src.index), C.long(src.offset),
		C.long(dst.length), &why[0], C.int(len(why)))
	runtime.KeepAlive(s)
	if failed != 0 {
		return errors.New("metal: " + C.GoString(&why[0]))
	}
	return nil
}

// Dispatch adds a kernel to the batch, over width by height threads,
// its buffers bound in order and its params after them.
func (s *Session) Dispatch(kernel string, width, height int,
	params []byte, buffers ...Buffer) error {
	p, err := s.Pipeline(kernel)
	if err != nil {
		return err
	}
	return s.dispatchPipeline(p, width, height, ThreadgroupSize{}, false,
		params, buffers)
}

// Grouped adds a kernel to the batch as height groups of width threads,
// each group sharing its threadgroup memory.
func (s *Session) Grouped(kernel string, width, height int,
	params []byte, buffers ...Buffer) error {
	p, err := s.Pipeline(kernel)
	if err != nil {
		return err
	}
	return s.dispatchPipeline(p, width, height, ThreadgroupSize{}, true,
		params, buffers)
}

// DispatchPipeline dispatches an immutable Pipeline handle directly.
func (s *Session) DispatchPipeline(p Pipeline, width, height int,
	params []byte, buffers ...Buffer) error {
	return s.dispatchPipeline(p, width, height, ThreadgroupSize{}, false,
		params, buffers)
}

// GroupedPipeline dispatches an immutable Pipeline in threadgroups.
func (s *Session) GroupedPipeline(p Pipeline, width, height int,
	params []byte, buffers ...Buffer) error {
	return s.dispatchPipeline(p, width, height, ThreadgroupSize{}, true,
		params, buffers)
}

// DispatchShaped dispatches an immutable Pipeline with an explicit
// threadgroup shape.
func (s *Session) DispatchShaped(p Pipeline, width, height int,
	tg ThreadgroupSize, params []byte, buffers ...Buffer) error {
	return s.dispatchPipeline(p, width, height, tg, false, params, buffers)
}

// validateDispatch checks ownership, dimensions, limits, and bindings.
func (s *Session) validateDispatch(p Pipeline, width, height int,
	tg ThreadgroupSize, grouped bool, params []byte,
	buffers []Buffer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.validateDispatchLocked(p, width, height, tg, grouped, params,
		buffers)
}

// validateDispatchLocked checks ownership, dimensions, limits, and bindings
// while s.mu is held.
func (s *Session) validateDispatchLocked(p Pipeline, width, height int,
	tg ThreadgroupSize, grouped bool, params []byte,
	buffers []Buffer) error {
	if s.ctx == nil {
		return errors.New("metal: the session is closed")
	}
	if p.owner != s {
		return errors.New("metal: pipeline belongs to another session")
	}
	if width <= 0 || height <= 0 ||
		width > math.MaxInt32 || height > math.MaxInt32 {
		return errors.New("metal: invalid dispatch dimensions")
	}
	if len(params) > maxParamBytes {
		return errors.New("metal: parameter block exceeds 4096 bytes")
	}
	slots := len(buffers)
	if len(params) > 0 {
		slots++
	}
	if slots > maxBufferBindings {
		return errors.New("metal: too many buffer bindings")
	}
	if grouped && width > p.maxThreads {
		return errors.New("metal: grouped width exceeds threadgroup limit")
	}
	if !grouped && (tg.Width != 0 || tg.Height != 0) {
		if tg.Width <= 0 || tg.Height <= 0 ||
			tg.Width*tg.Height > p.maxThreads {
			return errors.New("metal: invalid threadgroup size")
		}
	}
	for _, b := range buffers {
		if b.owner != s {
			return errors.New("metal: buffer belongs to another session")
		}
	}
	return nil
}

// dispatchPipeline validates and encodes one dispatch onto the session.
func (s *Session) dispatchPipeline(p Pipeline, width, height int,
	tg ThreadgroupSize, grouped bool, params []byte,
	buffers []Buffer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.validateDispatchLocked(p, width, height, tg, grouped, params,
		buffers); err != nil {
		return err
	}
	var bound [maxBufferBindings]C.int
	var offsets [maxBufferBindings]C.long
	for b, buf := range buffers {
		bound[b] = C.int(buf.index)
		offsets[b] = C.long(buf.offset)
	}
	pp := unsafe.Pointer(unsafe.SliceData(params))
	flag := C.int(0)
	if grouped {
		flag = 1
	}
	var why [1024]C.char
	failed := C.slayer_session_dispatch_shaped(s.ctx, C.int(p.index),
		&bound[0], &offsets[0], C.int(len(buffers)), pp, C.int(len(params)),
		C.int(width), C.int(height), C.int(tg.Width), C.int(tg.Height),
		flag, &why[0], C.int(len(why)))
	runtime.KeepAlive(params)
	runtime.KeepAlive(s)
	if failed != 0 {
		return errors.New("metal: " + C.GoString(&why[0]))
	}
	return nil
}

// TuneThreadgroup benchmarks candidate shapes for p on a scratch session
// without mutating the caller's buffers and returns the shape with the
// lowest measured GPU time. Private buffers are rejected.
func (s *Session) TuneThreadgroup(p Pipeline, width, height int,
	params []byte, buffers ...Buffer) (ThreadgroupSize, error) {
	if err := s.validateDispatch(p, width, height, ThreadgroupSize{}, false,
		params, buffers); err != nil {
		return ThreadgroupSize{}, err
	}
	maxEndByIndex := make(map[int]int)
	for _, b := range buffers {
		if b.private {
			return ThreadgroupSize{}, errors.New(
				"metal: TuneThreadgroup does not support private buffers")
		}
		if b.offset < 0 || b.length < 0 {
			return ThreadgroupSize{}, errors.New(
				"metal: invalid session buffer size")
		}
		if end := b.offset + b.length; end > maxEndByIndex[b.index] {
			maxEndByIndex[b.index] = end
		}
	}
	scratch, err := OpenSession(s.source, p.name)
	if err != nil {
		return ThreadgroupSize{}, err
	}
	defer scratch.Close()
	s.mu.Lock()
	limit := s.limit
	s.mu.Unlock()
	scratch.SetLimit(limit)
	sp, _ := scratch.Pipeline(p.name)
	backing := make(map[int]Buffer, len(maxEndByIndex))
	for idx, size := range maxEndByIndex {
		sb, err := scratch.BytesBuffer(size)
		if err != nil {
			return ThreadgroupSize{}, err
		}
		backing[idx] = sb
	}
	snapshots, err := s.snapshotBuffers(maxEndByIndex, buffers)
	if err != nil {
		return ThreadgroupSize{}, err
	}
	scratchBufs := make([]Buffer, len(buffers))
	for i, b := range buffers {
		scratchBufs[i], _ = backing[b.index].Slice(b.offset, b.length)
	}
	candidates := candidateShapes(sp, height)
	best := candidates[0]
	bestTime := time.Duration(math.MaxInt64)
	for _, shape := range candidates {
		for idx, snap := range snapshots {
			copy(backing[idx].raw, snap)
		}
		err := scratch.DispatchShaped(sp, width, height, shape, params,
			scratchBufs...)
		var flight *Flight
		if err == nil {
			flight, err = scratch.submitAndWait(context.Background())
		}
		if err != nil {
			return ThreadgroupSize{}, err
		}
		if gpu := flight.GPUTime(); gpu < bestTime {
			bestTime = gpu
			best = shape
		}
	}
	return best, nil
}

// snapshotBuffers copies caller shared buffers once under a scoped borrow so
// tuning never races with Close or GPU submissions on s.
func (s *Session) snapshotBuffers(sizes map[int]int,
	buffers []Buffer) (map[int][]byte, error) {
	if err := s.beginBorrow(); err != nil {
		return nil, err
	}
	defer s.endBorrow()
	snapshots := make(map[int][]byte, len(sizes))
	for idx, size := range sizes {
		snapshots[idx] = make([]byte, size)
	}
	for _, b := range buffers {
		copy(snapshots[b.index][b.offset:b.offset+b.length], b.raw)
	}
	return snapshots, nil
}

// submitAndWait submits the session's batch and waits for completion.
func (s *Session) submitAndWait(ctx context.Context) (*Flight, error) {
	flight, err := s.Submit()
	if err != nil {
		return nil, err
	}
	if err := flight.Wait(ctx); err != nil {
		return nil, err
	}
	return flight, nil
}

// candidateShapes builds a small legal set of threadgroup shapes for p.
func candidateShapes(p Pipeline, height int) []ThreadgroupSize {
	w := max(1, p.execWidth)
	capT := max(w, p.maxThreads)
	if height <= 1 {
		var out []ThreadgroupSize
		for _, mult := range []int{1, 2, 4, 8} {
			if n := w * mult; n <= capT {
				out = append(out, ThreadgroupSize{Width: n, Height: 1})
			}
		}
		return out
	}
	var out []ThreadgroupSize
	for _, h := range []int{1, 2, 4, 8} {
		if w*h <= capT {
			out = append(out, ThreadgroupSize{Width: w, Height: h})
		}
	}
	return out
}

// Commit runs the batch, in the order it was given, and waits for it.
func (s *Session) Commit() error {
	return s.CommitContext(context.Background())
}

// CommitContext submits the batch and waits for completion, cancelling
// only this wait if ctx ends.
func (s *Session) CommitContext(ctx context.Context) error {
	_, err := s.submitAndWait(ctx)
	return err
}

// GPUTime is how long the GPU has spent on the session's batches.
func (s *Session) GPUTime() time.Duration {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx == nil {
		return 0
	}
	t := time.Duration(float64(C.slayer_session_gpu(s.ctx)) *
		float64(time.Second))
	runtime.KeepAlive(s)
	return t
}

// Close lets the session and its buffers go; their numbers are not to be
// read after. If a buffer borrow is active, native teardown is deferred
// until the borrow returns.
func (s *Session) Close() {
	s.mu.Lock()
	ctx := s.ctx
	s.ctx = nil
	if ctx != nil && s.borrows > 0 {
		s.pendingClose = ctx
		ctx = nil
	}
	s.mu.Unlock()
	if ctx != nil {
		C.slayer_session_close(ctx)
	}
}

// SetLimit sets how long the wait for one batch lasts before it gives up
// with an error. The batch is not cancelled and may keep the device busy,
// so the session refuses every later dispatch.
func (s *Session) SetLimit(limit time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.limit = limit
	if s.ctx == nil {
		return
	}
	C.slayer_session_limit(s.ctx, C.double(limit.Seconds()))
	runtime.KeepAlive(s)
}
