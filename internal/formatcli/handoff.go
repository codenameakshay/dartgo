package formatcli

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed dart_style.pin
var pinFile string

// DartStyleVersion and DartSDKVersion are the releases the output is byte-compared
// against. They come from dart_style.pin, which tool/ scripts and docs read too.
var DartStyleVersion, DartSDKVersion = pinned("dart_style"), pinned("dart_sdk")

func pinned(key string) string {
	for _, line := range strings.Split(pinFile, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok && k == key {
			return strings.TrimSpace(v)
		}
	}
	panic("dart_style.pin has no " + key)
}

const fallbackDart = "/Users/codenameakshay/fvm/default/bin/dart"
const dartChildEnv = "DARTGO_FORMAT_CHILD"

// locateDart finds the executable a hand-off would run, or "" if none is installed.
func locateDart() string {
	if p := os.Getenv("DARTGO_DART"); p != "" {
		return p
	}
	if root := os.Getenv("FLUTTER_ROOT"); root != "" {
		if p, err := exec.LookPath(filepath.Join(root, "bin", "cache", "dart-sdk", "bin", "dart")); err == nil {
			return p
		}
	}
	for _, candidate := range []string{"dart", fallbackDart} {
		if p, err := exec.LookPath(candidate); err == nil {
			return p
		}
	}
	return ""
}

func dartCommand(dart string, args ...string) (*exec.Cmd, error) {
	if dart == "" {
		return nil, errors.New("dart not found")
	}
	cmd := exec.Command(dart, args...)
	if exe, err := os.Executable(); err == nil {
		self, selfErr := os.Stat(exe)
		target, targetErr := os.Stat(cmd.Path)
		if selfErr == nil && targetErr == nil && os.SameFile(self, target) {
			return nil, errors.New("dart resolves to dartgo")
		}
	}
	cmd.Env = append(os.Environ(), "DART_SUPPRESS_ANALYTICS=true", dartChildEnv+"=1")
	return cmd, nil
}

// sdkVersion queries the executable because wrappers can select a different SDK
// from the one a nearby version file describes.
func sdkVersion(dart string) string {
	cmd, err := dartCommand(dart, "--version")
	if err != nil {
		return ""
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(out), "\n") {
		if rest, ok := strings.CutPrefix(line, "Dart SDK version: "); ok {
			version, _, _ := strings.Cut(strings.TrimSpace(rest), " ")
			return version
		}
	}
	return ""
}

func versionGuard(dart string) string {
	if dart == "" {
		return ""
	}
	version := sdkVersion(dart)
	switch {
	case version == "":
		return fmt.Sprintf("cannot read the version of the Dart SDK of %s", dart)
	case version != DartSDKVersion:
		return fmt.Sprintf("Dart SDK %s is not the pinned %s (dart_style %s)", version, DartSDKVersion, DartStyleVersion)
	}
	return ""
}

// handoff runs the real `dart format` with args, wired to the given streams, after one
// line on stderr saying why. It returns dart's exit code.
func handoff(dart, reason string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fmt.Fprintf(stderr, "dartgo: handing off to dart format: %s\n", reason)
	cmd, err := dartCommand(dart, append([]string{"format"}, args...)...)
	if err == nil {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
		err = cmd.Run()
	}
	var ee *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &ee) && ee.ExitCode() >= 0:
		return ee.ExitCode()
	}
	fmt.Fprintf(stderr, "dartgo: could not run dart: %v\n", err)
	return 1
}
