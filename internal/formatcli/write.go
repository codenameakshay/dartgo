package formatcli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

var (
	errSourceChanged     = errors.New("file changed while formatting")
	errUnsafeReplacement = errors.New("cannot safely replace this file")
	errTargetNotWritable = errors.New("target is not writable")
	errCannotStage       = errors.New("cannot create a replacement next to the file")
)

type fileSnapshot struct {
	target string
	info   os.FileInfo
	raw    string
}

func snapshotFile(path string) (*fileSnapshot, error) {
	target, err := resolvedPath(path)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(target)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, errUnsafeReplacement
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}
	return &fileSnapshot{target, info, string(data)}, nil
}

func (s *fileSnapshot) matches(info os.FileInfo) bool {
	return os.SameFile(s.info, info) && info.Mode() == s.info.Mode() &&
		info.Size() == s.info.Size() && info.ModTime().Equal(s.info.ModTime()) &&
		identity(info) == identity(s.info)
}

func (s *fileSnapshot) replace(path, out string) error {
	if out == "" {
		return errUnsafeReplacement
	}
	// This also checks that the file is writable without truncating it.
	f, err := os.OpenFile(s.target, os.O_RDWR, 0)
	if err != nil {
		if os.IsNotExist(err) {
			return errSourceChanged
		}
		// Preserve Dart's exit and reporting behavior for a read-only target.
		if os.IsPermission(err) || errors.Is(err, syscall.EROFS) {
			return errors.Join(errTargetNotWritable, err)
		}
		return err
	}
	defer f.Close()
	err = s.replaceAtomically(f, path, out)
	if errors.Is(err, errUnsafeReplacement) || errors.Is(err, errCannotStage) {
		// Dart writes the file in place; do the same when a new file cannot take its place.
		return s.writeInPlace(f, path, out)
	}
	return err
}

// writeInPlace rewrites the opened target, after checking it is still what was formatted.
func (s *fileSnapshot) writeInPlace(f *os.File, path, out string) error {
	if err := s.stillCurrent(f, path); err != nil {
		return err
	}
	if err := f.Truncate(0); err != nil {
		return err
	}
	_, err := f.WriteAt([]byte(out), 0)
	return err
}

// stillCurrent reports errSourceChanged unless f and path still lead to the file that
// was read, with the contents that were read.
func (s *fileSnapshot) stillCurrent(f *os.File, path string) error {
	info, err := f.Stat()
	if err != nil || !s.matches(info) {
		return errSourceChanged
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return err
	}
	if string(data) != s.raw {
		return errSourceChanged
	}
	target, err := resolvedPath(path)
	if err != nil || target != s.target {
		return errSourceChanged
	}
	info, err = os.Lstat(target)
	if err != nil || !s.matches(info) {
		return errSourceChanged
	}
	return nil
}

func (s *fileSnapshot) replaceAtomically(f *os.File, path, out string) error {
	tmp, err := os.CreateTemp(filepath.Dir(s.target), ".dartgo-format-*")
	if err != nil {
		if os.IsPermission(err) || errors.Is(err, syscall.EROFS) {
			return errors.Join(errCannotStage, err)
		}
		return err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	original := identity(s.info)
	if original.links > 1 {
		return fmt.Errorf("%w: file has multiple hard links", errUnsafeReplacement)
	}
	tempInfo, err := tmp.Stat()
	if err != nil {
		return err
	}
	if id := identity(tempInfo); id.uid != original.uid || id.gid != original.gid {
		if err := tmp.Chown(original.uid, original.gid); err != nil {
			return err
		}
	}
	if _, err := tmp.WriteString(out); err != nil {
		return err
	}
	if err := tmp.Chmod(s.info.Mode() & (os.ModePerm | os.ModeSetuid | os.ModeSetgid | os.ModeSticky)); err != nil {
		return err
	}
	if err := checkReplacementMetadata(tmp, tempInfo); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}

	if err := s.stillCurrent(f, path); err != nil {
		return err
	}
	info, err := os.Lstat(s.target)
	if err != nil {
		return errSourceChanged
	}
	if err := checkReplacementMetadata(f, info); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.target)
}

func checkReplacementMetadata(f *os.File, info os.FileInfo) error {
	special, err := hasSpecialMetadata(f, info)
	if err != nil {
		return fmt.Errorf("could not check file metadata: %w", err)
	}
	if special {
		return fmt.Errorf("%w: file has extended metadata", errUnsafeReplacement)
	}
	return nil
}

type fileIdentity struct {
	uid, gid int
	links    uint64
	dev, ino uint64
}

type fileKey struct {
	dev, ino uint64
	path     string
}

func writeKey(path string) fileKey {
	if info, err := os.Stat(path); err == nil {
		if id := identity(info); id.ino != 0 {
			return fileKey{dev: id.dev, ino: id.ino}
		}
	}
	target, err := resolvedPath(path)
	if err != nil {
		target, _ = filepath.Abs(path)
	}
	return fileKey{path: target}
}
