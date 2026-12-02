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
	b.WriteString(generatedLanguageVersion + `import 'dart:async';
import 'dart:convert';
import 'dart:ffi';
import 'dart:io' show Platform, WebSocket, exit;
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:stream_channel/stream_channel.dart';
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

void _catchIsolateErrors() {
  final ReceivePort errorPort = ReceivePort();
  Isolate.current.setErrorsFatal(false);
  Isolate.current.addErrorListener(errorPort.sendPort);
  errorPort.listen((dynamic message) {
    final IsolateSpawnException error = IsolateSpawnException(message[0] as String);
    final StackTrace stackTrace = message[1] == null
        ? StackTrace.empty
        : StackTrace.fromString(message[1] as String);
    Zone.current.handleUncaughtError(error, stackTrace);
  });
}

void _runSolo(String path, Function testMain, String wsUrl) {
  final StreamChannel<dynamic> channel = RemoteListener.start(() {
    _catchIsolateErrors();
    goldenFileComparator = LocalFileComparator(Uri.file(path));
`)
	fmt.Fprintf(&b, "    autoUpdateGoldenFiles = %v;\n", updateGoldens)
	b.WriteString(`    return testMain;
  });
  WebSocket.connect(wsUrl).then((WebSocket socket) {
    unawaited(socket.map((dynamic message) => json.decode(message as String)).pipe(channel.sink).catchError((Object _) {}));
    unawaited(socket.addStream(channel.stream.map(json.encode)).catchError((Object _) {}));
  }).catchError((Object _) {
    exit(1);
  });
}

Function? _lookupSolo(String path) => <String, Function>{
`)
	for _, f := range files {
		r := routes[f.Path]
		if f.Config != "" {
			fmt.Fprintf(&b, "  %s: () => %s.testExecutable(%s.main),\n", dartString(f.Path), cfgAlias[f.Config], r)
		} else {
			fmt.Fprintf(&b, "  %s: %s.main,\n", dartString(f.Path), r)
		}
	}
	b.WriteString(`}[path];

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
    return;
  }
  final String? wsUrl = Platform.environment['DARTGO_WS_URL'];
  final String? soloPath = Platform.environment['DARTGO_SOLO_PATH'];
  if (wsUrl != null && soloPath != null) {
    final Function? fn = _lookupSolo(soloPath);
    if (fn != null) {
      _runSolo(soloPath, fn, wsUrl);
    } else {
      exit(2);
    }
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
import 'dart:io' show ContentType, File, HttpClient, HttpClientRequest, HttpClientResponse, HttpRequest, HttpServer, HttpStatus, InternetAddress, Platform, WebSocket, WebSocketTransformer, exit, exitCode, stdin;
import 'dart:isolate';
import 'dart:ui';

import 'package:ffi/ffi.dart';
import 'package:stream_channel/isolate_channel.dart';
import 'package:stream_channel/stream_channel.dart';
import 'package:test_core/src/executable.dart' as test; // ignore: implementation_imports
import 'package:test_core/src/platform.dart'; // ignore: implementation_imports
import 'package:test_core/src/runner/parse_metadata.dart'; // ignore: implementation_imports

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

Future<void> runSoloHost(String ctrlBase) async {
  final HttpServer server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
  final SoloWebSocketPlugin platform = SoloWebSocketPlugin(ctrlBase, server);
  platform.listen();
  registerPlatformPlugin(<Runtime>[Runtime.vm], () => platform);
  await test.main(<String>[...packageTestArgs, '--', ...testPaths.map((String path) => Uri.file(path).toString())]);
}

late final Isolate rootTestIsolate;
late final SendPort commandPort;
bool readyToRun = false;

// A prestarted tester (DARTGO_PRESTART set) boots while the tests compile:
// it warms up test_core's metadata parser on the named test file, then waits
// for a byte on stdin. Its spec file, written before that byte, also names
// the child dill and URI. End of input means it got no work. The byte is read
// in a helper isolate so the root isolate never listens on stdin, which tests
// may read themselves.
Future<bool> awaitGo() async {
  final String? warm = Platform.environment['DARTGO_PRESTART'];
  if (warm == null) {
    return true;
  }
  if (warm.isNotEmpty) {
    try {
      parseMetadata(warm, File(warm).readAsStringSync(), <String>{});
    } catch (_) {}
  }
  return await Isolate.run(() => stdin.readByteSync()) != -1;
}

Map<String, dynamic> readSpec() =>
    jsonDecode(File(Platform.environment['DARTGO_TEST_SPEC']!).readAsStringSync()) as Map<String, dynamic>;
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
    if (!await awaitGo()) {
      exit(0);
    }
    final Map<String, dynamic> spec = readSpec();
    packageTestArgs = (spec['args'] as List<dynamic>).cast<String>();
    testPaths = (spec['paths'] as List<dynamic>).cast<String>();
    final String? soloCtrl = Platform.environment['DARTGO_SOLO_CTRL'];
    if (soloCtrl != null && soloCtrl.isNotEmpty) {
      await runSoloHost(soloCtrl);
      exit(exitCode);
    }
    final ReceivePort port = ReceivePort();
    port.listen((dynamic message) {
      final [SendPort sendPort] = message as List<dynamic>;
      commandPort = sendPort;
      readyToRun = true;
      readyToRunSignal.complete();
    });
    rootTestIsolate = await Isolate.spawn(
      _loadLibraryFromKernel(((Platform.environment['DARTGO_CHILD_DILL'] ?? spec['dill']) as String).toNativeUtf8())
          as void Function(SendPort),
      port.sendPort,
    );
    await readyToRunSignal.future;
    port.close();
    await registerPluginAndRun();
    exit(exitCode);
  } else {
    final String uri = Platform.environment['DARTGO_CHILD_URI'] ?? readSpec()['uri'] as String;
    (_lookupEntryPoint(uri.toNativeUtf8(), 'testMain'.toNativeUtf8()) as void Function())();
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

class SoloWebSocketPlugin extends PlatformPlugin {
  SoloWebSocketPlugin(this._ctrlBase, this._server);

  final String _ctrlBase;
  final HttpServer _server;
  final HttpClient _http = HttpClient();
  final Map<String, Completer<WebSocket>> _pending = <String, Completer<WebSocket>>{};
  int _nextToken = 0;

  void listen() {
    _server.listen((HttpRequest req) async {
      final String path = req.uri.path;
      if (path.startsWith('/ws/')) {
        final String token = path.substring(4);
        final Completer<WebSocket>? c = _pending.remove(token);
        if (c != null && !c.isCompleted) {
          try {
            final WebSocket ws = await WebSocketTransformer.upgrade(req);
            c.complete(ws);
            return;
          } catch (e, st) {
            c.completeError(e, st);
            return;
          }
        }
      }
      req.response.statusCode = HttpStatus.notFound;
      await req.response.close();
    });
  }

  Future<Map<String, dynamic>> _postJson(String path, Map<String, dynamic> body) async {
    final HttpClientRequest req = await _http.postUrl(Uri.parse('$_ctrlBase$path'));
    req.headers.contentType = ContentType.json;
    req.write(jsonEncode(body));
    final HttpClientResponse resp = await req.close();
    final String text = await utf8.decodeStream(resp);
    if (resp.statusCode != 200) {
      throw StateError('solo control $path failed (${resp.statusCode}): $text');
    }
    return text.isEmpty ? <String, dynamic>{} : jsonDecode(text) as Map<String, dynamic>;
  }

  Future<Map<String, dynamic>> _getJson(String path) async {
    final HttpClientRequest req = await _http.getUrl(Uri.parse('$_ctrlBase$path'));
    final HttpClientResponse resp = await req.close();
    final String text = await utf8.decodeStream(resp);
    if (resp.statusCode != 200) {
      throw StateError('solo control $path failed (${resp.statusCode}): $text');
    }
    return text.isEmpty ? <String, dynamic>{} : jsonDecode(text) as Map<String, dynamic>;
  }

  @override
  Future<void> close() async {
    await _server.close(force: true);
    _http.close(force: true);
  }

  @override
  Future<RunnerSuite> load(String path, SuitePlatform platform, SuiteConfiguration suiteConfig, Object message) async {
    final StreamChannel<dynamic> channel = _loadChannel(path);
    final RunnerSuiteController controller =
        deserializeSuite(path, platform, suiteConfig, const PluginEnvironment(), channel, message);
    return controller.suite;
  }

  StreamChannel<dynamic> _loadChannel(String path) {
    final String token = '${++_nextToken}';
    final StreamChannelController<dynamic> controller = StreamChannelController<dynamic>();
    final Completer<WebSocket> wsCompleter = Completer<WebSocket>();
    _pending[token] = wsCompleter;
    final String wsUrl = 'ws://127.0.0.1:${_server.port}/ws/$token';

    unawaited(Future<void>(() async {
      WebSocket? ws;
      bool sinkClosed = false;
      bool started = false;
      unawaited(controller.local.sink.done.catchError((Object _) {}).whenComplete(() {
        sinkClosed = true;
      }));
      try {
        await _postJson('/start', <String, dynamic>{'token': token, 'path': path, 'wsUrl': wsUrl});
        started = true;
        final Future<Map<String, dynamic>?> exitFuture = _getJson('/wait?token=$token')
            .then<Map<String, dynamic>?>((Map<String, dynamic> info) => info)
            .catchError((Object _) => null);

        bool exitedEarly = false;
        int earlyCode = -1;
        await Future.any<void>(<Future<void>>[
          wsCompleter.future.then((WebSocket s) {
            ws = s;
          }),
          exitFuture.then((Map<String, dynamic>? info) {
            if (ws == null) {
              exitedEarly = true;
              earlyCode = (info?['exitCode'] as int?) ?? -1;
            }
          }),
        ]);
        if (exitedEarly || ws == null) {
          _pending.remove(token);
          if (!sinkClosed) {
            controller.local.sink.addError('Shell subprocess exited with exit code $earlyCode before connecting.');
            await controller.local.sink.close();
          }
          return;
        }
        final WebSocket socket = ws!;
        final Completer<void> done = Completer<void>();
        void finish() {
          if (!done.isCompleted) {
            done.complete();
          }
        }
        bool harnessDone = false;
        bool unexpectedExit = false;
        int unexpectedCode = -1;

        final StreamSubscription<dynamic> wsSub = socket.listen(
          (dynamic data) {
            if (!sinkClosed) {
              controller.local.sink.add(jsonDecode(data as String));
            }
          },
          onError: (Object e, StackTrace st) {
            if (!sinkClosed) {
              controller.local.sink.addError(e, st);
            }
            finish();
          },
          onDone: () {
            if (harnessDone) {
              finish();
              return;
            }
            unawaited(exitFuture
                .timeout(const Duration(seconds: 2), onTimeout: () => null)
                .then((Map<String, dynamic>? info) {
              if (info != null) {
                final bool stopped = (info['stopped'] as bool?) ?? false;
                if (!stopped && !harnessDone) {
                  unexpectedExit = true;
                  unexpectedCode = (info['exitCode'] as int?) ?? -1;
                }
              }
              finish();
            }));
          },
        );
        final StreamSubscription<dynamic> outSub = controller.local.stream.listen(
          (dynamic msg) {
            if (socket.readyState == WebSocket.open) {
              socket.add(jsonEncode(msg));
            }
          },
          onDone: () {
            harnessDone = true;
            unawaited(socket.close().catchError((Object _) {}));
            finish();
          },
        );
        unawaited(exitFuture.then((Map<String, dynamic>? info) {
          if (info == null) {
            return;
          }
          final bool stopped = (info['stopped'] as bool?) ?? false;
          if (!stopped && !harnessDone) {
            unexpectedExit = true;
            unexpectedCode = (info['exitCode'] as int?) ?? -1;
            finish();
          }
        }));
        await done.future;
        await wsSub.cancel();
        await outSub.cancel();
        try {
          await socket.close();
        } catch (_) {}
        if (unexpectedExit && !sinkClosed) {
          controller.local.sink.addError('Shell subprocess exited with exit code $unexpectedCode before completing test.');
        }
      } catch (e, st) {
        if (!sinkClosed) {
          controller.local.sink.addError(e, st);
        }
      } finally {
        _pending.remove(token);
        if (started) {
          try {
            await _postJson('/stop', <String, dynamic>{'token': token});
          } catch (_) {}
        }
        if (!sinkClosed) {
          try {
            await controller.local.sink.close();
          } catch (_) {}
        }
      }
    }));

    return controller.foreign;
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

// mergeChildPackageConfig writes a package config holding every package of the
// project untouched (with absolutized rootUris), plus any helper package that
// child.dart imports (such as package:ffi) if the project does not already
// depend on it. Because root.dart is compiled separately with flutter_tools'
// own package_config.json, child.dart never needs test_core or analyzer
// packages swapped.
func mergeChildPackageConfig(projectConfig, toolsConfig, out string) error {
	pkgs, err := readPackages(projectConfig)
	if err != nil {
		return err
	}
	tools, err := readPackages(toolsConfig)
	if err != nil {
		return err
	}
	have := make(map[string]bool, len(pkgs))
	for _, p := range pkgs {
		have[p["name"].(string)] = true
	}
	for _, p := range tools {
		name := p["name"].(string)
		if !have[name] {
			pkgs = append(pkgs, p)
			have[name] = true
		}
	}
	sort.SliceStable(pkgs, func(i, j int) bool { return pkgs[i]["name"].(string) < pkgs[j]["name"].(string) })
	b, err := json.MarshalIndent(pkgConfig{ConfigVersion: 2, Packages: pkgs}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return err
	}
	return os.WriteFile(out, b, 0o644)
}
