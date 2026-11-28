class A {
  final int x;
  A(int a) : x = (() => a + 1)();
}
