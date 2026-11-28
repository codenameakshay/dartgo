// Port of pkg/_fe_analyzer_shared/lib/src/exhaustiveness/path.dart.
package exhaustive

// Path describes the location of a SingleSpace from the root of the enclosing
// Space. The zero Path is the root.
type Path struct {
	parent *Path
	key    Key
}

var rootPath = &Path{}

// RootPath returns the root path.
func RootPath() *Path { return rootPath }

func (p *Path) isRoot() bool { return p.key == nil }

// Add returns a path that adds a step by key to p.
func (p *Path) Add(key Key) *Path { return &Path{p, key} }

// ToList returns the keys from the root to p.
func (p *Path) ToList() []Key {
	var list []Key
	for q := p; !q.isRoot(); q = q.parent {
		list = append(list, q.key)
	}
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list
}

func (p *Path) Equal(other *Path) bool {
	for {
		if p == other {
			return true
		}
		if p.isRoot() || other.isRoot() || !p.key.Equal(other.key) {
			return p.isRoot() && other.isRoot()
		}
		p, other = p.parent, other.parent
	}
}

func (p *Path) String() string {
	if p.isRoot() {
		return "@"
	}
	if p.parent.isRoot() {
		return p.key.Name()
	}
	return p.parent.String() + "." + p.key.Name()
}
