mixin M {
  set foo(int _) {}
}

enum E with M {
  v;
  static final int foo = 0;
}
