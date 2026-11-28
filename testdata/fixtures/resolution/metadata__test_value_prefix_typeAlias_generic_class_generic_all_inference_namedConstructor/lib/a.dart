class A<T> {
  final T f;
  const A.named(this.f);
}

typedef B<U> = A<U>;
