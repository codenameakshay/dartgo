mixin M {
  int get foo => 0;
}

enum E with M {
  v;
  static final int foo = 0;
}
