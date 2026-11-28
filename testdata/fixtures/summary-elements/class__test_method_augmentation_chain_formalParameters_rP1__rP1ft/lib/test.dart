class A {
  void foo(void Function(int) p1) {}
  augment void foo(void p1(int a)) {}
}
