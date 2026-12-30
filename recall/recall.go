// Package recall keeps the answers to questions that are dear to work out and
// are asked again: so many of them at the most, by keys that hold everything
// that decides an answer. An answer is made once however many ask for it at
// once, and the one asked for longest ago makes room for a new one. What is
// handed out is the one that is kept, so nobody may write on it.
package recall

import "sync"

// Recall is the answers kept, by their keys.
type Recall[Key comparable, Answer any] struct {
	// most is how many it keeps.
	most int
	// lock guards held and asked, which counts the askings.
	lock  sync.Mutex
	held  map[Key]*held[Answer]
	asked uint64
}

// held is one answer: who makes it, what it came to, and when it was last
// asked for.
type held[Answer any] struct {
	once   sync.Once
	answer Answer
	err    error
	last   uint64
}

// New is a Recall of so many answers at the most, one or more.
func New[Key comparable, Answer any](most int) *Recall[Key, Answer] {
	return &Recall[Key, Answer]{most: max(most, 1), held: map[Key]*held[Answer]{}}
}

// Of is the answer to a key: the one kept, or else the one work gives, which
// is kept. Who asks for a key while it is being made waits for it. An answer
// that could not be made is not kept, and a key that is not equal to itself
// (one holding a number that is none) is made and never kept.
func (recall *Recall[Key, Answer]) Of(key Key,
	work func() (Answer, error)) (Answer, error) {
	if key != key {
		return work()
	}
	one := recall.entry(key)
	one.once.Do(func() { one.answer, one.err = work() })
	if one.err != nil {
		recall.forget(key, one)
	}
	return one.answer, one.err
}

// entry is where the answer to a key is kept, new if there was none, after
// letting the one asked longest ago go where there is no room for it.
func (recall *Recall[Key, Answer]) entry(key Key) *held[Answer] {
	recall.lock.Lock()
	defer recall.lock.Unlock()
	recall.asked++
	one, known := recall.held[key]
	if !known {
		if len(recall.held) >= recall.most {
			recall.shed()
		}
		one = &held[Answer]{}
		recall.held[key] = one
	}
	one.last = recall.asked
	return one
}

// shed lets the answer asked for longest ago go. The lock is held.
func (recall *Recall[Key, Answer]) shed() {
	var oldest Key
	least := recall.asked
	for key, one := range recall.held {
		if one.last < least {
			oldest, least = key, one.last
		}
	}
	delete(recall.held, oldest)
}

// forget lets an answer that could not be made go, unless its key has been
// given another since.
func (recall *Recall[Key, Answer]) forget(key Key, one *held[Answer]) {
	recall.lock.Lock()
	defer recall.lock.Unlock()
	if recall.held[key] == one {
		delete(recall.held, key)
	}
}
