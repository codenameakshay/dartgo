U foo<T, U>(T a) => throw Error();

main() {
  bool v = foo(0);
}
