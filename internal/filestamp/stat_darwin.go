package filestamp

import (
	"sync"
	"syscall"
)

const mntLocal = 0x1000

func statPath(path string) (stamp, bool) {
	var st syscall.Stat_t
	for {
		err := syscall.Stat(path, &st)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			return stamp{}, false
		}
		break
	}
	if !localDevice(uint64(st.Dev), path) {
		return stamp{}, false
	}
	return stamp{uint64(st.Dev), st.Ino, st.Size, st.Mtimespec.Nano(), st.Ctimespec.Nano(), uint32(st.Mode)}, true
}

var localDevices sync.Map // device number -> bool

// localDevice says whether the file system of path keeps exact times.
func localDevice(dev uint64, path string) bool {
	if v, ok := localDevices.Load(dev); ok {
		return v.(bool)
	}
	var fs syscall.Statfs_t
	if syscall.Statfs(path, &fs) != nil {
		return false
	}
	var name []byte
	for _, c := range fs.Fstypename {
		if c == 0 {
			break
		}
		name = append(name, byte(c))
	}
	local := fs.Flags&mntLocal != 0 && (string(name) == "apfs" || string(name) == "hfs" || string(name) == "ufs")
	localDevices.Store(dev, local)
	return local
}
