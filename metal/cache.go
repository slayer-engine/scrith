//go:build darwin

package metal

/*
#include "bridge.h"
*/
import "C"

// CacheStats reports counts and hit/miss totals for the unified bounded
// shader library and compute pipeline caches.
type CacheStats struct {
	Libraries      int
	Pipelines      int
	LibraryHits    int
	LibraryMisses  int
	PipelineHits   int
	PipelineMisses int
}

// ShaderCacheStats returns a snapshot of the process-wide bounded
// library and pipeline cache counters.
func ShaderCacheStats() CacheStats {
	var libs, pipes, lh, lm, ph, pm C.long
	C.slayer_cache_stats(&libs, &pipes, &lh, &lm, &ph, &pm)
	return CacheStats{
		Libraries:      int(libs),
		Pipelines:      int(pipes),
		LibraryHits:    int(lh),
		LibraryMisses:  int(lm),
		PipelineHits:   int(ph),
		PipelineMisses: int(pm),
	}
}
