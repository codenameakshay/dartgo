// Package features holds the language version and feature set a syntax tree is built with.
package features

// Version is a language version, such as 3.13.
type Version struct {
	Major, Minor int
}

// LibraryLanguageVersion is the version of the package and the version a
// `// @dart = x.y` comment overrides it with, if any.
type LibraryLanguageVersion struct {
	Package  Version
	Override *Version
}

// FeatureSet is the set of language features enabled for a file.
type FeatureSet struct{}
