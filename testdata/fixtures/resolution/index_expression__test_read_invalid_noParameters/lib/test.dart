class A {
  int operator []() => 0;
}

void f(A foo) {
  foo[[]];
}
