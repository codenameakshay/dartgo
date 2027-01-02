package libanalyzer

import (
	"strings"

	"github.com/codenameakshay/dartgo/internal/ast"
	"github.com/codenameakshay/dartgo/internal/diagnostic"
	"github.com/codenameakshay/dartgo/internal/features"
	"github.com/codenameakshay/dartgo/internal/libgraph"
	"github.com/codenameakshay/dartgo/internal/model"
	"github.com/codenameakshay/dartgo/internal/scanner"
	"github.com/codenameakshay/dartgo/internal/sdkver"
)

func toLower(s string) string { return strings.ToLower(s) }

var isGenerated = model.IsGenerated

// reportLibraryDirectives follows the analyzer's depth-first directive traversal.
func reportLibraryDirectives(lib *Library) {
	byState := make(map[*libgraph.File]*File, len(lib.Files))
	for _, f := range lib.Files {
		byState[f.State] = f
	}
	seen := make(map[*libgraph.File]bool, len(lib.Files))
	var visit func(*File)
	visit = func(f *File) {
		if f == nil || f.State == nil || seen[f.State] {
			return
		}
		seen[f.State] = true
		reportDirectiveDiagnostics(lib, f, seen, func(part *libgraph.File) {
			visit(byState[part])
		})
	}
	for _, f := range lib.Files {
		visit(f)
	}
}

// reportDirectiveDiagnostics is the reporting of LibraryAnalyzer._resolveDirectives:
// the URI errors of the file's imports, exports, parts and doc imports.
func reportDirectiveDiagnostics(lib *Library, f *File, seen map[*libgraph.File]bool, visit func(*libgraph.File)) {
	r := f.Reporter
	var imports, exports, parts int
	for _, directive := range f.Unit.Directives().Slice() {
		switch d := directive.(type) {
		case *ast.ExportDirective:
			if exports < len(f.State.Exports) {
				reportExport(r, d, f.State.Exports[exports])
			}
			exports++
		case *ast.ImportDirective:
			if imports < len(f.State.Imports) {
				reportImport(r, d, f.State.Imports[imports], false)
			}
			imports++
		case *ast.PartDirective:
			if parts < len(f.State.Parts) {
				reportPart(lib, f, d, f.State.Parts[parts], parts, seen, visit)
			}
			parts++
		}
	}
	for _, directive := range f.Unit.Directives().Slice() {
		var c *ast.Comment
		switch d := directive.(type) {
		case *ast.LibraryDirective:
			if f.State.Kind != libgraph.Library {
				continue
			}
			c = d.DocumentationComment()
		case *ast.PartOfDirective:
			if f.State.Kind == libgraph.Library || (d.LibraryName() != nil) != (f.State.Kind == libgraph.PartOfName) {
				continue
			}
			c = d.DocumentationComment()
		default:
			continue
		}
		if c != nil {
			if f.State.Kind != libgraph.Library {
				fs := lib.Files[0].State.Features
				if fs == nil || !fs.IsEnabled(features.FeatureEnhanced_parts) {
					if sdkver.Before(3, 14, 0) {
						return // older SDKs read only the library's doc imports
					}
					for _, imp := range c.DocImports() {
						r.Report(diagnostic.DocImportInPartFile.At(imp.Import.Uri()))
					}
					return
				}
			}
			for i, imp := range c.DocImports() {
				if i < len(f.State.DocImports) {
					reportImport(r, imp.Import, f.State.DocImports[i], true)
				}
			}
		}
		break
	}
}

func rel(u libgraph.DirURI) string {
	if u.Rel != nil {
		return *u.Rel
	}
	return ""
}

// reportImport is _reportImportDirectiveErrors.
func reportImport(r *diagnostic.Reporter, d *ast.ImportDirective, state *libgraph.DirectiveState, docImport bool) {
	u := state.SelectedURI()
	at := d.Uri()
	switch u.Kind {
	case libgraph.WithoutString:
		r.Report(diagnostic.UriWithInterpolation.At(at))
	case libgraph.WithString:
		r.Report(diagnostic.InvalidUri.WithArguments()(rel(u)).At(at))
	default:
		s := rel(u)
		switch {
		case strings.HasPrefix(s, "dart-ext:"):
			r.Report(diagnostic.UseOfNativeExtension.At(at))
		case u.Kind == libgraph.WithURI:
			code := diagnostic.UriDoesNotExist
			if docImport {
				code = diagnostic.UriDoesNotExistInDocImport
			}
			r.Report(code.WithArguments()(s).At(at))
		case !u.File.Exists:
			code := diagnostic.UriDoesNotExist
			if docImport {
				code = diagnostic.UriDoesNotExistInDocImport
			} else if isGenerated(u.File.Path) {
				code = diagnostic.UriHasNotBeenGenerated
			}
			r.Report(code.WithArguments()(s).At(at))
		case !u.File.IsLibrary():
			r.Report(diagnostic.ImportOfNonLibrary.WithArguments()(s).At(at))
		}
	}
}

// reportExport is the reporting of _resolveLibraryExportDirective.
func reportExport(r *diagnostic.Reporter, d *ast.ExportDirective, state *libgraph.DirectiveState) {
	u := state.SelectedURI()
	at := d.Uri()
	switch u.Kind {
	case libgraph.WithoutString:
		r.Report(diagnostic.UriWithInterpolation.At(at))
	case libgraph.WithString:
		r.Report(diagnostic.InvalidUri.WithArguments()(rel(u)).At(at))
	default:
		s := rel(u)
		switch {
		case strings.HasPrefix(s, "dart-ext:"):
			r.Report(diagnostic.UseOfNativeExtension.At(at))
		case u.Kind == libgraph.WithURI:
			r.Report(diagnostic.UriDoesNotExist.WithArguments()(s).At(at))
		case !u.File.Exists:
			code := diagnostic.UriDoesNotExist
			if isGenerated(u.File.Path) {
				code = diagnostic.UriHasNotBeenGenerated
			}
			r.Report(code.WithArguments()(s).At(at))
		case !u.File.IsLibrary():
			r.Report(diagnostic.ExportOfNonLibrary.WithArguments()(s).At(at))
		}
	}
}

// reportPart is the reporting of _resolvePartDirective.
func reportPart(lib *Library, f *File, d *ast.PartDirective, state *libgraph.DirectiveState, index int, seen map[*libgraph.File]bool, visit func(*libgraph.File)) {
	r := f.Reporter
	u := state.SelectedURI()
	at := d.Uri()
	switch u.Kind {
	case libgraph.WithoutString:
		r.Report(diagnostic.UriWithInterpolation.At(at))
		return
	case libgraph.WithString:
		r.Report(diagnostic.InvalidUri.WithArguments()(rel(u)).At(at))
		return
	case libgraph.WithURI:
		r.Report(diagnostic.UriDoesNotExist.WithArguments()(rel(u)).At(at))
		return
	}
	included := u.File
	if included.IsLibrary() {
		code := diagnostic.UriDoesNotExist
		switch {
		case included.Exists:
			code = diagnostic.PartOfNonPart
		case isGenerated(included.Path):
			code = diagnostic.UriHasNotBeenGenerated
		}
		r.Report(code.WithArguments()(included.URIString()).At(at))
		return
	}
	if seen[included] {
		r.Report(diagnostic.DuplicatePart.WithArguments()(included.URIString()).At(at))
		return
	}
	// The directives are reported before resolution binds d.PartInclude().
	if f.Fragment == nil || index >= len(f.Fragment.Parts()) {
		return
	}
	if _, ok := f.Fragment.Parts()[index].Uri().(model.DirectiveUriWithUnitImpl); ok {
		visit(included)
		return
	}
	switch included.Kind {
	case libgraph.PartOfName:
		if fs := lib.Files[0].State.Features; fs == nil || !fs.IsEnabled(features.FeatureEnhanced_parts) {
			name := included.Unlinked.PartOfName
			libraryName := lib.Element.Name()
			if libraryName == nil || *libraryName == "" {
				r.Report(diagnostic.PartOfUnnamedLibrary.WithArguments()(name).At(at))
			} else {
				r.Report(diagnostic.PartOfDifferentLibrary.WithArguments()(name, *libraryName).At(at))
			}
		}
	default:
		r.Report(diagnostic.PartOfDifferentLibrary.WithArguments()(included.URIString(), f.URI).At(at))
	}
}

// checkInconsistentLanguageVersionOverride is _checkForInconsistentLanguageVersionOverride.
func checkInconsistentLanguageVersionOverride(lib *Library) {
	if len(lib.Files) == 0 {
		return
	}
	byFragment := map[model.LibraryFragment]*File{}
	for _, f := range lib.Files {
		if f.Fragment != nil {
			byFragment[f.Fragment] = f
		}
	}
	libraryToken := LanguageVersionToken(lib.Files[0].Unit)
	var visit func(container *File)
	visit = func(container *File) {
		for _, directive := range container.Unit.Directives().Slice() {
			d, ok := directive.(*ast.PartDirective)
			if !ok || d.PartInclude() == nil {
				continue
			}
			uri, ok := d.PartInclude().Uri().(model.DirectiveUriWithUnitImpl)
			if !ok {
				continue
			}
			part := byFragment[uri.LibraryFragment()]
			if part == nil {
				continue
			}
			partToken := LanguageVersionToken(part.Unit)
			report := false
			switch {
			case libraryToken != nil && partToken != nil:
				report = partToken.Major() != libraryToken.Major() || partToken.Minor() != libraryToken.Minor()
			case libraryToken != nil || partToken != nil:
				report = true
			}
			if report {
				container.Reporter.Report(diagnostic.InconsistentLanguageVersionOverride.At(d.Uri()))
			} else {
				visit(part)
			}
		}
	}
	visit(lib.Files[0])
}

// LanguageVersionToken is CompilationUnit.languageVersionToken.
func LanguageVersionToken(unit *ast.CompilationUnit) *scanner.Token {
	t := unit.BeginToken()
	if t.Type == scanner.TokenTypeScriptTag {
		t = t.Next
	}
	if t == nil {
		return nil
	}
	for c := t.PrecedingComments(); c != nil; c = c.Next {
		if c.IsLanguageVersionToken() {
			return c
		}
	}
	return nil
}
