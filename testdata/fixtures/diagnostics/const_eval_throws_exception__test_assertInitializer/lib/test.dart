class A {
  const A(int x, int y) : assert(x < y);
}
var v = const A(3, 2);
