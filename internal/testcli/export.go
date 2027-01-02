package testcli

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/codenameakshay/dartgo/internal/proc"
)

// FlutterBinary finds the Flutter command for `dartgo analyze` to hand off to.
func FlutterBinary() string { return flutterBinary() }

// DartWithoutFlutter returns the dart executable of a machine that has a Dart SDK and no
// Flutter, else "".
func DartWithoutFlutter() string {
	if os.Getenv("FLUTTER_ROOT") != "" || hasFlutterOnPath() {
		return ""
	}
	dart := lookupStandaloneDart()
	if dart == "" || isSelfExecutable(dart) {
		return ""
	}
	return dart
}

func hasFlutterOnPath() bool {
	if _, err := exec.LookPath("flutter"); err == nil || errors.Is(err, exec.ErrDot) {
		return true
	}
	names := []string{"flutter"}
	if proc.Windows {
		names = []string{"flutter.bat", "flutter.exe", "flutter.cmd", "flutter"}
	}
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			dir = "."
		}
		for _, name := range names {
			if st, err := os.Stat(filepath.Join(dir, name)); err == nil && st.Mode().IsRegular() {
				return true
			}
		}
	}
	return false
}

func lookupStandaloneDart() string {
	if p := os.Getenv("DARTGO_DART"); p != "" {
		return p
	}
	p, err := exec.LookPath("dart")
	if err != nil {
		return ""
	}
	return p
}

func isSelfExecutable(path string) bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	if p, err := exec.LookPath(path); err == nil {
		path = p
	}
	self, err1 := os.Stat(exe)
	target, err2 := os.Stat(path)
	return err1 == nil && err2 == nil && os.SameFile(self, target)
}

// PubGetNeeded reports whether Flutter would run pub get before analysis.
func PubGetNeeded(root, frameworkVersion string) bool { return pubGetNeeded(root, frameworkVersion) }
