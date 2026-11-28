package libgraph

import "github.com/codenameakshay/dartgo/internal/project"

func (g *Graph) count() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return len(g.byPath)
}

// HasPart says whether container includes part with a part directive.
func (g *Graph) HasPart(container, part *File) bool {
	for _, d := range container.Parts {
		if u := d.SelectedURI(); u.Kind == WithFile && u.File == part {
			return true
		}
	}
	return false
}

// IsPartOf is PartFileKind.isPartOf: the part's `part of` confirms container.
func IsPartOf(part, container *File) bool {
	switch part.Kind {
	case PartOfName:
		return container.Kind == Library && container.LibraryNameOrEmpty() == part.Unlinked.PartOfName && container.LibraryName() != nil
	case PartOfURIKnown:
		return part.PartTarget == container
	}
	return false
}

// LibraryNameOrEmpty is the library name, or the empty string.
func (f *File) LibraryNameOrEmpty() string {
	if n := f.LibraryName(); n != nil {
		return *n
	}
	return ""
}

// IsPart says whether the file has a `part of` directive and no library directive.
func (f *File) IsPart() bool { return f.Kind != Library }

func (g *Graph) includingContainer(part *File) *File {
	target := part.PartTarget
	if g.HasPart(target, part) {
		return target
	}
	return nil
}

// LibraryOf is FileKind.library: the library the file belongs to, or nil.
func (g *Graph) LibraryOf(f *File) *File {
	switch f.Kind {
	case Library:
		return f
	case PartOfName:
		var result *File
		for _, lib := range g.libsByName[f.Unlinked.PartOfName] {
			if g.HasPart(lib, f) && (result == nil || project.CompareDartStrings(lib.Path, result.Path) < 0) {
				result = lib
			}
		}
		return result
	case PartOfURIKnown:
		visited := map[*File]bool{}
		current := g.includingContainer(f)
		for current != nil && !visited[current] {
			visited[current] = true
			switch current.Kind {
			case Library:
				return current
			case PartOfURIKnown:
				current = g.includingContainer(current)
			default:
				return nil
			}
		}
	}
	return nil
}

// AnalysisLibraryOf is the library the driver analyzes for f. An orphan part
// is analyzed as a library, but other files still cannot import it.
func (g *Graph) AnalysisLibraryOf(f *File) *File {
	if lib := g.LibraryOf(f); lib != nil {
		return lib
	}
	return f
}

// IncludedPart is PartIncludeWithFile.includedPart: the file a part directive includes
// if it is a part that confirms container.
func IncludedPart(container *File, d *DirectiveState) *File {
	u := d.SelectedURI()
	if u.Kind == WithFile && u.File.Kind != Library && IsPartOf(u.File, container) {
		return u.File
	}
	return nil
}

// FileKinds is the library file followed by its parts in depth-first pre-order.
func FileKinds(lib *File) []*File {
	var out []*File
	seen := map[*File]bool{}
	var visit func(f *File)
	visit = func(f *File) {
		if seen[f] {
			return
		}
		seen[f] = true
		out = append(out, f)
		for _, d := range f.Parts {
			if part := IncludedPart(f, d); part != nil {
				visit(part)
			}
		}
	}
	visit(lib)
	return out
}

// Libraries lists the library files of the graph sorted by path.
func (g *Graph) Libraries() []*File {
	var out []*File
	for _, f := range g.all() {
		if f.Kind == Library {
			out = append(out, f)
		}
	}
	return out
}
