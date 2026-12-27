// a session on the gpu: one library of kernels, buffers that outlive a
// dispatch, and a batch of dispatches encoded into one command, so work
// that steps many times, as a fluid does, stays on the device between
// its steps. built with ARC; the session holds its objects through
// retained bridges, its pipelines and buffers in arrays, and gives them
// back on close.

#import <Foundation/Foundation.h>
#import <Metal/Metal.h>
#include <stdatomic.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include "bridge.h"
#include "library.h"

enum {
	maxSessionBindings = 31,
	maxSessionParams = 4096,
};

typedef struct {
	void *device;
	void *queue;
	void *pipelines;
	void *buffers;
	void *commands;
	void *encoder;
	int kernel;
	int bound[maxSessionBindings];
	long bound_off[maxSessionBindings];
	int bound_count;
	int dispatches;
	uint64_t encode_start_ns;
	double gpu;
	double limit; // seconds one batch may take before the wait gives up
	atomic_int stuck; // set when a batch outran its limit or was cancelled
	atomic_int refs;        // caller + live flights + pending GPU completion handlers
	atomic_int device_busy; // submitted command buffers not yet completed by the GPU
} session;

typedef struct {
	session *owner;
	void *commands;
	void *done;
	double limit;
	double encode_sec;
	int dispatches;
} session_flight;

// session_release drops one reference to s and frees it when the last
// reference (caller, flight handle, or GPU completion handler) is gone.
static void session_release(session *s) {
	if (s == NULL || atomic_fetch_sub(&s->refs, 1) > 1) {
		return;
	}
	// under a pool, as every call from Go is: what these objects
	// autorelease as they go has nowhere else to drain
	@autoreleasepool {
		if (s->encoder != NULL) {
			id<MTLComputeCommandEncoder> encoder =
				(__bridge_transfer id<MTLComputeCommandEncoder>)s->encoder;
			[encoder endEncoding];
			s->encoder = NULL;
		}
		if (s->commands != NULL) {
			(void)(__bridge_transfer id)s->commands;
			s->commands = NULL;
		}
		(void)(__bridge_transfer id)s->buffers;
		(void)(__bridge_transfer id)s->pipelines;
		(void)(__bridge_transfer id)s->queue;
		(void)(__bridge_transfer id)s->device;
	}
	free(s);
}

// tell writes why something failed into err, cut to fit
static void tell(char *err, int errlen, NSString *what) {
	if (err == NULL || errlen <= 0) {
		return;
	}
	strncpy(err, [what UTF8String], errlen - 1);
	err[errlen - 1] = 0;
}

// library is the source compiled on a device, through the process's
// shared shader cache, or says why not
static id<MTLLibrary> library(id<MTLDevice> device, const char *source,
                              char *err, int errlen) {
	NSError *why = nil;
	id<MTLLibrary> made = slayer_shared_library(device, source, &why);
	if (made == nil) {
		tell(err, errlen, [NSString stringWithFormat:@"compile: %@",
		                   why.localizedDescription]);
	}
	return made;
}

// pipelines preserves the caller's kernel numbering through the shared
// bounded pipeline cache.
static NSMutableArray *pipelines(id<MTLDevice> device, id<MTLLibrary> made,
                                 const char **kernels, int count, char *err,
                                 int errlen) {
	NSMutableArray *all = [NSMutableArray arrayWithCapacity:count];
	for (int k = 0; k < count; k++) {
		NSString *name = [NSString stringWithUTF8String:kernels[k]];
		if (name == nil) {
			tell(err, errlen, @"invalid UTF-8 in kernel name");
			return nil;
		}
		NSError *why = nil;
		id<MTLComputePipelineState> one =
			slayer_shared_pipeline(device, made, name, &why);
		if (one == nil) {
			NSString *msg = why.localizedDescription;
			if ([msg hasPrefix:@"no kernel named "]) {
				tell(err, errlen, msg);
			} else {
				tell(err, errlen, [NSString stringWithFormat:@"pipeline %@: %@",
				                   name, msg]);
			}
			return nil;
		}
		[all addObject:one];
	}
	return all;
}

void *slayer_session_open(const char *source, const char **kernels,
                          int count, int *nodevice, char *err, int errlen) {
	@autoreleasepool {
		*nodevice = 0;
		id<MTLDevice> device = MTLCreateSystemDefaultDevice();
		if (device == nil) {
			*nodevice = 1;
			tell(err, errlen, @"no metal device");
			return NULL;
		}
		id<MTLLibrary> made = library(device, source, err, errlen);
		if (made == nil) {
			return NULL;
		}
		NSMutableArray *all = pipelines(device, made, kernels, count, err,
		                                errlen);
		if (all == nil) {
			return NULL;
		}
		id<MTLCommandQueue> queue = [device newCommandQueue];
		if (queue == nil) {
			tell(err, errlen, @"could not make a command queue");
			return NULL;
		}
		session *s = calloc(1, sizeof(session));
		if (s == NULL) {
			tell(err, errlen, @"out of memory for the session");
			return NULL;
		}
		s->device = (__bridge_retained void *)device;
		s->queue = (__bridge_retained void *)queue;
		s->pipelines = (__bridge_retained void *)all;
		s->buffers = (__bridge_retained void *)[NSMutableArray array];
		atomic_init(&s->refs, 1);
		atomic_init(&s->device_busy, 0);
		return s;
	}
}

void slayer_session_limit(void *ctx, double seconds) {
	((session *)ctx)->limit = seconds;
}

int slayer_session_buffer_with_mode(void *ctx, long length, int private_mode,
                                    char *err, int errlen) {
	@autoreleasepool {
		session *s = ctx;
		id<MTLDevice> device = (__bridge id<MTLDevice>)s->device;
		NSMutableArray *buffers = (__bridge NSMutableArray *)s->buffers;
		if (length < 0 || (NSUInteger)length > device.maxBufferLength) {
			tell(err, errlen, @"buffer exceeds device limit");
			return -1;
		}
		MTLResourceOptions opts = private_mode != 0
			? MTLResourceStorageModePrivate
			: MTLResourceStorageModeShared;
		id<MTLBuffer> made = [device
			newBufferWithLength:(NSUInteger)(length > 0 ? length : 1)
			            options:opts];
		if (made == nil) {
			tell(err, errlen, @"could not make a buffer");
			return -1;
		}
		if (private_mode == 0) {
			memset(made.contents, 0, made.length);
		}
		[buffers addObject:made];
		return (int)buffers.count - 1;
	}
}

int slayer_session_buffer(void *ctx, long length, char *err, int errlen) {
	return slayer_session_buffer_with_mode(ctx, length, 0, err, errlen);
}

// reading a buffer out of the array may hand it back retained and
// autoreleased. Go's threads have no autorelease pool of their own, so
// without one here that last reference is never dropped, and the buffer
// outlives its session for as long as the process runs.
void *slayer_session_contents(void *ctx, int buffer) {
	@autoreleasepool {
		session *s = ctx;
		NSMutableArray *buffers = (__bridge NSMutableArray *)s->buffers;
		if (buffer < 0 || buffer >= (int)buffers.count) {
			return NULL;
		}
		id<MTLBuffer> buf = buffers[buffer];
		if (buf.storageMode == MTLStorageModePrivate) {
			return NULL;
		}
		return buf.contents;
	}
}

int slayer_session_pipeline_info(void *ctx, int kernel, int *max_threads,
                                 int *exec_width) {
	@autoreleasepool {
		session *s = ctx;
		NSArray *all = (__bridge NSArray *)s->pipelines;
		if (kernel < 0 || kernel >= (int)all.count) {
			return 1;
		}
		id<MTLComputePipelineState> made = all[kernel];
		if (max_threads != NULL) {
			*max_threads = (int)made.maxTotalThreadsPerThreadgroup;
		}
		if (exec_width != NULL) {
			*exec_width = (int)made.threadExecutionWidth;
		}
		return 0;
	}
}

// ensure_commands starts a command buffer on s if none is active.
static id<MTLCommandBuffer> ensure_commands(session *s) {
	if (s->commands == NULL) {
		id<MTLCommandQueue> queue = (__bridge id<MTLCommandQueue>)s->queue;
		id<MTLCommandBuffer> commands = [queue commandBuffer];
		if (commands == nil) {
			return nil;
		}
		s->encode_start_ns = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
		s->dispatches = 0;
		s->commands = (__bridge_retained void *)commands;
	}
	return (__bridge id<MTLCommandBuffer>)s->commands;
}

// encoding is the batch's compute encoder, begun if there is none.
static id<MTLComputeCommandEncoder> encoding(session *s) {
	if (s->encoder == NULL) {
		id<MTLCommandBuffer> commands = ensure_commands(s);
		if (commands == nil) {
			return nil;
		}
		id<MTLComputeCommandEncoder> encoder = [commands computeCommandEncoder];
		if (encoder == nil) {
			return nil;
		}
		s->kernel = -1;
		s->bound_count = 0;
		s->encoder = (__bridge_retained void *)encoder;
	}
	return (__bridge id<MTLComputeCommandEncoder>)s->encoder;
}

int slayer_session_copy(void *ctx, int dst, long dst_off, int src,
                        long src_off, long length, char *err, int errlen) {
	@autoreleasepool {
		session *s = ctx;
		if (atomic_load(&s->stuck) != 0) {
			tell(err, errlen, slayer_stuck());
			return 1;
		}
		NSArray *held = (__bridge NSArray *)s->buffers;
		if (dst < 0 || dst >= (int)held.count ||
		    src < 0 || src >= (int)held.count) {
			tell(err, errlen, @"invalid buffer index for copy");
			return 1;
		}
		if (length < 0 || dst_off < 0 || src_off < 0) {
			tell(err, errlen, @"invalid copy range");
			return 1;
		}
		id<MTLBuffer> dstBuf = held[dst];
		id<MTLBuffer> srcBuf = held[src];
		if ((NSUInteger)dst_off + (NSUInteger)length > dstBuf.length ||
		    (NSUInteger)src_off + (NSUInteger)length > srcBuf.length) {
			tell(err, errlen, @"copy range exceeds buffer length");
			return 1;
		}
		if (length == 0) {
			return 0;
		}
		if (s->encoder != NULL) {
			id<MTLComputeCommandEncoder> enc =
				(__bridge_transfer id<MTLComputeCommandEncoder>)s->encoder;
			[enc endEncoding];
			s->encoder = NULL;
			s->kernel = -1;
			s->bound_count = 0;
		}
		id<MTLCommandBuffer> commands = ensure_commands(s);
		if (commands == nil) {
			tell(err, errlen, @"could not begin command buffer for copy");
			return 1;
		}
		id<MTLBlitCommandEncoder> blit = [commands blitCommandEncoder];
		if (blit == nil) {
			tell(err, errlen, @"could not encode buffer copy");
			return 1;
		}
		[blit copyFromBuffer:srcBuf
		        sourceOffset:(NSUInteger)src_off
		            toBuffer:dstBuf
		   destinationOffset:(NSUInteger)dst_off
		                size:(NSUInteger)length];
		[blit endEncoding];
		s->dispatches++;
		return 0;
	}
}

static int encode_one(session *s, int kernel, const int *buffers,
                      const long *offsets, int count, const void *params,
                      int paramlen, int width, int height, int tg_width,
                      int tg_height, int grouped, char *err, int errlen) {
	NSArray *all = (__bridge NSArray *)s->pipelines;
	NSArray *held = (__bridge NSArray *)s->buffers;
	if (kernel < 0 || kernel >= (int)all.count) {
		tell(err, errlen, @"no such kernel");
		return 1;
	}
	if (width <= 0 || height <= 0) {
		tell(err, errlen, @"invalid dispatch dimensions");
		return 1;
	}
	int extra = (params != NULL && paramlen > 0) ? 1 : 0;
	if (count < 0 || count + extra > maxSessionBindings) {
		tell(err, errlen, @"too many buffer bindings");
		return 1;
	}
	if (paramlen < 0 || paramlen > maxSessionParams) {
		tell(err, errlen, @"parameter block exceeds 4096 bytes");
		return 1;
	}
	for (int b = 0; b < count; b++) {
		if (buffers[b] < 0 || buffers[b] >= (int)held.count) {
			tell(err, errlen, @"buffer index out of range");
			return 1;
		}
		long off = offsets != NULL ? offsets[b] : 0;
		id<MTLBuffer> buf = held[buffers[b]];
		if (off < 0 || (NSUInteger)off >= buf.length) {
			tell(err, errlen, @"buffer offset out of range");
			return 1;
		}
	}
	id<MTLComputePipelineState> made = all[kernel];
	NSUInteger maxThreads = made.maxTotalThreadsPerThreadgroup;
	if (grouped && (NSUInteger)width > maxThreads) {
		tell(err, errlen, @"grouped width exceeds pipeline threadgroup limit");
		return 1;
	}
	if (!grouped && (tg_width > 0 || tg_height > 0)) {
		if (tg_width <= 0 || tg_height <= 0 ||
		    (NSUInteger)tg_width * (NSUInteger)tg_height > maxThreads) {
			tell(err, errlen, @"threadgroup size exceeds pipeline limit");
			return 1;
		}
	}
	id<MTLComputeCommandEncoder> encoder = encoding(s);
	if (encoder == nil) {
		tell(err, errlen, @"could not encode a session batch");
		return 1;
	}
	if (s->kernel != kernel) {
		[encoder setComputePipelineState:made];
		s->kernel = kernel;
	}
	// Bindings persist on this encoder. Keep only the current prefix:
	// setBytes below may replace the very next buffer slot.
	for (int b = 0; b < count; b++) {
		long off = offsets != NULL ? offsets[b] : 0;
		if (b < s->bound_count && buffers[b] == s->bound[b] &&
		    off == s->bound_off[b]) {
			continue;
		}
		[encoder setBuffer:held[buffers[b]]
		            offset:(NSUInteger)off
		           atIndex:(NSUInteger)b];
	}
	s->bound_count = count;
	for (int b = 0; b < count; b++) {
		s->bound[b] = buffers[b];
		s->bound_off[b] = offsets != NULL ? offsets[b] : 0;
	}
	if (extra) {
		[encoder setBytes:params
		           length:(NSUInteger)paramlen
		          atIndex:(NSUInteger)count];
	}
	if (grouped) {
		[encoder dispatchThreadgroups:MTLSizeMake(height, 1, 1)
		        threadsPerThreadgroup:MTLSizeMake(width, 1, 1)];
		s->dispatches++;
		return 0;
	}
	NSUInteger across = made.threadExecutionWidth;
	NSUInteger down = maxThreads / across;
	if (tg_width > 0 && tg_height > 0) {
		across = (NSUInteger)tg_width;
		down = (NSUInteger)tg_height;
	} else if (height == 1) {
		across = maxThreads;
		down = 1;
	}
	[encoder dispatchThreads:MTLSizeMake(width, height, 1)
	   threadsPerThreadgroup:MTLSizeMake(across, down, 1)];
	s->dispatches++;
	return 0;
}

int slayer_session_dispatch_shaped(void *ctx, int kernel, const int *buffers,
                                   const long *offsets, int count,
                                   const void *params, int paramlen,
                                   int width, int height, int tg_width,
                                   int tg_height, int grouped, char *err,
                                   int errlen) {
	@autoreleasepool {
		session *s = ctx;
		if (atomic_load(&s->stuck) != 0) {
			tell(err, errlen, slayer_stuck());
			return 1;
		}
		return encode_one(s, kernel, buffers, offsets, count, params, paramlen,
		                  width, height, tg_width, tg_height, grouped, err,
		                  errlen);
	}
}

int slayer_session_dispatch(void *ctx, int kernel, const int *buffers,
                            int count, const void *params, int paramlen,
                            int width, int height, int grouped, char *err,
                            int errlen) {
	return slayer_session_dispatch_shaped(ctx, kernel, buffers, NULL, count,
	                                      params, paramlen, width, height, 0, 0,
	                                      grouped, err, errlen);
}

int slayer_session_encode_plan(void *ctx, const slayer_plan_step *steps,
                               int count, const void *param_blob,
                               long param_blob_len, char *err, int errlen) {
	@autoreleasepool {
		session *s = ctx;
		if (atomic_load(&s->stuck) != 0) {
			tell(err, errlen, slayer_stuck());
			return 1;
		}
		const char *blob = (const char *)param_blob;
		for (int i = 0; i < count; i++) {
			const slayer_plan_step *st = &steps[i];
			const void *pp = NULL;
			if (st->param_len > 0) {
				if (blob == NULL || st->param_offset < 0 ||
				    (long)st->param_offset + st->param_len > param_blob_len) {
					tell(err, errlen, @"plan parameter slice out of range");
					return 1;
				}
				pp = blob + st->param_offset;
			}
			if (encode_one(s, st->kernel, st->buffers, st->offsets,
			               st->buffer_count, pp, st->param_len,
			               st->width, st->height, st->tg_width, st->tg_height,
			               st->grouped, err, errlen) != 0) {
				return 1;
			}
		}
		return 0;
	}
}

void *slayer_session_submit(void *ctx, int *empty, char *err, int errlen) {
	@autoreleasepool {
		session *s = ctx;
		if (empty != NULL) {
			*empty = 0;
		}
		if (atomic_load(&s->stuck) != 0) {
			tell(err, errlen, slayer_stuck());
			return NULL;
		}
		if (s->commands == NULL) {
			if (empty != NULL) {
				*empty = 1;
			}
			return NULL;
		}
		if (s->encoder != NULL) {
			id<MTLComputeCommandEncoder> encoder =
				(__bridge_transfer id<MTLComputeCommandEncoder>)s->encoder;
			s->encoder = NULL;
			[encoder endEncoding];
		}
		id<MTLCommandBuffer> commands =
			(__bridge_transfer id<MTLCommandBuffer>)s->commands;
		s->commands = NULL;
		uint64_t now = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
		double encodeSec = (double)(now - s->encode_start_ns) / NSEC_PER_SEC;
		int dispatches = s->dispatches;
		s->dispatches = 0;
		session_flight *f = calloc(1, sizeof(session_flight));
		if (f == NULL) {
			tell(err, errlen, @"out of memory for flight");
			return NULL;
		}
		f->owner = s;
		f->limit = s->limit;
		f->encode_sec = encodeSec;
		f->dispatches = dispatches;
		atomic_fetch_add(&s->refs, 2);
		atomic_fetch_add(&s->device_busy, 1);
		dispatch_semaphore_t done = dispatch_semaphore_create(0);
		[commands addCompletedHandler:^(id<MTLCommandBuffer> finished) {
			@autoreleasepool {
				atomic_fetch_sub(&s->device_busy, 1);
				// Defer the completion handler's release off Metal's
				// completion queue so releasing the command buffer does
				// not dealloc the command queue without an autorelease pool.
				dispatch_async(dispatch_get_global_queue(QOS_CLASS_DEFAULT, 0), ^{
					session_release(s);
				});
				dispatch_semaphore_signal(done);
			}
		}];
		[commands commit];
		f->done = (__bridge_retained void *)done;
		f->commands = (__bridge_retained void *)commands;
		return f;
	}
}

int slayer_flight_wait(void *flight, void *cancel, slayer_flight_timing *out,
                       char *err, int errlen) {
	@autoreleasepool {
		session_flight *f = flight;
		id<MTLCommandBuffer> commands =
			(__bridge id<MTLCommandBuffer>)f->commands;
		dispatch_semaphore_t done =
			(__bridge dispatch_semaphore_t)f->done;
		uint64_t waitStart = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
		NSString *why = nil;
		int cancelled = 0;
		if (!slayer_wait_command_cancel(commands, done, f->limit, cancel,
		                                @"the session batch", &why,
		                                &cancelled)) {
			if (f->owner != NULL) {
				atomic_store(&f->owner->stuck, 1);
			}
			tell(err, errlen, why);
			return cancelled ? 2 : 1;
		}
		uint64_t waitEnd = clock_gettime_nsec_np(CLOCK_UPTIME_RAW);
		if (commands.error != nil) {
			tell(err, errlen, [NSString stringWithFormat:@"run: %@",
			                   commands.error.localizedDescription]);
			return 1;
		}
		double gpuSec = commands.GPUEndTime - commands.GPUStartTime;
		if (gpuSec < 0) {
			gpuSec = 0;
		}
		double queueSec = commands.GPUStartTime - commands.kernelStartTime;
		if (queueSec < 0) {
			queueSec = 0;
		}
		if (f->owner != NULL) {
			f->owner->gpu += gpuSec;
		}
		if (out != NULL) {
			out->encode_sec = f->encode_sec;
			out->queue_sec = queueSec;
			out->gpu_sec = gpuSec;
			out->wait_sec = (double)(waitEnd - waitStart) / NSEC_PER_SEC;
			out->dispatches = f->dispatches;
		}
		return 0;
	}
}

void slayer_flight_free(void *flight) {
	if (flight == NULL) {
		return;
	}
	@autoreleasepool {
		session_flight *f = flight;
		if (f->commands != NULL) {
			(void)(__bridge_transfer id)f->commands;
			f->commands = NULL;
		}
		if (f->done != NULL) {
			(void)(__bridge_transfer id)f->done;
			f->done = NULL;
		}
		if (f->owner != NULL) {
			session_release(f->owner);
			f->owner = NULL;
		}
		free(f);
	}
}

int slayer_session_commit(void *ctx, char *err, int errlen) {
	int empty = 0;
	void *flight = slayer_session_submit(ctx, &empty, err, errlen);
	if (empty) {
		return 0;
	}
	if (flight == NULL) {
		return 1;
	}
	int rc = slayer_flight_wait(flight, NULL, NULL, err, errlen);
	slayer_flight_free(flight);
	return rc;
}

double slayer_session_gpu(void *ctx) { return ((session *)ctx)->gpu; }

int slayer_session_busy(void *ctx) {
	if (ctx == NULL) {
		return 0;
	}
	return atomic_load(&((session *)ctx)->device_busy) > 0 ? 1 : 0;
}

int slayer_session_stuck(void *ctx) {
	if (ctx == NULL) {
		return 0;
	}
	return atomic_load(&((session *)ctx)->stuck) != 0 ? 1 : 0;
}

void slayer_session_close(void *ctx) {
	if (ctx == NULL) {
		return;
	}
	session *s = ctx;
	// End any unsubmitted encoder/command buffer before releasing the caller's
	// reference; flights and GPU completion handlers may still hold refs.
	@autoreleasepool {
		if (s->encoder != NULL) {
			id<MTLComputeCommandEncoder> encoder =
				(__bridge_transfer id<MTLComputeCommandEncoder>)s->encoder;
			[encoder endEncoding];
			s->encoder = NULL;
		}
		if (s->commands != NULL) {
			(void)(__bridge_transfer id)s->commands;
			s->commands = NULL;
		}
	}
	session_release(s);
}
