# Your own lint rules

`custom_lint` runs a project's own rules, but starts a second analyzer for them. On a large app
that takes minutes and a few GB, on every run. Package
[`customlint`](../customlint/customlint.go) runs such rules inside `dartgo analyze` instead:
they see the same resolved AST, and use the same cache and background worker.

The rules are Go functions, in a module of the project:

```go
package main

import . "github.com/codenameakshay/dartgo/customlint"

func main() {
	Main("my-rules-1", Pack{
		Plugin: "my_lint",
		Rules: []Rule{{Name: "no_print", Check: func(f *File) {
			On(f, func(n *MethodInvocation) {
				if e := n.MethodName().Element(); e != nil && n.MethodName().Name() == "print" && e.Library().Uri() == "dart:core" {
					f.Report(n.MethodName(), "Use the logger.")
				}
			})
		}}},
	})
}
```

The program is dartgo with one more command. `custom_lint` prints what `dart run custom_lint`
prints, with the same exit code.

- **Version:** the first argument of `Main` keys the caches. Change it when the rules change;
  a hash of the sources works well.
- **Where the rules apply:** to a package whose `pubspec.yaml` depends on `Plugin`, or to its
  whole pub workspace, as with `custom_lint`.
- **Ignore comments:** as in `custom_lint`, a comment counts on the line above the hit, or for
  the whole file.
- **Other files:** the result of a rule is cached per library. What depends on another file, such
  as a baseline or a directory of rules, belongs in `Finish` or `HandOff`, and the path in `Inputs`.
- **Rules that also exist in Dart:** return a reason from `HandOff` when the two may differ, for
  example when a hash of the Dart sources changed. The run then goes to `dart run custom_lint`.
- **Not supported:** options of `custom_lint` such as `--format=json`, `--fix` and `--watch` go to
  the real one. Turning a rule off in `analysis_options.yaml` has no effect.
- **Stability:** the API follows dartgo's internal types, and can change in any release.
