// Package features holds the language version and feature set a syntax tree is built with.
package features

// Version is a language version, such as 3.13.
type Version struct {
	Major, Minor, Patch int
}

// Compare orders versions: negative, zero or positive.
func (v Version) Compare(o Version) int {
	if v.Major != o.Major {
		return v.Major - o.Major
	}
	return v.Minor - o.Minor
}

// LibraryLanguageVersion is the version of the package and the version a
// `// @dart = x.y` comment overrides it with, if any.
type LibraryLanguageVersion struct {
	Package  Version
	Override *Version
}

// Feature is a language feature (the analyzer's ExperimentalFeature).
type Feature struct {
	Index                      int
	EnableString               string
	ExperimentalReleaseVersion *Version
	ReleaseVersion             *Version
}

// FeatureSet is the set of language features enabled for a file.
type FeatureSet struct {
	flags []bool
}

// Latest is the feature set of the newest language version, with no experiment flags.
func Latest() *FeatureSet { return forVersion(CurrentVersion) }

func forVersion(v Version) *FeatureSet {
	flags := make([]bool, len(Features))
	for _, f := range Features {
		if f.ReleaseVersion != nil && v.Compare(*f.ReleaseVersion) >= 0 {
			flags[f.Index] = true
		}
	}
	return &FeatureSet{flags}
}

func (s *FeatureSet) IsEnabled(f *Feature) bool { return s.flags[f.Index] }

// RestrictToVersion is the feature set code at language version v sees.
func (s *FeatureSet) RestrictToVersion(v Version) *FeatureSet { return forVersion(v) }
