// Class hierarchy model for the classes being translated.
import 'package:analyzer/dart/element/element.dart';
import 'package:analyzer/dart/element/type.dart';

import 'names.dart';

class ClassInfo {
  final InterfaceElement el;
  ClassInfo? parent;
  final List<ClassInfo> children = [];
  final List<ClassInfo> implementers = [];
  ClassInfo(this.el);

  String get name => el.name!;
  bool get isEnum => el is EnumElement;
  bool get isAbstract => el is ClassElement && (el as ClassElement).isAbstract;
  bool implementsModeled = false;
  bool get hierarchical => parent != null || children.isNotEmpty || implementsModeled;
  ClassInfo get root => parent == null ? this : parent!.root;
  bool get isRoot => parent == null;
  bool get hasChildren => children.isNotEmpty;

  /// Go name of the struct for this class.
  static const structOverride = {'Listener': 'NopListener'};

  String get structName {
    if (structOverride.containsKey(name)) return structOverride[name]!;
    if (hasChildren) return '${lower(goTypeName(name))}Base';
    return goTypeName(name);
  }

  /// Go name used for a variable declared with this class.
  String get typeName => goTypeName(name);

  static String goTypeName(String n) => n.startsWith('_') ? lower(n.substring(1)) : n;

  Iterable<ClassInfo> get descendants sync* {
    for (final c in children) {
      yield c;
      yield* c.descendants;
    }
  }

  Iterable<ClassInfo> get hierarchy sync* {
    final r = root;
    yield r;
    yield* r.descendants;
  }

  /// True when a strict descendant declares [name], so a call on `this` must
  /// dispatch through the class's `self` interface.
  bool overriddenBelow(String name) {
    for (final d in descendants) {
      if (d.el.methods.any((m) => !m.isStatic && m.name == name)) return true;
      if (d.el.getters.any((g) => !g.isStatic && !g.isOriginVariable && g.name == name)) return true;
      if (d.el.fields.any((f) => !f.isStatic && f.name == name)) return true;
    }
    return false;
  }

  String get selfField => 'self${goTypeName(name)}';
}

class Model {
  final Map<InterfaceElement, ClassInfo> infos = {};

  void add(InterfaceElement e) {
    infos[e] = ClassInfo(e);
  }

  void link() {
    for (final ci in infos.values) {
      final st = ci.el.supertype;
      final p = st == null ? null : infos[st.element];
      if (p != null) {
        ci.parent = p;
        p.children.add(ci);
      }
      for (final i in ci.el.interfaces) {
        final x = infos[i.element];
        if (x != null) {
          x.implementers.add(ci);
          ci.implementsModeled = true;
        }
      }
    }
  }

  bool hasUnnamedCtor(ClassInfo c) {
    final cs = c.el.constructors;
    return cs.isEmpty || cs.any((x) => x.name == 'new' || x.name == null || x.name!.isEmpty);
  }

  ClassInfo? of(Element? e) => e is InterfaceElement ? infos[e] : null;
}
