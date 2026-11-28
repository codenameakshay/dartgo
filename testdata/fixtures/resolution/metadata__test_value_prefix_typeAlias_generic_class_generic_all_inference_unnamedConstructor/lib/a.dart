class A<T> {
  final T f;
  const A(this.f);
}

typedef B<U> = A<U>;
