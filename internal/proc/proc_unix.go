//go:build unix

package proc

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

// Exec replaces this process with path. It returns only when that fails.
func Exec(path string, argv []string) (int, error) {
	return 2, syscall.Exec(path, argv, os.Environ())
}

// NewGroup makes cmd start its own process group.
func NewGroup(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

func killGroup(cmd *exec.Cmd) { _ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }

// TermColumns returns the width of the terminal f, or ok false when f is not a terminal.
func TermColumns(f *os.File) (columns int, ok bool) {
	var ws [4]uint16 // struct winsize: rows, cols, xpixel, ypixel
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
	return int(ws[1]), e == 0
}

// EnableANSI reports whether the terminal f shows ANSI codes.
// ponytail: Dart's native check is assumed to be "TERM is set and is not dumb".
func EnableANSI(*os.File) bool {
	term, ok := os.LookupEnv("TERM")
	return ok && term != "dumb"
}
