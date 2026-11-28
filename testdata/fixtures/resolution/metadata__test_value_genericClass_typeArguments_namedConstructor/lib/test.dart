class A<T> {
  final T f;
  const A.named(this.f);
}

@A<int>.named(42)
void f() {}
