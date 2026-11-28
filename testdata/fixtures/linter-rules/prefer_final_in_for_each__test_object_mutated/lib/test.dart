class A {
  int a;
  A(this.a);
}

f() {
  for (var A(:a) in [A(1)]) {
    a += 2;
  }
}
