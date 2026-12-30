package metal

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// shared names the two files of a test, or leaves a variable empty, and
// starts the program's first turn over.
func shared(t *testing.T, turnFile, wordFile string) {
	t.Helper()
	t.Setenv(turnName, turnFile)
	t.Setenv(wordName, wordFile)
	first.come = false
	t.Cleanup(func() { first.come = false })
}

// TestAWaitEndsWhenTheProgramIsToldToStop
//
//	tests: turn, until, StopOn
//	behaviour: a wait for a turn or on a hold ends within a second of the stop, and says so
//	ft:id=metal.turn.stopped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestAWaitEndsWhenTheProgramIsToldToStop(t *testing.T) {
	folder := t.TempDir()
	held := filepath.Join(folder, "word")
	say(t, held, "hold")
	for name, files := range map[string][2]string{
		"turn": {filepath.Join(folder, "turn"), ""}, "word": {"", held},
	} {
		t.Run(name, func(t *testing.T) {
			shared(t, files[0], files[1])
			synctest.Test(t, func(t *testing.T) {
				stop, told := context.WithCancel(context.Background())
				defer StopOn(stop)()
				later(told)
				took, err := waited()
				if took < time.Second || took > 2*time.Second ||
					!errors.Is(err, context.Canceled) || !errors.Is(err, errTurn) {
					t.Errorf("waited %v, %v", took, err)
				}
			})
		})
	}
}

// TestAStoppedWaitIsNotATurnHad
//
//	tests: firstTurn
//	behaviour: after a wait that was stopped, later work waits for the first turn still
//	anti-test of: TestTheFirstTurnIsMadeAndWaitedForOnce
//	ft:id=metal.turn.stopped_is_not_had
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestAStoppedWaitIsNotATurnHad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "turn")
	shared(t, file, "")
	synctest.Test(t, func(t *testing.T) {
		stop, told := context.WithCancel(context.Background())
		release := StopOn(stop)
		later(told)
		if err := turn(); !errors.Is(err, context.Canceled) {
			t.Errorf("stopped: %v", err)
		}
		release()
		later(func() {
			if err := os.Remove(file); err != nil {
				t.Error(err)
			}
		})
		if took, err := waited(); took < time.Second || err != nil {
			t.Errorf("the next waited %v, %v", took, err)
		}
	})
}

// say writes a word into a file.
func say(t *testing.T, file, word string) {
	t.Helper()
	if err := os.WriteFile(file, []byte(word), 0o600); err != nil {
		t.Error(err)
	}
}

// later does something a second from now, on the test's own clock.
func later(do func()) {
	go func() {
		time.Sleep(time.Second)
		do()
	}()
}

// waited is how long a turn took to come, and how it ended.
func waited() (time.Duration, error) {
	began := time.Now()
	err := turn()
	return time.Since(began), err
}

// TestAProgramToldNothingWaitsForNoTurn
//
//	tests: turn, takeFirstTurn
//	behaviour: with neither variable set work is sent at once
//	ft:id=metal.turn.told_nothing
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestAProgramToldNothingWaitsForNoTurn(t *testing.T) {
	shared(t, "", "")
	synctest.Test(t, func(t *testing.T) {
		if took, err := waited(); took != 0 || err != nil {
			t.Errorf("waited %v, %v", took, err)
		}
	})
}

// TestTheFirstTurnIsMadeAndWaitedForOnce
//
//	tests: turn, takeFirstTurn
//	behaviour: the named file is made, work waits till it is taken away, and later work does not
//	ft:id=metal.turn.first_turn
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestTheFirstTurnIsMadeAndWaitedForOnce(t *testing.T) {
	file := filepath.Join(t.TempDir(), "turn")
	shared(t, file, "")
	synctest.Test(t, func(t *testing.T) {
		later(func() {
			if err := os.Remove(file); err != nil {
				t.Errorf("the file was not made: %v", err)
			}
		})
		if took, err := waited(); took < time.Second || err != nil {
			t.Errorf("waited %v, %v", took, err)
		}
		took, err := waited()
		_, made := os.Stat(file)
		if took != 0 || err != nil || !errors.Is(made, fs.ErrNotExist) {
			t.Errorf("a second time waited %v, %v, the file %v", took, err, made)
		}
	})
}

// TestWorkWaitsWhileTheWordIsHold
//
//	tests: turn
//	behaviour: each time, work waits while the file says hold and goes at another word or none
//	ft:id=metal.turn.word
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestWorkWaitsWhileTheWordIsHold(t *testing.T) {
	file := filepath.Join(t.TempDir(), "word")
	shared(t, "", file)
	synctest.Test(t, func(t *testing.T) {
		if took, err := waited(); took != 0 || err != nil {
			t.Errorf("with no file waited %v, %v", took, err)
		}
		for range 2 {
			say(t, file, "hold\n")
			later(func() { say(t, file, "go\n") })
			if took, err := waited(); took < time.Second || err != nil {
				t.Errorf("on hold waited %v, %v", took, err)
			}
		}
		if took, err := waited(); took != 0 || err != nil {
			t.Errorf("on go waited %v, %v", took, err)
		}
	})
}

// TestATurnIsWaitedForAndThenTheWord
//
//	tests: turn, takeFirstTurn
//	behaviour: with both set, work waits for its turn and then while the word is hold
//	ft:id=metal.turn.both
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestATurnIsWaitedForAndThenTheWord(t *testing.T) {
	folder := t.TempDir()
	turnFile := filepath.Join(folder, "turn")
	wordFile := filepath.Join(folder, "word")
	shared(t, turnFile, wordFile)
	say(t, wordFile, "hold")
	synctest.Test(t, func(t *testing.T) {
		later(func() {
			if err := os.Remove(turnFile); err != nil {
				t.Error(err)
			}
			later(func() { say(t, wordFile, "go") })
		})
		if took, err := waited(); took < 2*time.Second || err != nil {
			t.Errorf("waited %v, %v", took, err)
		}
	})
}

// TestATurnThatCannotBeAskedForIsRefused
//
//	tests: takeFirstTurn
//	behaviour: where the file cannot be written no work is sent, then or later
//	ft:id=metal.turn.unwritable
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestATurnThatCannotBeAskedForIsRefused(t *testing.T) {
	shared(t, filepath.Join(t.TempDir(), "absent", "turn"), "")
	for range 2 {
		err := turn()
		if !errors.Is(err, errTurn) || !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("turn: %v", err)
		}
	}
}

// TestATurnNobodyGivesIsGivenUp
//
//	tests: until
//	behaviour: a file never taken away, or a hold never lifted, is an error after six hours
//	ft:id=metal.turn.given_up
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-28
func TestATurnNobodyGivesIsGivenUp(t *testing.T) {
	folder := t.TempDir()
	held := filepath.Join(folder, "word")
	say(t, held, "hold")
	for name, files := range map[string][2]string{
		"turn": {filepath.Join(folder, "turn"), ""}, "word": {"", held},
	} {
		t.Run(name, func(t *testing.T) {
			shared(t, files[0], files[1])
			synctest.Test(t, func(t *testing.T) {
				took, err := waited()
				if took < turnLongest || took > turnLongest+turnOften ||
					!errors.Is(err, errTurn) {
					t.Errorf("waited %v, %v", took, err)
				}
			})
		})
	}
}
