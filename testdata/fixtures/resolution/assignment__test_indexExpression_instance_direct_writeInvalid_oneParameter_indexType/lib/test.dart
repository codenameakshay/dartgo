class A {
  void operator []=(int index) {}
}

void f(A foo) {
  foo['bar'] = 0;
}
