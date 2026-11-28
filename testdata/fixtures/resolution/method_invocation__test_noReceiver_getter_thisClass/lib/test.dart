class C {
  double Function(int) get foo => throw Error();

  void bar() {
    foo(0);
  }
}
