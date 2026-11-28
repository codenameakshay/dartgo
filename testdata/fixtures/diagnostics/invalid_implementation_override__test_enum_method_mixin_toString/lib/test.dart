abstract class I {
  String toString([int? value]);
}

enum E1 implements I {
    v
}

enum E2 implements I {
  v;
  String toString([int? value]) => '';
}
