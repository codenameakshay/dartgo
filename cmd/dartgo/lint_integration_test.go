package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/codenameakshay/dartgo/internal/lint"
)

func TestAnalyzeBuildContextAcrossAsyncGap(t *testing.T) {
	sdk := dartSDK("")
	if sdk == "" {
		t.Skip("no Dart SDK")
	}
	const code = `import 'package:flutter/src/widgets/framework.dart';
void use(BuildContext context) {}
Future<void> missing(BuildContext c) async {
  await Future<void>.value();
  use(c);
}
Future<void> guarded(BuildContext c) async {
  await Future<void>.value();
  if (!c.mounted) return;
  use(c);
}
Future<void> guardedInBranch(BuildContext c) async {
  await Future<void>.value();
  if (c.mounted) use(c);
}
Future<void> wrongGuard(BuildContext c, State state) async {
  await Future<void>.value();
  if (!state.mounted) return;
  use(c);
}
void callback(BuildContext c) {
  Future<void>(() => use(c));
}
`
	dir := writeDiagsFixture(t, map[string]string{
		".dart_tool/package_config.json": `{"configVersion":2,"packages":[{"name":"flutter","rootUri":"../flutter","packageUri":"lib/","languageVersion":"3.13"}]}`,
		"analysis_options.yaml":          "linter:\n  rules: [use_build_context_synchronously]\n",
		"flutter/lib/src/widgets/framework.dart": `abstract class BuildContext { bool get mounted; }
abstract class State { bool get mounted; BuildContext get context; }
`,
		"test.dart": code,
	})
	var got bytes.Buffer
	if err := runDiags(&got, "dump", dir, sdk, nil, "use_build_context_synchronously"); err != nil {
		t.Fatal(err)
	}
	out := got.String()
	if strings.Count(out, "\tuse_build_context_synchronously_async_use\t") != 2 ||
		strings.Count(out, "\tuse_build_context_synchronously_wrong_mounted\t") != 1 {
		t.Fatalf("want an unguarded use, wrong guard, and deferred callback only:\n%s", out)
	}
}

func TestAnalyzeAllU9aOptionsSupported(t *testing.T) {
	// The spec lists the exact SDK lint sources in the native batch.
	names := lintUnitRuleNames(t)
	if len(names) != 104 {
		t.Fatalf("got %d rules, want the 104-rule U9a batch", len(names))
	}
	for _, name := range names {
		if !lint.Ported(name) {
			t.Errorf("%s would still trigger handoff", name)
		}
	}
}

func lintUnitRuleNames(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("../../tool/portgen/units/lint.json")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct{ Files []json.RawMessage }
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range spec.Files {
		var path string
		if json.Unmarshal(entry, &path) == nil && strings.HasPrefix(path, "rules/") {
			names = append(names, strings.TrimSuffix(filepath.Base(path), ".dart"))
		}
	}
	return names
}
