package lint

import "math"

// dartToInt converts like Dart's double.toInt on the VM: it truncates, and it
// clamps values outside the 64-bit range instead of wrapping as Go does.
func dartToInt(f float64) int {
	switch {
	case f >= math.MaxInt64:
		return math.MaxInt64
	case f <= math.MinInt64:
		return math.MinInt64
	}
	return int(f)
}
