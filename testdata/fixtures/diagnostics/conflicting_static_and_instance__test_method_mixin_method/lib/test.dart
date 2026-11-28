mixin M {
  void foo() {}
}

enum E with M {
  v;
  static void foo() {}
}
