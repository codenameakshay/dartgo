//go:build unix

package formatcli

import (
	"os"
	"path/filepath"
)

// isTrustedStatCacheLocation verifies that the stat index's parent directory (when
// present) is a non-symlink directory owned by the caller with no group/world write
// bits, and that every existing ancestor up to root is owned by the caller or root
// and either non-group/world-writable or sticky.
func isTrustedStatCacheLocation(path string, requireDirExists bool) bool {
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return false
	}
	euid := os.Geteuid()

	dirExists := false
	if lst, err := os.Lstat(dir); err == nil {
		if !lst.IsDir() || lst.Mode()&os.ModeSymlink != 0 {
			return false
		}
		if identity(lst).uid != euid || lst.Mode().Perm()&0o022 != 0 {
			return false
		}
		dirExists = true
	} else if !os.IsNotExist(err) || requireDirExists {
		return false
	}

	// Find the nearest existing ancestor, rejecting any untrusted symlink along
	// the lexical path before resolving symlinks (e.g. /var -> private/var on macOS).
	cur := dir
	for {
		if st, err := os.Lstat(cur); err == nil {
			if st.Mode()&os.ModeSymlink != 0 {
				uid := identity(st).uid
				if uid != euid && uid != 0 {
					return false
				}
			}
			break
		} else if !os.IsNotExist(err) {
			return false
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return false
		}
		cur = parent
	}
	for p := filepath.Dir(cur); ; p = filepath.Dir(p) {
		st, err := os.Lstat(p)
		if err != nil {
			return false
		}
		if st.Mode()&os.ModeSymlink != 0 {
			uid := identity(st).uid
			if uid != euid && uid != 0 {
				return false
			}
		}
		if filepath.Dir(p) == p {
			break
		}
	}

	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return false
	}
	first := true
	for {
		st, err := os.Lstat(resolved)
		if err != nil || !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
			return false
		}
		uid := identity(st).uid
		perm := st.Mode().Perm()
		if dirExists && first {
			if uid != euid || perm&0o022 != 0 {
				return false
			}
		} else {
			if uid != euid && uid != 0 {
				return false
			}
			if perm&0o022 != 0 && st.Mode()&os.ModeSticky == 0 {
				return false
			}
		}
		first = false
		parent := filepath.Dir(resolved)
		if parent == resolved {
			return true
		}
		resolved = parent
	}
}

func isTrustedStatCacheFileInfo(info os.FileInfo) bool {
	if info == nil || !info.Mode().IsRegular() {
		return false
	}
	return identity(info).uid == os.Geteuid() && info.Mode().Perm()&0o022 == 0
}
