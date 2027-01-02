// Package features holds the language version and feature set a syntax tree is built with.
package features

import (
	"fmt"
	"slices"
)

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

// Released says whether the feature is on without a flag in CurrentVersion. The table is the
// newest SDK's, so an older one treats the features released after it as experiments.
func (f *Feature) Released() bool {
	return f.ReleaseVersion != nil && f.ReleaseVersion.Compare(CurrentVersion) <= 0
}

// FeatureSet is the set of language features enabled for a file.
type FeatureSet struct {
	flags    []bool
	sdk      Version
	enabled  []bool
	disabled []bool
}

// Equal says whether the two sets enable the same features.
func (s *FeatureSet) Equal(o *FeatureSet) bool {
	return s == o || (s.sdk == o.sdk && slices.Equal(s.flags, o.flags) && slices.Equal(s.enabled, o.enabled) && slices.Equal(s.disabled, o.disabled))
}

// Key identifies the feature set: two sets with the same key enable the same features.
func (s *FeatureSet) Key() string {
	return fmt.Sprintf("%v|%v|%v|%v", s.flags, s.sdk, s.enabled, s.disabled)
}

// Latest is the feature set of the newest language version, with no experiment flags.
func Latest() *FeatureSet { return NewFeatureSet(CurrentVersion, nil) }

// NewFeatureSet is FeatureSet.fromEnableFlags2: the features of language version
// sdk plus the experiments named in flags ("name" enables, "no-name" disables,
// the last of a name wins, unknown names are ignored).
func NewFeatureSet(sdk Version, flags []string) *FeatureSet {
	explicit := map[int]bool{}
	for _, flag := range flags {
		name, value := flag, true
		if len(flag) > 3 && flag[:3] == "no-" {
			name, value = flag[3:], false
		}
		for _, f := range Features {
			if f.EnableString == name {
				explicit[f.Index] = value
			}
		}
	}
	enabled := make([]bool, len(Features))
	disabled := make([]bool, len(Features))
	for i, v := range explicit {
		if v {
			enabled[i] = true
		} else {
			disabled[i] = true
		}
	}
	return &FeatureSet{flags: restrictFlags(sdk, enabled, disabled, sdk), sdk: sdk, enabled: enabled, disabled: disabled}
}

// restrictFlags is restrictEnableFlagsToVersion.
func restrictFlags(sdk Version, enabled, disabled []bool, version Version) []bool {
	decoded := make([]bool, len(Features))
	for _, f := range Features {
		if disabled[f.Index] {
			continue
		}
		if f.Released() && version.Compare(*f.ReleaseVersion) >= 0 {
			decoded[f.Index] = true
		}
		if enabled[f.Index] {
			if f.ExperimentalReleaseVersion == nil {
				if version.Compare(sdk) == 0 {
					decoded[f.Index] = true
				}
			} else if version.Compare(*f.ExperimentalReleaseVersion) >= 0 || version.Compare(sdk) >= 0 {
				decoded[f.Index] = true
			}
		}
	}
	return decoded
}

func (s *FeatureSet) IsEnabled(f *Feature) bool { return s.flags[f.Index] }

// RestrictToVersion is the feature set code at language version v sees.
func (s *FeatureSet) RestrictToVersion(v Version) *FeatureSet {
	return &FeatureSet{flags: restrictFlags(s.sdk, s.enabled, s.disabled, v), sdk: s.sdk, enabled: s.enabled, disabled: s.disabled}
}
