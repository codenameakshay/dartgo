mixin M {
  void foo() {}
}

enum E with M {
  v;
  int get foo => 0;
}
