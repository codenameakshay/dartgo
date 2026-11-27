package testrunner

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var nonAlnum = regexp.MustCompile(`[^a-zA-Z0-9]`)

// RouteName is the name flutter_tools derives from a test path to route a
// spawned engine to the right test main.
func RouteName(path string) string {
	s := nonAlnum.ReplaceAllString(path, "_")
	return s[:len(s)-len(".dart")]
}

func dartString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`, `$`, `\$`, "\n", `\n`, "\r", `\r`)
	return "'" + r.Replace(s) + "'"
}

// GenerateChild returns the Dart source that imports every test file and
// serves as the library each spawned engine runs.
func GenerateChild(files []TestFile, updateGoldens bool) (string, error) {
	routes := map[string]string{}
	var b strings.Builder
	b.WriteString(`import 'dart:ffi';
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:test_api/backend.dart'; // flutter_ignore: test_api_import

`)
	cfgAlias := map[string]string{}
	for _, f := range files {
		r := RouteName(f.Path)
		if prev, ok := routes[r]; ok {
			return "", fmt.Errorf("test files %s and %s map to the same route name %s", prev, f.Path, r)
		}
		routes[r] = f.Path
		fmt.Fprintf(&b, "import %s as %s;\n", dartString(f.Path), r)
		if f.Config != "" {
			if _, ok := cfgAlias[f.Config]; !ok {
				cfgAlias[f.Config] = "cfg" + fmt.Sprint(len(cfgAlias))
				fmt.Fprintf(&b, "import %s as %s;\n", dartString(f.Config), cfgAlias[f.Config])
			}
		}
	}
	b.WriteString(`
@Native<Void Function(Pointer<Utf8>, Pointer<Utf8>)>(symbol: 'Spawn')
external void _spawn(Pointer<Utf8> entrypoint, Pointer<Utf8> route);

void spawn({required SendPort port, String entrypoint = 'main', String route = '/'}) {
  IsolateNameServer.registerPortWithName(port, route);
  _spawn(entrypoint.toNativeUtf8(), route.toNativeUtf8());
}

void createChannelAndConnect(String path, String name, Function testMain) {
  goldenFileComparator = LocalFileComparator(Uri.file(path));
`)
	fmt.Fprintf(&b, "  autoUpdateGoldenFiles = %v;\n", updateGoldens)
	b.WriteString(`  final IsolateChannel<dynamic> channel = IsolateChannel<dynamic>.connectSend(
    IsolateNameServer.lookupPortByName(name)!,
  );
  channel.pipe(RemoteListener.start(() => testMain));
}

@pragma('vm:entry-point')
void testMain() {
  final String route = PlatformDispatcher.instance.defaultRouteName;
  switch (route) {
`)
	for _, f := range files {
		r := RouteName(f.Path)
		fmt.Fprintf(&b, "    case %s:\n", dartString(r))
		if f.Config != "" {
			fmt.Fprintf(&b, "      createChannelAndConnect(%s, route, () => %s.testExecutable(%s.main));\n",
				dartString(f.Path), cfgAlias[f.Config], r)
		} else {
			fmt.Fprintf(&b, "      createChannelAndConnect(%s, route, %s.main);\n", dartString(f.Path), r)
		}
	}
	b.WriteString(`  }
}

@pragma('vm:entry-point')
void main([dynamic sendPort]) {
  if (sendPort is SendPort) {
    final ReceivePort receivePort = ReceivePort();
    receivePort.listen((dynamic msg) {
      switch (msg as List<dynamic>) {
        case ['spawn', final SendPort port, final String entrypoint, final String route]:
          spawn(port: port, entrypoint: entrypoint, route: route);
        case ['close']:
          receivePort.close();
      }
    });
    sendPort.send(<Object>[receivePort.sendPort]);
  }
}
`)
	return b.String(), nil
}

// GenerateRoot returns the Dart entrypoint that runs package:test inside one
// flutter_tester. The spec file named by DARTGO_TEST_SPEC holds the package:test
// arguments and the test paths to run.
func GenerateRoot(childSource, childDill string) string {
	childURI := (&url.URL{Scheme: "file", Path: childSource}).String()
	return `import 'dart:async';
import 'dart:convert';
import 'dart:ffi';
import 'dart:io' show File, Platform, exit, exitCode;
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:stream_channel/stream_channel.dart';
import 'package:test_core/src/executable.dart' as test; // ignore: implementation_imports
import 'package:test_core/src/platform.dart'; // ignore: implementation_imports

@Native<Handle Function(Pointer<Utf8>)>(symbol: 'LoadLibraryFromKernel')
external Object _loadLibraryFromKernel(Pointer<Utf8> path);

@Native<Handle Function(Pointer<Utf8>, Pointer<Utf8>)>(symbol: 'LookupEntryPoint')
external Object _lookupEntryPoint(Pointer<Utf8> library, Pointer<Utf8> name);

late final List<String> packageTestArgs;
late final List<String> testPaths;

Future<void> registerPluginAndRun() {
  final SpawnPlugin platform = SpawnPlugin();
  registerPlatformPlugin(<Runtime>[Runtime.vm], () => platform);
  return test.main(<String>[...packageTestArgs, '--', ...testPaths]);
}

late final Isolate rootTestIsolate;
late final SendPort commandPort;
bool readyToRun = false;
final Completer<void> readyToRunSignal = Completer<void>();

Future<void> spawn({required SendPort port, String entrypoint = 'main', String route = '/'}) async {
  if (!readyToRun) {
    await readyToRunSignal.future;
  }
  commandPort.send(<Object>['spawn', port, entrypoint, route]);
}

@pragma('vm:entry-point')
void main() async {
  final String route = PlatformDispatcher.instance.defaultRouteName;
  if (route == '/') {
    final spec = jsonDecode(File(Platform.environment['DARTGO_TEST_SPEC']!).readAsStringSync()) as Map<String, dynamic>;
    packageTestArgs = (spec['args'] as List<dynamic>).cast<String>();
    testPaths = (spec['paths'] as List<dynamic>).cast<String>();
    final ReceivePort port = ReceivePort();
    port.listen((dynamic message) {
      final [SendPort sendPort] = message as List<dynamic>;
      commandPort = sendPort;
      readyToRun = true;
      readyToRunSignal.complete();
    });
    rootTestIsolate = await Isolate.spawn(
      _loadLibraryFromKernel(` + dartString(childDill) + `.toNativeUtf8()) as void Function(SendPort),
      port.sendPort,
    );
    await readyToRunSignal.future;
    port.close();
    await registerPluginAndRun();
    exit(exitCode);
  } else {
    (_lookupEntryPoint(` + dartString(childURI) + `.toNativeUtf8(), 'testMain'.toNativeUtf8()) as void Function())();
  }
}

String pathToImport(String path) {
  return path.replaceRange(path.length - '.dart'.length, null, '').replaceAll(RegExp(r'[^a-zA-Z0-9]'), '_');
}

class SpawnPlugin extends PlatformPlugin {
  final Map<String, IsolateChannel<dynamic>> _channels = <String, IsolateChannel<dynamic>>{};

  Future<void> launchIsolate(String path) async {
    final String name = pathToImport(path);
    final ReceivePort port = ReceivePort();
    _channels[name] = IsolateChannel<dynamic>.connectReceive(port);
    await spawn(port: port.sendPort, route: name);
  }

  @override
  Future<void> close() async {
    commandPort.send(<String>['close']);
  }

  @override
  Future<RunnerSuite> load(String path, SuitePlatform platform, SuiteConfiguration suiteConfig, Object message) async {
    await launchIsolate(path);
    final StreamChannel<dynamic> channel = _channels[pathToImport(path)]!;
    final RunnerSuiteController controller =
        deserializeSuite(path, platform, suiteConfig, const PluginEnvironment(), channel, message);
    return controller.suite;
  }
}
`
}

type pkgConfig struct {
	ConfigVersion int              `json:"configVersion"`
	Packages      []map[string]any `json:"packages"`
}

func readPackages(file string) ([]map[string]any, error) {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("reading package config: %w", err)
	}
	var c pkgConfig
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", file, err)
	}
	base := &url.URL{Scheme: "file", Path: file}
	for _, p := range c.Packages {
		root, _ := p["rootUri"].(string)
		ref, err := url.Parse(root)
		if err != nil {
			return nil, fmt.Errorf("%s: bad rootUri %q: %w", file, root, err)
		}
		abs := base.ResolveReference(ref).String()
		if !strings.HasSuffix(abs, "/") {
			abs += "/"
		}
		p["rootUri"] = abs
	}
	return c.Packages, nil
}

var versionRE = regexp.MustCompile(`-(\d+)\.(\d+)\.(\d+)(.*?)/?$`)

// rootVersion extracts the version from a hosted package's rootUri; ok is
// false for path and git dependencies.
func rootVersion(rootURI string) (v [3]int, pre string, ok bool) {
	m := versionRE.FindStringSubmatch(rootURI)
	if m == nil || !strings.Contains(rootURI, "/hosted/") {
		return v, "", false
	}
	for i := range v {
		fmt.Sscan(m[i+1], &v[i])
	}
	return v, m[4], true
}

func newerThan(a, b string) bool {
	av, ap, aok := rootVersion(a)
	bv, bp, bok := rootVersion(b)
	if !aok || !bok {
		return false
	}
	if av != bv {
		for i := range av {
			if av[i] != bv[i] {
				return av[i] > bv[i]
			}
		}
	}
	return ap == "" && bp != ""
}

// closure returns roots plus everything they depend on according to a pub
// package_graph.json.
func closure(graphFile string, roots []string) (map[string]bool, error) {
	b, err := os.ReadFile(graphFile)
	if err != nil {
		return nil, err
	}
	var g struct {
		Packages []struct {
			Name         string   `json:"name"`
			Dependencies []string `json:"dependencies"`
		} `json:"packages"`
	}
	if err := json.Unmarshal(b, &g); err != nil {
		return nil, err
	}
	deps := map[string][]string{}
	for _, p := range g.Packages {
		deps[p.Name] = p.Dependencies
	}
	seen := map[string]bool{}
	stack := append([]string(nil), roots...)
	for len(stack) > 0 {
		n := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if seen[n] {
			continue
		}
		seen[n] = true
		stack = append(stack, deps[n]...)
	}
	return seen, nil
}

// MergePackageConfig writes a package config holding the project's packages
// plus any package of flutter_tools (test_core, ffi, ...) the project lacks.
// For packages test_core needs, flutter_tools' copy replaces the project's
// when it is newer, so test_core compiles against an API it knows. Every
// rootUri is made absolute against the file it came from. It returns the names
// it replaced.
func MergePackageConfig(projectConfig, toolsConfig, out string) (replaced []string, err error) {
	pkgs, err := readPackages(projectConfig)
	if err != nil {
		return nil, err
	}
	tools, err := readPackages(toolsConfig)
	if err != nil {
		return nil, err
	}
	needed, err := closure(filepath.Join(filepath.Dir(toolsConfig), "package_graph.json"),
		[]string{"test_core", "ffi", "stream_channel"})
	if err != nil {
		return nil, err
	}
	idx := map[string]int{}
	for i, p := range pkgs {
		idx[p["name"].(string)] = i
	}
	for _, p := range tools {
		name := p["name"].(string)
		i, have := idx[name]
		switch {
		case !have:
			pkgs = append(pkgs, p)
		case needed[name] && newerThan(p["rootUri"].(string), pkgs[i]["rootUri"].(string)):
			pkgs[i] = p
			replaced = append(replaced, name)
		}
	}
	sort.SliceStable(pkgs, func(i, j int) bool { return pkgs[i]["name"].(string) < pkgs[j]["name"].(string) })
	b, err := json.MarshalIndent(pkgConfig{ConfigVersion: 2, Packages: pkgs}, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return nil, err
	}
	return replaced, os.WriteFile(out, b, 0o644)
}
