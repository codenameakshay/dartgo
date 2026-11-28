class A {
  void where(bool Function(Object) f) {}

  void m(A a) {
    a.where((e) => e is String);
  }
}

