class A {
  static A make(int x) => throw 0;
}
A f() => .make(1, 2);
