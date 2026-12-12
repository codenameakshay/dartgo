//go:build !unix

package analyzecache

import (
	"crypto/sha256"
	"os"
)

func hashFile(path string) (size int64, sum [32]byte, exists bool, err error) {
	st, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, [32]byte{}, false, nil
		}
		return 0, [32]byte{}, false, err
	}
	if !st.Mode().IsRegular() {
		return 0, [32]byte{}, false, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, [32]byte{}, false, err
	}
	return int64(len(data)), sha256.Sum256(data), true, nil
}

func verifyFile(path string, wantExists bool, wantSize int64, wantHash [32]byte) bool {
	if !wantExists {
		_, err := os.Stat(path)
		return os.IsNotExist(err)
	}
	st, err := os.Stat(path)
	if err != nil || !st.Mode().IsRegular() || st.Size() != wantSize {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil || int64(len(data)) != wantSize {
		return false
	}
	return sha256.Sum256(data) == wantHash
}
