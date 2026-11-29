package tool

import (
	"github.com/codenameakshay/dartgo/internal/project"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func put(t *testing.T, path, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(s), 0755); err != nil {
		t.Fatal(err)
	}
}

// Execute the actual embedded shell, not a separately maintained copy.
func shellBlock(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(b), "\n")
	var block []string
	active := false
	for _, line := range lines {
		if strings.TrimSpace(line) == "run: |" || strings.TrimSpace(line) == "- run: |" {
			active = true
			block = nil
			continue
		}
		if active {
			if strings.TrimSpace(line) == "env:" {
				break
			}
			if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "        ") {
				break
			}
			block = append(block, strings.TrimPrefix(line, "        "))
		}
	}
	return strings.Join(block, "\n")
}

func TestReleaseCreateAndUpload(t *testing.T) {
	script := shellBlock(t, "../.github/workflows/release.yml")
	for _, existing := range []string{"0", "1"} {
		t.Run(existing, func(t *testing.T) {
			dir := t.TempDir()
			put(t, filepath.Join(dir, "dist", "archive"), "archive")
			put(t, filepath.Join(dir, "gh"), `#!/bin/sh
case "$2" in
 view) exit "$EXISTING" ;;
 create) for a do
   if [ "$prev" = --notes-file ] && [ ! -f "$a" ]; then exit 8; fi
   prev=$a
 done ;;
 upload) exit 0 ;;
 *) exit 9 ;;
esac
`)
			cmd := exec.Command("bash", "-e", "-c", script)
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "EXISTING="+existing, "GITHUB_REF_NAME=v1")
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, out)
			}
		})
	}
}

func TestActionRejectsBrokenCachedBinary(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "cache", "dartgo", "v1-linux-amd64", "dartgo"), "#!/bin/sh\nexit 7\n")
	cmd := exec.Command("bash", "-c", shellBlock(t, "../action.yml"))
	cmd.Env = append(os.Environ(), "VERSION=v1", "RUNNER_OS=Linux", "RUNNER_ARCH=X64", "RUNNER_TOOL_CACHE="+filepath.Join(dir, "cache"), "GITHUB_PATH="+filepath.Join(dir, "path"), "GITHUB_OUTPUT="+filepath.Join(dir, "output"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("accepted broken version command: %s", out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "output")); len(b) != 0 {
		t.Fatalf("published success: %q", b)
	}
}

func TestInstallerRejectsBrokenBinary(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "payload", "dartgo-linux-amd64", "dartgo"), "#!/bin/sh\nexit 7\n")
	archive := filepath.Join(dir, "archive")
	cmd := exec.Command("tar", "-czf", archive, "-C", filepath.Join(dir, "payload"), "dartgo-linux-amd64")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	put(t, filepath.Join(dir, "curl"), `#!/bin/sh
case "$4" in
 */checksums.txt) shasum -a 256 "$ARCHIVE" | sed 's@  .*@  dartgo-linux-amd64.tar.gz@' > "$3" ;;
 *) cp "$ARCHIVE" "$3" ;;
esac
`)
	put(t, filepath.Join(dir, "uname"), "#!/bin/sh\ncase $1 in -s) echo Linux;; *) echo x86_64;; esac\n")
	cmd = exec.Command("sh", "../install.sh")
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "ARCHIVE="+archive, "DARTGO_BIN="+filepath.Join(dir, "bin"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("accepted broken binary: %s", out)
	}
}

func TestActionLatestResolvesTagBeforeCache(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "gh"), "#!/bin/sh\nif [ \"$2\" = view ]; then echo v2; else exit 9; fi\n")
	for tag, text := range map[string]string{"latest": "stale", "v2": "fresh"} {
		put(t, filepath.Join(dir, "cache", "dartgo", tag+"-linux-amd64", "dartgo"), "#!/bin/sh\necho "+text+"\n")
	}
	cmd := exec.Command("bash", "-c", shellBlock(t, "../action.yml"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "REPO=owner/repo", "VERSION=latest", "RUNNER_OS=Linux", "RUNNER_ARCH=X64", "RUNNER_TOOL_CACHE="+filepath.Join(dir, "cache"), "GITHUB_PATH="+filepath.Join(dir, "path"), "GITHUB_OUTPUT="+filepath.Join(dir, "output"))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "output")); string(b) != "version=fresh\n" {
		t.Fatalf("latest reused stale cache: %q", b)
	}
}

func TestDropinRejectsFailedNormalizer(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "pkg")
	put(t, filepath.Join(pkg, "test", "test.dart"), "")
	put(t, filepath.Join(dir, "flutter"), "#!/bin/sh\nexit 0\n")
	put(t, filepath.Join(dir, "dart"), "#!/bin/sh\nexit 0\n")
	put(t, filepath.Join(dir, "dartgo"), "#!/bin/sh\nif [ \"$1\" = test-normalize ]; then exit 2; fi\nexit 0\n")
	cmd := exec.Command("bash", "ci-dropin.sh", pkg)
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("normalizer failure passed: %s", out)
	}
}

func TestDevSetupResolvesRelativeCache(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "tool", "dev-setup.sh"), mustRead(t, "dev-setup.sh"))
	for _, p := range []string{"oracle/.keep", "tool/astgen/.keep", "cache/sdk/.git/.keep", "cache/dart_style/.git/.keep"} {
		put(t, filepath.Join(dir, p), "")
	}
	put(t, filepath.Join(dir, "git"), "#!/bin/sh\nexit 0\n")
	put(t, filepath.Join(dir, "dart"), `#!/bin/sh
if grep -q 'path: cache/' pubspec_overrides.yaml; then exit 3; fi
`)
	cmd := exec.Command("sh", filepath.Join(dir, "tool", "dev-setup.sh"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "DARTGO_CACHE=cache")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("relative cache generated unusable overrides: %v %s", err, out)
	}
}

func mustRead(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestActionChecksums(t *testing.T) {
	for _, runnerOS := range []string{"Linux", "macOS"} {
		for _, checksum := range []string{"valid", "corrupt", "missing"} {
			t.Run(runnerOS+"/"+checksum, func(t *testing.T) {
				dir := t.TempDir()
				osName := "linux"
				if runnerOS == "macOS" {
					osName = "darwin"
				}
				name := "dartgo-" + osName + "-amd64"
				put(t, filepath.Join(dir, "payload", name, "dartgo"), "#!/bin/sh\necho dartgo v1\n")
				archive := filepath.Join(dir, name+".tar.gz")
				if out, err := exec.Command("tar", "-czf", archive, "-C", filepath.Join(dir, "payload"), name).CombinedOutput(); err != nil {
					t.Fatalf("%v %s", err, out)
				}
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
				cmd := exec.Command("bash", "-c", shellBlock(t, "../action.yml"))
				cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "VERSION=v1", "REPO=owner/repo", "RUNNER_OS="+runnerOS, "RUNNER_ARCH=X64", "RUNNER_TOOL_CACHE="+filepath.Join(dir, "cache"), "GITHUB_PATH="+filepath.Join(dir, "path"), "GITHUB_OUTPUT="+filepath.Join(dir, "output"), "ARCHIVE="+archive, "NAME="+name, "CHECKSUM="+checksum)
				out, err := cmd.CombinedOutput()
				if (err == nil) != (checksum == "valid") {
					t.Fatalf("checksum %s: %v %s", checksum, err, out)
				}
			})
		}
	}
}

func TestActionFailedExtractionDoesNotPopulateCache(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "gh"), `#!/bin/sh
while [ "$#" -gt 0 ]; do
 if [ "$1" = -D ]; then shift; dest=$1; fi
 shift
done
printf archive > "$dest/dartgo-linux-amd64.tar.gz"
(cd "$dest" && shasum -a 256 dartgo-linux-amd64.tar.gz) > "$dest/checksums.txt"
`)
	put(t, filepath.Join(dir, "tar"), `#!/bin/sh
while [ "$#" -gt 0 ]; do
 if [ "$1" = -C ]; then shift; dest=$1; fi
 shift
done
printf '#!/bin/sh\necho incomplete\n' > "$dest/dartgo"
chmod +x "$dest/dartgo"
exit 2
`)
	cmd := exec.Command("bash", "-c", shellBlock(t, "../action.yml"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "VERSION=v1", "REPO=owner/repo", "RUNNER_OS=Linux", "RUNNER_ARCH=X64", "RUNNER_TOOL_CACHE="+filepath.Join(dir, "cache"), "GITHUB_PATH="+filepath.Join(dir, "path"), "GITHUB_OUTPUT="+filepath.Join(dir, "output"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("failed extraction passed: %s", out)
	}
	if _, err := os.Stat(filepath.Join(dir, "cache", "dartgo", "v1-linux-amd64", "dartgo")); !os.IsNotExist(err) {
		t.Fatalf("partial executable cached for retry: %v", err)
	}
}

func TestDropinRejectsMissingPackage(t *testing.T) {
	dir := t.TempDir()
	for _, tool := range []string{"flutter", "dart", "dartgo"} {
		put(t, filepath.Join(dir, tool), "#!/bin/sh\nexit 0\n")
	}
	cmd := exec.Command("bash", "ci-dropin.sh", filepath.Join(dir, "missing"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"))
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("missing package passed: %s", out)
	}
}

func TestDevSetupQuotesCachePaths(t *testing.T) {
	dir := t.TempDir()
	put(t, filepath.Join(dir, "tool", "dev-setup.sh"), mustRead(t, "dev-setup.sh"))
	put(t, filepath.Join(dir, "oracle", ".keep"), "")
	put(t, filepath.Join(dir, "tool", "astgen", ".keep"), "")
	put(t, filepath.Join(dir, "git"), "#!/bin/sh\nexit 0\n")
	put(t, filepath.Join(dir, "dart"), "#!/bin/sh\nexit 0\n")
	cache := filepath.Join(dir, "cache #1's")
	cmd := exec.Command("sh", filepath.Join(dir, "tool", "dev-setup.sh"))
	cmd.Env = append(os.Environ(), "PATH="+dir+":"+os.Getenv("PATH"), "DARTGO_CACHE="+cache)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	node, err := project.ParseYAMLNode(mustRead(t, filepath.Join(dir, "oracle", "pubspec_overrides.yaml")))
	if err != nil {
		t.Fatal(err)
	}
	got := node.ValueAt("dependency_overrides").ValueAt("dart_style").ValueAt("path").DartString()
	if got != filepath.Join(cache, "dart_style") {
		t.Fatalf("cache path changed by YAML: %q", got)
	}
}
