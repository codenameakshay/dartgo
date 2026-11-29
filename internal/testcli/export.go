package testcli

import (
	"context"
	"io"
)

// FlutterBinary, PubGetNeeded and PubGet let `dartgo analyze` find flutter and run
// pub get the way `flutter test` and `flutter analyze` both do.
func FlutterBinary() string { return flutterBinary() }

func PubGetNeeded(root, frameworkVersion string) bool { return pubGetNeeded(root, frameworkVersion) }

func PubGet(ctx context.Context, flutter, root string, stdout, stderr io.Writer) error {
	return pubGet(ctx, flutter, root, stdout, stderr)
}
