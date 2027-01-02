package testcli

import "github.com/codenameakshay/dartgo/internal/formatcli"

// FlutterBinary finds the Flutter command for `dartgo analyze` to hand off to.
func FlutterBinary() string { return flutterBinary() }

// DartWithoutFlutter returns the dart executable of a machine that has a Dart SDK and no
// Flutter, else "".
func DartWithoutFlutter() string {
	if flutterBinary() != "" {
		return ""
	}
	return formatcli.LocateDart()
}

// PubGetNeeded reports whether Flutter would run pub get before analysis.
func PubGetNeeded(root, frameworkVersion string) bool { return pubGetNeeded(root, frameworkVersion) }
