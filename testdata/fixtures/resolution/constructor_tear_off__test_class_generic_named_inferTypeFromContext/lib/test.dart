class A<T> {
  A.foo();
}

A<int> Function() bar() {
  return A.foo;
}
