package filestamp

import (
	"sync"
	"syscall"
)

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
	return stamp{uint64(st.Dev), st.Ino, st.Size, st.Mtim.Nano(), st.Ctim.Nano(), st.Mode}, true
}

var localDevices sync.Map // device number -> bool

// localDevice says whether the file system of path keeps exact times. Network and
// overlay file systems may not.
func localDevice(dev uint64, path string) bool {
	if v, ok := localDevices.Load(dev); ok {
		return v.(bool)
	}
	var fs syscall.Statfs_t
	if syscall.Statfs(path, &fs) != nil {
		return false
	}
	local := false
	switch int64(fs.Type) {
	case 0xEF53, // ext2/ext3/ext4
		0x58465342, // xfs
		0x9123683E, // btrfs
		0x01021994, // tmpfs
		0x2FC12FC1, // zfs
		0xF2F52010, // f2fs
		0xCA451A4E: // bcachefs
		local = true
	}
	localDevices.Store(dev, local)
	return local
}
