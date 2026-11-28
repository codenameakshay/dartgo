mixin M {
  void foo() {}
}

enum E with M {
  v;
  static final int foo = 0;
}
