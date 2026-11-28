class A {
  void call() {}
}
Function f<X extends A, Y extends X?>(Y y) => y;
