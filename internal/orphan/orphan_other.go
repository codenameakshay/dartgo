//go:build !unix

package orphan

// ponytail: nothing outside Unix. Windows needs a job object for this.
func watch(int)   {}
func unwatch(int) {}
