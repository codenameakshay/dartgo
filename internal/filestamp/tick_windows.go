package filestamp

import "time"

// Tick waits until the clock moves, and returns the new time. Windows stamps files with the
// clock of time.Now, which moves in steps of up to 16 ms: a file changed before the call has an
// earlier time, and every file changed after Tick returns does not.
func Tick() time.Time {
	start := time.Now().Round(0)
	for {
		if now := time.Now().Round(0); now.After(start) {
			return now
		}
		time.Sleep(200 * time.Microsecond)
	}
}
