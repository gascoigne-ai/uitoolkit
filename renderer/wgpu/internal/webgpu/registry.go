package webgpu

import "sync"

// A registry matches the callbacks of one kind with the calls that wait for
// them. C gets a call ID as userdata1, never a Go pointer.
//
// Access: one insert per asynchronous call, one delete when it fires or the
// caller gives up; a few calls are pending at a time, and callbacks may come
// from any thread. So it is a map from ID to a channel with room for the one
// result, under a mutex, with IDs that never repeat: a callback that comes late
// or twice finds nothing and is counted, and can never reach a later call.
// Rejected: a slice of slots, whose reused IDs would give a late callback to
// the wrong call, and cgo.Handle, which needs cgo and panics on a stale handle.
// Revisit if a profile shows the lock or the channel of each call.
//
// The mutex is never held across a call into C, which may call back on the
// same thread.
type registry[R any] struct {
	mutex   sync.Mutex
	last    uint64
	pending map[uint64]chan R
	dropped uint64
}

// add makes a pending call. Its ID is never zero.
func (r *registry[R]) add() (uint64, <-chan R) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.pending == nil {
		r.pending = map[uint64]chan R{}
	}
	r.last++
	results := make(chan R, 1)
	r.pending[r.last] = results
	return r.last, results
}

// fire hands result to the pending call id and forgets the call. It never
// blocks. A result for a call that is not pending is dropped and counted.
func (r *registry[R]) fire(id uint64, result R) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	results, ok := r.pending[id]
	if !ok {
		r.dropped++
		return
	}
	delete(r.pending, id)
	results <- result
}

// abandon forgets a call whose caller stopped waiting.
func (r *registry[R]) abandon(id uint64) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	delete(r.pending, id)
}

func (r *registry[R]) droppedCount() uint64 {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.dropped
}
