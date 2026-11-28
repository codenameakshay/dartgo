class A {
  factory A(int a) => throw 0;
}

void f() {
  const A(0);
}
