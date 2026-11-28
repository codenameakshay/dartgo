class C {
  static double Function(int) get foo => throw Error();
}

main() {
  C.foo(0);
}
