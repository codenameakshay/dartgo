// Package dircache holds cache entries that are folders and that several checkouts share.
// An entry appears under its final name only when it is complete, so a reader needs no lock.
package dircache

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// maxAge is how long an entry stays without being used.
const maxAge = 30 * 24 * time.Hour

// Root returns the folder of the named cache: the value of dirEnv, or dartgo/<name> in the
// user's cache folder. It returns "" when offEnv turns the cache off or there is no folder.
func Root(name, dirEnv, offEnv string) string {
	if v := strings.TrimSpace(os.Getenv(offEnv)); v == "1" || strings.EqualFold(v, "true") {
		return ""
	}
	if dir := os.Getenv(dirEnv); dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			return abs
		}
		return ""
	}
	base, err := os.UserCacheDir()
	if err != nil || base == "" {
		return ""
	}
	return filepath.Join(base, "dartgo", name)
}

// Lock takes the lock file at path, and waits for the process that holds it. It calls
// waiting, if not nil, once before it waits. The system drops the lock when its holder dies.
func Lock(ctx context.Context, path string, waiting func()) (unlock func(), err error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	for {
		unlock, busy, err := tryLock(path)
		if !busy {
			return unlock, err
		}
		if waiting != nil {
			waiting()
			waiting = nil
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// TryLock takes the lock file at path if no process holds it.
func TryLock(path string) (unlock func(), ok bool) {
	unlock, busy, err := tryLock(path)
	return unlock, !busy && err == nil
}

// Replace puts a folder that fill writes at dir, in place of what is there. Nobody sees a
// half-written folder.
func Replace(dir string, fill func(stage string) error) error {
	parent := filepath.Dir(dir)
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".dartgo-stage-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	// MkdirTemp makes a folder that only its owner can read.
	if err := os.Chmod(stage, 0o755); err != nil {
		return err
	}
	if err := fill(stage); err != nil {
		return err
	}
	// A rename does not replace a folder that has files, so move the old one away first. Another
	// process can put its own folder there in between: then try again.
	old := stage + ".old"
	defer os.RemoveAll(old)
	for range 5 {
		if err = os.Rename(dir, old); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err = os.Rename(stage, dir); err == nil {
			return nil
		}
		// Bring the old folder back, unless another one is there now.
		if os.Rename(old, dir) != nil {
			_ = os.RemoveAll(old)
		}
	}
	return err
}

// Copy copies the file src to dst with its permissions and returns the SHA-256 of its bytes.
// It does not make a hard link: Flutter and build_runner write into these files in place, and
// that would change the cache and every other checkout.
func Copy(dst, src string) (sum string, err error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	st, err := in.Stat()
	if err != nil {
		return "", err
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", src)
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, st.Mode().Perm())
	if err != nil {
		return "", err
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(out, h), in); err != nil {
		_ = out.Close()
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), out.Close()
}

// Sum returns the SHA-256 of the file at path, or "" if it cannot be read.
func Sum(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

// Used marks the entry at dir as used now, for Prune.
func Used(dir string) {
	now := time.Now()
	_ = os.Chtimes(dir, now, now)
}

// Prune removes the entries of root, and the lock files, that nobody used for 30 days.
func Prune(root string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		info, err := e.Info()
		if err != nil || time.Since(info.ModTime()) <= maxAge {
			continue
		}
		path := filepath.Join(root, e.Name())
		if e.IsDir() {
			_ = os.RemoveAll(path)
		} else if strings.HasSuffix(path, ".lock") {
			removeLock(path)
		}
	}
}
