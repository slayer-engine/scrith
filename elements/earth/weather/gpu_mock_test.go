//go:build darwin

package weather

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/earth/weather/mocks"
	"github.com/slayer-engine/scrith/metal"
)

// errBroken is the error a mock session gives when it is told to break.
var errBroken = errors.New("the session broke")

// the calls a stream solve, a stage and a step make of a session when
// nothing breaks: a stage is its stream solve, a laplacian five times,
// the means, the tendency and a combine a field; a step is three stages
// and a filter a field.
const (
	streamCalls = 3
	laplacians  = 5
	stages      = 3
	stageCalls  = streamCalls + laplacians + 1 + 1 + fields
	stepCalls   = stages*stageCalls + fields
)

// calls counts what a mock session was asked.
type calls struct{ batched, buffered, closed int }

// breaksAt is a mock session whose which-th dispatch or grouped call
// fails, and whose commit gives commit; which of nought breaks none.
// every buffer it makes is empty, so it is for what only passes them on.
func breaksAt(t *testing.T, which int, commit error) (*mocks.MockCompute,
	*calls) {
	t.Helper()
	session, asked := mocks.NewMockCompute(gomock.NewController(t)), &calls{}
	batch := func(string, int, int, []byte, ...metal.Buffer) error {
		asked.batched++
		if asked.batched == which {
			return errBroken
		}
		return nil
	}
	anything := gomock.Any()
	session.EXPECT().Dispatch(anything, anything, anything, anything,
		anything).DoAndReturn(batch).AnyTimes()
	session.EXPECT().Grouped(anything, anything, anything, anything,
		anything).DoAndReturn(batch).AnyTimes()
	session.EXPECT().Commit().Return(commit).AnyTimes()
	return session, asked
}

// streaming is a stream solve of a small weather on a session.
func streaming(t *testing.T) func(*mocks.MockCompute) error {
	made := small(t, 5)
	return func(session *mocks.MockCompute) error {
		return (&device{session: session}).stream(made, made.sky(1, 0, 1),
			metal.Buffer{})
	}
}

// staging is a stage of a small weather on a session.
func staging(t *testing.T) func(*mocks.MockCompute) error {
	made := small(t, 5)
	return func(session *mocks.MockCompute) error {
		return (&device{session: session}).stageOf(made,
			[fields]metal.Buffer{}, [fields]metal.Buffer{}, 1, 0, 1)
	}
}

// stepping is a step of a small weather on a session.
func stepping(t *testing.T) func(*mocks.MockCompute) error {
	made := small(t, 5)
	return func(session *mocks.MockCompute) error {
		return (&device{session: session}).stepOn(made, 1)
	}
}

// callsOf is how many dispatch and grouped calls a run makes of a
// session that breaks nothing, which it must run without an error.
func callsOf(t *testing.T, run func(*mocks.MockCompute) error) int {
	t.Helper()
	session, asked := breaksAt(t, 0, nil)
	if err := run(session); err != nil {
		t.Fatalf("a run that breaks nothing gave %v", err)
	}
	return asked.batched
}

// brokenEach is what a run gives when each of its calls breaks in turn,
// the error for each.
func brokenEach(t *testing.T, run func(*mocks.MockCompute) error) []error {
	t.Helper()
	var given []error
	for which, total := 1, callsOf(t, run); which <= total; which++ {
		session, _ := breaksAt(t, which, nil)
		given = append(given, run(session))
	}
	return given
}

// allBroken fails the test for each error that is not errBroken.
func allBroken(t *testing.T, what string, given []error) {
	t.Helper()
	for which, err := range given {
		if !errors.Is(err, errBroken) {
			t.Errorf("call %d broke and the %s gave %v", which+1, what, err)
		}
	}
}

// TestAnyCallThatBreaksEndsTheStreamSolve
//
//	tests: device.stream
//	behaviour: whichever of the stream solve's three calls breaks, the solve gives that error
//	added: 2026-12-10
func TestAnyCallThatBreaksEndsTheStreamSolve(t *testing.T) {
	allBroken(t, "solve", brokenEach(t, streaming(t)))
}

// TestASolveThatBreaksNothingMakesEveryCall
//
//	tests: device.stream
//	behaviour: with nothing broken the stream solve makes its three calls and gives no error
//	anti-test of: TestAnyCallThatBreaksEndsTheStreamSolve
//	added: 2026-12-10
func TestASolveThatBreaksNothingMakesEveryCall(t *testing.T) {
	if got := callsOf(t, streaming(t)); got != streamCalls {
		t.Errorf("the solve made %d calls, want %d", got, streamCalls)
	}
}

// TestAnyCallThatBreaksEndsTheStage
//
//	tests: device.stageOf
//	behaviour: whichever call of a stage breaks, the stream, a laplacian, the means, tendency or combine, errs
//	added: 2026-12-10
func TestAnyCallThatBreaksEndsTheStage(t *testing.T) {
	allBroken(t, "stage", brokenEach(t, staging(t)))
}

// TestAStageThatBreaksNothingMakesEveryCall
//
//	tests: device.stageOf
//	behaviour: with nothing broken a stage makes its stream solve, five laplacians, means, tendency and combine
//	anti-test of: TestAnyCallThatBreaksEndsTheStage
//	added: 2026-12-10
func TestAStageThatBreaksNothingMakesEveryCall(t *testing.T) {
	if got := callsOf(t, staging(t)); got != stageCalls {
		t.Errorf("the stage made %d calls, want %d", got, stageCalls)
	}
}

// TestAnyCallThatBreaksEndsTheStep
//
//	tests: device.stepOn
//	behaviour: whichever call of the three stages or the filters breaks, or the commit, the step gives that error
//	added: 2026-12-10
func TestAnyCallThatBreaksEndsTheStep(t *testing.T) {
	allBroken(t, "step", brokenEach(t, stepping(t)))
	session, _ := breaksAt(t, 0, errBroken)
	if err := stepping(t)(session); !errors.Is(err, errBroken) {
		t.Errorf("the commit broke and the step gave %v", err)
	}
}

// TestAStepThatBreaksNothingMakesEveryCall
//
//	tests: device.stepOn
//	behaviour: with nothing broken a step makes its three stages and a filter a field, and commits once
//	anti-test of: TestAnyCallThatBreaksEndsTheStep
//	added: 2026-12-10
func TestAStepThatBreaksNothingMakesEveryCall(t *testing.T) {
	if got := callsOf(t, stepping(t)); got != stepCalls {
		t.Errorf("the step made %d calls, want %d", got, stepCalls)
	}
}

// buffersBreakingAt asks a weather for its device on a mock session
// whose which-th buffer fails, or none if which is nought, and gives
// what the session was asked and the error.
func buffersBreakingAt(t *testing.T, which int) (*calls, error) {
	t.Helper()
	session, asked := mocks.NewMockCompute(gomock.NewController(t)), &calls{}
	session.EXPECT().Buffer(gomock.Any()).DoAndReturn(
		func(int) (metal.Buffer, error) {
			asked.buffered++
			if asked.buffered == which {
				return metal.Buffer{}, errBroken
			}
			return metal.Buffer{}, nil
		}).AnyTimes()
	session.EXPECT().Close().Do(func() { asked.closed++ }).AnyTimes()
	_, err := small(t, 5).deviceOn(session)
	return asked, err
}

// TestAnyBufferThatBreaksClosesTheSession
//
//	tests: Weather.deviceOn
//	behaviour: whichever of the device's buffers cannot be made, its error is given and its session is closed once
//	added: 2026-12-10
func TestAnyBufferThatBreaksClosesTheSession(t *testing.T) {
	whole, _ := buffersBreakingAt(t, 0)
	for which := 1; which <= whole.buffered; which++ {
		asked, err := buffersBreakingAt(t, which)
		if !errors.Is(err, errBroken) || asked.closed != 1 {
			t.Errorf("buffer %d broke: %v, closed %d times", which, err,
				asked.closed)
		}
	}
}

// TestEveryBufferThatHoldsLeavesTheSessionOpen
//
//	tests: Weather.deviceOn
//	behaviour: when every buffer is made the device is given and its session is not closed
//	anti-test of: TestAnyBufferThatBreaksClosesTheSession
//	added: 2026-12-10
func TestEveryBufferThatHoldsLeavesTheSessionOpen(t *testing.T) {
	asked, err := buffersBreakingAt(t, 0)
	if err != nil || asked.closed != 0 {
		t.Errorf("every buffer held: %v, closed %d times", err, asked.closed)
	}
}

// opening is what opening and opens give on a mock opener that gives
// an error and no session.
func opening(t *testing.T, given error) (session Compute, open bool,
	err error) {
	t.Helper()
	opener := mocks.NewMockOpener(gomock.NewController(t))
	opener.EXPECT().OpenSession(gomock.Any(), gomock.Any()).Return(nil,
		given).AnyTimes()
	session, err = opened(opener)
	return session, opens(opener), err
}

// TestNoDeviceIsNoGPUAndNotOpen
//
//	tests: opened, opens
//	behaviour: an opener that finds no device gives ErrNoGPU, wrapping the device's own error, and does not open
//	added: 2026-12-10
func TestNoDeviceIsNoGPUAndNotOpen(t *testing.T) {
	session, open, err := opening(t, metal.ErrNoDevice)
	if !errors.Is(err, ErrNoGPU) || !errors.Is(err, metal.ErrNoDevice) {
		t.Errorf("no device gave %v", err)
	}
	if session != nil || open {
		t.Errorf("no device gave a session %v, open %v", session, open)
	}
}

// TestADeviceFromAnOpenerWithNoDeviceIsNoGPU
//
//	tests: Weather.deviceFrom
//	behaviour: asking an opener that finds no device for the weather's device gives ErrNoGPU and no device
//	added: 2026-12-10
func TestADeviceFromAnOpenerWithNoDeviceIsNoGPU(t *testing.T) {
	opener := mocks.NewMockOpener(gomock.NewController(t))
	opener.EXPECT().OpenSession(gomock.Any(), gomock.Any()).Return(nil,
		metal.ErrNoDevice)
	on, err := small(t, 5).deviceFrom(opener)
	if !errors.Is(err, ErrNoGPU) || on != nil {
		t.Errorf("no device gave %v and %v", on, err)
	}
}

// TestAWideGridIsRefusedBeforeTheOpenerIsAsked
//
//	tests: Weather.deviceFrom
//	behaviour: a row wider than the kernels hold is refused, not as ErrNoGPU, without the opener being asked
//	anti-test of: TestADeviceFromAnOpenerWithNoDeviceIsNoGPU
//	added: 2026-12-10
func TestAWideGridIsRefusedBeforeTheOpenerIsAsked(t *testing.T) {
	grid, err := NewGrid(2*widest, 4, 1, 6e7)
	if err != nil {
		t.Fatal(err)
	}
	made := small(t, 5)
	wide, err := New(grid, 18000, 3e6, 2e6, made.stirring, 1)
	if err != nil {
		t.Fatal(err)
	}
	opener := mocks.NewMockOpener(gomock.NewController(t))
	on, err := wide.deviceFrom(opener)
	if err == nil || errors.Is(err, ErrNoGPU) || on != nil {
		t.Errorf("a wide grid gave %v and %v", on, err)
	}
}

// TestKernelsThatDoNotCompileAreNotNoGPU
//
//	tests: opened, opens
//	behaviour: an opener that fails for another reason gives that error as it is, not ErrNoGPU, and does not open
//	anti-test of: TestNoDeviceIsNoGPUAndNotOpen
//	added: 2026-12-10
func TestKernelsThatDoNotCompileAreNotNoGPU(t *testing.T) {
	session, open, err := opening(t, errBroken)
	if err != errBroken || errors.Is(err, ErrNoGPU) {
		t.Errorf("a broken opener gave %v", err)
	}
	if session != nil || open {
		t.Errorf("a broken opener gave a session %v, open %v", session, open)
	}
}
