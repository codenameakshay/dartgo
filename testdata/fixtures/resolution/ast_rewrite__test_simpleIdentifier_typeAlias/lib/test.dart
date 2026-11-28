class A {
  void call() {}
}
typedef B = A;
Function f(B b) => b;
