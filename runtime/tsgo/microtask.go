package tsgo

// Microtasks are queued in FIFO order. The runtime is single-threaded, like
// the JavaScript event loop it models, so no locking is needed here.
var microtaskQueue []func() Value

var microtasksRunning bool

// QueueMicrotask appends fn to the microtask queue and returns undefined,
// matching JavaScript's void-returning global. Nil callbacks are ignored.
func QueueMicrotask(fn func() Value) Value {
	if fn == nil {
		return Undefined
	}
	microtaskQueue = append(microtaskQueue, fn)
	return Undefined
}

// RunMicrotasks drains the queue in FIFO order, including tasks queued by
// other tasks, and returns the result of the last task (or undefined).
func RunMicrotasks() Value {
	if microtasksRunning {
		// A nested drain is a no-op; the outer drain continues after the
		// current task returns.
		return Undefined
	}
	microtasksRunning = true
	defer func() {
		microtasksRunning = false
		// Rejections are reported only after every queued reaction had a
		// chance to attach a handler.
		reportUnhandledRejections()
	}()

	last := Undefined
	for len(microtaskQueue) > 0 {
		task := microtaskQueue[0]
		microtaskQueue = microtaskQueue[1:]
		last = task()
	}
	return last
}

// ResetMicrotasks discards all pending microtasks. It is intended for tests
// and program boundaries.
func ResetMicrotasks() {
	microtaskQueue = nil
	resetUnhandledRejections()
}

// runMicrotasksAtBoundary drains everything queued before Main returns. A
// throwing microtask is reported and does not prevent later tasks from running.
func runMicrotasksAtBoundary() {
	for len(microtaskQueue) > 0 {
		func() {
			defer func() {
				if r := recover(); r != nil {
					if v, ok := RecoverThrown(r); ok {
						PrintError(v)
						return
					}
					panic(r)
				}
			}()
			_ = RunMicrotasks()
		}()
	}
}
