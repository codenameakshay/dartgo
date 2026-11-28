class A {
  int get foo => 0;
}
mixin M on A {
  static void foo() {}
}
