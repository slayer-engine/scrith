package recall

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"errors"
	"math"
	"sync"
	"sync/atomic"
	"testing"
)

// asking is a Recall of numbers and how many answers it has had made.
func asking(most int) (ask func(float64) float64, made *atomic.Int64) {
	kept := New[float64, float64](most)
	made = &atomic.Int64{}
	return func(key float64) float64 {
		answer, _ := kept.Of(key, func() (float64, error) {
			made.Add(1)
			return 2 * key, nil
		})
		return answer
	}, made
}

// TestAnAnswerIsMadeOnce
//
//	tests: New, Recall.Of
//	behaviour: many asking a key at once have one answer made, and another key has its own
//	added: 2026-12-28
//
//	ft:id=recall.an_answer_is_made_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAnAnswerIsMadeOnce(t *testing.T) {
	t.Parallel()
	ask, made := asking(4)
	var askers sync.WaitGroup
	for range 16 {
		askers.Go(func() {
			if got := ask(3); got != 6 {
				t.Errorf("3 is answered %v", got)
			}
		})
	}
	askers.Wait()
	if got := ask(4); got != 8 || made.Load() != 2 {
		t.Errorf("4 is answered %v after %d were made", got, made.Load())
	}
}

// TestTheOneAskedLongestAgoMakesRoom
//
//	tests: Recall.Of, Recall.shed
//	behaviour: past its limit the answer asked longest ago is made again, and no other
//	added: 2026-12-28
//
//	ft:id=recall.the_oldest_makes_room
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheOneAskedLongestAgoMakesRoom(t *testing.T) {
	t.Parallel()
	ask, made := asking(2)
	for _, each := range []struct {
		key  float64
		made int64
	}{{1, 1}, {2, 2}, {1, 2}, {3, 3}, {1, 3}, {2, 4}} {
		ask(each.key)
		if got := made.Load(); got != each.made {
			t.Fatalf("after asking %v, %d were made, not %d", each.key, got,
				each.made)
		}
	}
}

// TestWhatCouldNotBeMadeIsNotKept
//
//	tests: Recall.Of, Recall.forget
//	behaviour: a failure is asked again, and a key that is no number is never kept
//	anti-test of: TestAnAnswerIsMadeOnce
//	added: 2026-12-28
//
//	ft:id=recall.what_could_not_be_made_is_not_kept
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestWhatCouldNotBeMadeIsNotKept(t *testing.T) {
	t.Parallel()
	kept := New[float64, int](0)
	refused := errors.New("no")
	if _, err := kept.Of(1, func() (int, error) { return 0, refused }); err != refused {
		t.Fatalf("the refusal is %v", err)
	}
	for _, key := range []float64{1, math.NaN(), math.NaN()} {
		if got, err := kept.Of(key, func() (int, error) { return 7, nil }); got != 7 || err != nil {
			t.Fatalf("%v is answered %d, %v", key, got, err)
		}
	}
	if len(kept.held) != 1 {
		t.Errorf("%d answers are kept", len(kept.held))
	}
}
