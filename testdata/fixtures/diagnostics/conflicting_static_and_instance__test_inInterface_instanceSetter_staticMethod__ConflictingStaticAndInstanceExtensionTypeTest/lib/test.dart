extension type A(int it) {
  set foo(_) {}
}

extension type B(int it) implements A {
  static void foo() {}
}
