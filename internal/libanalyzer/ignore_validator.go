package libanalyzer

import (
	"maps"
	"slices"

	"github.com/codenameakshay/dartgo/internal/diagnostic"
)

// validateIgnores is IgnoreValidator.reportErrors (error/ignore_validator.dart):
// unignorable and duplicate names in ignore comments. Unnecessary ignores are the
// unnecessary_ignore lint's, which runs only with lints.
func validateIgnores(reporter *diagnostic.Reporter, info *IgnoreInfo, unignorable map[string]bool) {
	if !info.HasIgnores() {
		return
	}
	namesForFile, typesForFile := map[string]bool{}, map[string]bool{}
	var bad, duplicated []*IgnoredElement
	for _, e := range info.ForFile {
		switch e.Kind {
		case IgnoredName:
			if unignorable[e.Name] {
				bad = append(bad, e)
			} else if namesForFile[e.Name] {
				duplicated = append(duplicated, e)
			} else {
				namesForFile[e.Name] = true
			}
		case IgnoredType:
			if typesForFile[e.Name] {
				duplicated = append(duplicated, e)
			} else {
				typesForFile[e.Name] = true
			}
		}
	}
	report(reporter, bad, duplicated)
	for _, line := range slices.Sorted(maps.Keys(info.OnLine)) {
		names, types := map[string]bool{}, map[string]bool{}
		var bad, duplicated []*IgnoredElement
		for _, e := range info.OnLine[line] {
			switch e.Kind {
			case IgnoredName:
				if unignorable[e.Name] {
					bad = append(bad, e)
				} else if namesForFile[e.Name] || names[e.Name] {
					duplicated = append(duplicated, e)
				} else {
					names[e.Name] = true
				}
			case IgnoredType:
				if typesForFile[e.Name] || types[e.Name] {
					duplicated = append(duplicated, e)
				} else {
					types[e.Name] = true
				}
			}
		}
		report(reporter, bad, duplicated)
	}
}

func report(reporter *diagnostic.Reporter, unignorable, duplicated []*IgnoredElement) {
	for _, e := range unignorable {
		reporter.Report(diagnostic.UnignorableIgnore.WithArguments()(e.Name).AtOffset(len(e.Name), e.Offset))
	}
	for _, e := range duplicated {
		length := len(e.Name)
		if e.Kind == IgnoredType {
			length = e.Length
		}
		reporter.Report(diagnostic.DuplicateIgnore.WithArguments()(e.Name).AtOffset(length, e.Offset))
	}
}
