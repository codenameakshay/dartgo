class A {
  void operator []=(List<int> index, int value, int extra) {}
}

void f(A foo) {
  foo..[[]] = 0;
}
