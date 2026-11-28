package libgraph

import (
	"io"
	"slices"
)

// readSourceBytes treats a positive stat size as the read limit, as Dart does.
// A zero size can mean that the file's length is unknown, so read until EOF.
func readSourceBytes(buf *[]byte, size int64, read func([]byte) (int, error)) ([]byte, error) {
	b := (*buf)[:0]
	b = slices.Grow(b, int(min(size, maxPooledBuffer-512))+512)
	for size == 0 || int64(len(b)) < size {
		if len(b) == cap(b) {
			b = slices.Grow(b, 512)
		}
		room := cap(b) - len(b)
		if size > 0 {
			room = int(min(int64(room), size-int64(len(b))))
		}
		n, err := read(b[len(b) : len(b)+room])
		if err != nil && err != io.EOF {
			return nil, err
		}
		b = b[:len(b)+n]
		if n == 0 || err == io.EOF {
			break
		}
	}
	*buf = b
	return b, nil
}
