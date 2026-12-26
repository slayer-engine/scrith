package dapple

import (
	"runtime"
	"sync"
	"sync/atomic"
)

// inParallel does count jobs, as many at once as Go is given threads, and
// returns when all are done. Each job writes only what is its own, so what
// they make does not depend on their order.
func inParallel(count int, job func(index int)) {
	var workers sync.WaitGroup
	var taken atomic.Int64
	for range min(runtime.GOMAXPROCS(0), count) {
		workers.Go(func() {
			for {
				index := int(taken.Add(1)) - 1
				if index >= count {
					return
				}
				job(index)
			}
		})
	}
	workers.Wait()
}
