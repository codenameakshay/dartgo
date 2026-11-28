class A {
  int a, b;
  A(this.a, this.b);
}
f() {
  var A(a: x, b: _) = A(1, 2);
}
