package filestamp

import (
	"syscall"
	"time"
	"unsafe"
)

const clockRealtimeCoarse = 5

// coarseNow is the clock Linux stamps files with. It moves every few milliseconds. Some
// kernels use the exact time instead for a file whose last stamp was looked at.
func coarseNow() (time.Time, bool) {
	var ts syscall.Timespec
	if _, _, errno := syscall.RawSyscall(syscall.SYS_CLOCK_GETTIME, clockRealtimeCoarse, uintptr(unsafe.Pointer(&ts)), 0); errno != 0 {
		return time.Time{}, false
	}
	return time.Unix(ts.Unix()), true
}

// Tick waits until the clock that stamps files is past the time of the call, and returns
// what it shows then. No file changed before the call has a time that late, and every
// file changed after Tick returns does. With time.Now, a file changed just after can have
// an earlier time.
func Tick() time.Time {
	start := time.Now()
	for time.Since(start) < 50*time.Millisecond { // a tick is 10 ms at most
		now, ok := coarseNow()
		if !ok {
			break
		}
		if now.After(start) {
			return now
		}
		time.Sleep(200 * time.Microsecond)
	}
	return start
}
