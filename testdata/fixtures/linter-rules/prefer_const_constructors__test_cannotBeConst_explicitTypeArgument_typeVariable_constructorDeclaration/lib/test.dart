class A<T> {
  const A({required List<T> p});

  factory A.named() => A(p: <T>[]);
}
