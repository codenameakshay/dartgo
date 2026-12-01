class A<T> {
  void foo(T value) {}
}

void f(A<int> a) {
  (a).foo ??= 0;
}
