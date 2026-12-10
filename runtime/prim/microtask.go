package prim

import "sync"

// MicrotaskQueue is a FIFO microtask queue with JavaScript drain semantics:
// a drain runs every task queued before it started plus tasks enqueued by
// those tasks (the queue empties completely), and a nested drain request is
// a no-op because the outer drain is still running.
//
// The Value ABI stores its promise-reaction tasks in this queue; the queue
// itself knows nothing about promises.
//
// Normally one thread drives the queue. The goroutine-async lowering profile
// (runtime/tsgo/goroutine_async.go) runs async bodies on real Go goroutines, so
// callbacks can be enqueued concurrently with the drain the program boundary
// performs; a mutex makes that safe. Drain never holds the mutex across exec,
// so a running task may itself enqueue.
type MicrotaskQueue struct {
	mu      sync.Mutex
	tasks   []func()
	running bool
}

// Enqueue appends fn to the queue.
func (q *MicrotaskQueue) Enqueue(fn func()) {
	q.mu.Lock()
	q.tasks = append(q.tasks, fn)
	q.mu.Unlock()
}

// Len returns the number of pending tasks.
func (q *MicrotaskQueue) Len() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.tasks)
}

// Running reports whether a drain is currently in progress.
func (q *MicrotaskQueue) Running() bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.running
}

// Drain runs pending tasks (in FIFO order) with exec, including tasks
// enqueued during the drain. A nested Drain call is a no-op: the outer
// drain continues after the current task returns. exec receives each task;
// if exec panics with a JS throw payload, Drain does not intercept it —
// the caller decides how to report (the Value ABI prints and continues).
//
// FIFO order is preserved exactly: each iteration hands over the tasks queued
// when it started and runs them in order, so anything enqueued meanwhile runs
// after them.
func (q *MicrotaskQueue) Drain(exec func(fn func())) (drained int) {
	q.mu.Lock()
	if q.running {
		q.mu.Unlock()
		return 0
	}
	q.running = true
	q.mu.Unlock()
	defer func() {
		q.mu.Lock()
		q.running = false
		q.mu.Unlock()
	}()
	for {
		q.mu.Lock()
		if len(q.tasks) == 0 {
			q.mu.Unlock()
			break
		}
		batch := q.tasks
		q.tasks = nil
		q.mu.Unlock()
		for _, task := range batch {
			exec(task)
			drained++
		}
	}
	return drained
}

// Reset discards all pending tasks. Intended for tests and program
// boundaries.
func (q *MicrotaskQueue) Reset() {
	q.mu.Lock()
	q.tasks = nil
	q.mu.Unlock()
}

// All returns a snapshot of the pending tasks (drained by Drain afterwards);
// used by the Value ABI's boundary helpers.
func (q *MicrotaskQueue) All() []func() {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]func(), len(q.tasks))
	copy(out, q.tasks)
	q.tasks = nil
	return out
}
