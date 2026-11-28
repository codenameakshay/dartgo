class A {
  int x;
  final Object y;
  A(this.x) : y = (() {
    x = 0;
  });
}
