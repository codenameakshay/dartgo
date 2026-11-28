class A<T> {
  static void foo<U>(int a, U u) {}
}

void f() {
  A.foo;
}
