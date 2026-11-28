class A {
  void foo({required int n1, required int n2}) {}
  augment void foo(int p1) {}
  augment void foo(int p1) {}
  augment void foo({required int n1, required int n2}) {}
}
