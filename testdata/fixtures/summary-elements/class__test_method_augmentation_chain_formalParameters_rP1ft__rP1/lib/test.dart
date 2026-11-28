class A {
  void foo(void p1(int a)) {}
  augment void foo(void Function(int) p1) {}
}
