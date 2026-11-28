class A {
  static void foo<T>() {}
}
augment class A {
  augment static void foo<T, U>();
}

void f() {
  A.foo<int>();
}
