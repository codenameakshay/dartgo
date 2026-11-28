class A {
  static final a = b.c;
  static final b = A();
  final c = a;
}
