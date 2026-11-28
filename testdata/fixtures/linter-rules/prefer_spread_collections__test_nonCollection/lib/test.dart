class A {
  void addAll(Iterable iterable) {}
}

void f() {
  A()..addAll(['a']);
}
