// Package proc holds the process and terminal calls that differ between Unix and Windows.
package proc

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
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

// batCmdLine builds a Windows cmd.exe /d /c command line for a .bat or .cmd script.
// The outer quotes around the command keep cmd.exe /c from stripping the quotes around
// path when both path and an argument contain spaces, and quoting arguments with cmd.exe
// metacharacters keeps them from being parsed as shell syntax.
func batCmdLine(comspec, path string, args []string) (string, error) {
	if strings.ContainsAny(path, "\"\r\n\x00") {
		return "", fmt.Errorf("invalid batch script path %q", path)
	}
	var b strings.Builder
	b.WriteString(batEscapeArg(comspec))
	b.WriteString(` /d /c ""`)
	b.WriteString(path)
	b.WriteByte('"')
	for _, a := range args {
		if strings.ContainsAny(a, "\r\n\x00") {
			return "", fmt.Errorf("batch argument contains control character: %q", a)
		}
		b.WriteByte(' ')
		b.WriteString(batEscapeArg(a))
	}
	b.WriteByte('"')
	return b.String(), nil
}

func batEscapeArg(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.ContainsAny(s, " \t\"&|<>^();,=") {
		return s
	}
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '\\':
			slashes++
		case '"':
			for range slashes*2 + 1 {
				b.WriteByte('\\')
			}
			slashes = 0
			b.WriteByte('"')
		default:
			for range slashes {
				b.WriteByte('\\')
			}
			slashes = 0
			b.WriteByte(s[i])
		}
	}
	for range slashes * 2 {
		b.WriteByte('\\')
	}
	b.WriteByte('"')
	return b.String()
}
