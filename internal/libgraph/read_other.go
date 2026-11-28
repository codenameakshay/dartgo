//go:build !unix

package libgraph

import "os"

// readSource reads the file into *buf. The result is only valid until the buffer is reused.
func readSource(path string, buf *[]byte) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() < 0 {
		return nil, os.ErrInvalid
	}
	return readSourceBytes(buf, info.Size(), f.Read)
}
