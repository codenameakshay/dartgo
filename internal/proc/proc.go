// Package proc holds the process and terminal calls that differ between Unix and Windows.
package proc

import (
	"os"
	"os/exec"
	"runtime"
)

// Windows reports whether dartgo runs on Windows.
const Windows = runtime.GOOS == "windows"

// Exe is the path of a program: path, with .exe on Windows.
func Exe(path string) string {
	if Windows {
		return path + ".exe"
	}
	return path
}

// Script is the path of a command of the Flutter SDK such as bin/flutter: path, with .bat on
// Windows, where the file without an extension is for Git Bash.
func Script(path string) string {
	if Windows {
		return path + ".bat"
	}
	return path
}

// IsExecutable reports whether path is a file that can be run.
func IsExecutable(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.Mode().IsRegular() && (Windows || st.Mode()&0o111 != 0)
}

// KillGroup kills a process started with NewGroup, and its children.
func KillGroup(cmd *exec.Cmd) {
	if cmd != nil && cmd.Process != nil {
		killGroup(cmd)
	}
}
