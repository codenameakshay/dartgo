package diagnostic

// SameInOlderSDKs reports whether code with this compile-time error gives the same
// diagnostics in every supported SDK older than the newest. The list has the errors for which
// all fixtures of the analyzer's own test suites do; tool/older-sdk-sweep.py prints it.
func (c *Code) SameInOlderSDKs() bool { return sameInOlderSDKs[c.Unique()] }

var sameInOlderSDKs = map[string]bool{}
