package formatcli

import (
	"os"
	"strings"
	"syscall"
	"unsafe"
)

func hasSpecialMetadata(f *os.File, info os.FileInfo) (bool, error) {
	if info.Sys().(*syscall.Stat_t).Flags != 0 {
		return true, nil
	}
	var attrs [256]byte
	n, _, errno := syscall.Syscall6(syscall.SYS_FLISTXATTR, f.Fd(), uintptr(unsafe.Pointer(&attrs)), uintptr(len(attrs)), 0, 0, 0)
	switch errno {
	case 0:
		for name := range strings.SplitSeq(string(attrs[:n]), "\x00") {
			// macOS manages this attribute on new files as well.
			if name != "" && name != "com.apple.provenance" {
				return true, nil
			}
		}
	case syscall.ERANGE:
		return true, nil
	case syscall.ENOTSUP:
	default:
		return false, errno
	}

	const extendedSecurity = 0x00400000 // ATTR_CMN_EXTENDED_SECURITY
	const reportFullSize = 0x00000004   // FSOPT_REPORT_FULLSIZE
	attrlist := struct {
		count, reserved                       uint16
		common, volume, directory, file, fork uint32
	}{count: 5, common: extendedSecurity}
	var result struct {
		length       uint32
		offset       int32
		securitySize uint32
	}
	_, _, errno = syscall.Syscall6(syscall.SYS_FGETATTRLIST, f.Fd(), uintptr(unsafe.Pointer(&attrlist)), uintptr(unsafe.Pointer(&result)), unsafe.Sizeof(result), reportFullSize, 0)
	if errno == syscall.ENOTSUP {
		return false, nil
	}
	if errno != 0 {
		return false, errno
	}
	return result.securitySize > 0, nil
}

func fileCtimeNs(info os.FileInfo) (int64, bool) {
	if st, ok := info.Sys().(*syscall.Stat_t); ok && st != nil {
		return st.Ctimespec.Nano(), true
	}
	return 0, false
}
