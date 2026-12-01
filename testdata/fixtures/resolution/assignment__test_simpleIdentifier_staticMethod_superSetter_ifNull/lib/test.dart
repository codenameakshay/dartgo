class A {
  set x(num _) {}
}

class B extends A {
  static void x() {}

  void f() {
    x ??= 2;
  }
}
