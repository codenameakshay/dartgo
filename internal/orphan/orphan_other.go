//go:build !unix

package orphan

// Outside Unix no process is watched yet. Windows would need a job object.
func watch(int)   {}
func unwatch(int) {}
