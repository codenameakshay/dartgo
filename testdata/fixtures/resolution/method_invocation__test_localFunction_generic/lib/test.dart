void f() {
  T g<T, U>(T a, U b) => throw 0;
  g(1, '2');
}
