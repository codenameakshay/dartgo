// A translation unit: the Dart files to translate, the Go package they become
// and how Dart library types map to Go types. Read from units/<name>.json.
import 'dart:convert';
import 'dart:io';

class SrcFile {
  final String path;
  final String? out;
  final Set<String>? only;
  SrcFile(this.path, this.out, this.only);
}

class MappedType {
  final String go;
  final String? import;
  final Set<String> fields;
  final bool value;
  final int typeArgs;
  MappedType(this.go, this.import, this.fields, this.value, this.typeArgs);
}

class UnitSpec {
  final String name;
  final String package;
  final String root;
  final List<SrcFile> files;
  final Map<String, MappedType> typeMap;
  final Map<String, String> imports;
  final Set<String> skip;
  final String? install;
  final String outDir;
  final String? stubsFile;
  final Set<String> erase;
  final bool dry;
  final Set<String> noop;
  final Set<String> inline;
  final Set<String> hand;
  final String? suiteBase;
  final Map<String, List<String>> extraFields;
  /// Getters (`Class.name`) that also get a twin returning their own list type, so callers that hold the subclass skip the covariant copy.
  final Set<String> typed;
  /// Translate null-aware collection elements (`[?x]`); off for units whose committed output predates them.
  final bool nullAwareElements;
  /// Compare values of other units' classes with rtEquals (their operator == may be overridden in a subclass).
  final bool foreignEquality;
  final Set<String> atomicFields;
  /// Go statements a class's init function runs right after it sets `this.self`, by class (for example to set an [extraFields] entry). A redirecting constructor leaves them to the constructor it redirects to, so they run once per instance.
  final Map<String, List<String>> extraInits;

  UnitSpec(this.name, this.package, this.root, this.files, this.typeMap, this.imports, this.skip, this.install, this.outDir, this.stubsFile, this.erase, this.dry, [this.noop = const {}, this.inline = const {}, this.hand = const {}, this.suiteBase, this.extraFields = const {}, this.typed = const {}, this.nullAwareElements = false, this.foreignEquality = false, this.atomicFields = const {}, this.extraInits = const {}]);

  /// A fixture may have a sidecar `<name>.json` next to `<name>.dart` holding `extraFields` and `extraInits`.
  factory UnitSpec.fixture(String path) {
    var extraFields = <String, List<String>>{};
    var extraInits = <String, List<String>>{};
    if (path.endsWith('.dart')) {
      final side = File('${path.substring(0, path.length - 5)}.json');
      if (side.existsSync()) {
        final j = jsonDecode(side.readAsStringSync()) as Map<String, dynamic>;
        extraFields = _stringListMap(j['extraFields']);
        extraInits = _stringListMap(j['extraInits']);
      }
    }
    return UnitSpec('fixture', 'fixture', '', [SrcFile(path, null, null)], {}, {}, {}, null, '', null, {}, false, {}, {}, {}, null, extraFields, {}, true, false, {}, extraInits);
  }

  static Map<String, List<String>> _stringListMap(Object? raw) =>
      {for (final e in (raw as Map<String, dynamic>? ?? {}).entries) e.key: List<String>.from(e.value as List)};

  factory UnitSpec.load(String path) {
    final j = jsonDecode(File(path).readAsStringSync()) as Map<String, dynamic>;
    final name = j['name'] as String;
    final tm = <String, MappedType>{};
    (j['typeMap'] as Map<String, dynamic>? ?? {}).forEach((k, v) {
      if (v is String) {
        tm[k] = MappedType(v, null, {}, false, 0);
      } else {
        final m = v as Map<String, dynamic>;
        tm[k] = MappedType(m['go'] as String, m['import'] as String?, {...?(m['fields'] as List?)?.cast<String>()}, m['value'] == true, 0);
      }
    });
    return UnitSpec(
      name,
      j['package'] as String,
      j['root'] as String? ?? '',
      [
        for (final f in j['files'] as List)
          if (f is String)
            SrcFile(f, null, null)
          else
            SrcFile((f as Map)['path'] as String, f['out'] as String?, (f['only'] as List?)?.cast<String>().toSet()),
      ],
      tm,
      (j['imports'] as Map<String, dynamic>? ?? {}).cast<String, String>(),
      {...?(j['skip'] as List?)?.cast<String>()},
      j['install'] as String?,
      j['outDir'] as String? ?? 'out/portgen/$name',
      j['stubs'] as String?,
      {...?(j['erase'] as List?)?.cast<String>()},
      j['dry'] == true,
      {...?(j['noop'] as List?)?.cast<String>()},
      {...?(j['inline'] as List?)?.cast<String>()},
      {...?(j['hand'] as List?)?.cast<String>()},
      j['suiteBase'] as String?,
      _stringListMap(j['extraFields']),
      {...?(j['typed'] as List?)?.cast<String>()},
      j['nullAwareElements'] == true,
      j['foreignEquality'] == true,
      {...?(j['atomicFields'] as List?)?.cast<String>()},
      _stringListMap(j['extraInits']),
    );
  }
}
