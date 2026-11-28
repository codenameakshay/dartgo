 class A<T> {
  final T f;
  const A(this.f);
}

@A(42)
void f() {}
