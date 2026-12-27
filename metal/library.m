// the shared shader cache. compiling a library from source costs tens
// of milliseconds; opening the same kernels for every frame, test or
// per-scene variant paid it every time. the cache holds the compiled
// library against its whole source text, so distinct sources can never
// collide, and against the device it was compiled for, so a machine
// with more than one gpu never crosses them.
//
// the cache only grows: a process compiles as many distinct sources as
// it has distinct kernels and per-scene variants, a handful, and each
// entry is the source string and the compiled library it already paid
// for.

#import "library.h"
#include "bridge.h"
#include <stdatomic.h>
#include <stdlib.h>
#include <time.h>

enum {
	libraryCacheLimit = 64,
	pipelineCacheLimit = 256,
};

static NSMutableDictionary<NSString *, id<MTLLibrary>> *kept;
static NSMutableArray<NSString *> *keptOrder;
static NSMutableDictionary<NSArray *, id<MTLComputePipelineState>> *keptPipes;
static NSMutableArray<NSArray *> *keptPipeOrder;
static NSLock *guard;
static long statLibHits;
static long statLibMisses;
static long statPipeHits;
static long statPipeMisses;

static void ensure_cache(void) {
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		kept = [NSMutableDictionary dictionary];
		keptOrder = [NSMutableArray array];
		keptPipes = [NSMutableDictionary dictionary];
		keptPipeOrder = [NSMutableArray array];
		guard = [NSLock new];
	});
}

// slayer_shared_library_count is how many distinct sources the cache
// holds, for the test that shows a second open compiles nothing.
long slayer_shared_library_count(void) {
	if (guard == NULL) {
		return 0;
	}
	[guard lock];
	long count = (long)kept.count;
	[guard unlock];
	return count;
}

void slayer_cache_stats(long *libs, long *pipes, long *lib_hits,
                        long *lib_misses, long *pipe_hits, long *pipe_misses) {
	@autoreleasepool {
		ensure_cache();
		[guard lock];
		if (libs) *libs = (long)kept.count;
		if (pipes) *pipes = (long)keptPipes.count;
		if (lib_hits) *lib_hits = statLibHits;
		if (lib_misses) *lib_misses = statLibMisses;
		if (pipe_hits) *pipe_hits = statPipeHits;
		if (pipe_misses) *pipe_misses = statPipeMisses;
		[guard unlock];
	}
}

static void lru_put(NSMutableDictionary *dict, NSMutableArray *order,
                    id key, id value, NSUInteger limit) {
	if (dict[key] != nil) {
		[order removeObject:key];
	} else if (order.count >= limit) {
		id oldest = order[0];
		[order removeObjectAtIndex:0];
		[dict removeObjectForKey:oldest];
	}
	dict[key] = value;
	[order addObject:key];
}

id<MTLLibrary> slayer_shared_library(id<MTLDevice> device,
                                     const char *source, NSError **why) {
	ensure_cache();
	NSString *text = [NSString stringWithUTF8String:source];
	NSString *name = [NSString stringWithFormat:@"%llu\n%@",
	                  device.registryID, text];
	[guard lock];
	id<MTLLibrary> found = kept[name];
	if (found != nil) {
		statLibHits++;
		[keptOrder removeObject:name];
		[keptOrder addObject:name];
		[guard unlock];
		return found;
	}
	statLibMisses++;
	[guard unlock];
	id<MTLLibrary> made = [device newLibraryWithSource:text
	                                           options:[MTLCompileOptions new]
	                                             error:why];
	if (made != nil) {
		[guard lock];
		lru_put(kept, keptOrder, name, made, libraryCacheLimit);
		[guard unlock];
	}
	return made;
}

id<MTLComputePipelineState> slayer_shared_pipeline(id<MTLDevice> device,
                                                   id<MTLLibrary> library,
                                                   NSString *name,
                                                   NSError **why) {
	ensure_cache();
	NSArray *key = @[library, name];
	[guard lock];
	id<MTLComputePipelineState> found = keptPipes[key];
	if (found != nil) {
		statPipeHits++;
		[keptPipeOrder removeObject:key];
		[keptPipeOrder addObject:key];
		[guard unlock];
		return found;
	}
	statPipeMisses++;
	[guard unlock];
	id<MTLFunction> fn = [library newFunctionWithName:name];
	if (fn == nil) {
		if (why != NULL) {
			*why = [NSError errorWithDomain:@"slayer.metal" code:1
			                       userInfo:@{
				NSLocalizedDescriptionKey:
					[NSString stringWithFormat:@"no kernel named %@", name]
			}];
		}
		return nil;
	}
	id<MTLComputePipelineState> one =
		[device newComputePipelineStateWithFunction:fn error:why];
	if (one != nil) {
		[guard lock];
		lru_put(keptPipes, keptPipeOrder, key, one, pipelineCacheLimit);
		[guard unlock];
	}
	return one;
}

dispatch_semaphore_t slayer_submit(id<MTLCommandBuffer> commands) {
	dispatch_semaphore_t done = dispatch_semaphore_create(0);
	[commands addCompletedHandler:^(id<MTLCommandBuffer> finished) {
		dispatch_semaphore_signal(done);
	}];
	[commands commit];
	return done;
}

// Completion wakes the waiter immediately. Only cancellation needs polling.
static const uint64_t look = 200 * NSEC_PER_USEC;

// stopped is whether waits are stopped: set from Go, when the context a
// drawing stops on is done, and read by every wait at each look. a wait
// ends at the next check, however long the command runs.
static atomic_int stopped;

typedef struct {
	atomic_int stopped;
} cancel_token;

void *slayer_cancel_new(void) {
	cancel_token *tok = calloc(1, sizeof(cancel_token));
	return tok;
}

void slayer_cancel_trigger(void *token) {
	if (token != NULL) {
		atomic_store(&((cancel_token *)token)->stopped, 1);
	}
}

void slayer_cancel_free(void *token) {
	free(token);
}

void slayer_stop_waits(int stop) {
	atomic_store(&stopped, stop != 0);
}

BOOL slayer_waits_stopped(void) {
	return atomic_load(&stopped) != 0;
}

BOOL slayer_wait_command_cancel(id<MTLCommandBuffer> commands,
                                dispatch_semaphore_t done, double limit,
                                void *cancel, NSString *what, NSString **why,
                                int *cancelled) {
	if (cancelled != NULL) {
		*cancelled = 0;
	}
	cancel_token *tok = (cancel_token *)cancel;
	uint64_t begun = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
	while (commands.status != MTLCommandBufferStatusCompleted &&
	       commands.status != MTLCommandBufferStatusError) {
		if ((tok != NULL && atomic_load(&tok->stopped) != 0) ||
		    slayer_waits_stopped()) {
			if (cancelled != NULL) {
				*cancelled = 1;
			}
			*why = [NSString stringWithFormat:
				@"%@ was stopped before it completed; the command may "
				@"still be running on the device, which may stay busy, "
				@"so do not reuse this one", what];
			return NO;
		}
		uint64_t elapsed = clock_gettime_nsec_np(CLOCK_UPTIME_RAW) - begun;
		double left = limit * NSEC_PER_SEC - elapsed;
		if (left <= 0) {
			*why = [NSString stringWithFormat:
				@"%@ did not complete in %g s; the command may still be "
				@"running on the device, which may stay busy, so do not "
				@"reuse this one", what, limit];
			return NO;
		}
		int64_t pause = left < look ? (int64_t)left : look;
		dispatch_time_t wake = dispatch_time(DISPATCH_TIME_NOW, pause);
		if (dispatch_semaphore_wait(done, wake) == 0) {
			break;
		}
	}
	// the command is over, so this returns at once; it leaves its status,
	// error and timestamps final, as every wait on a command has
	[commands waitUntilCompleted];
	return YES;
}

BOOL slayer_wait_command(id<MTLCommandBuffer> commands,
                         dispatch_semaphore_t done, double limit,
                         NSString *what, NSString **why) {
	return slayer_wait_command_cancel(commands, done, limit, NULL, what, why,
	                                  NULL);
}

NSString *slayer_stuck(void) {
	return @"a command timed out earlier and may still be running on the "
	       @"device; do not reuse this one";
}

// the stop as it was measured on a stopped band of the city, 2026-11-16:
// MTLCommandBufferErrorDomain code 1, "Impacting Interactivity
// (0000000e:kIOGPUCommandBufferCallbackErrorImpactingInteractivity)",
// over an underlying IOGPUCommandQueueErrorDomain code 14, its encoder
// faulted. metal's own code is only "internal"; the underlying one names it.
static NSString *const displayStopDomain = @"IOGPUCommandQueueErrorDomain";

// displayStopCode is kIOGPUCommandBufferCallbackErrorImpactingInteractivity.
static const NSInteger displayStopCode = 0xe;

BOOL slayer_stopped_for_display(NSError *why) {
	NSError *under = why.userInfo[NSUnderlyingErrorKey];
	return why != nil &&
	       [why.domain isEqualToString:MTLCommandBufferErrorDomain] &&
	       [under.domain isEqualToString:displayStopDomain] &&
	       under.code == displayStopCode;
}

// encoder_states is each encoder's execution state, from a command made
// to keep them, which is what says whether the kernel ran, faulted or
// was never reached when the command stopped
static NSString *encoder_states(NSError *why) {
	NSArray *infos = why.userInfo[MTLCommandBufferEncoderInfoErrorKey];
	NSMutableArray<NSString *> *states = [NSMutableArray array];
	for (id<MTLCommandBufferEncoderInfo> info in infos) {
		[states addObject:[NSString stringWithFormat:@"%@ state %ld",
		                   info.label, (long)info.errorState]];
	}
	return [states componentsJoinedByString:@", "];
}

NSString *slayer_command_failure(NSString *what, NSError *why) {
	NSString *said = [NSString stringWithFormat:@"%@: %@ (%@ code %ld)",
	                  what, why.localizedDescription, why.domain,
	                  (long)why.code];
	if (!slayer_keeps_encoder_states()) {
		return said;
	}
	return [NSString stringWithFormat:@"%@; encoders: [%@]; user info: %@",
	        said, encoder_states(why), why.userInfo];
}

BOOL slayer_keeps_encoder_states(void) {
	static BOOL kept;
	static dispatch_once_t once;
	dispatch_once(&once, ^{
		kept = getenv("SLAYER_BAND_TIMES") != NULL;
	});
	return kept;
}
