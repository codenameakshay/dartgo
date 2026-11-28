// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/profile.dart.
package exhaustive

import (
	"fmt"
	"io"
	"sort"
)

// ProfileEnabled turns on the counters of ProfileCount.
var ProfileEnabled bool

var profileCounts = map[string]int{}

func ProfileCount(name string, subname ...string) {
	if !ProfileEnabled {
		return
	}
	profileCounts[name]++
	if len(subname) > 0 {
		ProfileCount(name + "/" + subname[0])
	}
}

func ProfileLog(w io.Writer) {
	names := make([]string, 0, len(profileCounts))
	nameLen := 0
	for n := range profileCounts {
		names = append(names, n)
		nameLen = max(nameLen, len(n))
	}
	sort.Strings(names)
	countLen := 0
	for _, c := range profileCounts {
		countLen = max(countLen, len(fmt.Sprint(c)))
	}
	for _, n := range names {
		fmt.Fprintf(w, "%-*s = %*d\n", nameLen, n, countLen, profileCounts[n])
	}
}

func ProfileReset() { clear(profileCounts) }

func ProfileRun(w io.Writer, callback func()) {
	ProfileReset()
	defer func() {
		ProfileLog(w)
		ProfileReset()
	}()
	callback()
}
