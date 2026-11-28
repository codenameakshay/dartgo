 class A<T> {
  final List<List<T>> f;
  const A(this.f);
}

@A([])
void f() {}
