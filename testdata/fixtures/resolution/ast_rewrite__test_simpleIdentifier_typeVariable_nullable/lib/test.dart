class A {
  void call() {}
}
Function f<X extends A>(X? x) => x;
