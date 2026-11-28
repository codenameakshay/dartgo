class A<T> {
  final int f;
  const A.named(this.f);
}

@A.named(42)
void f() {}
