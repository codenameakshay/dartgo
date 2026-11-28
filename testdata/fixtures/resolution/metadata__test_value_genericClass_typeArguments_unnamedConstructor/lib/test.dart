 class A<T> {
  final T f;
  const A(this.f);
}

@A<int>(42)
void f() {}
