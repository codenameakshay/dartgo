package testcli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"time"
	"unicode/utf8"

	"github.com/codenameakshay/dartgo/internal/proc"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

// pubGetNeeded mirrors flutter's pub.get(checkUpToDate: true): pub get is
// skipped for pub configurations only when the Flutter version matches and
// Dart pub confirms the resolution is current (including workspace members).
func pubGetNeeded(root, frameworkVersion string) bool {
	dartTool := filepath.Join(root, ".dart_tool")
	config := filepath.Join(dartTool, "package_config.json")
	refDir := filepath.Join(dartTool, "pub")
	// A malformed workspace_ref.json falls back to .dart_tool/package_config.json
	// in flutter_tools 3.50.1+ (dart/pub.dart, "The workspace_ref.json file was
	// malformed"). Flutter < 3.50 throws on invalid JSON and joins workspaceRoot
	// directly without .dart_tool/package_config.json.
	if b, err := os.ReadFile(filepath.Join(refDir, "workspace_ref.json")); err == nil {
		var ref map[string]json.RawMessage
		var workspaceRoot *string

		if sdkver.Before(3, 14, 0) && (!utf8.Valid(b) || !json.Valid(b)) {
			return true
		}
		if utf8.Valid(b) && json.Unmarshal(b, &ref) == nil &&
			json.Unmarshal(ref["workspaceRoot"], &workspaceRoot) == nil && workspaceRoot != nil {
			config = *workspaceRoot
			if !filepath.IsAbs(config) {
				config = filepath.Join(refDir, config)
			}
			if !sdkver.Before(3, 14, 0) {
				config = filepath.Join(config, ".dart_tool", "package_config.json")
			}
		}
	} else if !os.IsNotExist(err) {
		return true
	}
	cst, err := os.Stat(config)
	if err != nil || !cst.Mode().IsRegular() {
		return true
	}
	b, err := os.ReadFile(config)
	if err != nil || !utf8.Valid(b) {
		return true
	}
	var c map[string]json.RawMessage
	if json.Unmarshal(b, &c) != nil || c == nil {
		return true
	}
	if value, ok := c["generator"]; ok {
		var generator string
		if json.Unmarshal(value, &generator) != nil || generator != "pub" {
			return false
		}
	}
	workspaceRoot := filepath.Dir(filepath.Dir(config))
	version, verr := os.ReadFile(filepath.Join(workspaceRoot, ".dart_tool", "version"))
	if sdkver.Before(3, 14, 0) {
		// Flutter < 3.50 (Dart < 3.14) compares file timestamps instead of
		// running `dart pub check-resolution-up-to-date`. dart:io reports ms.
		lock, lerr := os.Stat(filepath.Join(workspaceRoot, "pubspec.lock"))
		pubspec, perr := os.Stat(filepath.Join(root, "pubspec.yaml"))
		ms := func(fi os.FileInfo) time.Time { return fi.ModTime().Truncate(time.Millisecond) }
		return !(frameworkVersion != "" && lerr == nil && lock.Mode().IsRegular() && perr == nil && verr == nil &&
			ms(pubspec).Before(ms(lock)) &&
			ms(pubspec).Before(ms(cst)) &&
			string(version) == frameworkVersion)
	}
	if frameworkVersion != "" && verr == nil && string(version) == frameworkVersion {
		return !resolutionUpToDate(root)
	}
	return true
}

func pubGet(ctx context.Context, flutter, root string, stdout, stderr io.Writer) error {
	cmd := prepCommand(ctx, flutter, "pub", "get")
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return runPrep(cmd)
}

// Use the same SDK and private pub command as flutter_tools, rather than
// approximating pub's workspace and content-hash freshness checks with mtimes.
// resolutionUpToDate runs `dart pub check-resolution-up-to-date`, as flutter_tools
// 3.50.1's _checkResolutionUpToDate does, with no timeout there either.
var resolutionUpToDate = func(root string) bool {
	bin, err := filepath.EvalSymlinks(flutterBinary())
	if err != nil {
		return false
	}
	sdk := filepath.Dir(filepath.Dir(bin))
	return stampedResolution(root, sdk, func() bool {
		cmd := exec.Command(proc.Exe(filepath.Join(sdk, "bin", "cache", "dart-sdk", "bin", "dart")),
			"pub", "--suppress-analytics", "--directory", root, "check-resolution-up-to-date")
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "FLUTTER_ROOT="+sdk)
		return cmd.Run() == nil
	})
}
