class A {
  void foo(int p1, int p2, {required int n1, required int n2}) {}
  augment void foo(int p1, {required int n1}) {}
}
