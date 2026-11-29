package testcli

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"time"
)

// pubGetNeeded mirrors flutter's pub.get(checkUpToDate: true): pub get is
// skipped only when the package config and lockfile are newer than the
// pubspec and the last pub run used this Flutter version.
func pubGetNeeded(root, frameworkVersion string) bool {
	dartTool := filepath.Join(root, ".dart_tool")
	config := filepath.Join(dartTool, "package_config.json")
	refDir := filepath.Join(dartTool, "pub")
	if b, err := os.ReadFile(filepath.Join(refDir, "workspace_ref.json")); err == nil {
		var ref struct {
			WorkspaceRoot string `json:"workspaceRoot"`
		}
		if json.Unmarshal(b, &ref) == nil && ref.WorkspaceRoot != "" {
			config = filepath.Join(refDir, ref.WorkspaceRoot)
		}
	}
	cst, err := os.Stat(config)
	if err != nil || !cst.Mode().IsRegular() {
		return true
	}
	if b, err := os.ReadFile(config); err == nil {
		var c map[string]json.RawMessage
		if json.Unmarshal(b, &c) == nil {
			if value, ok := c["generator"]; ok && string(value) != `"pub"` {
				var generator string
				if json.Unmarshal(value, &generator) != nil || generator != "pub" {
					return false
				}
			}
		}
	}
	workspaceRoot := filepath.Dir(filepath.Dir(config))
	version, verr := os.ReadFile(filepath.Join(workspaceRoot, ".dart_tool", "version"))
	lock, lerr := os.Stat(filepath.Join(workspaceRoot, "pubspec.lock"))
	pubspec, perr := os.Stat(filepath.Join(root, "pubspec.yaml"))
	// dart:io reports modification times in whole milliseconds.
	ms := func(fi os.FileInfo) time.Time { return fi.ModTime().Truncate(time.Millisecond) }
	if lerr == nil && perr == nil && verr == nil &&
		ms(pubspec).Before(ms(lock)) &&
		ms(pubspec).Before(ms(cst)) &&
		string(version) == frameworkVersion {
		return false
	}
	return true
}

func pubGet(ctx context.Context, flutter, root string, stdout, stderr io.Writer) error {
	cmd := prepCommand(ctx, flutter, "pub", "get")
	cmd.Dir = root
	cmd.Stdout, cmd.Stderr = stdout, stderr
	return runPrep(cmd)
}
