package formatcli

// Dart returns the dart command that dartgo runs, or "" if there is none, and the version of
// its SDK, or "" if that is not known.
func Dart() (path, version string) {
	path = locateDart()
	if path == "" {
		return "", ""
	}
	return path, sdkVersion(path)
}
