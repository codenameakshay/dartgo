class B<T1, T2> {
  const B();
}

class C<E1> {
  void foo<E2>([B<E1, E2> b = const B()]) {}
}
