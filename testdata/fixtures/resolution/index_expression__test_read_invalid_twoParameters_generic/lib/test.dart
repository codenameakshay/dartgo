class A<T> {
  int operator [](List<T> index, int extra) => 0;
}

void f(A<int> foo) {
  foo[[]];
}
