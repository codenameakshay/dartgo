package formatcli

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
)

//go:embed dart_style.pin
var pinFile string

// DartStyleVersion and DartSDKVersion are the releases the output is byte-compared
// against. They come from dart_style.pin, which tool/ scripts and docs read too.
var DartStyleVersion, DartSDKVersion = pinned("dart_style"), pinned("dart_sdk")

// sameSDKs are the patch releases whose analyzer, linter and dart_style sources are
// identical to DartSDKVersion's, oldest first. docs/analyze.md says how to check one.
var sameSDKs = strings.Fields(pinned("dart_sdk_same"))

// SupportedSDKs names the supported releases in messages.
var SupportedSDKs = supportedSDKsLabel(DartSDKVersion, sameSDKs)

func supportedSDKsLabel(sdk string, same []string) string {
	if len(same) == 0 {
		return sdk
	}
	return same[0] + " to " + sdk
}

// SupportsSDK reports whether dartgo's output is the same as that of Dart SDK version.
func SupportsSDK(version string) bool {
	return version == DartSDKVersion || slices.Contains(sameSDKs, version)
}

func pinned(key string) string {
	for _, line := range strings.Split(pinFile, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok && k == key {
			return strings.TrimSpace(v)
		}
	}
	panic("dart_style.pin has no " + key)
}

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
	if p, err := exec.LookPath("dart"); err == nil {
		return p
	} else if errors.Is(err, exec.ErrDot) {
		// Keep Go's refusal to run this PATH entry instead of skipping to
		// a different SDK. Command must look up the bare name to report it.
		return "dart"
	}
	if userHome, err := os.UserHomeDir(); err == nil {
		if p, err := exec.LookPath(filepath.Join(userHome, "fvm", "default", "bin", "dart")); err == nil {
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
// from the one a nearby version file describes. Starting Flutter's bin/dart wrapper
// costs about 50 ms, so the version file is read instead when it provably names the
// SDK the executable would run (see versionFromFiles).
func sdkVersion(dart string) string {
	if v := versionFromFiles(dart); v != "" {
		return v
	}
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
	case !SupportsSDK(version):
		return fmt.Sprintf("Dart SDK %s is not the pinned %s (dart_style %s)", version, SupportedSDKs, DartStyleVersion)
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
	case errors.As(err, &ee):
		if code := ee.ExitCode(); code >= 0 {
			return code
		}
		if status, ok := ee.Sys().(syscall.WaitStatus); ok && status.Signaled() {
			return 128 + int(status.Signal())
		}
	}
	fmt.Fprintf(stderr, "dartgo: could not run dart: %v\n", err)
	return 1
}
