//go:build unix

package tool

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestActionWindowsArchive(t *testing.T) {
	for _, checksum := range []string{"valid", "corrupt", "missing"} {
		t.Run(checksum, func(t *testing.T) {
			dir := t.TempDir()
			const name = "dartgo-windows-amd64"
			put(t, filepath.Join(dir, "payload", name, "dartgo.exe"), "#!/bin/sh\necho dartgo v1\n")
			archive := filepath.Join(dir, name+".tar.gz")
			if out, err := exec.Command("tar", "-czf", archive, "-C", filepath.Join(dir, "payload"), name).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			put(t, filepath.Join(dir, "cygpath"), "#!/bin/sh\necho \"$2\"\n")
			put(t, filepath.Join(dir, "gh"), `#!/bin/sh
while [ "$#" -gt 0 ]; do
 if [ "$1" = -D ]; then shift; dest=$1; fi
 shift
done
cp "$ARCHIVE" "$dest/$NAME.tar.gz"
case "$CHECKSUM" in
 valid) (cd "$(dirname "$ARCHIVE")" && shasum -a 256 "$NAME.tar.gz") > "$dest/checksums.txt" ;;
 corrupt) printf '%064d  %s.tar.gz\n' 0 "$NAME" > "$dest/checksums.txt" ;;
 missing) : > "$dest/checksums.txt" ;;
esac
`)
			cache := filepath.Join(dir, "cache")
			ghOut := filepath.Join(dir, "output")
			ghPath := filepath.Join(dir, "path")
			cmd := exec.Command("bash", "-c", shellBlock(t, "../action.yml"))
			cmd.Env = append(os.Environ(),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"VERSION=v1", "REPO=owner/repo", "RUNNER_OS=Windows", "RUNNER_ARCH=X64",
				"RUNNER_TOOL_CACHE="+cache, "GITHUB_PATH="+ghPath, "GITHUB_OUTPUT="+ghOut,
				"ARCHIVE="+archive, "NAME="+name, "CHECKSUM="+checksum,
			)
			out, err := cmd.CombinedOutput()
			if (err == nil) != (checksum == "valid") {
				t.Fatalf("checksum %s: %v %s", checksum, err, out)
			}
			installed := filepath.Join(cache, "dartgo", "v1-windows-amd64", "dartgo.exe")
			if checksum == "valid" {
				if _, err := os.Stat(installed); err != nil {
					t.Fatalf("expected installed binary: %v", err)
				}
				if b, _ := os.ReadFile(ghOut); string(b) != "version=dartgo v1\n" {
					t.Fatalf("GITHUB_OUTPUT = %q", b)
				}
			} else {
				if _, err := os.Stat(installed); !os.IsNotExist(err) {
					t.Fatalf("failed checksum left binary installed: %v", err)
				}
			}
		})
	}
}

func TestInstallShWindows(t *testing.T) {
	for _, checksum := range []string{"valid", "corrupt"} {
		t.Run(checksum, func(t *testing.T) {
			dir := t.TempDir()
			const name = "dartgo-windows-amd64"
			put(t, filepath.Join(dir, "payload", name, "dartgo.exe"), "#!/bin/sh\necho dartgo v1\n")
			archive := filepath.Join(dir, name+".tar.gz")
			if out, err := exec.Command("tar", "-czf", archive, "-C", filepath.Join(dir, "payload"), name).CombinedOutput(); err != nil {
				t.Fatalf("%v %s", err, out)
			}
			put(t, filepath.Join(dir, "curl"), `#!/bin/sh
case "$4" in
 */checksums.txt)
  if [ "$CHECKSUM" = valid ]; then
    shasum -a 256 "$ARCHIVE" | sed 's@  .*@  dartgo-windows-amd64.tar.gz@' > "$3"
  else
    printf '%064d  dartgo-windows-amd64.tar.gz\n' 0 > "$3"
  fi ;;
 *) cp "$ARCHIVE" "$3" ;;
esac
`)
			put(t, filepath.Join(dir, "uname"), "#!/bin/sh\ncase $1 in -s) echo MINGW64_NT-10.0;; *) echo x86_64;; esac\n")
			bin := filepath.Join(dir, "bin")
			cmd := exec.Command("sh", "../install.sh")
			cmd.Env = append(os.Environ(),
				"PATH="+dir+":"+os.Getenv("PATH"),
				"ARCHIVE="+archive, "CHECKSUM="+checksum, "DARTGO_BIN="+bin,
			)
			out, err := cmd.CombinedOutput()
			if (err == nil) != (checksum == "valid") {
				t.Fatalf("checksum %s: %v %s", checksum, err, out)
			}
			installed := filepath.Join(bin, "dartgo.exe")
			if checksum == "valid" {
				if !strings.Contains(string(out), installed) {
					t.Errorf("output %q did not report %s", out, installed)
				}
			} else if _, err := os.Stat(installed); !os.IsNotExist(err) {
				t.Fatalf("failed checksum left binary installed: %v", err)
			}
		})
	}
}
