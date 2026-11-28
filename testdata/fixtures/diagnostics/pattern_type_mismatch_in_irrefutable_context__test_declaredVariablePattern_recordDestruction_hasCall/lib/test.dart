void f((A,) x) {
  var (int Function(int) v,) = x;
}

class A {
  int call(int x) => x;
}
