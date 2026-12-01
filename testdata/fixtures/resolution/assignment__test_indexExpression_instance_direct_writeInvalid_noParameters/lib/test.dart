class A {
  void operator []=() {}
}

void f(A foo) {
  foo[[]] = 0;
}
