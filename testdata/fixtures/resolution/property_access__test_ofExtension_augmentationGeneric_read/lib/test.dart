class A<T> {}

extension E<U> on A<U> {}

void f(A<int> a) {
  (a).foo;
}

augment extension E<U> {
  U get foo => throw 0;
}
