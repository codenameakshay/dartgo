class A {
  const A();
}

void f(int named) {
  @A.named(42)
  int x = 0;
}
