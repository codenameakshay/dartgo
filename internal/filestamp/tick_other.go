//go:build !linux && !windows

package filestamp

import "time"

// Tick returns a time that no file changed before the call has, and that no file changed
// after it is older than. Other systems stamp files with the exact time.
func Tick() time.Time { return time.Now() }
