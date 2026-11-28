class A {
  void where(bool Function(Object) g) {}
}

void f(A a) {
  a.where((e) => e is String);
}
