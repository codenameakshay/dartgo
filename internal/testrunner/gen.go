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

func dartString(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `'`, `\'`, `$`, `\$`, "\n", `\n`, "\r", `\r`)
	return "'" + r.Replace(s) + "'"
}

// GenerateChild returns the Dart source that imports every test file and
// serves as the library each spawned engine runs.
func GenerateChild(files []TestFile, updateGoldens bool) (string, error) {
	routes := map[string]string{}
	var b strings.Builder
	b.WriteString(generatedLanguageVersion + `import 'dart:ffi';
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:test_api/backend.dart'; // flutter_ignore: test_api_import

`)
	cfgAlias := map[string]string{}
	for i, f := range files {
		// Use the full path as the isolate route and a synthetic import alias.
		// Sanitizing paths can collide (and Dart's default RegExp treats
		// non-BMP characters differently from Go's regexp implementation).
		r := fmt.Sprintf("test%d", i)
		routes[f.Path] = r
		uri := (&url.URL{Scheme: "file", Path: f.Path}).String()
		fmt.Fprintf(&b, "import %s as %s;\n", dartString(uri), r)
		if f.Config != "" {
			if _, ok := cfgAlias[f.Config]; !ok {
				cfgAlias[f.Config] = "cfg" + fmt.Sprint(len(cfgAlias))
				configURI := (&url.URL{Scheme: "file", Path: f.Config}).String()
				fmt.Fprintf(&b, "import %s as %s;\n", dartString(configURI), cfgAlias[f.Config])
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
		r := routes[f.Path]
		fmt.Fprintf(&b, "    case %s:\n", dartString(f.Path))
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
// arguments and the test paths to run. DARTGO_CHILD_DILL and DARTGO_CHILD_URI
// name the compiled child library the tester loads, so one root program serves
// every chunk of test files.
// generatedLanguageVersion pins the generated files' language version. They live in the
// package's build directory, so they would otherwise get the package's version, and a
// package that allows Dart 2.x cannot compile their patterns and generic annotations.
const generatedLanguageVersion = "// @dart=3.0\n"

func GenerateRoot() string {
	return generatedLanguageVersion + `import 'dart:async';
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
  return test.main(<String>[...packageTestArgs, '--', ...testPaths.map((String path) => Uri.file(path).toString())]);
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
      _loadLibraryFromKernel(Platform.environment['DARTGO_CHILD_DILL']!.toNativeUtf8()) as void Function(SendPort),
      port.sendPort,
    );
    await readyToRunSignal.future;
    port.close();
    await registerPluginAndRun();
    exit(exitCode);
  } else {
    (_lookupEntryPoint(Platform.environment['DARTGO_CHILD_URI']!.toNativeUtf8(), 'testMain'.toNativeUtf8()) as void Function())();
  }
}

class SpawnPlugin extends PlatformPlugin {
  final Map<String, IsolateChannel<dynamic>> _channels = <String, IsolateChannel<dynamic>>{};

  Future<void> launchIsolate(String path) async {
    final String name = path;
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
    final StreamChannel<dynamic> channel = _channels[path]!;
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
		name, nameOK := p["name"].(string)
		root, rootOK := p["rootUri"].(string)
		if !nameOK || name == "" || !rootOK {
			return nil, fmt.Errorf("%s: package without a name or rootUri", file)
		}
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
	return mergePackageConfig(projectConfig, toolsConfig, out, mergeNewer)
}

// mergeMode says which of test_core's packages flutter_tools supplies when the project has
// them too. Packages the project lacks always come from flutter_tools.
type mergeMode string

const (
	mergeNewer   mergeMode = "newer"   // flutter_tools' copy when it is the newer version
	mergeMissing mergeMode = "missing" // the project's copy
	mergeAll     mergeMode = "all"     // flutter_tools' copy
)

func mergePackageConfig(projectConfig, toolsConfig, out string, mode mergeMode) (replaced []string, err error) {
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
		case needed[name] && pkgs[i]["rootUri"] != p["rootUri"] &&
			(mode == mergeAll || mode == mergeNewer && newerThan(p["rootUri"].(string), pkgs[i]["rootUri"].(string))):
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
