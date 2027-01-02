package proc

import (
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

// Exec runs path with the streams of this process and returns its exit code: Windows cannot
// replace a process.
func Exec(path string, argv []string) (int, error) {
	// The console sends Ctrl-C to the child too, and the child decides what to do.
	signal.Ignore(os.Interrupt)
	defer signal.Reset(os.Interrupt)
	var args []string
	if len(argv) > 1 {
		args = argv[1:]
	}
	var cmd *exec.Cmd
	if ext := filepath.Ext(path); strings.EqualFold(ext, ".bat") || strings.EqualFold(ext, ".cmd") {
		comspec := os.Getenv("COMSPEC")
		if comspec == "" {
			comspec = "cmd.exe"
		}
		line, err := batCmdLine(comspec, path, args)
		if err != nil {
			return 2, err
		}
		cmd = exec.Command(comspec)
		cmd.SysProcAttr = &syscall.SysProcAttr{CmdLine: line}
	} else {
		cmd = exec.Command(path, args...)
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 2, err
	}
	return 0, nil
}

// NewGroup does nothing: KillGroup finds the children without a group.
func NewGroup(cmd *exec.Cmd) {}

func killGroup(cmd *exec.Cmd) {
	if cmd.ProcessState != nil {
		return // it ended, and the system can have given its id to another process
	}
	_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	_ = cmd.Process.Kill()
}

var (
	kernel32                   = syscall.NewLazyDLL("kernel32.dll")
	getConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	setConsoleMode             = kernel32.NewProc("SetConsoleMode")
)

// TermColumns returns the width of the console window f, or ok false when f is not a console.
func TermColumns(f *os.File) (columns int, ok bool) {
	var info struct {
		sizeX, sizeY, cursorX, cursorY int16
		attributes                     uint16
		left, top, right, bottom       int16
		maxX, maxY                     int16
	}
	r, _, _ := getConsoleScreenBufferInfo.Call(f.Fd(), uintptr(unsafe.Pointer(&info)))
	return int(info.right-info.left) + 1, r != 0
}

// EnableANSI makes the console f show ANSI codes, as Dart does when it starts. It reports
// whether the console can.
func EnableANSI(f *os.File) bool {
	const virtualTerminalProcessing = 4
	var mode uint32
	h := syscall.Handle(f.Fd())
	if syscall.GetConsoleMode(h, &mode) != nil {
		return false
	}
	r, _, _ := setConsoleMode.Call(uintptr(h), uintptr(mode|virtualTerminalProcessing))
	return r != 0
}
