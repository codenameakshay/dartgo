class A {
  void foo() {}
}
mixin M on A {
  static set foo(_) {}
}
