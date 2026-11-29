package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/pubspec"
)

func dumpPubspecLint(w io.Writer, dr diagsRoot, isFile bool, rule string, rel, scrub func(string) string) error {
	slices.Sort(dr.yaml)
	for _, path := range dr.yaml {
		if filepath.Base(path) != "pubspec.yaml" {
			continue
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !isFile {
			if _, err := fmt.Fprintln(w, "// file: "+rel(path)); err != nil {
				return err
			}
		}
		ds := pubspec.ValidateWithLints(path, string(data), dr.ctx.OptionsFor(path).LintRules)
		ds = slices.DeleteFunc(ds, func(d *diagnostic.Diagnostic) bool {
			return d.Code.Type != diagnostic.TypeLint || d.Code.Name != rule
		})
		if _, err := io.WriteString(w, diagsDump(path, ds, scrub)); err != nil {
			return err
		}
	}
	return nil
}
