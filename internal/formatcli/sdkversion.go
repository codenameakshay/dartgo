package formatcli

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/codenameakshay/dartgo/internal/proc"
)

// versionFromFiles returns the Dart SDK version that `dart --version` would print,
// read from the SDK's version file without starting a process, or "" when that cannot
// be proven and the caller must run the executable.
//
// Two layouts qualify:
//   - dart resolves to a native executable at <sdk>/bin/dart: <sdk>/version.
//   - dart is Flutter's bin/dart wrapper and the wrapper would not update the SDK:
//     it then runs <flutter>/bin/cache/dart-sdk/bin/dart, whose version file is read.
func versionFromFiles(dart string) string {
	if dart == "" || !filepath.IsAbs(dart) {
		return ""
	}
	real, err := filepath.EvalSymlinks(dart)
	if err != nil {
		return ""
	}
	head := readHead(real, 64)
	if isNativeExecutable(head) {
		return sdkVersionFile(filepath.Dir(filepath.Dir(real)), real)
	}
	if script := bytes.HasPrefix(head, []byte("#!")); script || proc.Windows && strings.EqualFold(filepath.Ext(real), ".bat") {
		settled := settledFlutterRoot
		if !script {
			settled = settledFlutterRootBat
		}
		if root := settled(real); root != "" {
			sdk := filepath.Join(root, "bin", "cache", "dart-sdk")
			bin := proc.Exe(filepath.Join(sdk, "bin", "dart"))
			if isNativeExecutable(readHead(bin, 4)) {
				return sdkVersionFile(sdk, bin)
			}
		}
	}
	return ""
}

func readHead(path string, n int) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, n)
	m, _ := f.Read(b)
	return b[:m]
}

func isNativeExecutable(head []byte) bool {
	for _, magic := range [][]byte{
		{0x7f, 'E', 'L', 'F'},
		{0xcf, 0xfa, 0xed, 0xfe}, {0xce, 0xfa, 0xed, 0xfe}, // Mach-O 64/32, little endian
		{0xca, 0xfe, 0xba, 0xbe}, // Mach-O universal
		{'M', 'Z'},               // Windows
	} {
		if bytes.HasPrefix(head, magic) {
			return true
		}
	}
	return false
}

// sdkVersionFile reads <sdk>/version for the executable bin, which must be <sdk>/bin/dart.
func sdkVersionFile(sdk, bin string) string {
	if filepath.Base(bin) != proc.Exe("dart") || filepath.Base(filepath.Dir(bin)) != "bin" {
		return ""
	}
	if st, err := os.Stat(bin); err != nil || !proc.Windows && st.Mode()&0o111 == 0 {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(sdk, "version"))
	if err != nil {
		return ""
	}
	v := strings.TrimSpace(string(b))
	if v == "" || strings.ContainsAny(v, " \t\n") {
		return ""
	}
	return v
}

// settledFlutterRoot returns the Flutter root of the bin/dart wrapper script at
// wrapper when the wrapper would exec bin/cache/dart-sdk/bin/dart without updating
// anything first. It mirrors upgrade_flutter in bin/internal/shared.sh: the SDK is
// only downloaded when bin/cache/flutter_tools.stamp is not "<git HEAD>:$FLUTTER_TOOL_ARGS",
// the tool snapshot is missing, or the tool's pubspec.yaml is newer than its lock.
// Anything it does not recognize returns "".
func settledFlutterRoot(wrapper string) string {
	if filepath.Base(wrapper) != "dart" {
		return ""
	}
	root := filepath.Dir(filepath.Dir(wrapper))
	if !strings.Contains(string(readHead(wrapper, 4096)), "shared::execute") {
		return ""
	}
	if _, err := os.Stat(filepath.Join(root, "bin", "internal", "shared.sh")); err != nil {
		return ""
	}
	// A bootstrap hook can do anything before the update check.
	if _, err := os.Lstat(filepath.Join(root, "bin", "internal", "bootstrap.sh")); !os.IsNotExist(err) {
		return ""
	}
	// Without git on PATH the wrapper fails instead of running dart.
	if _, err := exec.LookPath("git"); err != nil {
		return ""
	}
	// shared.sh runs git -C "$FLUTTER_ROOT" rev-parse HEAD, which GIT_DIR redirects to another repository.
	if _, set := os.LookupEnv("GIT_DIR"); set {
		return ""
	}
	rev := gitHead(filepath.Join(root, ".git"))
	if rev == "" {
		return ""
	}
	stamp, err := os.ReadFile(filepath.Join(root, "bin", "cache", "flutter_tools.stamp"))
	if err != nil || strings.TrimRight(string(stamp), "\n") != rev+":"+os.Getenv("FLUTTER_TOOL_ARGS") {
		return ""
	}
	if st, err := os.Stat(filepath.Join(root, "bin", "cache", "flutter_tools.snapshot")); err != nil || !st.Mode().IsRegular() {
		return ""
	}
	tools := filepath.Join(root, "packages", "flutter_tools")
	yaml, err1 := os.Stat(filepath.Join(tools, "pubspec.yaml"))
	lock, err2 := os.Stat(filepath.Join(tools, "pubspec.lock"))
	if err1 != nil || err2 != nil || yaml.ModTime().After(lock.ModTime()) {
		return ""
	}
	return root
}

// settledFlutterRootBat is settledFlutterRoot for bin\dart.bat. Its bin\internal\shared.bat can
// rebuild the tool first, which does not change the Dart SDK. It only downloads another SDK when
// bin\cache\engine-dart-sdk.stamp is not the engine version of the checkout, and it fails before
// running dart.exe if PowerShell, git, or the git checkout is missing or on 32-bit Windows.
func settledFlutterRootBat(wrapper string) string {
	if !strings.EqualFold(filepath.Base(wrapper), "dart.bat") || !strings.EqualFold(filepath.Base(filepath.Dir(wrapper)), "bin") {
		return ""
	}
	if !strings.Contains(string(readHead(wrapper, 4096)), "shared.bat") {
		return ""
	}
	root := filepath.Dir(filepath.Dir(wrapper))
	if _, err := os.Stat(filepath.Join(root, "bin", "internal", "shared.bat")); err != nil {
		return ""
	}
	if _, err := os.Lstat(filepath.Join(root, "bin", "internal", "bootstrap.bat")); !os.IsNotExist(err) {
		return ""
	}
	if os.Getenv("FLUTTER_PREBUILT_ENGINE_VERSION") != "" {
		return ""
	}
	if strings.EqualFold(os.Getenv("PROCESSOR_ARCHITECTURE"), "x86") && os.Getenv("PROCESSOR_ARCHITEW6432") == "" {
		return ""
	}
	// update_engine_version.ps1 runs git -C "$flutterRoot" ls-files bin/internal/engine.version;
	// without git or a git checkout it falls back to content_aware_hash.ps1 and fails.
	if _, err := exec.LookPath("git"); err != nil {
		return ""
	}
	if proc.Windows {
		if _, err := exec.LookPath("pwsh"); err != nil {
			if _, err := exec.LookPath("PowerShell.exe"); err != nil {
				return ""
			}
		}
	}
	if gitHead(filepath.Join(root, ".git")) == "" {
		return ""
	}
	want, err1 := os.ReadFile(filepath.Join(root, "bin", "internal", "engine.version"))
	stamp, err2 := os.ReadFile(filepath.Join(root, "bin", "cache", "engine.stamp"))
	have, err3 := os.ReadFile(filepath.Join(root, "bin", "cache", "engine-dart-sdk.stamp"))
	w := bytes.TrimSpace(want)
	if err1 != nil || err2 != nil || err3 != nil || len(w) == 0 || bytes.ContainsAny(w, " \t\r\n") {
		return ""
	}
	if !bytes.Equal(w, bytes.TrimSpace(stamp)) || !bytes.Equal(w, bytes.TrimSpace(have)) {
		return ""
	}
	return root
}

// gitHead resolves HEAD of a plain .git directory (no worktree files) to a commit SHA,
// or returns "".
func gitHead(gitDir string) string {
	if st, err := os.Stat(gitDir); err != nil || !st.IsDir() {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	head := strings.TrimSpace(string(b))
	ref, isRef := strings.CutPrefix(head, "ref: ")
	if !isRef {
		return sha(head)
	}
	if !strings.HasPrefix(ref, "refs/") || strings.Contains(ref, "..") {
		return ""
	}
	if b, err := os.ReadFile(filepath.Join(gitDir, filepath.FromSlash(ref))); err == nil {
		return sha(strings.TrimSpace(string(b)))
	}
	packed, err := os.ReadFile(filepath.Join(gitDir, "packed-refs"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(packed), "\n") {
		if s, name, ok := strings.Cut(strings.TrimSpace(line), " "); ok && name == ref {
			return sha(s)
		}
	}
	return ""
}

func sha(s string) string {
	if len(s) != 40 {
		return ""
	}
	for _, c := range s {
		if !strings.ContainsRune("0123456789abcdef", c) {
			return ""
		}
	}
	return s
}
