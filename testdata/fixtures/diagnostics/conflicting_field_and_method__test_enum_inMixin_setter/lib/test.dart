mixin M {
  void foo() {}
}

enum E with M {
  v;
  set foo(int _) {}
}
