class A {
  void foo<T>() {}
}
augment class A {
  augment void foo<T, U>();
}

void f(A a) {
  a.foo<int>();
}
