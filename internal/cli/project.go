package cli

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/pprof"
	"strings"

	"github.com/codenameakshay/dartgo/internal/formatcli"
	"github.com/codenameakshay/dartgo/internal/project"
	"github.com/codenameakshay/dartgo/internal/projectdump"
)

// dartSDK is the SDK to analyze against: --sdk, DARTGO_SDK, or the one the dart on PATH belongs to.
func dartSDK(flagValue string) string {
	sdk := findDartSDK(flagValue)
	formatcli.UseSDKAt(sdk) // the development commands also run on an unsupported SDK
	return sdk
}

func findDartSDK(flagValue string) string {
	if flagValue != "" {
		return filepath.Clean(flagValue)
	}
	if env := os.Getenv("DARTGO_SDK"); env != "" {
		return filepath.Clean(env)
	}
	dart, err := exec.LookPath("dart")
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(dart); err == nil {
		dart = real
	}
	bin := filepath.Dir(dart)
	if cached := filepath.Join(bin, "cache", "dart-sdk"); project.IsFile(filepath.Join(cached, "version")) {
		return cached
	}
	return filepath.Dir(bin)
}

func projectMain(args []string) int {
	var dir, sdk string
	usage := func() int {
		fmt.Fprintln(os.Stderr, "usage: dartgo project <package dir> [--sdk=<dart sdk>] [--define=name=value]...")
		return 64
	}
	declared := map[string]string{}
	for _, a := range args {
		switch {
		case strings.HasPrefix(a, "--sdk="):
			sdk = a[len("--sdk="):]
		case strings.HasPrefix(a, "--define="):
			name, value, ok := strings.Cut(a[len("--define="):], "=")
			if !ok || name == "" {
				return usage()
			}
			declared[name] = value
		case dir == "":
			dir = a
		default:
			return usage()
		}
	}
	if dir == "" {
		return usage()
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		return 1
	}
	if sdk = dartSDK(sdk); sdk == "" {
		fmt.Fprintln(os.Stderr, "dartgo: no Dart SDK: pass --sdk or set DARTGO_SDK")
		return 64
	}
	if path := os.Getenv("DARTGO_CPUPROFILE"); path != "" {
		if pf, err := os.Create(path); err == nil {
			pprof.StartCPUProfile(pf)
			defer pprof.StopCPUProfile()
		}
	}
	out := bufio.NewWriterSize(os.Stdout, 1<<16)
	err = projectdump.Run(out, abs, sdk, declared)
	if err == nil {
		err = out.Flush()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "dartgo:", err)
		return 1
	}
	return 0
}
