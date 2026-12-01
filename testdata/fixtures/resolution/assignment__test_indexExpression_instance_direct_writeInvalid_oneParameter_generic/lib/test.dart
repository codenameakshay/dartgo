class A<T> {
  void operator []=(List<T> index) {}
}

void f(A<int> foo) {
  foo[[]] = 0;
}
