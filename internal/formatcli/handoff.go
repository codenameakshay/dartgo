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

// sdkVersionOf reads the version file of the SDK that the dart executable at path
// belongs to: next to a Flutter checkout's bin/dart wrapper (bin/cache/dart-sdk) or
// at the root of a plain SDK (bin/dart). It never starts dart.
func sdkVersionOf(path string) (string, bool) {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	dir := filepath.Dir(path)
	for _, file := range []string{
		filepath.Join(dir, "cache", "dart-sdk", "version"),
		filepath.Join(filepath.Dir(dir), "version"),
	} {
		if data, err := os.ReadFile(file); err == nil {
			return strings.TrimSpace(string(data)), true
		}
	}
	return "", false
}

// locateDart finds the dart executable a hand-off would run and the version of its SDK
// ("" if it cannot be read). $DARTGO_DART wins, then the SDK in $FLUTTER_ROOT, then
// dart in PATH. It returns "" for the executable when there is none.
func locateDart() (dart, version string) {
	if p := os.Getenv("DARTGO_DART"); p != "" {
		v, _ := sdkVersionOf(p)
		return p, v
	}
	if root := os.Getenv("FLUTTER_ROOT"); root != "" {
		sdk := filepath.Join(root, "bin", "cache", "dart-sdk")
		if data, err := os.ReadFile(filepath.Join(sdk, "version")); err == nil {
			return filepath.Join(sdk, "bin", "dart"), strings.TrimSpace(string(data))
		}
	}
	if p, err := exec.LookPath("dart"); err == nil {
		v, _ := sdkVersionOf(p)
		return p, v
	}
	return "", ""
}

// DartBinary is the dart a hand-off runs: see locateDart, else the fvm default.
func DartBinary() string {
	if p, _ := locateDart(); p != "" {
		return p
	}
	return fallbackDart
}

// versionGuard returns why the run must go to the real dart format because its SDK is
// not the pinned one, or "" when dartgo may run it. Without any dart there is nothing
// to compare against, so dartgo runs.
func versionGuard() string {
	dart, version := locateDart()
	switch {
	case dart == "":
		return ""
	case version == "":
		return fmt.Sprintf("cannot read the version of the Dart SDK of %s", dart)
	case version != DartSDKVersion:
		return fmt.Sprintf("Dart SDK %s is not the pinned %s (dart_style %s)", version, DartSDKVersion, DartStyleVersion)
	}
	return ""
}

// handoff runs the real `dart format` with args, wired to the given streams, after one
// line on stderr saying why. It returns dart's exit code.
func handoff(reason string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fmt.Fprintf(stderr, "dartgo: handing off to dart format: %s\n", reason)
	cmd := exec.Command(DartBinary(), append([]string{"format"}, args...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	cmd.Env = append(os.Environ(), "DART_SUPPRESS_ANALYTICS=true")
	err := cmd.Run()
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
