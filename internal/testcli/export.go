package testcli

// FlutterBinary finds the Flutter command for `dartgo analyze` to hand off to.
func FlutterBinary() string { return flutterBinary() }

// PubGetNeeded reports whether Flutter would run pub get before analysis.
func PubGetNeeded(root, frameworkVersion string) bool { return pubGetNeeded(root, frameworkVersion) }
