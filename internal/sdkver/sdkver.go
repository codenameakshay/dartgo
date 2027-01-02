// Package sdkver holds the Dart SDK release whose output this process reproduces. dartgo is
// a port of the newest release; code that behaves differently in an older supported one asks
// Before.
package sdkver

import (
	"fmt"
	"strconv"
	"strings"
)

// Newest is the release dartgo is ported from.
var Newest = [3]int{3, 14, 4}

// One process serves one SDK: a command sets target before any work starts, and the analyze
// worker's socket is keyed by the SDK's version file.
var target = Newest

// Set makes the process reproduce release v, such as "3.13.7". Call it before starting
// goroutines that read the version.
func Set(v string) {
	t := Newest
	for i, part := range strings.SplitN(v, ".", 3) {
		n, err := strconv.Atoi(part)
		if err != nil {
			return // not a release; callers reject those before they get here
		}
		t[i] = n
	}
	target = t
}

// Before reports whether the target release is older than major.minor.patch.
func Before(major, minor, patch int) bool {
	o := [3]int{major, minor, patch}
	for i := range target {
		if target[i] != o[i] {
			return target[i] < o[i]
		}
	}
	return false
}

// Language is the target's current language version.
func Language() (major, minor int) { return target[0], target[1] }

// String is the target release, such as "3.13.7".
func String() string { return fmt.Sprintf("%d.%d.%d", target[0], target[1], target[2]) }
