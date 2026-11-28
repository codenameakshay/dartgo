mixin M {
  void foo() {}
}

enum E with M {
  v;
  final int foo = 0;
}
