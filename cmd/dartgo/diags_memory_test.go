package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"testing"
)

func TestAnalysisMemoryLimitHonorsOverride(t *testing.T) {
	const override = 8 << 30
	defer debug.SetMemoryLimit(debug.SetMemoryLimit(override))

	t.Setenv("GOMEMLIMIT", "8GiB")
	setAnalysisMemoryLimit()
	if got := debug.SetMemoryLimit(-1); got != override {
		t.Fatalf("memory limit = %d, want override %d", got, override)
	}

	t.Setenv("GOMEMLIMIT", "")
	setAnalysisMemoryLimit()
	want := int64(analysisMemoryLimit)
	if ram := totalMemory(); ram > 0 {
		want = min(want, ram/5*3)
	}
	if got := debug.SetMemoryLimit(-1); got != want {
		t.Fatalf("memory limit = %d, want default %d", got, want)
	}
}

func TestAnalysisGCPercentHonorsOverride(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(100))

	t.Setenv("GOGC", "100")
	setAnalysisMemoryLimit()
	if got := debug.SetGCPercent(100); got != 100 {
		t.Fatalf("GC percent = %d, want override 100", got)
	}

	t.Setenv("GOGC", "")
	setAnalysisMemoryLimit()
	if got := debug.SetGCPercent(100); got != analysisGCPercent {
		t.Fatalf("GC percent = %d, want default %d", got, analysisGCPercent)
	}
}

// Start a fresh runtime so Go parses GOMEMLIMIT just as it would at CLI startup.
func TestAnalysisMemoryLimitAtStartup(t *testing.T) {
	if os.Getenv("DARTGO_TEST_MEMORY_CHILD") == "1" {
		before := debug.SetMemoryLimit(-1)
		setAnalysisMemoryLimit()
		if got := debug.SetMemoryLimit(-1); got != before {
			t.Fatalf("%s: runtime limit changed from %d to %d", os.Getenv("GOMEMLIMIT"), before, got)
		}
		return
	}
	for _, limit := range []string{"256MiB", "off"} {
		t.Run(limit, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestAnalysisMemoryLimitAtStartup$")
			cmd.Env = append(os.Environ(), "DARTGO_TEST_MEMORY_CHILD=1", "GOMEMLIMIT="+limit)
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%v: %s", err, b)
			}
		})
	}
}

func TestCgroupLimit(t *testing.T) {
	write := func(root, name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  int64
	}{
		{"v2 namespace", map[string]string{
			"proc/self/cgroup":         "0::/\n",
			"sys/fs/cgroup/memory.max": "2147483648\n",
		}, 2 << 30},
		{"v2 nested, limit on a parent", map[string]string{
			"proc/self/cgroup": "0::/system.slice/ci.service/job\n",
			"sys/fs/cgroup/system.slice/ci.service/job/memory.max": "max\n",
			"sys/fs/cgroup/system.slice/ci.service/memory.max":     "1073741824\n",
			"sys/fs/cgroup/memory.max":                             "max\n",
		}, 1 << 30},
		{"v1", map[string]string{
			"proc/self/cgroup": "12:cpu,cpuacct:/docker/abc\n4:memory:/docker/abc\n",
			"sys/fs/cgroup/memory/docker/abc/memory.limit_in_bytes": "536870912\n",
			"sys/fs/cgroup/memory/memory.limit_in_bytes":            "9223372036854771712\n",
		}, 512 << 20},
		{"v1 mount is the container's cgroup", map[string]string{
			"proc/self/cgroup":                           "4:memory:/docker/abc\n",
			"sys/fs/cgroup/memory/memory.limit_in_bytes": "536870912\n",
		}, 512 << 20},
		{"none", map[string]string{}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range tc.files {
				write(root, name, content)
			}
			if got := cgroupLimit(root); got != tc.want {
				t.Errorf("cgroupLimit = %d, want %d", got, tc.want)
			}
		})
	}
}
