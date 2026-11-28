class A {
  final int f;
  const A(this.f);
}

typedef B = A;

@B(42)
void f() {}
