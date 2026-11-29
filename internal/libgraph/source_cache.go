package libgraph

import "sync"

// SourceCache keeps the first read of each path, including failed reads.
// Use one cache per run so a later run sees changes on disk.
type SourceCache struct {
	paths sync.Map // path -> func() *sourceSnapshot
}

type sourceSnapshot struct {
	text   string
	exists bool
}

func (c *SourceCache) load(g *Graph, path string) *sourceSnapshot {
	if v, ok := c.paths.Load(path); ok {
		return v.(func() *sourceSnapshot)()
	}
	read := sync.OnceValue(func() *sourceSnapshot {
		s := new(sourceSnapshot)
		g.withSource(path, func(data []byte, exists bool) {
			if exists {
				s.text = string(data)
				s.exists = true
			}
		})
		return s
	})
	v, _ := c.paths.LoadOrStore(path, read)
	return v.(func() *sourceSnapshot)()
}
