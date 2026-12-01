class A {
  int operator [](int index, int extra) => 0;
}

void f(A foo) {
  foo..['bar'];
}
