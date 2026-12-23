//go:build !linux && !darwin

package filestamp

func statPath(string) (stamp, bool) { return stamp{}, false }
